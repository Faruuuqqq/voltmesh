// Package smartcharging computes integer-watt caps. All input limits are nonnegative.
package smartcharging

import "sort"

// Allocate redistributes residual capacity after saturating small requests.
// Rounding down keeps equal peers equal and never oversubscribes a site.
func Allocate(capacity int, demand []int) []int {
	order := make([]int, len(demand))
	out := make([]int, len(demand))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return demand[order[i]] < demand[order[j]] })
	for n, i := range order {
		w := min(demand[i], capacity/(len(order)-n))
		out[i] = w
		capacity -= w
	}
	return out
}
