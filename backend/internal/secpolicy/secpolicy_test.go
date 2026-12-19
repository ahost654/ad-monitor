package secpolicy

import (
	"net/netip"
	"testing"

	"adtrafficmonitor/internal/classifier"
)

func TestValidateAndEvaluateANDORPolicies(t *testing.T) {
	rules := []Rule{
		{
			ID:            "allow-admin-cidr",
			Name:          "Allow Office Network",
			Action:        "allow",
			LogicOperator: "AND",
			Priority:      10,
			Enabled:       true,
			Conditions: ConditionGroup{
				Operator: "AND",
				Conditions: []Condition{
					{Field: "ip_cidr", Operator: "cidr_match", Value: "203.0.113.0/24"},
				},
			},
		},
		{
			ID:            "deny-bot-or-proxy-subdir",
			Name:          "Block Bot or Proxy in Protected Subdir",
			Action:        "deny",
			LogicOperator: "AND",
			Priority:      20,
			Enabled:       true,
			DenialReason:  "Automated bot or proxy access is denied for /protected",
			Conditions: ConditionGroup{
				Operator: "AND",
				Conditions: []Condition{
					{Field: "request_path", Operator: "prefix", Value: "/protected"},
				},
				Groups: []ConditionGroup{
					{
						Operator: "OR",
						Conditions: []Condition{
							{Field: "is_bot", Operator: "eq", Value: "true"},
							{Field: "is_proxy", Operator: "eq", Value: "true"},
							{Field: "is_empty_ua", Operator: "eq", Value: "true"},
						},
					},
				},
			},
		},
	}

	for i := range rules {
		if err := ValidateRule(&rules[i]); err != nil {
			t.Fatalf("ValidateRule(%d): %v", i, err)
		}
	}

	// 1. Bot requesting /protected/file.php from public IP -> denied with reason & rule ID.
	botRes := classifier.Result{
		Device:      "unknown",
		Browser:     "other",
		Country:     "DE",
		IPVersion:   "ipv6",
		IsBot:       true,
		RequestPath: "/protected/file.php",
	}
	eval := Evaluate(rules, botRes, "curl/8.5.0", netip.MustParseAddr("2a00:1450::1"))
	if !eval.Matched || eval.Action != "deny" || eval.RuleID != "deny-bot-or-proxy-subdir" {
		t.Fatalf("expected deny on protected subdir bot, got %+v", eval)
	}

	// 2. Clean IPv6 human requesting /protected/file.php -> allowed (IPv6 alone never blocked).
	ipv6Human := classifier.Result{
		Device:      "desktop",
		Browser:     "chrome",
		Country:     "DE",
		IPVersion:   "ipv6",
		IsBot:       false,
		IsProxy:     false,
		IsEmptyUA:   false,
		RequestPath: "/protected/file.php",
	}
	eval = Evaluate(rules, ipv6Human, "Mozilla/5.0 Chrome/120.0", netip.MustParseAddr("2001:4860:4860::8888"))
	if eval.Matched {
		t.Fatalf("expected no block for normal IPv6 visitor, got %+v", eval)
	}

	// 3. Priority allow rule overrides later deny rule.
	eval = Evaluate(rules, botRes, "curl/8.5.0", netip.MustParseAddr("203.0.113.55"))
	if !eval.Matched || eval.Action != "allow" || eval.RuleID != "allow-admin-cidr" {
		t.Fatalf("expected allow rule override, got %+v", eval)
	}

	// 4. Country + device OR rule.
	geoRule := Rule{
		ID:            "geo-dev",
		Name:          "Block Console or Specific Country",
		Action:        "deny",
		LogicOperator: "OR",
		Enabled:       true,
		Conditions: ConditionGroup{
			Operator: "OR",
			Conditions: []Condition{
				{Field: "device", Operator: "in", Values: []string{"console", "camera"}},
				{Field: "country", Operator: "eq", Value: "XX"},
			},
		},
	}
	if err := ValidateRule(&geoRule); err != nil {
		t.Fatal(err)
	}
	if got := Evaluate([]Rule{geoRule}, classifier.Result{Device: "console", Country: "US"}, "", netip.Addr{}); !got.Matched || got.Action != "deny" {
		t.Fatalf("expected console match, got %+v", got)
	}
}

func TestValidateRuleRejectsInvalidDefinitions(t *testing.T) {
	bad := Rule{
		Name:          "Invalid Regex",
		Action:        "deny",
		LogicOperator: "AND",
		Conditions: ConditionGroup{
			Operator:   "AND",
			Conditions: []Condition{{Field: "user_agent", Operator: "regex", Value: "[unclosed"}},
		},
	}
	if err := ValidateRule(&bad); err == nil {
		t.Fatal("expected invalid regex to be rejected")
	}

	badCIDR := Rule{
		Name:          "Invalid CIDR",
		Action:        "deny",
		LogicOperator: "AND",
		Conditions: ConditionGroup{
			Operator:   "AND",
			Conditions: []Condition{{Field: "ip_cidr", Operator: "cidr_match", Value: "999.999.999.999"}},
		},
	}
	if err := ValidateRule(&badCIDR); err == nil {
		t.Fatal("expected invalid CIDR to be rejected")
	}
}
