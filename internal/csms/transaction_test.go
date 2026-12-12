package csms

import (
	"chargegrid/database"
	"chargegrid/internal/auth"
	"chargegrid/internal/messaging"
	"chargegrid/internal/ocpp"
	"chargegrid/internal/storage"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMeterUnits(t *testing.T) {
	var p M
	json.Unmarshal([]byte(`{"meterValue":[{"sampledValue":[{"value":12.345,"unitOfMeasure":{"unit":"kWh"}},{"value":22,"measurand":"Power.Active.Import","unitOfMeasure":{"unit":"kW"}}]}]}`), &p)
	v, w := readMeter(p)
	if v == nil || *v != 12345 || w != 22000 {
		t.Fatal(v, w)
	}
	if v, _ := readMeter(M{}); v != nil {
		t.Fatal("charged missing reading")
	}
}
func TestIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to an isolated database")
	}
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.Migrate(dsn))
	pool, e := pgxpool.New(ctx, dsn)
	must(e)
	defer pool.Close()
	must(storage.Seed(ctx, pool, 3, "integration-secret", "testpassword", false))
	s := New(pool)
	s.Key = []byte("test-secret")
	id := auth.Station(1)
	server := httptest.NewServer(s.Router())
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ocpp/" + id
	dial := func(pw string) (*websocket.Conn, *http.Response, error) {
		return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(id+":"+pw))}}, Subprotocols: []string{ocpp.Protocol}})
	}
	if _, r, e := dial("wrong"); e == nil || r == nil || r.StatusCode != 401 {
		t.Fatal("unexpected auth result")
	}
	c, _, e := dial(auth.Device(id, "integration-secret"))
	must(e)
	defer c.CloseNow()
	exchange := func(a string, p M, want int) {
		t.Helper()
		k := auth.ID()
		must(ocpp.Write(ctx, c, []any{2, k, a, p}))
		_, b, e := c.Read(ctx)
		must(e)
		f, e := ocpp.Decode(b)
		must(e)
		if f.Type != want || f.ID != k {
			t.Fatal(string(b))
		}
	}
	exchange("BootNotification", M{}, 4)
	exchange("BootNotification", M{"reason": "PowerUp", "chargingStation": M{"model": "Test", "vendorName": "Test"}}, 3)
	exchange("StartTransaction", M{}, 4)
	exchange("Heartbeat", M{}, 3)
	start := time.Now().UTC()
	txid := auth.ID()
	ev := func(k string, seq, wh int) {
		exchange("TransactionEvent", M{"timestamp": start.Add(time.Duration(seq) * time.Second).Format(time.RFC3339Nano), "eventType": k, "seqNo": seq, "evse": M{"id": 1}, "transactionInfo": M{"transactionId": txid}, "triggerReason": "MeterValuePeriodic", "meterValue": []M{{"timestamp": start.Format(time.RFC3339Nano), "sampledValue": []M{{"value": wh}}}}}, 3)
	}
	check := func(state string, cost int) {
		t.Helper()
		var st string
		var n int
		must(pool.QueryRow(ctx, "SELECT s.status,coalesce(b.cost,-1) FROM sessions s LEFT JOIN billing b USING(station,id) WHERE s.station=$1 AND s.id=$2", id, txid).Scan(&st, &n))
		if st != state || n != cost {
			t.Fatalf("%s %d expected %s %d", st, n, state, cost)
		}
	}
	ev("Started", 0, 1000)
	ev("Ended", 2, 3000)
	check("Incomplete", -1)
	ev("Updated", 1, 2000)
	check("Ended", 5000)
	ev("Ended", 2, 3000)
	check("Ended", 5000)
	ev("Ended", 2, 5000)
	check("Ended", 5000)
	var count int
	must(pool.QueryRow(ctx, "SELECT count(*) FROM incidents WHERE kind='EVENT_CONFLICT'").Scan(&count))
	if count < 1 {
		t.Fatal("missing conflict")
	}
	txid = auth.ID()
	ev("Started", 0, 2000)
	ev("Ended", 1, 0)
	check("Incomplete", -1)
	// A duplicated raw sample must not increment the hourly rollup twice.
	telemetryTx, err := pool.Begin(ctx)
	must(err)
	defer telemetryTx.Rollback(ctx)
	at := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour).Add(17*time.Minute)
	for i := 0; i < 2; i++ {
		must(storeTelemetry(ctx, telemetryTx, id, 1, at, nil, 200))
	}
	must(storeTelemetry(ctx, telemetryTx, id, 1, at.Add(time.Second), nil, 400))
	var n, sum, low, high int
	must(telemetryTx.QueryRow(ctx, "SELECT sample_count,sum_power_w,min_power_w,max_power_w FROM telemetry_hourly WHERE station=$1 AND evse=1 AND bucket=$2", id, at.Truncate(time.Hour)).Scan(&n,&sum,&low,&high))
	if n != 2 || sum != 600 || low != 200 || high != 400 {
		t.Fatalf("unexpected telemetry rollup: %d %d %d %d",n,sum,low,high)
	}
	must(telemetryTx.Rollback(ctx))
	// Confirm projection deduplication across repeated and batched deliveries.
	key := time.Now().UnixNano()
	topic := fmt.Sprint(key)
	for i := 0; i < 2; i++ {
		must(messaging.Project(ctx, pool, []int64{key, key}, []string{topic, topic}))
	}
	must(pool.QueryRow(ctx, "SELECT total FROM topic_counts WHERE topic=$1", topic).Scan(&count))
	if count != 1 {
		t.Fatal(count)
	}
	token, e := auth.User{Org: "OTHER", Role: "Admin", Email: "other@demo.test"}.Sign(s.Key)
	must(e)
	req := httptest.NewRequest("GET", "/api/v1/stations/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Fatal(rec.Code)
	}
}
