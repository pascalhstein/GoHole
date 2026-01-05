package services

import (
	"database/sql"
	"log"
	"strings"
	"time"
)

type Report struct {
	ID        int 
	Timestamp time.Time
	Domain    string
	QType     string
	Blocked   bool
	ClientIP  string
	Type      string
}

type ReportService struct {
	db       *sql.DB
	chanLog chan Report
}

type DashboardSummary struct {
	MostBlocked  []DomainCount `json:"mostBlocked"`
	TotalBlocked int           `json:"totalBlocked"`
	TotalAllowed int           `json:"totalAllowed"`
	TopClients   []ClientCount `json:"topClients"`
}

type DomainCount struct {
	Domain string `json:"domain"`
	Count  int    `json:"count"`
}

type ClientCount struct {
	ClientIP string `json:"client"`
	Count  int    `json:"count"`
}

func NewReportService(db *sql.DB) *ReportService {
	rs := &ReportService{
		db:      db,
		chanLog: make(chan Report, 1000),
	}
	go rs.worker()
	return rs
}

func (rs *ReportService) worker() {
	for r := range rs.chanLog {
		_, err := rs.db.Exec(`INSERT INTO reports(timestamp, domain, qType, blocked, clientIP, type) VALUES(?,?,?,?,?,?)`,
			r.Timestamp.Format(time.RFC3339), r.Domain, r.QType, r.Blocked, r.ClientIP, r.Type)
		if err != nil {
			log.Printf("[REPORT ERROR] %v", err)
		}
	}
}

// Log schickt einen Report in den Channel
func (rs *ReportService) Log(r Report) {
	select {
	case rs.chanLog <- r:
	default:
		log.Printf("[REPORT DROPPED] %s", r.Domain)
	}
}

func (r *ReportService) GetReports(start, end *time.Time, filter *string, offset, limit int) ([]Report, error) {
    query := "SELECT * FROM reports"
    args := []interface{}{}

    where := []string{}

    if start != nil && end != nil {
        where = append(where, "timestamp BETWEEN ? AND ?")
        args = append(args, start.Format(time.RFC3339), end.Format(time.RFC3339))
    } else if start != nil {
        where = append(where, "timestamp >= ?")
        args = append(args, start.Format(time.RFC3339))
    } else if end != nil {
        where = append(where, "timestamp <= ?")
        args = append(args, end.Format(time.RFC3339))
    }

    if filter != nil {
        if *filter == "blocked" {
            where = append(where, "blocked = 1")
        } else if *filter == "allowed" {
            where = append(where, "blocked = 0")
        }
    }

    if len(where) > 0 {
        query += " WHERE " + strings.Join(where, " AND ")
    }

    query += " ORDER BY timestamp DESC"
    query += " LIMIT ? OFFSET ?"

    args = append(args, limit, offset)

    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var reports []Report
    for rows.Next() {
        var rep Report
        var ts string
        var blockedInt int

        if err := rows.Scan(&rep.ID, &ts, &rep.Domain, &rep.QType, &blockedInt, &rep.ClientIP, &rep.Type); err != nil {
            return nil, err
        }

        rep.Timestamp, _ = time.Parse(time.RFC3339, ts)
        rep.Blocked = blockedInt != 0

        reports = append(reports, rep)
    }

    return reports, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (r *ReportService) GetSummary() (*DashboardSummary, error) {
	summary := &DashboardSummary{}

	var totalBlocked, totalAllowed int
	err := r.db.QueryRow(`SELECT 
		SUM(CASE WHEN blocked = 1 THEN 1 ELSE 0 END),
		SUM(CASE WHEN blocked = 0 THEN 1 ELSE 0 END)
		FROM reports`).Scan(&totalBlocked, &totalAllowed)
	if err != nil {
		return nil, err
	}
	summary.TotalBlocked = totalBlocked
	summary.TotalAllowed = totalAllowed

	rows, err := r.db.Query(`SELECT domain, COUNT(*) as cnt 
		FROM reports 
		WHERE blocked = 1
		GROUP BY domain
		ORDER BY cnt DESC
		LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var dc DomainCount
		if err := rows.Scan(&dc.Domain, &dc.Count); err != nil {
			return nil, err
		}
		summary.MostBlocked = append(summary.MostBlocked, dc)
	}

	rows2, err := r.db.Query(`SELECT ClientIP, COUNT(*) as cnt 
		FROM reports 
		GROUP BY ClientIP
		ORDER BY cnt DESC
		LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	for rows2.Next() {
		var cc ClientCount
		if err := rows2.Scan(&cc.ClientIP, &cc.Count); err != nil {
			return nil, err
		}
		summary.TopClients = append(summary.TopClients, cc)
	}

	return summary, nil
}

func (r *ReportService) GetLatestReports(limit int) ([]Report, error) {
    rows, err := r.db.Query(`
        SELECT id, timestamp, domain, qType, blocked, clientIP, type
        FROM reports
        ORDER BY timestamp DESC
        LIMIT ?
    `, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Report
    for rows.Next() {
        var rep Report
        var ts string
        var blockedInt int

        rows.Scan(&rep.ID, &ts, &rep.Domain, &rep.QType, &blockedInt, &rep.ClientIP, &rep.Type)
        rep.Timestamp, _ = time.Parse(time.RFC3339, ts)
        rep.Blocked = blockedInt != 0
        list = append(list, rep)
    }

    return list, nil
}

