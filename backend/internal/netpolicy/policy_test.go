package netpolicy

import (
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
	device, browser := ClassifyUserAgent("Mozilla/5.0 (compatible; ExampleBot/1.0)")
	if device != "bot" || browser == "" {
		t.Fatalf("%s %s", device, browser)
	}
	device, browser = ClassifyUserAgent("Mozilla/5.0 Mobile Chrome/120.0")
	if device != "mobile" || browser != "chrome" {
		t.Fatalf("%s %s", device, browser)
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
