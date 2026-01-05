// File: dnsserver/dnsserver.go
package dnsserver

import (
	"crypto/tls"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"GoHole/config"
	"GoHole/services"

	"github.com/miekg/dns"
)

type DNSServer struct {
	Blocklist *services.BlocklistService
	WhiteList *services.WhitelistService
	Report    *services.ReportService
	Addr      string
	TLSAddr   string
	Cache     map[string]cacheEntry
	mu        sync.RWMutex
	UpstreamServers  []string
	TTL       time.Duration
}

type cacheEntry struct {
	msg     *dns.Msg
	expires time.Time
}

func New(blocklist *services.BlocklistService, report *services.ReportService, addr, tlsaddr string, whiteList *services.WhitelistService) *DNSServer {
	cfg, err := config.LoadConfig("settings.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	return &DNSServer{
		Blocklist: blocklist,
		Report:    report,
		Addr:      addr,
		TLSAddr:   tlsaddr,
		Cache:     make(map[string]cacheEntry),
		UpstreamServers:  cfg.DNS.UpstreamServers,
		TTL:       10 * time.Minute,
		WhiteList: whiteList,
	}
}

func (s *DNSServer) IsBlockedDeep(name string) bool {
    name = strings.ToLower(name)
    name = strings.TrimSuffix(name, ".")
    
    // Exact Domain Blocked?
    if s.Blocklist.IsBlocked(name + ".") {
        return true
    }
    
    // Subdomain block?
    parts := strings.Split(name, ".")
    for i := 1; i < len(parts); i++ {
        parent := strings.Join(parts[i:], ".") + "."
        if s.Blocklist.IsBlocked(parent) {
            return true
        }
    }
    
    return false
}

func (s *DNSServer) ResolveDomain(q dns.Question, clientIP string, queryType string) []dns.RR {
	domain := q.Name
	cacheKey := domain + ":" + string(rune(q.Qtype))

	// Check Cache
	s.mu.RLock()
	entry, cached := s.Cache[cacheKey]
	s.mu.RUnlock()

	if cached && time.Now().Before(entry.expires) {
		log.Printf("[CACHE %s] %s type %d", queryType, domain, q.Qtype)
		return entry.msg.Answer
	}

	var rr []dns.RR
	blocked := false

	// is whitelisted?
	if s.WhiteList.IsWhitelisted(domain) {
		resp, err := s.queryUpstream(q)
		if err == nil {
			rr = append(rr, resp.Answer...)
		}
		blocked = false
		log.Printf("[WHITELISTED] %s", domain)

	// is on blocklist?
	} else if s.IsBlockedDeep(domain) {
		blocked = true
		switch q.Qtype {
		case dns.TypeA:
			// yes return 0.0.0.0 or :::: for IPv6
			block, _ := dns.NewRR(domain + " A 0.0.0.0")
			rr = append(rr, block)
		case dns.TypeAAAA:
			block, _ := dns.NewRR(domain + " AAAA ::")
			rr = append(rr, block)
		default:
		}
		log.Printf("[BLOCKED %s] %s", queryType, domain)

	// Call upstream dns
	} else {
		resp, err := s.queryUpstream(q)
		if err == nil {
			rr = append(rr, resp.Answer...)
		} else {
			log.Printf("[UPSTREAM ERROR %s] %s: %v", queryType, domain, err)
		}
		log.Printf("[ALLOWED %s] %s", queryType, domain)
	}

	// Set to cache
	s.mu.Lock()
	s.Cache[cacheKey] = cacheEntry{
		msg:     &dns.Msg{Answer: rr},
		expires: time.Now().Add(s.TTL),
	}
	s.mu.Unlock()

	// Log report
	s.Report.Log(services.Report{
		Timestamp: time.Now(),
		Domain:    domain,
		QType:     dns.TypeToString[q.Qtype],
		Blocked:   blocked,
		ClientIP:  clientIP,
		Type:      queryType,
	})

	return rr
}

