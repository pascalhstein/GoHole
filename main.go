package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"GoHole/api"
	"GoHole/config"
	"GoHole/dnsserver"
	"GoHole/services"
	"GoHole/workers"
)

func main() {
	var err error

    cfg, err := config.LoadConfig("settings.json")
    log.Println("Loaded settings.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

    err = InitDB(cfg.Database.File, cfg)
    if err != nil {
        log.Fatalf("Failed to init DB: %v", err)
    }

    userService := services.NewUserService(db)
    reportService := services.NewReportService(db)
    systemService := services.NewSystemService("gohole.db", db)
    blocklistService := services.NewBlocklistService(db, systemService)
    whiteListService := services.NewWhitelistService(db)

    workers.StartBlocklistUpdater(blocklistService, systemService, cfg.BlocklistWorkerInterval)

    err2 := whiteListService.LoadWhitelist()
    if err2 != nil {
        log.Fatalf("Could not load whitelist")
    }
    log.Println("Loaded Whitelist")

	server := dnsserver.New(blocklistService, reportService, cfg.DNS.ListenAddr, cfg.DNS.TLSListenAddr, whiteListService)
	go func() {
        if(cfg.DNS.TLSPemFile != "" && cfg.DNS.TLSKeyFile != "") {
            if err := server.StartDNSTLSServer(cfg.DNS.TLSPemFile, cfg.DNS.TLSKeyFile); err != nil {
			    log.Fatalf("DNS Server failed: %v", err)
		    }
        }
        if err := server.StartDNSServer(); err != nil {
			log.Fatalf("DNS Server failed: %v", err)
		}
	}()

    router := mux.NewRouter()

    router.HandleFunc("/api/login", api.LoginHandler(userService)).Methods("POST")

    adminRouter := router.PathPrefix("/api/admin").Subrouter()
    adminRouter.Use(APIAuthMiddleware(userService))

    api.RegisterAdminAPI(
        adminRouter,
        blocklistService,
        userService,
        reportService,
        cfg,
        systemService,
        server,
        whiteListService,
    )

    dnsserver.RegisterWebDNSServer(router, blocklistService, reportService, server)

    fs := http.FileServer(http.Dir("./frontend"))
    router.PathPrefix("/dashboard.html").Handler(AuthMiddleware(userService)(fs))
    router.PathPrefix("/docs.html").Handler(AuthMiddleware(userService)(fs))
    router.PathPrefix("/").Handler(fs)

    printStartupInfo(cfg)

    if cfg.Web.PemFile != "" && cfg.Web.KeyFile != "" {
        log.Fatal(http.ListenAndServeTLS(cfg.Web.ListenAddr, cfg.Web.PemFile, cfg.Web.KeyFile, router))
    } else {
        log.Fatal(http.ListenAndServe(cfg.Web.ListenAddr, router))
    }
}

func printStartupInfo(cfg *config.Config) {
    println("")
    println("========================================================")
    println("                     GoHole DNS Server                   ")
    println("========================================================")

    println(" Configuration:")
    println("   → Config File:         settings.json")
    println("   → Database:            gohole.db")
    println("   → Blocklist Interval:  ", cfg.BlocklistWorkerInterval, "min")

    println("")
    println(" DNS:")
    println("   → DNS Listen:          ", cfg.DNS.ListenAddr)
    if cfg.DNS.TLSListenAddr != "" {
        println("   → DNS-over-TLS:        ", cfg.DNS.TLSListenAddr)
        if cfg.DNS.TLSPemFile != "" && cfg.DNS.TLSKeyFile != "" {
            println("   → TLS Certificate:     ", cfg.DNS.TLSPemFile)
            println("   → TLS Key:             ", cfg.DNS.TLSKeyFile)
        } else {
            println("   → TLS:                 DISABLED (no cert/key)")
        }
    }

    println("")
    println(" Web Interface:")
    println("   → Listen:              ", cfg.Web.ListenAddr)
    if cfg.Web.PemFile != "" && cfg.Web.KeyFile != "" {
        println("   → HTTPS Enabled")
    } else {
        println("   → HTTP only")
    }

    println("")
    println(" Services:")
    println("   → Blocklist Worker:    RUNNING")
    println("   → Report Engine:       ACTIVE")
    println("   → User Service:        ACTIVE")
    println("   → System Service:      ACTIVE")

    println("")
    println(" Startup:")
    println("   → Dashboard:           http://", cfg.Web.ListenAddr,"/dashboard.html")
    println("   → Login Page:          http://", cfg.Web.ListenAddr,"/login")
    println("   → Default Credentials: admin/admin")
    println("")
    println("========================================================")
    println("")
}
