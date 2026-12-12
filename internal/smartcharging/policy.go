package smartcharging

import (
	"errors"
	"sort"
	"time"
)

// Request describes a configured EVSE's maximum demand and optional scheduling hints.
// Priority is larger-is-more-important; a zero deadline has no urgency.
type Request struct {
	Demand   int
	Priority int
	Deadline time.Time
}

// Plan allocates integer watts within the lesser of the site and optional peak cap.
// Equal-priority/deadline groups share their capacity using max-min fairness.
// Deadline order is earliest first, not a guarantee of energy delivery by that time.
func Plan(capacity, peak int, strategy string, requests []Request) ([]int, error) {
	if capacity < 0 || peak < 0 {
		return nil, errors.New("negative capacity")
	}
	if peak > 0 {
		capacity = min(capacity, peak)
	}
	if strategy == "" {
		strategy = "fair"
	}
	if strategy != "fair" && strategy != "priority" && strategy != "deadline" {
		return nil, errors.New("unknown strategy")
	}
	order := make([]int, len(requests))
	out := make([]int, len(requests))
	for i, r := range requests {
		if r.Demand < 0 || r.Priority < 0 {
			return nil, errors.New("negative request")
		}
		order[i] = i
	}
	less := func(a, b Request) bool {
		switch strategy {
		case "priority":
			return a.Priority > b.Priority
		case "deadline":
			return !a.Deadline.IsZero() && (b.Deadline.IsZero() || a.Deadline.Before(b.Deadline))
		default:
			return false
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return less(requests[order[i]], requests[order[j]]) })
	for start := 0; start < len(order); {
		end := start + 1
		for end < len(order) && !less(requests[order[start]], requests[order[end]]) {
			end++
		}
		d := make([]int, end-start)
		for i, k := range order[start:end] {
			d[i] = requests[k].Demand
		}
		group := Allocate(capacity, d)
		for i, k := range order[start:end] {
			out[k] = group[i]
			capacity -= group[i]
		}
		start = end
	}
	return out, nil
}
