package secpolicy

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"adtrafficmonitor/internal/classifier"
	"adtrafficmonitor/internal/netpolicy"
)

const maxGroupDepth = 5

// Condition represents one leaf predicate in a security policy tree.
type Condition struct {
	Field    string   `json:"field"`
	Operator string   `json:"operator"`
	Value    string   `json:"value,omitempty"`
	Values   []string `json:"values,omitempty"`
}

// ConditionGroup combines conditions and optional nested child groups using AND or OR.
type ConditionGroup struct {
	Operator   string           `json:"operator"` // "AND" or "OR"
	Conditions []Condition      `json:"conditions,omitempty"`
	Groups     []ConditionGroup `json:"groups,omitempty"`
}

// Rule is a configurable security policy rule evaluated against classified visitor traffic.
type Rule struct {
	ID            string         `json:"id"`
	CampaignID    *string        `json:"campaign_id,omitempty"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Action        string         `json:"action"` // "allow" or "deny"
	LogicOperator string         `json:"logic_operator"` // "AND" or "OR"
	Conditions    ConditionGroup `json:"conditions"`
	Priority      int            `json:"priority"`
	Enabled       bool           `json:"enabled"`
	DenialReason  string         `json:"denial_reason"`
}

// EvalResult records the outcome of policy evaluation along with the matched rule and reason.
type EvalResult struct {
	Matched      bool
	Action       string
	RuleID       string
	RuleName     string
	DenialReason string
}

var validFields = map[string]bool{
	"device":           true,
	"browser":          true,
	"country":          true,
	"ip_version":       true,
	"ip_cidr":          true,
	"is_bot":           true,
	"is_proxy":         true,
	"is_empty_ua":      true,
	"is_suspicious_ua": true,
	"crawler_verified": true,
	"crawler_provider": true,
	"user_agent":       true,
	"request_path":     true,
}

var validOperators = map[string]bool{
	"eq":             true,
	"neq":            true,
	"in":             true,
	"not_in":         true,
	"contains":       true,
	"not_contains":   true,
	"prefix":         true,
	"regex":          true,
	"cidr_match":     true,
	"not_cidr_match": true,
}

// ValidateRule checks action, logic operator, fields, operators, CIDR syntax, regex validity, and depth.
func ValidateRule(rule *Rule) error {
	rule.Name = strings.TrimSpace(rule.Name)
	if rule.Name == "" || len(rule.Name) > 120 {
		return fmt.Errorf("rule name must be between 1 and 120 characters")
	}
	if rule.Action != "allow" && rule.Action != "deny" {
		return fmt.Errorf("rule action must be allow or deny")
	}
	if rule.LogicOperator == "" {
		if rule.Conditions.Operator != "" {
			rule.LogicOperator = strings.ToUpper(rule.Conditions.Operator)
		} else {
			rule.LogicOperator = "AND"
		}
	}
	rule.LogicOperator = strings.ToUpper(rule.LogicOperator)
	if rule.LogicOperator != "AND" && rule.LogicOperator != "OR" {
		return fmt.Errorf("logic_operator must be AND or OR")
	}
	if rule.Conditions.Operator == "" {
		rule.Conditions.Operator = rule.LogicOperator
	}
	return validateGroup(&rule.Conditions, 1)
}

func validateGroup(g *ConditionGroup, depth int) error {
	if depth > maxGroupDepth {
		return fmt.Errorf("condition nesting exceeds maximum depth of %d", maxGroupDepth)
	}
	g.Operator = strings.ToUpper(strings.TrimSpace(g.Operator))
	if g.Operator == "" {
		g.Operator = "AND"
	}
	if g.Operator != "AND" && g.Operator != "OR" {
		return fmt.Errorf("group operator must be AND or OR")
	}
	if len(g.Conditions) == 0 && len(g.Groups) == 0 {
		return fmt.Errorf("security policy must define at least one condition")
	}
	for i := range g.Conditions {
		if err := validateCondition(&g.Conditions[i]); err != nil {
			return err
		}
	}
	for i := range g.Groups {
		if err := validateGroup(&g.Groups[i], depth+1); err != nil {
			return err
		}
	}
	return nil
}

func validateCondition(c *Condition) error {
	c.Field = strings.ToLower(strings.TrimSpace(c.Field))
	c.Operator = strings.ToLower(strings.TrimSpace(c.Operator))
	if !validFields[c.Field] {
		return fmt.Errorf("unsupported policy field: %s", c.Field)
	}
	if !validOperators[c.Operator] {
		return fmt.Errorf("unsupported policy operator: %s", c.Operator)
	}
	if c.Operator == "in" || c.Operator == "not_in" {
		if len(c.Values) == 0 && strings.TrimSpace(c.Value) != "" {
			for _, part := range strings.Split(c.Value, ",") {
				if v := strings.TrimSpace(part); v != "" {
					c.Values = append(c.Values, v)
				}
			}
		}
		if len(c.Values) == 0 {
			return fmt.Errorf("operator %s requires non-empty values", c.Operator)
		}
	} else if c.Field == "ip_cidr" || c.Operator == "cidr_match" || c.Operator == "not_cidr_match" {
		targets := append([]string(nil), c.Values...)
		if strings.TrimSpace(c.Value) != "" {
			targets = append(targets, strings.Split(c.Value, ",")...)
		}
		validCount := 0
		for _, entry := range targets {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			if _, err := netpolicy.ParseListEntry(entry); err != nil {
				return fmt.Errorf("invalid IP/CIDR in condition: %s", entry)
			}
			validCount++
		}
		if validCount == 0 {
			return fmt.Errorf("ip_cidr condition requires at least one valid IP or CIDR")
		}
	} else if c.Operator == "regex" {
		if strings.TrimSpace(c.Value) == "" {
			return fmt.Errorf("regex pattern cannot be empty")
		}
		if _, err := regexp.Compile(c.Value); err != nil {
			return fmt.Errorf("invalid regex pattern: %w", err)
		}
	}
	if c.Field == "is_bot" || c.Field == "is_proxy" || c.Field == "is_empty_ua" || c.Field == "is_suspicious_ua" || c.Field == "crawler_verified" {
		val := strings.ToLower(strings.TrimSpace(c.Value))
		if val != "true" && val != "false" {
			return fmt.Errorf("boolean field %s requires value true or false", c.Field)
		}
	}
	return nil
}

// Evaluate inspects enabled rules in deterministic slice order and returns the first matched rule.
func Evaluate(rules []Rule, res classifier.Result, rawUA string, addr netip.Addr) EvalResult {
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		if evalGroup(rule.Conditions, res, rawUA, addr) {
			reason := strings.TrimSpace(rule.DenialReason)
			if reason == "" {
				if rule.Action == "deny" {
					reason = "Blocked by security policy: " + rule.Name
				} else {
					reason = "Allowed by security policy: " + rule.Name
				}
			}
			return EvalResult{
				Matched:      true,
				Action:       rule.Action,
				RuleID:       rule.ID,
				RuleName:     rule.Name,
				DenialReason: reason,
			}
		}
	}
	return EvalResult{}
}

func evalGroup(g ConditionGroup, res classifier.Result, rawUA string, addr netip.Addr) bool {
	op := strings.ToUpper(strings.TrimSpace(g.Operator))
	if op == "" {
		op = "AND"
	}
	total := len(g.Conditions) + len(g.Groups)
	if total == 0 {
		return false
	}
	if op == "OR" {
		for _, c := range g.Conditions {
			if evalCondition(c, res, rawUA, addr) {
				return true
			}
		}
		for _, child := range g.Groups {
			if evalGroup(child, res, rawUA, addr) {
				return true
			}
		}
		return false
	}
	// AND
	for _, c := range g.Conditions {
		if !evalCondition(c, res, rawUA, addr) {
			return false
		}
	}
	for _, child := range g.Groups {
		if !evalGroup(child, res, rawUA, addr) {
			return false
		}
	}
	return true
}

func evalCondition(c Condition, res classifier.Result, rawUA string, addr netip.Addr) bool {
	field := strings.ToLower(strings.TrimSpace(c.Field))
	op := strings.ToLower(strings.TrimSpace(c.Operator))

	if field == "ip_cidr" {
		matched := matchCIDRList(c, addr)
		if op == "not_cidr_match" || op == "neq" {
			return !matched
		}
		return matched
	}

	var actual string
	caseSensitive := false
	switch field {
	case "device":
		actual = strings.ToLower(res.Device)
	case "browser":
		actual = strings.ToLower(res.Browser)
	case "country":
		actual = strings.ToUpper(res.Country)
	case "ip_version":
		actual = strings.ToLower(res.IPVersion)
	case "is_bot":
		actual = strconv.FormatBool(res.IsBot)
	case "is_proxy":
		actual = strconv.FormatBool(res.IsProxy)
	case "is_empty_ua":
		actual = strconv.FormatBool(res.IsEmptyUA)
	case "is_suspicious_ua":
		actual = strconv.FormatBool(res.IsSuspiciousUA)
	case "crawler_verified":
		actual = strconv.FormatBool(res.CrawlerVerified)
	case "crawler_provider":
		actual = strings.ToLower(res.CrawlerProvider)
	case "user_agent":
		actual = rawUA
	case "request_path":
		actual = res.RequestPath
		caseSensitive = true
	default:
		return false
	}

	switch op {
	case "eq":
		if field == "country" {
			return actual == strings.ToUpper(strings.TrimSpace(c.Value))
		}
		if caseSensitive {
			return actual == strings.TrimSpace(c.Value)
		}
		return strings.EqualFold(actual, strings.TrimSpace(c.Value))
	case "neq":
		if field == "country" {
			return actual != strings.ToUpper(strings.TrimSpace(c.Value))
		}
		if caseSensitive {
			return actual != strings.TrimSpace(c.Value)
		}
		return !strings.EqualFold(actual, strings.TrimSpace(c.Value))
	case "in":
		return valueInList(actual, c.Values, c.Value, caseSensitive)
	case "not_in":
		return !valueInList(actual, c.Values, c.Value, caseSensitive)
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(strings.TrimSpace(c.Value)))
	case "not_contains":
		return !strings.Contains(strings.ToLower(actual), strings.ToLower(strings.TrimSpace(c.Value)))
	case "prefix":
		if caseSensitive {
			return strings.HasPrefix(actual, strings.TrimSpace(c.Value))
		}
		return strings.HasPrefix(strings.ToLower(actual), strings.ToLower(strings.TrimSpace(c.Value)))
	case "regex":
		re, err := regexp.Compile(c.Value)
		return err == nil && re.MatchString(actual)
	default:
		return false
	}
}

func valueInList(actual string, values []string, fallbackCSV string, caseSensitive bool) bool {
	candidates := values
	if len(candidates) == 0 && fallbackCSV != "" {
		candidates = strings.Split(fallbackCSV, ",")
	}
	for _, candidate := range candidates {
		item := strings.TrimSpace(candidate)
		if item == "" {
			continue
		}
		if caseSensitive {
			if actual == item {
				return true
			}
		} else if strings.EqualFold(actual, item) {
			return true
		}
	}
	return false
}

func matchCIDRList(c Condition, addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap()
	candidates := append([]string(nil), c.Values...)
	if strings.TrimSpace(c.Value) != "" {
		candidates = append(candidates, strings.Split(c.Value, ",")...)
	}
	var prefixes []netip.Prefix
	for _, item := range candidates {
		if p, err := netpolicy.ParseListEntry(item); err == nil {
			prefixes = append(prefixes, p)
		}
	}
	return netpolicy.Match(prefixes, addr)
}
