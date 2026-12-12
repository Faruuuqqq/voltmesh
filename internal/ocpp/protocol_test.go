package ocpp

import "testing"

func TestProtocol(t *testing.T) {
	for _, v := range []string{`[2,"1","Heartbeat",{}]`, `[2,"2","BootNotification",{"reason":"PowerUp","chargingStation":{"model":"Duo","vendorName":"CG"}}]`, `[3,"3",{}]`, `[4,"4","NotSupported","unknown",{}]`} {
		if _, e := Decode([]byte(v)); e != nil {
			t.Fatal(v, e)
		}
	}
	for _, v := range []string{`[2,"x","BootNotification",{}]`, `[2,"x","TransactionEvent",{}]`, `[2,"","Heartbeat",{}]`, `[2,"x","Heartbeat",{"foo":1}]`, `[2,"x","StartTransaction",{}]`, `[3,"id",null]`, `{}`} {
		if _, e := Decode([]byte(v)); e == nil {
			t.Fatal(v)
		}
	}
}
func FuzzDecode(f *testing.F) {
	f.Add([]byte(`[2,"1","Heartbeat",{}]`))
	f.Fuzz(func(t *testing.T, b []byte) { Decode(b) })
}
