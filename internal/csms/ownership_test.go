package csms

import (
	"chargegrid/database"
	"chargegrid/internal/auth"
	"chargegrid/internal/ocpp"
	"chargegrid/internal/storage"
	"context"
	"encoding/base64"
	"errors"
	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGatewayOwnership(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.Migrate(dsn))
	db, e := pgxpool.New(ctx, dsn)
	must(e)
	defer db.Close()
	must(storage.Seed(ctx, db, 3, "integration-secret", "testpassword", false))
	a, b := New(db), New(db)
	a.Role = "gateway"
	b.Role = "gateway"
	sa, sb := httptest.NewServer(a.Router()), httptest.NewServer(b.Router())
	defer sa.Close()
	defer sb.Close()
	id := auth.Station(2)
	connect := func(s *httptest.Server) *websocket.Conn {
		t.Helper()
		c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(s.URL, "http")+"/ocpp/"+id, &websocket.DialOptions{Subprotocols: []string{ocpp.Protocol}, HTTPHeader: http.Header{"Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(id+":"+auth.Device(id, "integration-secret")))}}})
		must(err)
		must(ocpp.Write(ctx, c, []any{2, auth.ID(), "BootNotification", M{"reason": "PowerUp", "chargingStation": M{"model": "Test", "vendorName": "Test"}}}))
		_, data, err := c.Read(ctx)
		must(err)
		f, err := ocpp.Decode(data)
		must(err)
		if f.Type != 3 {
			t.Fatal(string(data))
		}
		return c
	}
	c1 := connect(sa)
	defer c1.CloseNow()
	var first int64
	must(db.QueryRow(ctx, "SELECT generation FROM stations WHERE id=$1", id).Scan(&first))
	c2 := connect(sb)
	defer c2.CloseNow()
	var second int64
	var owner string
	must(db.QueryRow(ctx, "SELECT generation,gateway_owner FROM stations WHERE id=$1", id).Scan(&second, &owner))
	if second <= first || owner != b.Owner {
		t.Fatal("takeover failed")
	}
	if _, e = a.ingest(ctx, id, first, ocpp.Frame{ID: auth.ID(), Action: "Heartbeat", Payload: M{}}); !errors.Is(e, errSuperseded) {
		t.Fatalf("stale owner accepted: %v", e)
	}
	tx, e := db.Begin(ctx)
	must(e)
	defer tx.Rollback(ctx)
	cmd, e := queue(ctx, tx, id, 1, "SetChargingProfile", profile(1, 7000), nil)
	must(e)
	must(tx.Commit(ctx))
	a.dispatch(ctx)
	var state string
	must(db.QueryRow(ctx, "SELECT status FROM commands WHERE id=$1", cmd).Scan(&state))
	if state != "Queued" {
		t.Fatal("non-owner claimed command", state)
	}
	b.dispatch(ctx)
	_, data, e := c2.Read(ctx)
	must(e)
	f, e := ocpp.Decode(data)
	must(e)
	if f.ID != cmd || f.Action != "SetChargingProfile" {
		t.Fatal(string(data))
	}
	if e = a.reply(ctx, id, first, ocpp.Frame{ID: cmd, Type: 3, Payload: M{"status": "Accepted"}}); !errors.Is(e, errSuperseded) {
		t.Fatalf("stale reply accepted: %v", e)
	}
	must(b.reply(ctx, id, second, ocpp.Frame{ID: cmd, Type: 3, Payload: M{"status": "Accepted"}}))
	must(db.QueryRow(ctx, "SELECT status FROM commands WHERE id=$1", cmd).Scan(&state))
	if state != "Accepted" {
		t.Fatal(state)
	}
	// Closing the old socket must not mark the new owner offline.
	c1.CloseNow()
	must(db.QueryRow(ctx, "SELECT gateway_owner FROM stations WHERE id=$1 AND online", id).Scan(&owner))
	if owner != b.Owner {
		t.Fatal("new owner lost")
	}
	// Simulate a crashed gateway by aging its lease, then run worker cleanup.
	_, e = db.Exec(ctx, "UPDATE stations SET lease_until=now()-interval '1 second' WHERE id=$1", id)
	must(e)
	must(b.expire(ctx))
	var online bool
	must(db.QueryRow(ctx, "SELECT online FROM stations WHERE id=$1", id).Scan(&online))
	if online {
		t.Fatal("expired station still online")
	}
}
