package smartcharging

import (
	"math/rand"
	"slices"
	"testing"
)

func TestFair(t *testing.T) {
	for _, c := range []struct {
		cap       int
		dem, want []int
	}{
		{100000, []int{22000, 22000, 22000, 22000, 22000}, []int{20000, 20000, 20000, 20000, 20000}},
		{31, []int{50, 1, 20}, []int{15, 1, 15}}, {100, []int{2, 4}, []int{2, 4}}, {0, []int{6}, []int{0}}, {20, nil, nil},
	} {
		if !slices.Equal(Allocate(c.cap, c.dem), c.want) {
			t.Fatal(c)
		}
	}
}
func TestConservation(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for n := 0; n < 2000; n++ {
		cap := r.Intn(3000000)
		d := make([]int, r.Intn(200))
		requested := 0
		for i := range d {
			d[i] = r.Intn(60001)
			requested += d[i]
		}
		sum := 0
		for i, v := range Allocate(cap, d) {
			if v < 0 || v > d[i] {
				t.Fatal("invalid cap")
			}
			sum += v
		}
		if sum != min(cap, requested) {
			t.Fatal(sum, cap, requested)
		}
	}
}
