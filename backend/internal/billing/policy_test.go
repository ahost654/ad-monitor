package billing

import (
	"testing"
	"time"
)

func TestCompareAndQuota(t *testing.T) {
	one := Limit{Max: 1}
	ten := Limit{Max: 10}
	unlimited := Limit{Unlimited: true}
	if Compare(one, ten) != 1 || Compare(ten, one) != -1 || Compare(ten, ten) != 0 {
		t.Fatal("numeric compare")
	}
	if Compare(ten, unlimited) != 1 || Compare(unlimited, one) != -1 {
		t.Fatal("unlimited compare")
	}
	if !CanCreate(unlimited, 1000) {
		t.Fatal("unlimited must not invent a cap")
	}
	if CanCreate(one, 1) || !CanCreate(one, 0) {
		t.Fatal("finite quota")
	}
	if ExcessCount(one, 3) != 2 || ExcessCount(unlimited, 9) != 0 {
		t.Fatal("excess")
	}
}

func TestExtendFrom(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	later := now.Add(48 * time.Hour)
	got := ExtendFrom(now, later, 24*time.Hour)
	if !got.Equal(later.Add(24 * time.Hour)) {
		t.Fatal(got)
	}
	expired := now.Add(-time.Hour)
	got = ExtendFrom(now, expired, 24*time.Hour)
	if !got.Equal(now.Add(24 * time.Hour)) {
		t.Fatal(got)
	}
}
