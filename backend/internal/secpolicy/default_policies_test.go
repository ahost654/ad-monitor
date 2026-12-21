package secpolicy

import (
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"adtrafficmonitor/internal/classifier"
)

func TestDefaultSecurityPoliciesMigrationAndBehavior(t *testing.T) {
	migPath := filepath.Join("..", "..", "migrations", "00005_default_security_policies.sql")
	raw, err := os.ReadFile(migPath)
	if err != nil {
		t.Fatalf("read migration 00005: %v", err)
	}
	sqlText := string(raw)

	for _, required := range []string{
		"-- +goose Up",
		"-- +goose Down",
		"ON CONFLICT (id) DO NOTHING",
		"DELETE FROM security_rules",
	} {
		if !strings.Contains(sqlText, required) {
			t.Fatalf("migration missing %q", required)
		}
	}

	type expectedTemplate struct {
		id       string
		name     string
		logic    string
		priority int
		jsonCond string
	}
	templates := []expectedTemplate{
		{
			id:       "00000000-0000-4000-8000-000000000101",
			name:     "Unsupported Device",
			logic:    "AND",
			priority: 100,
			jsonCond: `{"operator":"AND","conditions":[{"field":"device","operator":"not_in","values":["mobile","tablet"]}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000102",
			name:     "India Service Availability",
			logic:    "AND",
			priority: 110,
			jsonCond: `{"operator":"AND","conditions":[{"field":"country","operator":"neq","value":"IN"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000103",
			name:     "Missing User-Agent",
			logic:    "AND",
			priority: 120,
			jsonCond: `{"operator":"AND","conditions":[{"field":"is_empty_ua","operator":"eq","value":"true"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000104",
			name:     "Suspicious User-Agent",
			logic:    "AND",
			priority: 130,
			jsonCond: `{"operator":"AND","conditions":[{"field":"is_suspicious_ua","operator":"eq","value":"true"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000105",
			name:     "Proxy Restriction",
			logic:    "AND",
			priority: 140,
			jsonCond: `{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000106",
			name:     "Suspicious Proxy Request",
			logic:    "AND",
			priority: 150,
			jsonCond: `{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"},{"field":"is_suspicious_ua","operator":"eq","value":"true"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000107",
			name:     "Unidentified Proxy Request",
			logic:    "AND",
			priority: 160,
			jsonCond: `{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"},{"field":"is_empty_ua","operator":"eq","value":"true"}]}`,
		},
		{
			id:       "00000000-0000-4000-8000-000000000108",
			name:     "Suspicious Client",
			logic:    "OR",
			priority: 170,
			jsonCond: `{"operator":"OR","conditions":[{"field":"is_suspicious_ua","operator":"eq","value":"true"},{"field":"is_empty_ua","operator":"eq","value":"true"}]}`,
		},
	}

	var rules []Rule
	for _, tpl := range templates {
		if strings.Count(sqlText, tpl.id) < 2 {
			t.Fatalf("expected fixed UUID %s in both Up and Down sections", tpl.id)
		}
		if !strings.Contains(sqlText, "'"+tpl.name+"'") {
			t.Fatalf("migration missing template name %q", tpl.name)
		}
		if !strings.Contains(sqlText, tpl.jsonCond) {
			t.Fatalf("migration missing exact JSON conditions for %q", tpl.name)
		}

		var grp ConditionGroup
		if err := json.Unmarshal([]byte(tpl.jsonCond), &grp); err != nil {
			t.Fatalf("unmarshal conditions for %q: %v", tpl.name, err)
		}
		// Never create duplicate bot rules in seeded templates.
		for _, c := range grp.Conditions {
			if c.Field == "is_bot" {
				t.Fatalf("seeded template %q must not duplicate global bot rule", tpl.name)
			}
		}

		r := Rule{
			ID:            tpl.id,
			Name:          tpl.name,
			Action:        "deny",
			LogicOperator: tpl.logic,
			Conditions:    grp,
			Priority:      tpl.priority,
			Enabled:       false,
		}
		if err := ValidateRule(&r); err != nil {
			t.Fatalf("ValidateRule(%q) failed: %v", tpl.name, err)
		}
		rules = append(rules, r)
	}

	// Ensure migration seeds every rule disabled (8 occurrences of ",\n        false," in Up).
	disabledPattern := regexp.MustCompile(`(?m)^\s+false,\s*$`)
	if matches := disabledPattern.FindAllString(sqlText, -1); len(matches) != len(templates) {
		t.Fatalf("expected %d disabled seeded templates, found %d", len(templates), len(matches))
	}

	// 1. When all templates are disabled (default), nothing is matched even for desktop/non-IN/proxy.
	ipv6NonINDesktop := classifier.Result{
		Device:         "desktop",
		Country:        "US",
		IPVersion:      "ipv6",
		IsProxy:        true,
		IsEmptyUA:      true,
		IsSuspiciousUA: true,
	}
	if got := Evaluate(rules, ipv6NonINDesktop, "", netip.MustParseAddr("2001:4860:4860::8888")); got.Matched {
		t.Fatalf("expected disabled templates not to match, got %+v", got)
	}

	// 2. Enable all templates and verify exact evaluation order, AND/OR semantics, and IPv6 neutrality.
	for i := range rules {
		rules[i].Enabled = true
	}

	// 2a. Mobile visitor from India over clean IPv6 must pass ALL 8 templates cleanly (IPv6 never denied by protocol).
	cleanMobileIN := classifier.Result{
		Device:    "mobile",
		Country:   "IN",
		IPVersion: "ipv6",
	}
	if got := Evaluate(rules, cleanMobileIN, "Mozilla/5.0 Mobile Chrome/124.0", netip.MustParseAddr("2401:4900::1")); got.Matched {
		t.Fatalf("expected clean India IPv6 mobile visitor allowed, got %+v", got)
	}

	// 2b. Tablet visitor in India over IPv6 also passes Unsupported Device (uses exact classifier values mobile, tablet).
	cleanTabletIN := classifier.Result{
		Device:    "tablet",
		Country:   "IN",
		IPVersion: "ipv6",
	}
	if got := Evaluate(rules, cleanTabletIN, "Mozilla/5.0 (iPad)", netip.MustParseAddr("2401:4900::2")); got.Matched {
		t.Fatalf("expected clean India IPv6 tablet visitor allowed, got %+v", got)
	}

	// 2c. Desktop in India blocked when Unsupported Device (priority 100) is enabled.
	if got := Evaluate(rules, classifier.Result{Device: "desktop", Country: "IN", IPVersion: "ipv6"}, "Chrome/124", netip.MustParseAddr("2401:4900::3")); !got.Matched || got.RuleName != "Unsupported Device" {
		t.Fatalf("expected Unsupported Device match, got %+v", got)
	}

	// 2d. Mobile outside India denied by India Service Availability (priority 110).
	if got := Evaluate(rules, classifier.Result{Device: "mobile", Country: "US", IPVersion: "ipv6"}, "Chrome/124", netip.MustParseAddr("2001:4860:4860::8888")); !got.Matched || got.RuleName != "India Service Availability" {
		t.Fatalf("expected India Service Availability match, got %+v", got)
	}

	// 2e. Suspicious Proxy Request (150, AND) requires BOTH is_proxy AND is_suspicious_ua.
	suspProxyRules := []Rule{rules[5]} // Suspicious Proxy Request
	if got := Evaluate(suspProxyRules, classifier.Result{IsProxy: true, IsSuspiciousUA: false}, "Chrome", netip.Addr{}); got.Matched {
		t.Fatalf("expected Suspicious Proxy Request AND rule not to match when only proxy=true, got %+v", got)
	}
	if got := Evaluate(suspProxyRules, classifier.Result{IsProxy: true, IsSuspiciousUA: true}, "BadUA", netip.Addr{}); !got.Matched || got.RuleName != "Suspicious Proxy Request" {
		t.Fatalf("expected Suspicious Proxy Request AND rule to match when both true, got %+v", got)
	}

	// 2f. Unidentified Proxy Request (160, AND) requires BOTH is_proxy AND is_empty_ua.
	unidProxyRules := []Rule{rules[6]}
	if got := Evaluate(unidProxyRules, classifier.Result{IsProxy: true, IsEmptyUA: false}, "Chrome", netip.Addr{}); got.Matched {
		t.Fatalf("expected Unidentified Proxy Request AND rule not to match without empty UA, got %+v", got)
	}
	if got := Evaluate(unidProxyRules, classifier.Result{IsProxy: true, IsEmptyUA: true}, "", netip.Addr{}); !got.Matched {
		t.Fatalf("expected Unidentified Proxy Request AND rule to match with proxy+empty UA, got %+v", got)
	}

	// 2g. Suspicious Client (170, OR) triggers on EITHER is_suspicious_ua OR is_empty_ua.
	suspClientRules := []Rule{rules[7]}
	if got := Evaluate(suspClientRules, classifier.Result{IsSuspiciousUA: true, IsEmptyUA: false}, "BadUA", netip.Addr{}); !got.Matched || got.RuleName != "Suspicious Client" {
		t.Fatalf("expected Suspicious Client OR rule to match suspicious UA alone, got %+v", got)
	}
	if got := Evaluate(suspClientRules, classifier.Result{IsSuspiciousUA: false, IsEmptyUA: true}, "", netip.Addr{}); !got.Matched || got.RuleName != "Suspicious Client" {
		t.Fatalf("expected Suspicious Client OR rule to match empty UA alone, got %+v", got)
	}
}
