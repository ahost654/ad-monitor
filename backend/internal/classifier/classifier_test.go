package classifier

import (
	"net/netip"
	"testing"
)

func TestClassifyAllDeviceTypesAndIPVersions(t *testing.T) {
	cases := []struct {
		ua     string
		device string
		empty  bool
		bot    bool
	}{
		{"", "unknown", true, false},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/124.0.0.0 Safari/537.36", "desktop", false, false},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1", "mobile", false, false},
		{"Mozilla/5.0 (iPad; CPU OS 17_4 like Mac OS X) AppleWebKit/605.1.15 Safari/604.1", "tablet", false, false},
		{"Mozilla/5.0 (PlayStation 5 9.00) AppleWebKit/605.1.15 (KHTML, like Gecko)", "console", false, false},
		{"Mozilla/5.0 (Web0S; Linux/SmartTV) AppleWebKit/537.36 Chrome/94.0.4606.128 Safari/537.36", "tv", false, false},
		{"Mozilla/5.0 (X11; GNU/Linux) AppleWebKit/537.36 Chrome/108.0 Safari/537.36 Tesla/2024.14", "car browser", false, false},
		{"Mozilla/5.0 (Linux; Android 11; Echo Show 10) AppleWebKit/537.36 Chrome/100.0 Safari/537.36", "smart display", false, false},
		{"GoPro HERO11 Camera/1.0", "camera", false, false},
		{"Mozilla/5.0 (iPod touch; CPU iPhone OS 15_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148", "portable media player", false, false},
		{"curl/8.5.0", "unknown", false, true},
	}

	rules := []SuspiciousUARule{
		{ID: "r1", Name: "Scanner SQLMap", Pattern: "sqlmap", MatchType: "contains", Enabled: true},
		{ID: "r2", Name: "Disabled Rule", Pattern: "chrome", MatchType: "contains", Enabled: false},
	}

	for _, tc := range cases {
		res := Classify("2001:4860:4860::8888", tc.ua, "", func(netip.Addr) string { return "US" }, nil, rules, nil, "https://example.com/landing", "")
		if res.Device != tc.device {
			t.Fatalf("ua=%q: got device %q, want %q", tc.ua, res.Device, tc.device)
		}
		if res.IsEmptyUA != tc.empty {
			t.Fatalf("ua=%q: got IsEmptyUA=%v, want %v", tc.ua, res.IsEmptyUA, tc.empty)
		}
		if res.IsBot != tc.bot {
			t.Fatalf("ua=%q: got IsBot=%v, want %v", tc.ua, res.IsBot, tc.bot)
		}
		if res.IPVersion != "ipv6" {
			t.Fatalf("expected ipv6, got %s", res.IPVersion)
		}
		// IPv6 alone must never cause proxy or suspicious flagging.
		if res.IsProxy || res.IsSuspiciousUA {
			t.Fatalf("expected IPv6 alone not to flag proxy/suspicious, got %+v", res)
		}
	}
}

func TestIPv4MappedIPv6AndProxyAndSuspiciousUARules(t *testing.T) {
	proxyRange := netip.MustParsePrefix("198.51.100.0/24")
	rules := []SuspiciousUARule{
		{ID: "1", Name: "SQLMap", Pattern: "sqlmap", MatchType: "contains", Enabled: true},
		{ID: "2", Name: "RegexHeadless", Pattern: `^CustomScanner/[0-9]+$`, MatchType: "regex", Enabled: true},
	}
	for i := range rules {
		if err := CompileSuspiciousUARule(&rules[i]); err != nil {
			t.Fatal(err)
		}
	}

	res := Classify(
		"::ffff:198.51.100.42",
		"sqlmap/1.8",
		"",
		nil,
		[]netip.Prefix{proxyRange},
		rules,
		map[string]string{"Via": "1.1 proxy.example"},
		"https://example.com/protected/../protected/secret.php?a=1",
		"",
	)
	if res.IPVersion != "ipv4" {
		t.Fatalf("expected unmapped ipv4, got %s", res.IPVersion)
	}
	if !res.IsProxy || !res.IsBot || !res.IsSuspiciousUA {
		t.Fatalf("expected proxy+bot+suspiciousUA, got %+v", res)
	}
	if res.RequestPath != "/protected/secret.php" {
		t.Fatalf("expected canonical path /protected/secret.php, got %q", res.RequestPath)
	}
}

func TestCanonicalRequestPathDirectSubdirectories(t *testing.T) {
	cases := []struct {
		page string
		path string
		want string
	}{
		{"https://example.com/admin/secret.php?x=1", "", "/admin/secret.php"},
		{"https://example.com/public/../protected/panel.php", "", "/protected/panel.php"},
		{"https://example.com/%2e%2e/protected/index.php", "", "/protected/index.php"},
		{"", "members/area/file.php", "/members/area/file.php"},
	}
	for _, tc := range cases {
		if got := CanonicalRequestPath(tc.page, tc.path); got != tc.want {
			t.Fatalf("CanonicalRequestPath(%q,%q) = %q, want %q", tc.page, tc.path, got, tc.want)
		}
	}
}
