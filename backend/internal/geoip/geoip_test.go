package geoip

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedLocalGeoIPDatabase(t *testing.T) {
	db, err := Open("")
	if err != nil {
		t.Fatalf("Open embedded GeoIP failed: %v", err)
	}
	defer db.Close()

	if db.EntryCount() < 10000 {
		t.Fatalf("expected large embedded RIR database, got %d entries", db.EntryCount())
	}

	// Well-known public IPv4 & IPv6 addresses and non-routable private IPs.
	if cc := db.Country(netip.MustParseAddr("8.8.8.8")); cc != "US" {
		t.Fatalf("expected 8.8.8.8 -> US, got %q", cc)
	}
	if cc := db.Country(netip.MustParseAddr("2001:4860:4860::8888")); cc != "US" {
		t.Fatalf("expected 2001:4860:4860::8888 -> US, got %q", cc)
	}
	// IPv4-mapped IPv6 unmaps cleanly
	if cc := db.Country(netip.MustParseAddr("::ffff:8.8.8.8")); cc != "US" {
		t.Fatalf("expected ::ffff:8.8.8.8 -> US, got %q", cc)
	}
	// Private / loopback return empty
	if cc := db.Country(netip.MustParseAddr("127.0.0.1")); cc != "" {
		t.Fatalf("expected loopback -> empty, got %q", cc)
	}
}

func TestOpenCustomCSVGeoIPFile(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "custom.csv")
	err := os.WriteFile(csvPath, []byte("203.0.113.0/24,DE\n2001:db8:abcd::/48,JP\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	db, err := Open(csvPath)
	if err != nil {
		t.Fatalf("Open custom CSV failed: %v", err)
	}
	defer db.Close()

	if got := db.Country(netip.MustParseAddr("203.0.113.7")); got != "DE" {
		t.Fatalf("got %q, want DE", got)
	}
	if got := db.Country(netip.MustParseAddr("2001:db8:abcd::1")); got != "JP" {
		t.Fatalf("got %q, want JP", got)
	}
	if got := db.Country(netip.MustParseAddr("198.51.100.1")); got != "" {
		t.Fatalf("expected empty for unmatched IP, got %q", got)
	}
	if !strings.EqualFold(db.Country(netip.MustParseAddr("203.0.113.200")), "DE") {
		t.Fatal("expected DE for /24 match")
	}
}
