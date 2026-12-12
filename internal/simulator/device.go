// Package simulator keeps each virtual station's state on one goroutine.
// Every transition and its unacknowledged messages share one SQLite row.
package simulator

import (
	"chargegrid/internal/auth"
	"chargegrid/internal/ocpp"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type M = ocpp.Map
type EV struct {
	ID, Max, Limit, Seq, Reservation int
	Wh, Carry                        int64
	Until                            time.Time
	Tx                               string
	Fault                            bool
}
type Call struct {
	ID, Action string
	Payload    json.RawMessage
}
type State struct {
	Units     []EV
	Pending   []Call
	Last      *Call
	DownUntil time.Time
	Reject    bool
}
type Device struct {
	State
	id       string
	db       *sql.DB
	config   Config
	control  chan injection
	writer   chan change
	conn     *websocket.Conn
	rx       chan packet
	booted   bool
	inflight string
	sent     time.Time
	retry    time.Time
	backoff  time.Duration
}
type packet struct {
	f   ocpp.Frame
	err error
}

func (d *Device) save() {
	b, e := json.Marshal(d.State)
	if e != nil {
		log.Fatal(e)
	}
	c := change{d.id, b, make(chan struct{})}
	d.writer <- c
	<-c.done
}
func (d *Device) add(action string, p M) {
	b, _ := json.Marshal(p)
	call := Call{auth.ID(), action, b}
	d.Pending = append(d.Pending, call)
	if action == "TransactionEvent" {
		d.Last = &call
	}
}
func (u *EV) status() string {
	if u.Fault {
		return "Faulted"
	}
	if u.Tx != "" {
		return "Occupied"
	}
	if u.Reservation > 0 {
		return "Reserved"
	}
	return "Available"
}
func (d *Device) status(u *EV) {
	d.add("StatusNotification", M{"timestamp": ocpp.Now(), "connectorStatus": u.status(), "evseId": u.ID, "connectorId": 1})
}
func (d *Device) event(u *EV, kind string) {
	w := u.Limit
	reason := "MeterValuePeriodic"
	state := "Charging"
	if kind == "Started" {
		reason = "RemoteStart"
	}
	if kind == "Ended" {
		w = 0
		reason = "RemoteStop"
		state = "Idle"
	} else if u.Fault || w == 0 {
		w = 0
		state = "SuspendedEVSE"
	}
	t := ocpp.Now()
	p := M{"eventType": kind, "timestamp": t, "seqNo": u.Seq, "offline": !d.booted, "triggerReason": reason,
		"evse": M{"id": u.ID, "connectorId": 1}, "transactionInfo": M{"transactionId": u.Tx, "chargingState": state},
		"meterValue": []M{{"timestamp": t, "sampledValue": []M{
			{"value": u.Wh, "measurand": "Energy.Active.Import.Register", "unitOfMeasure": M{"unit": "Wh"}},
			{"value": w, "measurand": "Power.Active.Import", "unitOfMeasure": M{"unit": "W"}}}}}}
	if kind == "Started" {
		token := "DEMO"
		if u.Reservation > 0 {
			p["reservationId"] = u.Reservation
			token = fmt.Sprintf("BOOK-%d", u.Reservation)
			u.Reservation = 0
		}
		p["idToken"] = M{"type": "Central", "idToken": token}
	}
	d.add("TransactionEvent", p)
	u.Seq++
}
func (d *Device) start(u *EV) {
	u.Tx = "TX-" + auth.ID()[:14]
	u.Seq = 0
	u.Carry = 0
	d.event(u, "Started")
	d.status(u)
}
func (d *Device) stop(u *EV) { d.event(u, "Ended"); u.Tx = ""; d.status(u) }
func (d *Device) tick() {
	changed := false
	for i := range d.Units {
		u := &d.Units[i]
		if u.Reservation > 0 && time.Now().After(u.Until) {
			u.Reservation = 0
			d.status(u)
			changed = true
		}
		if u.Tx == "" {
			continue
		}
		if !u.Fault {
			u.Carry += int64(u.Limit * d.config.Interval)
			u.Wh += u.Carry / 3600
			u.Carry %= 3600
		}
		d.event(u, "Updated")
		changed = true
	}
	if changed {
		d.save()
	}
}
func (d *Device) command(f ocpp.Frame) M {
	p := f.Payload
	ev := ocpp.Num(p, "evseId")
	if f.Action == "ClearChargingProfile" {
		ev = ocpp.Num(p, "chargingProfileId")
	}
	no := M{"status": "Rejected"}
	yes := M{"status": "Accepted"}
	if f.Action == "Reset" {
		return yes
	}
	if f.Action == "RequestStopTransaction" || f.Action == "CancelReservation" {
		for i := range d.Units {
			u := &d.Units[i]
			if f.Action == "RequestStopTransaction" && u.Tx != "" && u.Tx == ocpp.Str(p, "transactionId") {
				d.stop(u)
				return yes
			}
			if f.Action == "CancelReservation" && u.Reservation > 0 && u.Reservation == ocpp.Num(p, "reservationId") {
				u.Reservation = 0
				d.status(u)
				return yes
			}
		}
		return no
	}
	if ev < 1 || ev > len(d.Units) {
		return no
	}
	u := &d.Units[ev-1]
	switch f.Action {
	case "RequestStartTransaction":
		token := ocpp.Str(ocpp.Obj(p, "idToken"), "idToken")
		booked := u.status() == "Reserved" && time.Now().Before(u.Until) && token == fmt.Sprintf("BOOK-%d", u.Reservation)
		if !booked && (u.status() != "Available" || token != "DEMO") {
			return no
		}
		d.start(u)
		yes["transactionId"] = u.Tx
	case "ReserveNow":
		if u.status() != "Available" {
			return no
		}
		until, e := time.Parse(time.RFC3339Nano, ocpp.Str(p, "expiryDateTime"))
		if e != nil || time.Now().After(until) {
			return no
		}
		u.Reservation = ocpp.Num(p, "id")
		u.Until = until
		d.status(u)
	case "SetChargingProfile":
		if d.Reject {
			d.Reject = false
			return no
		}
		v := ocpp.Num(ocpp.First(ocpp.First(ocpp.Obj(p, "chargingProfile"), "chargingSchedule"), "chargingSchedulePeriod"), "limit")
		if v < 0 || v > u.Max {
			return no
		}
		u.Limit = v
	case "ClearChargingProfile":
		u.Limit = u.Max
	case "GetCompositeSchedule":
		yes["schedule"] = M{"evseId": ev, "duration": ocpp.Num(p, "duration"), "scheduleStart": ocpp.Now(), "chargingRateUnit": "W", "chargingSchedulePeriod": []M{{"startPeriod": 0, "limit": u.Limit}}}
	default:
		return no
	}
	return yes
}
func (d *Device) disconnect() {
	if d.conn != nil {
		d.conn.CloseNow()
	}
	d.conn = nil
	d.rx = nil
	d.booted = false
	d.inflight = ""
	d.retry = time.Now().Add(d.backoff + time.Duration(rand.Intn(500))*time.Millisecond)
	d.backoff = min(15*time.Second, d.backoff*2)
}
func (d *Device) connect(ctx context.Context) {
	h := http.Header{}
	token := d.id + ":" + auth.Device(d.id, d.config.Secret)
	h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(token)))
	deadline, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	c, _, e := websocket.Dial(deadline, strings.TrimRight(d.config.URL, "/")+"/"+d.id, &websocket.DialOptions{Subprotocols: []string{ocpp.Protocol}, HTTPHeader: h})
	if e != nil {
		d.disconnect()
		return
	}
	d.conn = c
	c.SetReadLimit(65536)
	ch := make(chan packet, 64)
	d.rx = ch
	go func() {
		for {
			_, b, e := c.Read(ctx)
			var f ocpp.Frame
			if e == nil {
				f, e = ocpp.Decode(b)
			}
			select {
			case ch <- packet{f, e}:
			case <-ctx.Done():
				return
			case <-time.After(8 * time.Second):
				return
			}
			if e != nil {
				return
			}
		}
	}()
	d.inflight = auth.ID()
	d.sent = time.Now()
	if ocpp.Write(ctx, c, []any{2, d.inflight, "BootNotification", M{"reason": "PowerUp", "chargingStation": M{"model": "CG-Duo", "vendorName": "VoltMesh", "firmwareVersion": "1.0.0"}}}) != nil {
		d.disconnect()
	}
}
func (d *Device) handle(ctx context.Context, msg packet) {
	if msg.err != nil {
		d.disconnect()
		return
	}
	f := msg.f
	if f.Type == 2 {
		out := d.command(f)
		d.save()
		if ocpp.Write(ctx, d.conn, []any{3, f.ID, out}) != nil || f.Action == "Reset" {
			d.disconnect()
		}
		return
	}
	if f.ID != d.inflight {
		return
	}
	if f.Type != 3 {
		log.Println(d.id, "CALLERROR", f.Action)
		d.disconnect()
		return
	}
	if !d.booted {
		if ocpp.Str(f.Payload, "status") != "Accepted" {
			d.disconnect()
			return
		}
		d.booted = true
		d.backoff = time.Second
		for i := range d.Units {
			d.status(&d.Units[i])
		}
	} else if len(d.Pending) > 0 && d.Pending[0].ID == f.ID {
		if ocpp.Check(d.Pending[0].Action+"Response", f.Payload) != nil {
			d.disconnect()
			return
		}
		d.Pending = d.Pending[1:]
	}
	d.inflight = ""
	d.save()
}
func (d *Device) inject(action string) {
	u := &d.Units[0]
	for i := range d.Units {
		if d.Units[i].Tx != "" {
			u = &d.Units[i]
			break
		}
	}
	switch action {
	case "disconnect":
		d.DownUntil = time.Now().Add(30 * time.Second)
		d.disconnect()
	case "reconnect":
		d.DownUntil = time.Time{}
		d.retry = time.Time{}
	case "duplicate":
		if d.Last != nil {
			c := *d.Last
			c.ID = auth.ID()
			d.Pending = append(d.Pending, c)
		}
	case "delay":
		if u.Tx != "" {
			d.event(u, "Updated")
			d.event(u, "Updated")
			n := len(d.Pending)
			d.Pending[n-1], d.Pending[n-2] = d.Pending[n-2], d.Pending[n-1]
		}
	case "meter-reset":
		if u.Tx != "" {
			u.Wh = 0
			d.event(u, "Updated")
		}
	case "fault":
		u.Fault = !u.Fault
		d.status(u)
	case "reject-profile":
		d.Reject = true
	case "peak":
		for i := range d.Units {
			if d.Units[i].status() == "Available" {
				d.start(&d.Units[i])
			}
		}
	}
	d.save()
}
func (d *Device) run(ctx context.Context, n int) {
	var b []byte
	e := d.db.QueryRow("SELECT state FROM devices WHERE id=?", d.id).Scan(&b)
	if e == sql.ErrNoRows {
		for i := 1; i <= 2; i++ {
			v := auth.Watts(n, i)
			u := EV{ID: i, Max: v, Limit: v, Wh: int64(n*10000 + i*2000)}
			if n%37 == 0 && i == 1 {
				u.Fault = true
			} else if (n*37+i*17+d.config.Seed)%100 < d.config.Ratio {
				d.start(&u)
			}
			d.Units = append(d.Units, u)
		}
		d.save()
	} else if e != nil || json.Unmarshal(b, &d.State) != nil {
		log.Fatal("cannot restore ", d.id, e)
	}
	d.backoff = time.Second
	d.retry = time.Now().Add(time.Duration(n*37%1000) * time.Millisecond)
	tick := time.NewTicker(time.Duration(d.config.Interval) * time.Second)
	hb := time.NewTicker(30 * time.Second)
	poll := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	defer hb.Stop()
	defer poll.Stop()
	defer d.disconnect()
	for {
		select {
		case <-ctx.Done():
			return
		case a := <-d.control:
			d.inject(a.action)
			close(a.applied)
		case msg := <-d.rx:
			d.handle(ctx, msg)
		case <-tick.C:
			d.tick()
		case <-hb.C:
			if d.booted {
				d.add("Heartbeat", M{})
				d.save()
			}
		case now := <-poll.C:
			if d.conn == nil && now.After(d.retry) && now.After(d.DownUntil) {
				d.connect(ctx)
			}
			if d.inflight != "" && time.Since(d.sent) > 15*time.Second {
				d.disconnect()
			}
		}
		if d.booted && d.inflight == "" && len(d.Pending) > 0 {
			c := d.Pending[0]
			d.inflight = c.ID
			d.sent = time.Now()
			if ocpp.Write(ctx, d.conn, []any{2, c.ID, c.Action, c.Payload}) != nil {
				d.disconnect()
			}
		}
	}
}
