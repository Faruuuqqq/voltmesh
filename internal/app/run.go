package app

import (
	"chargegrid/database"
	"chargegrid/internal/config"
	"chargegrid/internal/coordination"
	"chargegrid/internal/csms"
	"chargegrid/internal/dispatchrpc"
	"chargegrid/internal/observability"
	"chargegrid/internal/messaging"
	"chargegrid/internal/storage"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
 "google.golang.org/grpc"
 "google.golang.org/grpc/credentials"
)

// Run starts the selected service. An empty role preserves the legacy all-in-one entrypoint.
func Run(fixedRole string) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	dsn := config.Env("DATABASE_URL", "postgres://localhost/chargegrid")
	role := fixedRole
	if role == "" {
		role = config.Env("PROCESS_ROLE", "all")
	}
	switch role {
	case "all", "api", "gateway", "worker":
	default:
		log.Fatal("invalid PROCESS_ROLE")
	}
	bootstrapOnly:=config.Env("BOOTSTRAP_ONLY","false")=="true"
 skipBootstrap:=config.Env("SKIP_BOOTSTRAP","false")=="true"
 if bootstrapOnly && (skipBootstrap || role!="api"){log.Fatal("bootstrap requires api role and cannot skip bootstrap")}
 if (role == "all" || role == "api") && !skipBootstrap {
		if e := database.Migrate(dsn); e != nil {
			log.Fatal(e)
		}
	}
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if (role == "all" || role == "api") && !skipBootstrap && config.Env("SEED_DEMO","true")=="true" {
		if e = storage.Seed(ctx, db, config.Num("STATIONS", 100, 1, 10000), config.Secret("DEVICE_SECRET"), config.Secret("DEMO_PASSWORD"), config.Env("HISTORY", "true") == "true"); e != nil {
			log.Fatal(e)
		}
	}
 if bootstrapOnly {
  if email:=config.Env("BOOTSTRAP_ADMIN_EMAIL","");email!=""{
   if config.Env("SEED_DEMO","true")=="true"{log.Fatal("initial administrator cannot be combined with demo seeding")}
   if err:=storage.BootstrapAdmin(ctx,db,config.Env("BOOTSTRAP_ORG_ID",""),config.Env("BOOTSTRAP_ORG_NAME",""),email,config.Secret("BOOTSTRAP_ADMIN_PASSWORD"));err!=nil{log.Fatal(err)}
  }
  log.Print("VoltMesh bootstrap complete");return
 }
	s := csms.New(db)
 s.RequireSessions=true
 s.SecureCookies=config.Env("COOKIE_SECURE","false")=="true"
 s.AutoSimulation=config.Env("AUTO_CHARGING_SIMULATION","false")=="true"
 traceRole:=role
 if role=="worker"{mode:=config.Env("KAFKA_ROLE","all");if mode=="relay"||mode=="projector"{traceRole=mode}}
 stopTracing,err:=observability.Configure(ctx,config.Env("OTEL_EXPORTER_OTLP_ENDPOINT",""),traceRole,s.Owner)
 if err!=nil {log.Fatal("tracing setup: ",err)}
 defer stopTracing()
 var rpcServerOpts []grpc.ServerOption
 var rpcClientCreds []credentials.TransportCredentials
 if config.Env("DISPATCH_RPC_MTLS","false")=="true" && (role=="api"||role=="gateway"){
  creds,err:=dispatchrpc.LoadMTLS(config.Env("DISPATCH_RPC_CA",""),config.Env("DISPATCH_RPC_CERT",""),config.Env("DISPATCH_RPC_KEY",""),role=="gateway");if err!=nil{log.Fatal("RPC mTLS: ",err)}
  if role=="gateway"{rpcServerOpts=append(rpcServerOpts,grpc.Creds(creds))}else{rpcClientCreds=append(rpcClientCreds,creds)}
 }
 if addr:=config.Env("DISPATCH_RPC_LISTEN","");addr!="" && role=="gateway" {
  if err:=dispatchrpc.Serve(ctx,addr,config.Secret("DISPATCH_RPC_SECRET"),s.WakeDispatch,rpcServerOpts...);err!=nil{log.Fatal(err)}
 }
 if targets:=config.Env("DISPATCH_RPC_TARGETS","");targets!="" && role=="api"{
  notifier,err:=dispatchrpc.NewNotifier(ctx,targets,config.Secret("DISPATCH_RPC_SECRET"),func(){s.RPCFailures.Add(1)},func(){s.RPCSuccess.Add(1)},rpcClientCreds...)
  if err!=nil{log.Fatal(err)}
  defer notifier.Close()
  s.NotifyDispatch=notifier.Notify
 }
	if url:=config.Env("REDIS_URL",""); url!="" && (role=="api" || role=="all") {
		limiter,err:=coordination.New(url)
		if err!=nil {log.Fatal("invalid Redis URL")}
		defer limiter.Close()
		s.Limiter=limiter
	}
	s.Role = role
	if role=="all"||role=="api"{
 s.Key = []byte(config.Secret("JWT_SECRET"))
 s.SimKey = config.Secret("SIM_KEY")
 }
	s.SimURL = config.Env("SIM_URL", "http://127.0.0.1:8091")
	s.WebDir = config.Env("WEB_DIR", "frontend/dist")
	s.Demo = config.Env("DEMO_PASSWORD", "") == "ChargeGrid-Demo!"
	if role != "worker" || config.Env("WORKER_SCHEDULER", "true") == "true" {
		s.Run(ctx)
	}
	if role == "all" || role == "worker" {
		if e = messaging.StartMode(ctx, db, config.Env("KAFKA_BROKERS", ""), config.Env("KAFKA_ROLE", "all")); e != nil {
			log.Fatal(e)
		}
	}
	server := http.Server{Addr: config.Env("ADDRESS", "127.0.0.1:8080"), Handler: s.Router(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	go func() { <-ctx.Done(); server.Close() }()
	log.Println("VoltMesh •", role, server.Addr)
	cert, key := config.Env("TLS_CERT_FILE", ""), config.Env("TLS_KEY_FILE", "")
	if (cert == "") != (key == "") {
		log.Fatal("TLS requires both certificate and key")
	}
	if cert != "" {
		e = server.ListenAndServeTLS(cert, key)
	} else {
		e = server.ListenAndServe()
	}
	if e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
