package billing

import "time"

// Limit is a campaign entitlement. Unlimited is distinct from a zero cap.
type Limit struct {
	Unlimited bool
	Max       int
}

// Compare returns -1 when next is lower, 0 when equal, and 1 when next is higher.
func Compare(current, next Limit) int {
	if current.Unlimited && next.Unlimited {
		return 0
	}
	if current.Unlimited {
		return -1
	}
	if next.Unlimited {
		return 1
	}
	switch {
	case next.Max < current.Max:
		return -1
	case next.Max > current.Max:
		return 1
	default:
		return 0
	}
}

// ExtendFrom returns the later of now and the current expiration, plus duration.
func ExtendFrom(now, currentExpiry time.Time, duration time.Duration) time.Time {
	base := now
	if currentExpiry.After(now) {
		base = currentExpiry
	}
	return base.Add(duration)
}

// CanCreate reports whether another non-deleted campaign fits the entitlement.
func CanCreate(limit Limit, existing int) bool {
	if limit.Unlimited {
		return true
	}
	return existing < limit.Max
}

// ExcessCount is how many campaigns sit above a finite limit.
func ExcessCount(limit Limit, existing int) int {
	if limit.Unlimited || existing <= limit.Max {
		return 0
	}
	return existing - limit.Max
}
