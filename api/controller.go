package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"GoHole/config"
	"GoHole/dnsserver"
	"GoHole/services"

	"github.com/gorilla/mux"
)

func RegisterAdminAPI(router *mux.Router, blocklistService *services.BlocklistService, userService *services.UserService, reportService *services.ReportService, config *config.Config, systemService *services.SystemService, dnsServer *dnsserver.DNSServer, whiteListService *services.WhitelistService) {
    router.HandleFunc("/blocklist/custom-domains", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            q := r.URL.Query()
            offset, _ := strconv.Atoi(q.Get("offset"))
            limit, _ := strconv.Atoi(q.Get("limit"))
            if limit == 0 {
                limit = 100 // default
            }
            domains, err := blocklistService.GetAllCustomDomains(offset, limit)
            if err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            json.NewEncoder(w).Encode(map[string]any{
                "offset": offset,
                "limit":  limit,
                "data":   domains,
            })
        case "POST":
            var body struct{ Domain string }
            if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Domain == "" {
                http.Error(w, "Invalid request body", http.StatusBadRequest)
                return
            }
            if err := blocklistService.AddDomain(body.Domain); err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
            w.Write([]byte("Domain added"))
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET", "POST")

    router.HandleFunc("/blocklist/domains", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            q := r.URL.Query()
            offset, _ := strconv.Atoi(q.Get("offset"))
            limit, _ := strconv.Atoi(q.Get("limit"))
            if limit == 0 {
                limit = 100 // default
            }
            domains, err := blocklistService.GetAllDomains(offset, limit)
            if err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            json.NewEncoder(w).Encode(map[string]any{
                "offset": offset,
                "limit":  limit,
                "data":   domains,
            })
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET")

    router.HandleFunc("/whitelist/domains", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            q := r.URL.Query()
            offset, _ := strconv.Atoi(q.Get("offset"))
            limit, _ := strconv.Atoi(q.Get("limit"))
            if limit == 0 {
                limit = 100 // default
            }
            domains, err := whiteListService.GetAllWhitelistDomains(offset, limit)
            if err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            json.NewEncoder(w).Encode(map[string]any{
                "offset": offset,
                "limit":  limit,
                "data":   domains,
            })
        case "POST":
            var body struct{ Domain string }
            if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Domain == "" {
                http.Error(w, "Invalid request body", http.StatusBadRequest)
                return
            }
            if err := whiteListService.AddWhiteListDomain(body.Domain); err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
            w.Write([]byte("Domain added"))
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET","POST")

    router.HandleFunc("/blocklist/domains/count", func(w http.ResponseWriter, r *http.Request) {
        count := blocklistService.CountAllDomainsInMap()
        json.NewEncoder(w).Encode(count)
    }).Methods("GET")

    router.HandleFunc("/blocklist/domains/{id}", func(w http.ResponseWriter, r *http.Request) {
        domain := r.URL.Query().Get("domain")
        vars := mux.Vars(r)
        id, _ := strconv.Atoi(vars["id"])
        if !strings.HasSuffix(domain, ".") {
            domain += "."
        }
        if err := blocklistService.RemoveDomain(id, domain); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Write([]byte("Domain removed"))
    }).Methods("DELETE")

    router.HandleFunc("/whitelist/domains/{id}", func(w http.ResponseWriter, r *http.Request) {
        domain := r.URL.Query().Get("domain")
        vars := mux.Vars(r)
        id, _ := strconv.Atoi(vars["id"])
        if !strings.HasSuffix(domain, ".") {
            domain += "."
        }
        if err := whiteListService.RemoveWhitelistDomain(id, domain); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Write([]byte("Domain removed"))
    }).Methods("DELETE")

    router.HandleFunc("/blocklist/sources", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            q := r.URL.Query()
            offset, _ := strconv.Atoi(q.Get("offset"))
            limit, _ := strconv.Atoi(q.Get("limit"))
            if limit == 0 {
                limit = 100 // default
            }
            sources, err := blocklistService.GetAllSources(offset, limit)
            if err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            json.NewEncoder(w).Encode(map[string]any{
                "offset": offset,
                "limit":  limit,
                "data":   sources,
            })
        case "POST":
            var body struct{ URL string }
            if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
                http.Error(w, "Invalid request body", http.StatusBadRequest)
                return
            }
            if err := blocklistService.AddSource(body.URL); err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
            w.Write([]byte("Source added"))
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET", "POST")

    router.HandleFunc("/blocklist/sources/{id}", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        id,_ := strconv.Atoi(vars["id"])
        if err := blocklistService.RemoveSource(id); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Write([]byte("Source removed"))
    }).Methods("DELETE")

    router.HandleFunc("/blocklist/check-access/{domain}", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        domain := vars["domain"]
        //result := blocklistService.IsBlocked(domain)
        result := dnsServer.IsBlockedDeep(domain);
        w.Header().Set("Content-Type", "application/json")

        var status string
        if result == true {
            status = "BLOCKED"
        } else {
            status = "ALLOWED"
        }

        result2,_ := blocklistService.FindDomain(domain)
        json.NewEncoder(w).Encode(map[string]any{
            "status": status,
            "foundIn": result2,
        })
        
        
    }).Methods("POST")

    router.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            users, err := userService.GetAllUsers()
            if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(users)
        case "POST":
            var body struct {
                Username string `json:"username"`
                Password string `json:"password"`
            }
            if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password == "" {
                http.Error(w, "Invalid request body", http.StatusBadRequest)
                return
            }
            if err := userService.AddUser(body.Username, body.Password); err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
            w.Write([]byte("User added"))
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET", "POST")

    router.HandleFunc("/users/{username}", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        username := vars["username"]
        if err := userService.RemoveUser(username); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Write([]byte("User removed"))
    }).Methods("DELETE")

    router.HandleFunc("/reports/history", func(w http.ResponseWriter, r *http.Request) {
        query := r.URL.Query()
        startStr := query.Get("start")
        endStr := query.Get("end")
        filterStr := query.Get("filter")
        offset, _ := strconv.Atoi(query.Get("offset"))
        limit, _ := strconv.Atoi(query.Get("limit"))
        if limit == 0 {
            limit = 100 // default
        }
            
        var startTime, endTime *time.Time
        if startStr != "" {
            t, err := time.Parse(time.RFC3339, startStr)
            if err != nil {
                http.Error(w, "Invalid start time", http.StatusBadRequest)
                return
            }
            startTime = &t
        }
        if endStr != "" {
            t, err := time.Parse(time.RFC3339, endStr)
            if err != nil {
                http.Error(w, "Invalid end time", http.StatusBadRequest)
                return
            }
            endTime = &t
        }

        reports, err := reportService.GetReports(startTime, endTime, &filterStr, offset, limit)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]any{
            "offset": offset,
            "limit":  limit,
            "data":   reports,
        })
    }).Methods("GET")

    router.HandleFunc("/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        
        reports, err := reportService.GetSummary()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(reports)
    }).Methods("GET")

    router.HandleFunc("/settings", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(config)
        case "PUT":
            // validate json
            if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
                http.Error(w, "Invalid JSON", http.StatusBadRequest)
                return
            }
            if len(config.DNS.UpstreamServers) == 0 {
                http.Error(w, "At least one upstream server required", http.StatusBadRequest)
                return
            }
            config.WriteConfiguration(config)
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode("Settings saved successfully")
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("GET", "PUT")

    router.HandleFunc("/restart-dns", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(config)
    }).Methods("GET")

    router.HandleFunc("/reports/live", func(w http.ResponseWriter, r *http.Request) {
        limitStr := r.URL.Query().Get("limit")
        if limitStr == "" {
            limitStr = "100"
        }

        limit, err := strconv.Atoi(limitStr)
        if err != nil || limit < 1 {
            limit = 100
        }

        reports, err := reportService.GetLatestReports(limit)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(reports)
    }).Methods("GET")

    router.HandleFunc("/system/status", func(w http.ResponseWriter, r *http.Request) {
        systemStatus := systemService.GetSystemInfo()
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(systemStatus)
    }).Methods("GET")

    router.HandleFunc("/system/messages", func(w http.ResponseWriter, r *http.Request) {
        q := r.URL.Query()
        offset, _ := strconv.Atoi(q.Get("offset"))
        limit, _ := strconv.Atoi(q.Get("limit"))
        if limit == 0 {
            limit = 100 // default
        }
        logs, err := systemService.GetSystemMessages(offset, limit)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]any{
            "offset": offset,
            "limit":  limit,
            "data":   logs,
        })
    }).Methods("GET")

    router.HandleFunc("/blocklist/reload", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "POST":
            count, err := blocklistService.LoadBlocklists()
            if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(map[string]any{
                "status": "Blocklist reloaded",
                "domains": count,
            })
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    }).Methods("POST")

    router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(map[string]any{
            "status": "Up and running",
        })
    }).Methods("POST")
}