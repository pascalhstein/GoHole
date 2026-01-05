package services

import (
	"database/sql"
	"log"
    "time"
	"strings"
    "sync"

	lru "github.com/hashicorp/golang-lru/v2"
)

type WhitelistDomain struct {
	ID int
	Timestamp time.Time
	Domain    string
	Message     string
}

type WhitelistService struct {
	db     *sql.DB
	cache  *lru.Cache[string, bool]
	mu     sync.RWMutex
	inMemory map[string]struct{}
}

func NewWhitelistService(db *sql.DB) *WhitelistService {
	cache, err := lru.New[string, bool](50000)
	if err != nil {
		log.Fatalf("Failed to create LRU cache: %v", err)
	}

	return &WhitelistService{
		db:     db,
		cache:  cache,
		inMemory: make(map[string]struct{}),
	}
}

func (w *WhitelistService) IsWhitelisted(domain string) bool {
    if !strings.HasSuffix(domain, ".") {
        domain += "."
    }
    
    w.mu.RLock()
    defer w.mu.RUnlock()
    _, ok := w.inMemory[domain]
    return ok
}

func (w *WhitelistService) LoadWhitelist() error {
    rows, err := w.db.Query("SELECT domain FROM whitelist")
    if err != nil {
        return err
    }
    defer rows.Close()

    temp := make(map[string]struct{})
    for rows.Next() {
        var d string
        rows.Scan(&d)
        if !strings.HasSuffix(d, ".") {
            d += "."
        }
        temp[d] = struct{}{}
    }

    w.mu.Lock()
    w.inMemory = temp
    w.mu.Unlock()

    return nil
}

func (w *WhitelistService) AddWhiteListDomain(whitelistDomain string) error {
	if !strings.HasSuffix(whitelistDomain, ".") {
		whitelistDomain += "."
	}

	_, err := w.db.Exec("INSERT OR IGNORE INTO whitelist(domain) VALUES(?)", whitelistDomain)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.cache.Add(whitelistDomain, true)
	w.mu.Unlock()

	return nil
}

func (w *WhitelistService) CountAllWhitelistDomainsInMap() int32 {
	var count int32
	err := w.db.QueryRow("SELECT COUNT(*) FROM whitelist").Scan(&count)
	if err != nil {
		log.Printf("Failed to count domains: %v", err)
		return 0
	}
	return count
}

func (w *WhitelistService) RemoveWhitelistDomain(id int, domain string) error {
	if !strings.HasSuffix(domain, ".") {
		domain += "."
	}

	_, err := w.db.Exec("DELETE FROM whitelist WHERE id = ?", id)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.cache.Remove(domain)
	w.mu.Unlock()

	return nil
}

func (w *WhitelistService) GetAllWhitelistDomains(offset, limit int) ([]WhitelistDomain, error) {
	rows, err := w.db.Query(`
        SELECT * 
        FROM whitelist 
        ORDER BY domain ASC
        LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	whitelist_domains := []WhitelistDomain{}
	for rows.Next() {
        var w WhitelistDomain
        var ts string
        rows.Scan(&w.ID, &ts, &w.Domain, &w.Message)
        w.Timestamp, _ = time.Parse(time.RFC3339, ts)
        whitelist_domains = append(whitelist_domains, w)
	}

	return whitelist_domains, rows.Err()
}