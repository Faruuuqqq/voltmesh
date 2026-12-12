package simulator

import (
	"database/sql"
	"log"
	"time"
)

// Coalesce simultaneous durable writes into a single WAL commit. Each device
// waits for that commit before sending a message or acknowledging a command.
type change struct {
	id   string
	data []byte
	done chan struct{}
}

func persist(db *sql.DB, stream <-chan change) {
	for first := range stream {
		batch := []change{first}
		timer := time.NewTimer(2 * time.Millisecond)
	collect:
		for len(batch) < 256 {
			select {
			case c := <-stream:
				batch = append(batch, c)
			case <-timer.C:
				break collect
			}
		}
		timer.Stop()
		tx, err := db.Begin()
		if err != nil {
			log.Fatal(err)
		}
		stmt, err := tx.Prepare("INSERT OR REPLACE INTO devices VALUES(?,?)")
		if err != nil {
			log.Fatal(err)
		}
		for _, c := range batch {
			if _, err = stmt.Exec(c.id, c.data); err != nil {
				log.Fatal(err)
			}
		}
		if err = tx.Commit(); err != nil {
			log.Fatal(err)
		}
		for _, c := range batch {
			close(c.done)
		}
	}
}

type injection struct {
	action  string
	applied chan struct{}
}
