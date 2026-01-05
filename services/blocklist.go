package services

import (
	"bufio"
	"database/sql"
	//"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
    "net"

	lru "github.com/hashicorp/golang-lru/v2"
)

type BlocklistService struct {
	db     *sql.DB
	cache  *lru.Cache[string, bool]
	system *SystemService
	mu     sync.RWMutex 
}

func NewBlocklistService(db *sql.DB, system *SystemService) *BlocklistService {
	cache, err := lru.New[string, bool](50000)
	if err != nil {
		log.Fatalf("Failed to create LRU cache: %v", err)
	}

	return &BlocklistService{
		db:     db,
		cache:  cache,
		system: system,
	}
}

func isValidDomain(domain string) bool {
	if domain == "" {
		return false
	}
	re := regexp.MustCompile(`^([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$`)
	return re.MatchString(domain)
}

func (s *BlocklistService) LoadBlocklists() (int32, error) {
    tx, err := s.db.Begin()
    if err != nil {
        return 0, err
    }
    defer tx.Rollback()

    _, err = tx.Exec("DELETE FROM blocklist_all")
    if err != nil {
        return 0, err
    }

    stmt, err := tx.Prepare("INSERT OR IGNORE INTO blocklist_all(domain, source) VALUES(?, ?)")
    if err != nil {
        return 0, err
    }
    defer stmt.Close()

    var count int32

    rows, err := s.db.Query("SELECT url FROM blocklist_sources")
    if err != nil {
        return 0, err
    }
    defer rows.Close()

    for rows.Next() {
        var url string
        rows.Scan(&url)

        loaded, err := s.loadFromURL(url, stmt)
        if err != nil {
            log.Printf("Error loading %s: %v", url, err)
        } else {
            count += loaded
            log.Printf("Loaded %d domains from %s", loaded, url)
        }
    }

    rows2, err := s.db.Query("SELECT domain FROM blocklist_domains")
    if err != nil {
        return 0, err
    }
    defer rows2.Close()

    for rows2.Next() {
        var domain string
        rows2.Scan(&domain)

        if !strings.HasSuffix(domain, ".") {
            domain += "."
        }

        _, err := stmt.Exec(domain, "CustomDomain")
        if err == nil {
            count++
        }
    }

    if err := tx.Commit(); err != nil {
        return 0, err
    }

    s.mu.Lock()
    s.cache.Purge()
    s.mu.Unlock()

    log.Printf("Blocklist loaded: %d domains", count)
    return count, nil
}


func (s *BlocklistService) loadFromURL(url string, stmt *sql.Stmt) (int32, error) {
    resp, err := http.Get(url)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()

    scanner := bufio.NewScanner(resp.Body)
    var count int32

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())

        // Skip empty and commented lines
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        domain := ""

        if strings.HasPrefix(line, "||") {
            d := strings.TrimPrefix(line, "||")
            d = strings.TrimSuffix(d, "^")
            d = strings.TrimSpace(d)
            domain = d
        }

        if domain == "" {
            fields := strings.Fields(line)
            if len(fields) >= 2 {
                // hosts file
                if net.ParseIP(fields[0]) != nil {
                    domain = fields[1]
                }
            }
        }

        if domain == "" {
            if strings.HasPrefix(line, "127.") ||
                strings.HasPrefix(line, "0.0.0.0") ||
                strings.HasPrefix(line, "::") {
                continue
            }

            domain = line
        }

        domain = normalizeDomain(domain)
        if domain == "" {
            continue
        }

        _, err := stmt.Exec(domain, url)
        if err == nil {
            count++
        }
    }

    return count, scanner.Err()
}

func normalizeDomain(d string) string {
    d = strings.ToLower(d)

    remove := []string{"*", "/", "^", "|"}
    for _, r := range remove {
        d = strings.ReplaceAll(d, r, "")
    }

    if !strings.Contains(d, ".") {
        return ""
    }

    if !strings.HasSuffix(d, ".") {
        d += "."
    }

    return d
}

func (s *BlocklistService) AddDomain(domain string) error {
	if !strings.HasSuffix(domain, ".") {
		domain += "."
	}

	_, err := s.db.Exec("INSERT OR IGNORE INTO blocklist_domains(domain) VALUES(?)", domain)
	if err != nil {
		return err
	}

	_, err = s.db.Exec("INSERT OR IGNORE INTO blocklist_all(domain, source) VALUES(?,?)", domain, "CustomDomain")
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.cache.Add(domain, true)
	s.mu.Unlock()

	return nil
}

