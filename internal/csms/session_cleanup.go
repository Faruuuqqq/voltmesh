package csms
import("context";"log";"time")
// Bound cleanup per tick. Expired sessions are already rejected by sessionValid.
func(s *Server) cleanupSessions(ctx context.Context){
 ticker:=time.NewTicker(10*time.Minute);defer ticker.Stop()
 for{
  _,err:=s.DB.Exec(ctx,`DELETE FROM auth_sessions WHERE id IN (SELECT id FROM auth_sessions WHERE expires<now()-interval '7 days' ORDER BY expires LIMIT 5000)`)
  if err!=nil&&ctx.Err()==nil{log.Println("session cleanup",err)}
  select{case <-ctx.Done():return;case <-ticker.C:}
 }
}
