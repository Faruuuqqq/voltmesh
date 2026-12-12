package simulator

import (
	"chargegrid/internal/auth"
	"context"
	"crypto/hmac"
	"database/sql"
	"encoding/json"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type Config struct {
	URL, Secret, Control, Address, File string
	Count, Interval, Ratio, Seed        int
}

func Run(ctx context.Context, c Config) error {
	if e := os.MkdirAll(filepath.Dir(c.File), 0700); e != nil {
		return e
	}
	db, e := sql.Open("sqlite3", c.File+"?_journal_mode=WAL&_synchronous=FULL&_busy_timeout=10000")
	if e != nil {
		return e
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, e = db.Exec("CREATE TABLE IF NOT EXISTS devices (id TEXT PRIMARY KEY,state BLOB NOT NULL)"); e != nil {
		return e
	}
	writer := make(chan change, 512)
	go persist(db, writer)
	fleet := map[string]*Device{}
	for n := 1; n <= c.Count; n++ {
		d := &Device{id: auth.Station(n), db: db, config: c, writer: writer, control: make(chan injection, 12)}
		fleet[d.id] = d
		go d.run(ctx, n)
	}
	log.Printf("Simulator • %d virtual devices → %s", len(fleet), c.URL)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /inject", func(w http.ResponseWriter, r *http.Request) {
		if !hmac.Equal([]byte(r.Header.Get("Authorization")), []byte("Bearer "+c.Control)) {
			http.Error(w, "denied", 403)
			return
		}
		var p struct {
			Action   string
			Stations []string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 131072)).Decode(&p) != nil || !slices.Contains([]string{"disconnect", "reconnect", "fault", "meter-reset", "duplicate", "delay", "peak", "reject-profile"}, p.Action) {
			http.Error(w, "invalid injection", 400)
			return
		}
		count := 0
		var wait []chan struct{}
		for _, id := range p.Stations {
			if d := fleet[id]; d != nil {
				done := make(chan struct{})
				select {
				case d.control <- injection{p.Action, done}:
					count++
					wait = append(wait, done)
				default:
				}
			}
		}
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		applied := 0
	await:
		for _, ch := range wait {
			select {
			case <-ch:
				applied++
			case <-timer.C:
				break await
			}
		}
		json.NewEncoder(w).Encode(M{"queued": count, "applied": applied})
	})
	srv := http.Server{Addr: c.Address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	return srv.ListenAndServe()
}
