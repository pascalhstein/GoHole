package main

import (
	"database/sql"
	"log"

	"GoHole/config"
	"GoHole/utils"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func InitDB(path string, cfg *config.Config) error {
    var err error
    db, err = sql.Open("sqlite", path)
    if err != nil {
        return err
    }

    createBlockListAll := `
    CREATE TABLE IF NOT EXISTS blocklist_all (
			domain TEXT PRIMARY KEY,
            source TEXT
		);
	CREATE INDEX IF NOT EXISTS idx_domain ON blocklist_all(domain);
    `
    _, err = db.Exec(createBlockListAll)
    if err != nil {
        return err
    }

    _, err = db.Exec(`
		PRAGMA journal_mode=WAL;
		PRAGMA synchronous=NORMAL;
		PRAGMA cache_size=10000;
	`)

    createDomains := `
    CREATE TABLE IF NOT EXISTS blocklist_domains (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        domain TEXT UNIQUE NOT NULL
    );
    `
    _, err = db.Exec(createDomains)
    if err != nil {
        return err
    }

    createSources := `
    CREATE TABLE IF NOT EXISTS blocklist_sources (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        url TEXT UNIQUE NOT NULL
    );
    `
    _, err = db.Exec(createSources)
    if err != nil {
        return err
    }

    for _, b := range cfg.DefaultBlocklistSources {
        var count int
        err = db.QueryRow("SELECT COUNT(*) FROM blocklist_sources WHERE url = ?", b).Scan(&count)
        if err != nil {
            return err
        }

        if count == 0 {
            _, err = db.Exec("INSERT INTO blocklist_sources(url) VALUES(?)", b)
            if err != nil {
                return err
            }
            log.Printf("Added default Blocklist Source: %b", b)
        }
    }

    createUsers := `
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        username TEXT UNIQUE NOT NULL,
        password TEXT NOT NULL
    );
    `
    _, err = db.Exec(createUsers)
    if err != nil {
        return err
    }

    var count int
    err = db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", "admin").Scan(&count)
    if err != nil {
        return err
    }
    if count == 0 {
        hashed := utils.HashPassword("admin")
        _, err = db.Exec("INSERT INTO users(username, password) VALUES(?, ?)", "admin", hashed)
        if err != nil {
            return err
        }
        log.Println("Default admin/admin created")
    }

    createReportsTable := `
    CREATE TABLE IF NOT EXISTS reports (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp TEXT NOT NULL,
        domain TEXT NOT NULL,
        qType TEXT NOT NULL,
        blocked INTEGER NOT NULL,
        clientIP TEXT NOT NULL,
        type TEXT NOT NULL
    );
    `
    _, err = db.Exec(createReportsTable)
    if err != nil {
        return err
    }

    createSystemLogs := `
    CREATE TABLE IF NOT EXISTS system_logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp TEXT NOT NULL,
        level TEXT NOT NULL,
        message TEXT NOT NULL
    );
    `
    _, err = db.Exec(createSystemLogs)
    if err != nil {
        return err
    }

    createWhiteList := `
    CREATE TABLE IF NOT EXISTS whitelist (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        domain TEXT NOT NULL,
        timestamp TEXT NOT NULL,
        message TEXT NOT NULL
    );
    `
    _, err = db.Exec(createWhiteList)
    if err != nil {
        return err
    }

    log.Println("SQLite initialized successfully")
    return nil
}
