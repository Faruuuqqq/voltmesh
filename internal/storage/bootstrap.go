package storage

import (
 "chargegrid/internal/auth"
 "context"
 "errors"
 "net/mail"
 "regexp"
 "strings"

 "github.com/jackc/pgx/v5/pgxpool"
)

// BootstrapAdmin creates the first real tenant/admin only on an empty installation.
// It never updates an existing password or silently adds privileged users.
func BootstrapAdmin(ctx context.Context,db *pgxpool.Pool,org,name,email,password string)error{
 email=strings.ToLower(strings.TrimSpace(email))
 address,err:=mail.ParseAddress(email)
 if err!=nil||address.Address!=email||len(email)>254||len(password)<16||len(password)>1024||!regexp.MustCompile("^[A-Z0-9-]{2,32}$").MatchString(org)||len(strings.TrimSpace(name))==0||len(name)>128{
  return errors.New("invalid initial administrator configuration")
 }
 tx,err:=db.Begin(ctx);if err!=nil{return err};defer tx.Rollback(ctx)
 if _,err=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(432018202)");err!=nil{return err}
 var count int
 if err=tx.QueryRow(ctx,"SELECT count(*) FROM users").Scan(&count);err!=nil{return err}
 if count>0{
  var exists bool
  if err=tx.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM users WHERE email=$1 AND org=$2 AND role='Admin')",email,org).Scan(&exists);err!=nil{return err}
  if !exists{return errors.New("initial administrator bootstrap refused on nonempty installation")}
  return tx.Commit(ctx)
 }
 if _,err=tx.Exec(ctx,"INSERT INTO organizations(id,name) VALUES($1,$2) ON CONFLICT DO NOTHING",org,name);err!=nil{return err}
 if _,err=tx.Exec(ctx,"INSERT INTO users(email,name,org,role,site,password) VALUES($1,$2,$3,'Admin',NULL,$4)",email,"Administrator",org,auth.Hash(password));err!=nil{return err}
 return tx.Commit(ctx)
}
