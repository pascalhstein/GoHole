package services

import (
	"database/sql"
	"os"
	"runtime"
	"time"
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

var startTime = time.Now()

type SystemService struct {
	DBPath string
	db *sql.DB
	chanLog chan Log
}

type Log struct {
	ID int
	Timestamp time.Time
	Level    string
	Message     string
}

type SystemInfo struct {
	CPUPercent float64 `json:"cpu_percent"`
	MemTotal   uint64  `json:"mem_total"`
	MemUsed    uint64  `json:"mem_used"`
	MemFree    uint64  `json:"mem_free"`
	Uptime     string  `json:"uptime"`
	GoHeap     uint64  `json:"go_heap"`
	DBPath       string `json:"db_path"`
	DBLastWriteTime string `json:"db_lastwrite"`
    SizeMB     float64 `json:"size_mb"`
}

func NewSystemService(dbPath string, db *sql.DB) *SystemService {
    s := &SystemService{
		DBPath: dbPath,
		db: db,
		chanLog: make(chan Log, 1000),
	}
	go s.worker()
	return s
}

func (s *SystemService) worker() {
	for r := range s.chanLog {
		_, err := s.db.Exec(`INSERT INTO system_logs(timestamp, level, message) VALUES(?,?,?)`, time.Now().Format(time.RFC3339), r.Level, r.Message)
		if err != nil {
			fmt.Printf("[LOG ERROR] %v\n", err)
		}
	}
}

func (s *SystemService) Log(l Log) {
	select {
	case s.chanLog <- l:
	default:
	}
}

func (s *SystemService) GetSystemMessages(offset, limit int) ([]Log, error){
	rows, err := s.db.Query(`
        SELECT * 
        FROM system_logs 
        ORDER BY timestamp DESC
        LIMIT ? OFFSET ?`, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var logs []Log
    for rows.Next() {
        var l Log
		var ts string
        if err := rows.Scan(&l.ID, &ts, &l.Level, &l.Message); err != nil {
            return nil, err
        }
		l.Timestamp, _ = time.Parse(time.RFC3339, ts)
		logs = append(logs, l)
    }
    return logs, rows.Err()
}

func (s *SystemService) GetSystemInfo() SystemInfo {
	cpuPercent, _ := cpu.Percent(time.Second, false)

	v, _ := mem.VirtualMemory()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fi, err := os.Stat(s.DBPath)
    sizeMB := 0.0
    lastWrite := ""
    if err == nil {
        sizeMB = float64(fi.Size()) / (1024 * 1024)
        lastWrite = fi.ModTime().Format(time.RFC3339)
    }

	info := SystemInfo{
		CPUPercent: cpuPercent[0],
		MemTotal:   v.Total,
		MemUsed:    v.Used,
		MemFree:    v.Free,
		Uptime:     time.Since(startTime).String(),
		GoHeap:     m.HeapAlloc,
		DBPath:     s.DBPath,
		DBLastWriteTime: lastWrite,
		SizeMB:     sizeMB,
	}

	return info
}