func (s *BlocklistService) AddSource(url string) error {
	_, err := s.db.Exec("INSERT OR IGNORE INTO blocklist_sources(url) VALUES(?)", url)
	if err != nil {
		return err
	}

	log.Println("Source added. Reload the Blocklists to load domains from this source.")
	return nil
}

func (s *BlocklistService) CountAllDomainsInMap() int32 {
	var count int32
	err := s.db.QueryRow("SELECT COUNT(*) FROM blocklist_all").Scan(&count)
	if err != nil {
		log.Printf("Failed to count domains: %v", err)
		return 0
	}
	return count
}

func (s *BlocklistService) GetAllCustomDomains(offset, limit int) ([]string, error) {
	rows, err := s.db.Query(`
        SELECT domain 
        FROM blocklist_domains 
        ORDER BY domain ASC
        LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	domains := []string{}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

type AllDomainResult struct {
    Domain string
    Source string
}
func (s *BlocklistService) GetAllDomains(offset, limit int) ([]AllDomainResult, error) {
	rows, err := s.db.Query(`
        SELECT domain, source 
        FROM blocklist_all 
        ORDER BY domain ASC
        LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	domains := []AllDomainResult{}
	for rows.Next() {
		var a AllDomainResult
		if err := rows.Scan(&a.Domain, &a.Source); err != nil {
			return nil, err
		}
		domains = append(domains, a)
	}
	return domains, rows.Err()
}

type FoundDomain struct {
    Domain  string
    FoundIn string
    Source  *string
}

func (s *BlocklistService) FindDomain(domain string) (*FoundDomain, error) {
    var d string
    var source string

    err := s.db.QueryRow(`
        SELECT domain, source
        FROM blocklist_all
        WHERE domain = ?
        LIMIT 1`, domain).Scan(&d, &source)

    if err == nil {
        return &FoundDomain{
            Domain:  d,
            FoundIn: "GlobalBlock",
            Source:  &source,
        }, nil
    }
    if err != sql.ErrNoRows {
        return nil, err
    }

    err = s.db.QueryRow(`
        SELECT domain
        FROM blocklist_domains
        WHERE domain = ?
        LIMIT 1`, domain).Scan(&d)

    if err == nil {
        return &FoundDomain{
            Domain:  d,
            FoundIn: "CustomDomains",
            Source:  nil,
        }, nil
    }
    if err != sql.ErrNoRows {
        return nil, err
    }

    return nil, nil
}


func (s *BlocklistService) RemoveDomain(id int, domain string) error {
	if !strings.HasSuffix(domain, ".") {
		domain += "."
	}

	_, err := s.db.Exec("DELETE FROM blocklist_domains WHERE id = ?", id)
	if err != nil {
		return err
	}

	_, err = s.db.Exec("DELETE FROM blocklist_all WHERE domain = ?", domain)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.cache.Remove(domain)
	s.mu.Unlock()

	return nil
}

func (s *BlocklistService) RemoveSource(id int) error {
	_, err := s.db.Exec("DELETE FROM blocklist_sources WHERE id = ?", id)
	if err != nil {
		return err
	}

	log.Println("Source removed. Run LoadBlocklists() to update blocklist.")
	return nil
}

func (s *BlocklistService) GetAllSources(offset, limit int) ([]string, error) {
	rows, err := s.db.Query(`
        SELECT url 
        FROM blocklist_sources 
        ORDER BY url ASC
        LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources := []string{}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		sources = append(sources, d)
	}
	return sources, rows.Err()
}

func (s *BlocklistService) IsBlocked(domain string) bool {
	if !strings.HasSuffix(domain, ".") {
		domain += "."
	}

	s.mu.RLock()
	if blocked, ok := s.cache.Get(domain); ok {
		s.mu.RUnlock()
		return blocked
	}
	s.mu.RUnlock()

	var exists bool
	err := s.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM blocklist_all WHERE domain = ?)",
		domain,
	).Scan(&exists)

	if err != nil {
		log.Printf("DB query error for %s: %v", domain, err)
		return false
	}

	s.mu.Lock()
	s.cache.Add(domain, exists)
	s.mu.Unlock()

	return exists
}

func cleanLine(line string) string {
	line = strings.TrimSpace(line)

	if line == "" || strings.HasPrefix(line, "#") {
		return ""
	}

	line = strings.TrimPrefix(line, "||")
	line = strings.TrimSuffix(line, "^")

	return line
}