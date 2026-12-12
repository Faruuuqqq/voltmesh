package auth

import "testing"

func TestCredentials(t *testing.T) {
	h := Hash("correct")
	if !Match(h, "correct") || Match(h, "wrong") {
		t.Fatal("password comparison")
	}
	if Device("A", "root") == Device("B", "root") {
		t.Fatal("shared credential")
	}
	u := User{Email: "demo@chargegrid.local", Role: "Operator", Org: "DEMO"}
	key := []byte("test")
	raw, e := u.Sign(key)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Parse(raw, []byte("wrong")); e == nil {
		t.Fatal("bad signature accepted")
	}
	check, e := Parse(raw, key)
	if e != nil || check.Role != u.Role {
		t.Fatal(e)
	}
}
