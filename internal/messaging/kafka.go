// Package messaging publishes committed outbox rows and maintains an independent
// Kafka projection. Outbox claims are serialized in PostgreSQL. Delivery is at least once.
package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"log"
 "os"
	"strings"
	"time"
 "go.opentelemetry.io/otel"
 "go.opentelemetry.io/otel/propagation"
 "go.opentelemetry.io/otel/trace"
)

type envelope struct {
	ID    int64           `json:"eventId"`
	Topic string          `json:"topic"`
	Key   string          `json:"key"`
	Data  json.RawMessage `json:"event"`
}

var topics = []string{"charging.station.events", "charging.transaction.events", "charging.telemetry.events", "charging.command.events", "charging.reservation.events", "charging.billing.events", "charging.incident.events"}

func Start(ctx context.Context, db *pgxpool.Pool, address string) error {
	return StartMode(ctx, db, address, "all")
}

// StartMode separates relay and projection workers while preserving the legacy combined mode.
func StartMode(ctx context.Context, db *pgxpool.Pool, address, mode string) error {
	if mode != "all" && mode != "relay" && mode != "projector" && mode != "off" {
		return fmt.Errorf("invalid Kafka role %q", mode)
	}
	if mode == "off" { return nil }
	if address == "" {
		log.Print("Kafka disabled; events retained in outbox")
		return nil
	}
	servers := kgo.SeedBrokers(strings.Split(address, ",")...)
 security,err:=securityOptions(os.Getenv);if err!=nil{return err}
 base:=append([]kgo.Opt{servers},security...)
	out, e := kgo.NewClient(append(append([]kgo.Opt{},base...),kgo.AllowAutoTopicCreation(),kgo.RecordDeliveryTimeout(10*time.Second))...)
	if e != nil {
		return e
	}
	var in *kgo.Client
	if mode != "relay" {
		in, e = kgo.NewClient(append(append([]kgo.Opt{},base...),kgo.AllowAutoTopicCreation(),kgo.ConsumeTopics(topics...),kgo.ConsumerGroup("cg-projection-v1"),kgo.DisableAutoCommit(),kgo.BlockRebalanceOnPoll())...)
		if e != nil {
			out.Close()
			return e
		}
	}
	if mode != "projector" {
	go func() {
		for ctx.Err() == nil {
			n, e := publish(ctx, db, out)
			if e != nil {
				log.Println("outbox retry", e)
				time.Sleep(2 * time.Second)
			} else if n < 500 {
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()
	}
	if in != nil {
	go func() {
		defer func() { in.AllowRebalance(); in.Close() }()
		for ctx.Err() == nil {
			batch := in.PollRecords(ctx, 500)
			if ctx.Err() != nil {
				return
			}
			for _, fetchErr := range batch.Errors() {
				log.Println("Kafka fetch", fetchErr.Err)
			}
			records := batch.Records()
			if len(records) == 0 {
				in.AllowRebalance()
				continue
			}
			var ids []int64
			var names []string
			var dead []*kgo.Record
 var links []trace.Link
			for _, r := range records {
				var v envelope
				if json.Unmarshal(r.Value, &v) != nil || v.ID < 1 || v.Topic != r.Topic || !json.Valid(v.Data) {
					// Preserve the original bytes (JSON encodes []byte as base64).
					body, _ := json.Marshal(map[string]any{"sourceTopic": r.Topic, "partition": r.Partition, "offset": r.Offset, "reason": "invalid envelope", "value": r.Value})
					dead = append(dead, &kgo.Record{Topic: "charging.deadletter.events", Key: []byte(fmt.Sprintf("%s:%d:%d", r.Topic, r.Partition, r.Offset)), Value: body})
					continue
				}
				carrier:=propagation.MapCarrier{}
 for _,h:=range r.Headers{if h.Key=="traceparent"||h.Key=="tracestate"{carrier.Set(h.Key,string(h.Value))}}
 sc:=trace.SpanContextFromContext(propagation.TraceContext{}.Extract(ctx,carrier))
 if sc.IsValid() && len(links)<128{links=append(links,trace.Link{SpanContext:sc})}
 ids = append(ids, v.ID)
 names = append(names, r.Topic)
			}
			// Retry the complete batch before allowing a rebalance or committing offsets.
			for ctx.Err() == nil {
				if len(dead) > 0 {
					if e := out.ProduceSync(ctx, dead...).FirstErr(); e != nil {
						log.Println("dead letter retry", e)
						time.Sleep(time.Second)
						continue
					}
					dead = nil
				}
				if len(ids) > 0 {
					projectCtx,span:=otel.Tracer("voltmesh.kafka").Start(ctx,"kafka.project",trace.WithNewRoot(),trace.WithLinks(links...),trace.WithSpanKind(trace.SpanKindConsumer))
 e:=Project(projectCtx, db, ids, names);span.End()
 if e != nil {
						log.Println("consumer retry", e)
						time.Sleep(time.Second)
						continue
					}
				}
				if e := in.CommitRecords(ctx, records...); e != nil {
					log.Println("offset commit retry", e)
					time.Sleep(time.Second)
					continue
				}
				break
			}
			in.AllowRebalance()
		}
	}()
	}
	// The producer is also used for dead letters by the projector.
	go func() { <-ctx.Done(); out.Close() }()
	return nil
}
func publish(ctx context.Context, db *pgxpool.Pool, c *kgo.Client) (int, error) {
	tx, e := db.Begin(ctx)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback(ctx)
	// Serialize relay batches even when multiple workers are started.
	var acquired bool
	if e = tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(432018201)").Scan(&acquired); e != nil || !acquired {
		return 0, e
	}
	rows, e := tx.Query(ctx, "SELECT id,topic,key,payload,traceparent,tracestate FROM outbox WHERE published IS NULL ORDER BY id LIMIT 500")
	if e != nil {
		return 0, e
	}
	defer rows.Close()
	var records []*kgo.Record
	var ids []int64
	for rows.Next() {
		var v envelope
 var parent,state string
		if e = rows.Scan(&v.ID, &v.Topic, &v.Key, &v.Data,&parent,&state); e != nil {
			return 0, e
		}
		b, e := json.Marshal(v)
		if e != nil {
			return 0, e
		}
		carrier:=propagation.MapCarrier{"traceparent":parent,"tracestate":state}
 publishCtx,span:=otel.Tracer("voltmesh.kafka").Start(propagation.TraceContext{}.Extract(ctx,carrier),"kafka.enqueue",trace.WithSpanKind(trace.SpanKindProducer))
 headers:=propagation.MapCarrier{};propagation.TraceContext{}.Inject(publishCtx,headers)
 record:=&kgo.Record{Topic:v.Topic,Key:[]byte(v.Key),Value:b}
 for key,value:=range headers{record.Headers=append(record.Headers,kgo.RecordHeader{Key:key,Value:[]byte(value)})}
 span.End();records=append(records,record)
		ids = append(ids, v.ID)
	}
	rows.Close()
	if e = rows.Err(); e != nil || len(records) == 0 {
		return 0, e
	}
	if e = c.ProduceSync(ctx, records...).FirstErr(); e != nil {
		return 0, e
	}
	_, e = tx.Exec(ctx, "UPDATE outbox SET published=now() WHERE id=ANY($1)", ids)
	if e != nil {
		return 0, e
	}
	return len(ids), tx.Commit(ctx)
}

// Project applies deduplication and aggregation atomically, including redelivery within one batch.
func Project(ctx context.Context, db *pgxpool.Pool, ids []int64, names []string) error {
	if len(ids) != len(names) {
		return errors.New("unpaired events")
	}
	_, e := db.Exec(ctx, `WITH batch AS (SELECT DISTINCT ON(id) * FROM unnest($1::bigint[],$2::text[]) b(id,topic)),
 fresh AS (INSERT INTO processed_events(id) SELECT id FROM batch ON CONFLICT DO NOTHING RETURNING id)
 INSERT INTO topic_counts(topic,total) SELECT topic,count(*) FROM batch JOIN fresh USING(id) GROUP BY topic
 ON CONFLICT(topic) DO UPDATE SET total=topic_counts.total+excluded.total`, ids, names)
	return e
}
