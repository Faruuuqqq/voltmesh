package smartcharging

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

func TestPolicies(t *testing.T) {
	now := time.Unix(1700000000, 0)
	r := []Request{{10, 1, now.Add(time.Hour)}, {10, 2, now.Add(2 * time.Hour)}, {10, 2, time.Time{}}}
	for _, c := range []struct {
		strategy string
		peak     int
		want     []int
	}{
		{"fair", 0, []int{5, 5, 5}}, {"priority", 0, []int{0, 7, 8}}, {"deadline", 0, []int{10, 5, 0}}, {"priority", 6, []int{0, 3, 3}},
	} {
		got, e := Plan(15, c.peak, c.strategy, r)
		if e != nil || !slices.Equal(got, c.want) {
			t.Fatalf("%s got %v, %v", c.strategy, got, e)
		}
	}
	if _, e := Plan(10, 0, "invalid", r); e == nil {
		t.Fatal("invalid strategy accepted")
	}
	if _, e := Plan(-1, 0, "fair", r); e == nil {
		t.Fatal("negative capacity accepted")
	}
	if _, e := Plan(1, 0, "fair", []Request{{Demand: -1}}); e == nil {
		t.Fatal("negative demand accepted")
	}
}
func TestPolicyConservation(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for n := 0; n < 1000; n++ {
		cap, peak := rng.Intn(100000), rng.Intn(100000)+1
		req := make([]Request, rng.Intn(50))
		demand := 0
		for i := range req {
			req[i] = Request{rng.Intn(20000), rng.Intn(4), time.Unix(int64(rng.Intn(8)), 0)}
			demand += req[i].Demand
		}
		for _, s := range []string{"fair", "priority", "deadline"} {
			out, e := Plan(cap, peak, s, req)
			if e != nil {
				t.Fatal(e)
			}
			sum := 0
			for i, w := range out {
				if w < 0 || w > req[i].Demand {
					t.Fatal("bad limit", w)
				}
				sum += w
			}
			if sum != min(cap, peak, demand) {
				t.Fatal("capacity mismatch", sum, cap, peak, demand)
			}
		}
	}
}
