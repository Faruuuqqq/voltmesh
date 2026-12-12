package storage

import (
	"chargegrid/internal/auth"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Seed creates virtual assets and an explicitly synthetic history once, on an empty tenant.
func Seed(ctx context.Context, db *pgxpool.Pool, n int, secret, pw string, history bool) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	res, e := tx.Exec(ctx, "INSERT INTO organizations VALUES('NUSA','Nusantara EV') ON CONFLICT DO NOTHING")
	if e != nil {
		return e
	}
	fresh := res.RowsAffected() > 0
	if fresh {
		for _, p := range [][]string{{"JKT", "Senayan City", "Jakarta"}, {"BDG", "Paris Van Java", "Bandung"}, {"SBY", "Tunjungan Plaza", "Surabaya"}, {"DPS", "Bali Collection", "Bali"}, {"YGY", "Plaza Ambarrukmo", "Yogyakarta"}} {
			if _, e = tx.Exec(ctx, "INSERT INTO sites VALUES($1,'NUSA',$2,$3,$4,2500)", p[0], p[1], p[2], max(120000, n*10000)); e != nil {
				return e
			}
		}
		for _, p := range [][]string{{"admin", "Aditya Pratama", "Admin", ""}, {"operator", "Nadia Putri", "Operator", ""}, {"manager", "Bayu Wijaya", "Manager", "JKT"}, {"tech", "Rizky Utama", "Technician", ""}, {"finance", "Dewi Lestari", "Finance", ""}, {"driver", "Andi Setiawan", "Driver", ""}} {
			if _, e = tx.Exec(ctx, "INSERT INTO users VALUES($1,$2,'NUSA',$3,NULLIF($4,''),$5)", p[0]+"@chargegrid.local", p[1], p[2], p[3], auth.Hash(pw)); e != nil {
				return e
			}
		}
	}
	for i := 1; i <= n; i++ {
		id := auth.Station(i)
		r, err := tx.Exec(ctx, "INSERT INTO stations(id,site,serial,vendor,model,credential) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING", id, id[3:6], fmt.Sprintf("CG%08d", i), []string{"Voltra", "Ampere", "GridCore"}[i%3], []string{"Duo 60", "Pulse X2", "Volt 22"}[i%3], auth.Digest(auth.Device(id, secret)))
		if err != nil {
			return err
		}
		if r.RowsAffected() == 0 {
			continue
		}
		for k := 1; k <= 2; k++ {
			w := auth.Watts(i, k)
			kind := "Type 2"
			if w > 22000 {
				kind = "CCS2"
			}
			if _, e = tx.Exec(ctx, "INSERT INTO evses(station,evse,max_w) VALUES($1,$2,$3)", id, k, w); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, "INSERT INTO connectors(station,evse,connector,kind) VALUES($1,$2,1,$3)", id, k, kind); e != nil {
				return e
			}
		}
	}
	if fresh && history {
		_, e = tx.Exec(ctx, `
 WITH sample AS (
 SELECT id, t, floor(1000*(1.7+3.5*exp(-power((h-9)/2.5,2))+6.2*exp(-power((h-17)/3.3,2))+1.3*sin(h*1.62+d)+1.5*random()))::bigint wh FROM stations
 CROSS JOIN generate_series(date_trunc('hour',now())-interval '14 days',date_trunc('hour',now())-interval '1 hour',interval '1 hour') t
 CROSS JOIN LATERAL (SELECT extract(hour FROM t AT TIME ZONE 'Asia/Jakarta')::float8 h,extract(doy FROM t)::float8 d) v
 WHERE random()<0.48)
 INSERT INTO sessions(station,id,evse,status,started,ended,first_wh,last_wh,energy_wh,tariff,last_seq)
 SELECT id,'DEMO-'||extract(epoch FROM t)::bigint||'-'||id,1,'Ended',t,t+interval '48 minutes',0,wh,wh,2500,1 FROM sample;
 INSERT INTO billing SELECT station,id,(energy_wh*tariff+500)/1000,ended FROM sessions;
 INSERT INTO hourly SELECT station,date_trunc('hour',started),sum(energy_wh) FROM sessions GROUP BY 1,2;
 `)
		if e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
