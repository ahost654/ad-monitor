package crawlers

import (
	"context"
	"fmt"
	"net/netip"
	"testing"
)

type fakeDNS struct {
	ptr  map[string][]string
	host map[string][]string
}

func (f fakeDNS) LookupAddr(_ context.Context, addr string) ([]string, error) {
	names, ok := f.ptr[addr]
	if !ok {
		return nil, fmt.Errorf("nxdomain")
	}
	return names, nil
}

func (f fakeDNS) LookupHost(_ context.Context, host string) ([]string, error) {
	addrs, ok := f.host[host]
	if !ok {
		return nil, fmt.Errorf("nxdomain")
	}
	return addrs, nil
}

func TestVerifierOfficialCIDRsAndSpoofProtection(t *testing.T) {
	v := NewVerifier(false)
	gCount, fCount := v.PrefixCounts()
	if gCount == 0 || fCount == 0 {
		t.Fatalf("expected non-empty official Google and Facebook CIDR lists, got %d / %d", gCount, fCount)
	}

	ctx := context.Background()

	// 1. Genuine Googlebot IP + Googlebot UA -> verified google.
	if prov, ok := v.Verify(ctx, "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", netip.MustParseAddr("66.249.66.1")); !ok || prov != "google" {
		t.Fatalf("expected genuine Googlebot verified, got (%q, %v)", prov, ok)
	}

	// 2. Genuine AdsBot-Google IPv6 -> verified google.
	if prov, ok := v.Verify(ctx, "AdsBot-Google (+http://www.google.com/adsbot.html)", netip.MustParseAddr("2001:4860:4801:2008::1")); !ok || prov != "google" {
		t.Fatalf("expected genuine AdsBot-Google IPv6 verified, got (%q, %v)", prov, ok)
	}

	// 3. Genuine Facebook crawler IPv4 & IPv6 -> verified facebook.
	if prov, ok := v.Verify(ctx, "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)", netip.MustParseAddr("66.220.149.11")); !ok || prov != "facebook" {
		t.Fatalf("expected genuine Facebook crawler IPv4 verified, got (%q, %v)", prov, ok)
	}
	if prov, ok := v.Verify(ctx, "meta-externalagent/1.1", netip.MustParseAddr("2a03:2880:fffe::1")); !ok || prov != "facebook" {
		t.Fatalf("expected genuine Meta crawler IPv6 verified, got (%q, %v)", prov, ok)
	}

	// 4. Spoofed Googlebot from random/non-crawler IP (including 8.8.8.8 Google DNS or TEST-NET-2) -> NOT verified.
	for _, fakeIP := range []string{"198.51.100.77", "8.8.8.8", "2001:db8::1", "66.220.149.11"} {
		if prov, ok := v.Verify(ctx, "Googlebot/2.1", netip.MustParseAddr(fakeIP)); ok || prov != "google" {
			t.Fatalf("expected spoofed/cross-provider Googlebot from %s to fail verification, got (%q, %v)", fakeIP, prov, ok)
		}
	}

	// 5. Cross-provider spoof: Facebook UA from Googlebot IP -> NOT verified.
	if prov, ok := v.Verify(ctx, "facebookexternalhit/1.1", netip.MustParseAddr("66.249.66.1")); ok || prov != "facebook" {
		t.Fatalf("expected cross-spoofed Facebookbot from Google IP to fail, got (%q, %v)", prov, ok)
	}

	// 6. Unrelated bot (Bingbot) -> not exempted even if IP happened to be anything.
	if prov, ok := v.Verify(ctx, "Mozilla/5.0 (compatible; Bingbot/2.0)", netip.MustParseAddr("66.249.66.1")); ok || prov != "" {
		t.Fatalf("expected Bingbot not exempted, got (%q, %v)", prov, ok)
	}
}

func TestVerifierFCrDNSFallback(t *testing.T) {
	v := NewVerifier(true)
	v.DNS = fakeDNS{
		ptr: map[string][]string{
			"203.0.113.99": {"crawl-203-0-113-99.googlebot.com."},
			"203.0.113.88": {"fake-spoof.example.com."},
			"203.0.113.77": {"crawl-1.googlebot.com."}, // forward mismatch
		},
		host: map[string][]string{
			"crawl-203-0-113-99.googlebot.com": {"203.0.113.99"},
			"crawl-1.googlebot.com":            {"203.0.113.1"},
		},
	}
	ctx := context.Background()

	if _, ok := v.Verify(ctx, "Googlebot/2.1", netip.MustParseAddr("203.0.113.99")); !ok {
		t.Fatal("expected FCrDNS verified Googlebot to succeed")
	}
	if _, ok := v.Verify(ctx, "Googlebot/2.1", netip.MustParseAddr("203.0.113.88")); ok {
		t.Fatal("expected non-googlebot PTR to fail")
	}
	if _, ok := v.Verify(ctx, "Googlebot/2.1", netip.MustParseAddr("203.0.113.77")); ok {
		t.Fatal("expected forward DNS mismatch to fail")
	}
}
