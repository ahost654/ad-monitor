package netpolicy

import (
	"net/http"
	"net/netip"
	"testing"
)

func TestParseAndMatch(t *testing.T) {
	v4, err := ParseListEntry("203.0.113.0/24")
	if err != nil {
		t.Fatal(err)
	}
	ip := netip.MustParseAddr("203.0.113.10")
	if !Match([]netip.Prefix{v4}, ip) {
		t.Fatal("expected CIDR match")
	}
	outside := netip.MustParseAddr("203.0.114.10")
	if Match([]netip.Prefix{v4}, outside) {
		t.Fatal("unexpected match")
	}
	one, err := ParseListEntry("2001:db8::1")
	if err != nil {
		t.Fatal(err)
	}
	if !Match([]netip.Prefix{one}, netip.MustParseAddr("2001:db8::1")) {
		t.Fatal("expected IPv6 match")
	}
	if _, err := ParseListEntry("not-an-ip"); err == nil {
		t.Fatal("expected invalid IP")
	}
}

func TestValidatePublicURL(t *testing.T) {
	got, err := ValidatePublicURL(" HTTPS://Example.COM/path ")
	if err != nil || got != "https://example.com/path" {
		t.Fatalf("%s %v", got, err)
	}
	for _, raw := range []string{
		"javascript:alert(1)",
		"http://localhost/admin",
		"http://127.0.0.1/",
		"http://169.254.169.254/latest",
		"http://10.0.0.5/",
		"http://user:pass@example.com/",
		"file:///etc/passwd",
	} {
		if _, err := ValidatePublicURL(raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestUserAgentDoesNotAffectAnythingButLabels(t *testing.T) {
	cases := []struct {
		ua     string
		device string
	}{
		{"", "unknown"},
		{"Mozilla/5.0 (compatible; ExampleBot/1.0)", "unknown"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36", "desktop"},
		{"Mozilla/5.0 Mobile Chrome/120.0", "mobile"},
		{"Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Safari/604.1", "tablet"},
		{"Mozilla/5.0 (PlayStation 5 10.00) AppleWebKit/605.1.15", "console"},
		{"Mozilla/5.0 (SMART-TV; Linux; Tizen 6.5) AppleWebKit/537.36", "tv"},
		{"Mozilla/5.0 (X11; GNU/Linux) AppleWebKit/537.36 (KHTML, like Gecko) Chromium/92.0.4515.159 Safari/537.36 Tesla/2023.2", "car browser"},
		{"Mozilla/5.0 (Linux; Android 9; Echo Show 8) AppleWebKit/537.36 Chrome/90.0 Safari/537.36", "smart display"},
		{"GoPro-Hero12/1.0 Camera/2.0", "camera"},
		{"Mozilla/5.0 (iPod touch; CPU iPhone OS 15_0 like Mac OS X) AppleWebKit/605.1.15", "portable media player"},
	}
	for _, tc := range cases {
		device, browser := ClassifyUserAgent(tc.ua)
		if device != tc.device || browser == "" {
			t.Fatalf("ua=%q: got (%q, %q), want device %q", tc.ua, device, browser, tc.device)
		}
	}
	_, browser := ClassifyUserAgent("Mozilla/5.0 Mobile Chrome/120.0")
	if browser != "chrome" {
		t.Fatalf("expected chrome, got %s", browser)
	}
}

func TestPasswordAndEmail(t *testing.T) {
	if err := ValidatePassword("short1"); err == nil {
		t.Fatal("expected short password to fail")
	}
	if err := ValidatePassword("longpassword"); err == nil {
		t.Fatal("expected missing digit to fail")
	}
	if err := ValidatePassword("longpassword1"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateEmail("person@example.com"); err != nil {
		t.Fatal(err)
	}
}

func TestResolveClientIPAndAntiSpoofing(t *testing.T) {
	// 1. Untrusted proxy mode ignores X-Forwarded-For and CF-Connecting-IP completely.
	hdrs := http.Header{}
	hdrs.Set("X-Forwarded-For", "66.249.66.1")
	hdrs.Set("CF-Connecting-IP", "66.249.66.1")
	if got := ResolveClientIP("198.51.100.25:4321", hdrs, false, nil); got != "198.51.100.25" {
		t.Fatalf("expected direct peer IP when trusted=false, got %q", got)
	}

	// 2. Public peer cannot spoof X-Forwarded-For even when trusted=true.
	if got := ResolveClientIP("198.51.100.25:4321", hdrs, true, nil); got != "198.51.100.25" {
		t.Fatalf("expected untrusted public peer headers to be rejected, got %q", got)
	}

	// 3. Trusted loopback reverse proxy selects right-most untrusted hop (defeats attacker XFF prepending).
	spoofedChain := http.Header{}
	spoofedChain.Set("X-Forwarded-For", "66.249.66.1, 203.0.113.99")
	if got := ResolveClientIP("127.0.0.1:8080", spoofedChain, true, nil); got != "203.0.113.99" {
		t.Fatalf("expected right-most untrusted hop 203.0.113.99, got %q", got)
	}

	// 4. Multi-hop trusted internal proxies walk right-to-left past internal hops.
	internalChain := http.Header{}
	internalChain.Set("X-Forwarded-For", "2a00:1450:4001::1, 10.0.0.2")
	if got := ResolveClientIP("[::1]:8080", internalChain, true, nil); got != "2a00:1450:4001::1" {
		t.Fatalf("expected real visitor IPv6 past internal hop, got %q", got)
	}

	// 5. Explicit custom proxy CIDR (e.g. Cloudflare edge) unlocks CF-Connecting-IP.
	cfHdrs := http.Header{}
	cfHdrs.Set("CF-Connecting-IP", "::ffff:66.249.66.1")
	custom := ParseTrustedProxies([]string{"173.245.48.0/20"})
	if got := ResolveClientIP("173.245.48.10:443", cfHdrs, true, custom); got != "66.249.66.1" {
		t.Fatalf("expected unmapped CF-Connecting-IP 66.249.66.1, got %q", got)
	}
}
