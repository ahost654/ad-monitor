package app

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"adtrafficmonitor/internal/classifier"
	"adtrafficmonitor/internal/crawlers"
	"adtrafficmonitor/internal/secpolicy"
)

func TestEvaluateTrafficAccessGlobalBotProtectionAndVerifiedCrawlers(t *testing.T) {
	verifier := crawlers.NewVerifier(false)
	future := time.Now().UTC().Add(24 * time.Hour)
	now := time.Now().UTC()
	ctx := context.Background()

	classifyReq := func(ip, ua, pageURL string) (classifier.Result, netip.Addr) {
		cls := classifier.Classify(ip, ua, "", nil, nil, nil, nil, pageURL, "")
		addr, _ := netip.ParseAddr(cls.NormalizedIP)
		cls.CrawlerProvider, cls.CrawlerVerified = verifier.Verify(ctx, ua, addr)
		return cls, addr
	}

	// 1. Normal human visitor (IPv4 & IPv6) -> permitted.
	for _, tc := range []struct{ ip, ua string }{
		{"198.51.100.12", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/124.0"},
		{"2001:4860:4860::8888", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) Mobile/15E148 Safari/604.1"},
	} {
		cls, addr := classifyReq(tc.ip, tc.ua, "https://example.com/")
		out := evaluateTrafficAccess("active", "active", "active", future, true, false, false, true, nil, cls, tc.ua, addr, now)
		if !out.Redirect || out.AccessDenied || out.Reason != "ok" {
			t.Fatalf("normal visitor %s blocked unexpectedly: %+v", tc.ip, out)
		}
	}

	// 2. Generic bots -> blocked by default HTTP 403.
	for _, ua := range []string{"curl/8.5.0", "python-requests/2.31.0", "Mozilla/5.0 (compatible; Bingbot/2.0)", "SemrushBot/7"} {
		cls, addr := classifyReq("198.51.100.40", ua, "https://example.com/")
		out := evaluateTrafficAccess("active", "active", "active", future, true, false, false, true, nil, cls, ua, addr, now)
		if out.Redirect || !out.AccessDenied || out.Reason != "bot_blocked" || out.MatchedRuleName != "Global Bot Protection" {
			t.Fatalf("expected bot %q to be blocked by default, got %+v", ua, out)
		}
	}

	// 3. Spoofed Google and Facebook crawlers (UA alone, unverified or cross-provider IPs) -> blocked.
	spoofs := []struct{ ip, ua string }{
		{"198.51.100.77", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"},
		{"8.8.8.8", "AdsBot-Google (+http://www.google.com/adsbot.html)"},
		{"66.220.149.11", "Googlebot/2.1"},
		{"203.0.113.99", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)"},
		{"66.249.66.1", "facebookexternalhit/1.1"},
	}
	for _, tc := range spoofs {
		cls, addr := classifyReq(tc.ip, tc.ua, "https://example.com/")
		out := evaluateTrafficAccess("active", "active", "active", future, true, false, false, true, nil, cls, tc.ua, addr, now)
		if out.Redirect || !out.AccessDenied || out.Reason != "bot_blocked" {
			t.Fatalf("expected spoofed crawler (%s @ %s) blocked, got %+v", tc.ua, tc.ip, out)
		}
	}

	// 4. Genuine verified Google & Facebook crawlers -> exempted from bot restriction and permitted cleanly.
	genuine := []struct{ ip, ua, prov string }{
		{"66.249.66.1", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", "google"},
		{"2001:4860:4801:2008::1", "AdsBot-Google (+http://www.google.com/adsbot.html)", "google"},
		{"66.220.149.11", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)", "facebook"},
		{"2a03:2880:fffe::1", "meta-externalagent/1.1", "facebook"},
	}
	for _, tc := range genuine {
		cls, addr := classifyReq(tc.ip, tc.ua, "https://example.com/")
		if !cls.CrawlerVerified || cls.CrawlerProvider != tc.prov {
			t.Fatalf("expected %s verified as %s, got (%q, %v)", tc.ua, tc.prov, cls.CrawlerProvider, cls.CrawlerVerified)
		}
		out := evaluateTrafficAccess("active", "active", "active", future, true, false, false, true, nil, cls, tc.ua, addr, now)
		if !out.Redirect || out.AccessDenied || out.Reason != "ok" {
			t.Fatalf("expected verified %s crawler permitted, got %+v", tc.prov, out)
		}
	}

	// 5. Verified crawlers MUST still pass all remaining security & access checks:
	gCls, gAddr := classifyReq("66.249.66.1", "Googlebot/2.1", "https://example.com/restricted/panel.php")

	// 5a. IP blocklist still blocks verified crawler.
	blockedOut := evaluateTrafficAccess("active", "active", "active", future, true, false, true, true, nil, gCls, "Googlebot/2.1", gAddr, now)
	if blockedOut.Redirect || !blockedOut.AccessDenied || blockedOut.Reason != "blocked" {
		t.Fatalf("expected IP blocklist to block verified crawler, got %+v", blockedOut)
	}

	// 5b. Path/country/security policy rule still blocks verified crawler.
	rules := []secpolicy.Rule{{
		ID:            "rule-1",
		Name:          "Restricted Dir Policy",
		Action:        "deny",
		LogicOperator: "AND",
		Enabled:       true,
		DenialReason:  "Protected path policy applies to all requests",
		Conditions: secpolicy.ConditionGroup{
			Operator:   "AND",
			Conditions: []secpolicy.Condition{{Field: "request_path", Operator: "prefix", Value: "/restricted"}},
		},
	}}
	polOut := evaluateTrafficAccess("active", "active", "active", future, true, false, false, true, rules, gCls, "Googlebot/2.1", gAddr, now)
	if polOut.Redirect || !polOut.AccessDenied || polOut.Reason != "policy_denied" || polOut.MatchedRuleName != "Restricted Dir Policy" {
		t.Fatalf("expected remaining security policy to deny verified crawler on /restricted, got %+v", polOut)
	}

	// 5c. Campaign paused -> consistent non-redirect for verified crawler and normal visitor alike.
	pausedOut := evaluateTrafficAccess("active", "paused", "active", future, true, false, false, true, nil, gCls, "Googlebot/2.1", gAddr, now)
	if pausedOut.Redirect || pausedOut.AccessDenied || pausedOut.Reason != "paused" {
		t.Fatalf("expected paused campaign to fall back consistently, got %+v", pausedOut)
	}
}
