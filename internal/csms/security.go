package csms

import(
 "chargegrid/internal/auth"
 "chargegrid/internal/storage/sqlc"
 "context"
 "net/http"
 "strings"
 "github.com/go-chi/chi/v5"
)

func(s *Server) sessionValid(ctx context.Context,u auth.User)bool{
 if u.ID==""{return !s.RequireSessions}
 var valid bool
 err:=s.DB.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM auth_sessions a JOIN users p ON p.email=a.email WHERE a.id=$1 AND a.email=$2 AND a.revoked IS NULL AND a.expires>now() AND p.org=$3 AND p.role=$4 AND coalesce(p.site,'')=$5)`,u.ID,u.Email,u.Org,u.Role,u.Site).Scan(&valid)
 return err==nil&&valid
}
func(s *Server) sessionCookie(w http.ResponseWriter,r *http.Request,name,value,path string,age int){
 http.SetCookie(w,&http.Cookie{Name:name,Value:value,Path:path,MaxAge:age,HttpOnly:true,Secure:s.SecureCookies||r.TLS!=nil,SameSite:http.SameSiteStrictMode})
}
func(s *Server) issueSession(w http.ResponseWriter,r *http.Request,u auth.User,refresh string){
 tok,err:=u.Sign(s.Key);if err!=nil{fail(w,500,"Cannot sign session");return}
 s.sessionCookie(w,r,"cg_token",tok,"/",900)
 s.sessionCookie(w,r,"cg_refresh",refresh,"/api/v1/auth",86400)
 send(w,200,M{"user":u,"token":tok})
}
func(s *Server) createSession(w http.ResponseWriter,r *http.Request,u auth.User){
 u.ID=auth.ID();refresh:=auth.ID()+auth.ID()
 _,err:=s.DB.Exec(r.Context(),"INSERT INTO auth_sessions(id,email,refresh_digest,expires) VALUES($1,$2,$3,now()+interval '24 hours')",u.ID,u.Email,auth.Digest(refresh))
 if err!=nil{fail(w,503,"Cannot create session");return}
 s.issueSession(w,r,u,refresh)
}
func(s *Server) refresh(w http.ResponseWriter,r *http.Request){
 c,err:=r.Cookie("cg_refresh");if err!=nil||len(c.Value)!=64{fail(w,401,"Sign in again");return}
 ctx:=r.Context();tx,err:=s.DB.Begin(ctx);if err!=nil{fail(w,503,"Unavailable");return};defer tx.Rollback(ctx)
 var id,email string
 err=tx.QueryRow(ctx,"SELECT id,email FROM auth_sessions WHERE refresh_digest=$1 AND revoked IS NULL AND expires>now() FOR UPDATE",auth.Digest(c.Value)).Scan(&id,&email)
 if err!=nil{fail(w,401,"Sign in again");return}
 row,err:=sqlc.New(tx).LookupUser(ctx,email);if err!=nil{fail(w,401,"Sign in again");return}
 next:=auth.ID()+auth.ID()
 // Rotate the secret atomically; absolute expiry does not slide.
 _,err=tx.Exec(ctx,"UPDATE auth_sessions SET refresh_digest=$2 WHERE id=$1",id,auth.Digest(next))
 if err==nil{err=tx.Commit(ctx)};if err!=nil{fail(w,503,"Cannot refresh");return}
 u:=auth.User{Email:row.Email,Name:row.Name,Org:row.Org,Role:row.Role,Site:row.Scope};u.ID=id
 s.issueSession(w,r,u,next)
}
func(s *Server) logout(w http.ResponseWriter,r *http.Request){
 raw:=strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer ")
 if raw==""{if c,e:=r.Cookie("cg_token");e==nil{raw=c.Value}}
 u,err:=auth.Parse(raw,s.Key)
 if err==nil&&u.ID!=""{if _,err=s.DB.Exec(r.Context(),"UPDATE auth_sessions SET revoked=now() WHERE id=$1 AND email=$2",u.ID,u.Email);err!=nil{fail(w,503,"Could not revoke session");return}}
 if c,e:=r.Cookie("cg_refresh");e==nil&&len(c.Value)==64{if _,err=s.DB.Exec(r.Context(),"UPDATE auth_sessions SET revoked=now() WHERE refresh_digest=$1",auth.Digest(c.Value));err!=nil{fail(w,503,"Could not revoke session");return}}
 s.sessionCookie(w,r,"cg_token","","/",-1);s.sessionCookie(w,r,"cg_refresh","","/api/v1/auth",-1);send(w,200,M{"ok":true})
}
func(s *Server) rotateCredential(w http.ResponseWriter,r *http.Request,u auth.User){
 if !allowed(u){deny(w);return}
 id:=chi.URLParam(r,"id");ctx:=r.Context();tx,err:=s.DB.Begin(ctx);if err!=nil{fail(w,503,"Unavailable");return};defer tx.Rollback(ctx)
 secret:=auth.ID()+auth.ID();var site string
 err=tx.QueryRow(ctx,`UPDATE stations t SET credential=$2,generation=generation+1,online=false,gateway_owner=NULL,lease_until=NULL FROM sites l WHERE t.id=$1 AND l.id=t.site AND l.org=$3 AND ($4='' OR l.id=$4) RETURNING t.site`,id,auth.Digest(secret),u.Org,u.Site).Scan(&site)
 if err!=nil{fail(w,404,"Station not found");return}
 if err=audit(ctx,tx,u,site,"Rotate device credential",id);err==nil{err=tx.Commit(ctx)}
 if err!=nil{fail(w,503,"Could not rotate credential");return}
 send(w,200,M{"station":id,"credential":secret,"warning":"Update device configuration before reconnecting"})
}
