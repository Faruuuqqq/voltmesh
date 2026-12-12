package csms
import(
 "chargegrid/database"
 "context"
 "os"
 "testing"
 "github.com/jackc/pgx/v5/pgxpool"
)
func TestTimescaleHypertable(t *testing.T){
 if os.Getenv("TEST_TIMESCALE")!="true"{t.Skip("requires TimescaleDB")}
 dsn:=os.Getenv("TEST_DATABASE_URL")
 if err:=database.Migrate(dsn);err!=nil{t.Fatal(err)}
 db,err:=pgxpool.New(context.Background(),dsn);if err!=nil{t.Fatal(err)};defer db.Close()
 var count int
 err=db.QueryRow(context.Background(),"SELECT count(*) FROM timescaledb_information.hypertables WHERE hypertable_name='telemetry_samples' AND hypertable_schema='public'").Scan(&count)
 if err!=nil||count!=1{t.Fatalf("telemetry hypertable missing: %d %v",count,err)}
}
