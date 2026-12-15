package billing

import "time"

// DecideAccess chooses whether a visitor may be sent to the campaign destination.
// The same destination is used for every eligible visitor.
func DecideAccess(userStatus, campaignStatus, subStatus string, subExpires time.Time, hasSub, blocked bool, now time.Time) (bool, string) {
	switch {
	case userStatus != "active":
		return false, "account"
	case campaignStatus == "deleted":
		return false, "deleted"
	case campaignStatus == "suspended":
		return false, "suspended"
	case campaignStatus == "paused":
		return false, "paused"
	case campaignStatus != "active":
		return false, "expired"
	case !hasSub || subStatus != "active" || !subExpires.After(now):
		return false, "subscription"
	case blocked:
		return false, "blocked"
	default:
		return true, "ok"
	}
}
