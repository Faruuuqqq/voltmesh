package messaging
import "testing"
func TestSecurityOptions(t *testing.T){
 for _,tc:=range []struct{env map[string]string;ok bool}{
  {map[string]string{},true},
  {map[string]string{"KAFKA_SASL_PASSWORD":"secret"},false},
  {map[string]string{"KAFKA_SECURITY_PROTOCOL":"SASL_PLAINTEXT"},false},
  {map[string]string{"KAFKA_SECURITY_PROTOCOL":"SSL"},true},
  {map[string]string{"KAFKA_SECURITY_PROTOCOL":"SSL","KAFKA_CERT_FILE":"missing"},false},
  {map[string]string{"KAFKA_SECURITY_PROTOCOL":"SASL_SSL"},false},
  {map[string]string{"KAFKA_SECURITY_PROTOCOL":"SASL_SSL","KAFKA_SASL_USERNAME":"relay","KAFKA_SASL_PASSWORD":"secret"},true},
 }{
  _,err:=securityOptions(func(k string)string{return tc.env[k]})
  if (err==nil)!=tc.ok{t.Fatalf("expected valid=%v; got %v",tc.ok,err)}
 }
}
