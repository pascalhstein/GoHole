package workers

import (
	"fmt"
	"time"

	"GoHole/services"
)

func StartBlocklistUpdater(s *services.BlocklistService, l *services.SystemService, c int) {
    go func() {
        for {
            l.Log(services.Log{
                Level: "INFO",
                Message: "Starting BlocklistUpdater",
            })
            count, err := s.LoadBlocklists()
            if err != nil {
				l.Log(services.Log{
                    Level: "ERROR",
                    Message: "Failed Updating Blocklist",
                })
            }
            l.Log(services.Log{
                Level: "INFO",
                Message: "Finished BlocklistUpdater: " + fmt.Sprintf("Collected Domains: %d\n", count),
            })
            time.Sleep(time.Duration(c) * time.Minute)
        }
    }()
}