// Queries the configured upstream dns servers
func (s *DNSServer) queryUpstream(q dns.Question) (*dns.Msg, error) {
	c := new(dns.Client)
	c.Timeout = 5 * time.Second
	
	req := new(dns.Msg)
	req.SetQuestion(q.Name, q.Qtype)

	var lastErr error
	
	for i, upstream := range s.UpstreamServers {
		resp, _, err := c.Exchange(req, upstream)
		
		if err == nil && resp != nil {
			if i > 0 {
				log.Printf("[UPSTREAM FAILOVER] Used server %d (%s) for %s", i+1, upstream, q.Name)
			}
			return resp, nil
		}
		
		lastErr = err
		log.Printf("[UPSTREAM RETRY] Server %s failed for %s: %v", upstream, q.Name, err)
		
		if i < len(s.UpstreamServers)-1 {
			continue
		}
	}

	return nil, fmt.Errorf("all upstream servers failed, last error: %v", lastErr)
}

func (s *DNSServer) StartDNSServer() error {
    handler := s.createHandler("DNS-Over-UDP/TCP")
    dns.HandleFunc(".", handler)

    udpServer := &dns.Server{Addr: s.Addr, Net: "udp"}
    tcpServer := &dns.Server{Addr: s.Addr, Net: "tcp"}

    log.Println("DNS server running on", s.Addr, "(UDP & TCP)")

    go func() {
        if err := udpServer.ListenAndServe(); err != nil {
            log.Fatalf("UDP server failed: %v", err)
        }
    }()

    go func() {
        if err := tcpServer.ListenAndServe(); err != nil {
            log.Fatalf("TCP server failed: %v", err)
        }
    }()

    return nil
}

func (s *DNSServer) StartDNSTLSServer(certFile, keyFile string) error {
    handler := s.createHandler("DNS-Over-TLS")
    dns.HandleFunc(".", handler)

    tlsConfig := loadTLSConfig(certFile, keyFile)
    tlsServer := &dns.Server{Addr: s.TLSAddr, Net: "tcp", TLSConfig: tlsConfig}

    log.Println("DNS-over-TLS running on", s.TLSAddr)

    go func() {
        if err := tlsServer.ListenAndServe(); err != nil {
            log.Fatalf("DoT server failed: %v", err)
        }
    }()

    return nil
}

func (s *DNSServer) createHandler(dnsType string) func(dns.ResponseWriter, *dns.Msg) {
    return func(w dns.ResponseWriter, r *dns.Msg) {
        s.handleDNS(w, r, dnsType)
    }
}

func (s *DNSServer) handleDNS(w dns.ResponseWriter, r *dns.Msg, dnsType string) {
    response := new(dns.Msg)
    response.SetReply(r)
    response.Authoritative = true
    response.RecursionAvailable = true
    response.Rcode = dns.RcodeSuccess

    clientIP := w.RemoteAddr().String()

    if len(r.Question) == 1 {
        rr := s.ResolveDomain(r.Question[0], clientIP, dnsType)
        response.Answer = append(response.Answer, rr...)
        w.WriteMsg(response)
        return
    }

    results := make(chan []dns.RR, len(r.Question))
    var wg sync.WaitGroup

    for _, q := range r.Question {
        wg.Add(1)
        go func(q dns.Question) {
            defer wg.Done()
            rr := s.ResolveDomain(q, clientIP, dnsType)
            results <- rr
        }(q)
    }

    wg.Wait()
    close(results)

    for rrs := range results {
        response.Answer = append(response.Answer, rrs...)
    }

    w.WriteMsg(response)
}
func loadTLSConfig(certFile, keyFile string) *tls.Config {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        log.Fatalf("Failed loading TLS cert: %v", err)
    }

    return &tls.Config{
        MinVersion: tls.VersionTLS12,
        Certificates: []tls.Certificate{cert},
        NextProtos: []string{"dot"},
    }
}