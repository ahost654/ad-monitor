package billing

import (
	"testing"
	"time"
)

func TestDecideAccessIsNotBasedOnClientIdentity(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	ok, reason := DecideAccess("active", "active", "active", exp, true, false, time.Now())
	if !ok || reason != "ok" {
		t.Fatalf("%v %s", ok, reason)
	}
	ok, reason = DecideAccess("active", "paused", "active", exp, true, false, time.Now())
	if ok || reason != "paused" {
		t.Fatalf("%v %s", ok, reason)
	}
	ok, reason = DecideAccess("suspended", "active", "active", exp, true, false, time.Now())
	if ok || reason != "account" {
		t.Fatalf("%v %s", ok, reason)
	}
	ok, reason = DecideAccess("active", "active", "active", exp, true, true, time.Now())
	if ok || reason != "blocked" {
		t.Fatalf("%v %s", ok, reason)
	}
}
