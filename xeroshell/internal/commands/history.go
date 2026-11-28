package commands

import (
	"fmt"
	"time"
)

type HistoryEntry struct {
	Command string
	Date    time.Time
}

var history []HistoryEntry

func AddHistory(text string) {
	history = append(history, HistoryEntry{
		Command: text,
		Date:    time.Now(),
	})
}
func History() {
	for i, item := range history {
		fmt.Printf("%d. [%s] %s\n",
			i+1,
			item.Date.Format("02.01.2006 15:04:05"),
			item.Command,
		)
	}
}
