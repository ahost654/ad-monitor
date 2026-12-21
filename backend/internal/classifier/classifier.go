package classifier

import (
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strings"

	"adtrafficmonitor/internal/netpolicy"
)

// Supported device types for traffic classification.
var ValidDevices = []string{
	"desktop",
	"mobile",
	"tablet",
	"console",
	"tv",
	"car browser",
	"smart display",
	"camera",
	"portable media player",
	"unknown",
}

// SuspiciousUARule defines an administrator-configurable rule for flagging suspicious user agents.
type SuspiciousUARule struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Pattern       string         `json:"pattern"`
	MatchType     string         `json:"match_type"` // contains, prefix, suffix, exact, regex
	CaseSensitive bool           `json:"case_sensitive"`
	Enabled       bool           `json:"enabled"`
	Description   string         `json:"description"`
	CompiledRegex *regexp.Regexp `json:"-"`
}

// Result contains the complete traffic classification metadata for a request.
// IPv6 by itself is never treated as malicious or suspicious.
type Result struct {
	Device              string   `json:"device"`
	Browser             string   `json:"browser"`
	Country             string   `json:"country"`
	IPVersion           string   `json:"ip_version"` // ipv4, ipv6, unknown
	IPScope             string   `json:"ip_scope"`   // public, private, loopback, link_local, unknown
	IsBot               bool     `json:"is_bot"`
	BotName             string   `json:"bot_name,omitempty"`
	BotCategory         string   `json:"bot_category,omitempty"`
	CrawlerProvider     string   `json:"crawler_provider,omitempty"`
	CrawlerVerified     bool     `json:"crawler_verified"`
	IsProxy             bool     `json:"is_proxy"`
	ProxyReason         string   `json:"proxy_reason,omitempty"`
	IsEmptyUA           bool     `json:"is_empty_ua"`
	IsSuspiciousUA      bool     `json:"is_suspicious_ua"`
	MatchedSuspiciousUA []string `json:"matched_suspicious_ua,omitempty"`
	RequestPath         string   `json:"request_path"`
	NormalizedIP        string   `json:"-"`
}

// ClassifyIP inspects an IP string (unmapping IPv4-mapped IPv6) and classifies version & scope.
// IPv6 addresses receive ip_version="ipv6" and are never marked malicious by protocol alone.
func ClassifyIP(raw string) (addr netip.Addr, version, scope string) {
	parsed, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return netip.Addr{}, "unknown", "unknown"
	}
	parsed = parsed.Unmap()
	version = "ipv4"
	if parsed.Is6() {
		version = "ipv6"
	}
	switch {
	case parsed.IsLoopback():
		scope = "loopback"
	case parsed.IsPrivate():
		scope = "private"
	case parsed.IsLinkLocalUnicast() || parsed.IsLinkLocalMulticast():
		scope = "link_local"
	case parsed.IsMulticast() || parsed.IsUnspecified():
		scope = "reserved"
	default:
		scope = "public"
	}
	return parsed, version, scope
}

// CanonicalRequestPath extracts and normalizes a request path so direct subdirectory requests
// and path traversal attempts (e.g. /protected/../protected/secret.php or /%2e%2e/) cannot bypass rules.
func CanonicalRequestPath(rawPageURL, explicitPath string) string {
	candidate := strings.TrimSpace(explicitPath)
	if candidate == "" && rawPageURL != "" {
		if parsed, err := url.Parse(strings.TrimSpace(rawPageURL)); err == nil {
			candidate = parsed.EscapedPath()
			if candidate == "" {
				candidate = parsed.Path
			}
		}
	}
	if candidate == "" {
		return "/"
	}
	// Strip query/fragment if passed directly in explicitPath.
	if idx := strings.IndexAny(candidate, "?#"); idx >= 0 {
		candidate = candidate[:idx]
	}
	if decoded, err := url.PathUnescape(candidate); err == nil && decoded != "" {
		candidate = decoded
	}
	candidate = strings.ReplaceAll(candidate, "\\", "/")
	if !strings.HasPrefix(candidate, "/") {
		candidate = "/" + candidate
	}
	cleaned := path.Clean(candidate)
	if cleaned == "." || cleaned == "" {
		return "/"
	}
	return cleaned
}

var knownBots = []struct {
	needle   string
	name     string
	category string
}{
	{"googlebot", "Googlebot", "crawler"},
	{"adsbot-google", "AdsBot-Google", "crawler"},
	{"mediapartners-google", "Mediapartners-Google", "crawler"},
	{"apis-google", "APIs-Google", "crawler"},
	{"feedfetcher-google", "FeedFetcher-Google", "crawler"},
	{"google-read-aloud", "Google-Read-Aloud", "crawler"},
	{"duplexweb-google", "DuplexWeb-Google", "crawler"},
	{"google-inspectiontool", "Google-InspectionTool", "crawler"},
	{"storebot-google", "Storebot-Google", "crawler"},
	{"googleother", "GoogleOther", "crawler"},
	{"google-safety", "Google-Safety", "crawler"},
	{"bingbot", "Bingbot", "crawler"},
	{"bingpreview", "BingPreview", "crawler"},
	{"duckduckbot", "DuckDuckBot", "crawler"},
	{"yandexbot", "YandexBot", "crawler"},
	{"baiduspider", "Baiduspider", "crawler"},
	{"applebot", "Applebot", "crawler"},
	{"facebookexternalhit", "FacebookExternalHit", "crawler"},
	{"facebot", "Facebot", "crawler"},
	{"meta-externalagent", "Meta-ExternalAgent", "crawler"},
	{"meta-externalfetcher", "Meta-ExternalFetcher", "crawler"},
	{"facebookcatalog", "FacebookCatalog", "crawler"},
	{"twitterbot", "Twitterbot", "crawler"},
	{"linkedinbot", "LinkedInBot", "crawler"},
	{"slackbot", "Slackbot", "crawler"},
	{"discordbot", "Discordbot", "crawler"},
	{"telegrambot", "TelegramBot", "crawler"},
	{"whatsapp", "WhatsApp", "crawler"},
	{"semrushbot", "SemrushBot", "crawler"},
	{"ahrefsbot", "AhrefsBot", "crawler"},
	{"mj12bot", "MJ12bot", "crawler"},
	{"dotbot", "DotBot", "crawler"},
	{"petalbot", "PetalBot", "crawler"},
	{"bytespider", "Bytespider", "crawler"},
	{"gptbot", "GPTBot", "crawler"},
	{"claudebot", "ClaudeBot", "crawler"},
	{"ccbot", "CCBot", "crawler"},
	{"perplexitybot", "PerplexityBot", "crawler"},
	{"headlesschrome", "HeadlessChrome", "automation"},
	{"playwright", "Playwright", "automation"},
	{"puppeteer", "Puppeteer", "automation"},
	{"selenium", "Selenium", "automation"},
	{"webdriver", "WebDriver", "automation"},
	{"phantomjs", "PhantomJS", "automation"},
	{"curl/", "curl", "library"},
	{"wget/", "wget", "library"},
	{"python-requests", "python-requests", "library"},
	{"python-urllib", "python-urllib", "library"},
	{"aiohttp", "aiohttp", "library"},
	{"httpx", "httpx", "library"},
	{"go-http-client", "Go-http-client", "library"},
	{"libwww-perl", "libwww-perl", "library"},
	{"okhttp/", "OkHttp", "library"},
	{"axios/", "Axios", "library"},
	{"node-fetch", "node-fetch", "library"},
	{"guzzlehttp", "GuzzleHttp", "library"},
	{"sqlmap", "sqlmap", "scanner"},
	{"nikto", "nikto", "scanner"},
	{"masscan", "masscan", "scanner"},
	{"nessus", "nessus", "scanner"},
	{"acunetix", "acunetix", "scanner"},
	{"zgrab", "zgrab", "scanner"},
	{"nmap", "nmap", "scanner"},
}

// DetectBot identifies generic crawlers, headless browsers, HTTP client libraries, and scanners.
func DetectBot(ua string) (isBot bool, name, category string) {
	trimmed := strings.TrimSpace(ua)
	if trimmed == "" {
		return false, "", ""
	}
	lower := strings.ToLower(trimmed)
	for _, entry := range knownBots {
		if strings.Contains(lower, entry.needle) {
			return true, entry.name, entry.category
		}
	}
	for _, token := range []string{"bot", "spider", "crawler", "scraper", "slurp", "archiver"} {
		if containsWordToken(lower, token) {
			return true, token, "crawler"
		}
	}
	return false, "", ""
}

func containsWordToken(s, token string) bool {
	idx := 0
	for {
		pos := strings.Index(s[idx:], token)
		if pos < 0 {
			return false
		}
		start := idx + pos
		end := start + len(token)
		// Allow suffixes like examplebot or prefix/word boundaries.
		if end == len(s) || !isAlphaNum(s[end]) {
			if start == 0 || !isAlphaNum(s[start-1]) || strings.HasSuffix(token, "bot") {
				return true
			}
		}
		idx = start + 1
	}
}

func isAlphaNum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

// CompileSuspiciousUARule compiles regex rules ahead of evaluation.
func CompileSuspiciousUARule(rule *SuspiciousUARule) error {
	if rule.MatchType != "regex" {
		return nil
	}
	pattern := rule.Pattern
	if !rule.CaseSensitive && !strings.HasPrefix(pattern, "(?i)") {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	rule.CompiledRegex = re
	return nil
}

// EvaluateSuspiciousUARules checks configurable suspicious user-agent rules against ua.
func EvaluateSuspiciousUARules(ua string, rules []SuspiciousUARule) []string {
	if strings.TrimSpace(ua) == "" || len(rules) == 0 {
		return nil
	}
	var matched []string
	for _, rule := range rules {
		if !rule.Enabled || rule.Pattern == "" {
			continue
		}
		if matchUARule(ua, rule) {
			label := rule.Name
			if label == "" {
				label = rule.Pattern
			}
			matched = append(matched, label)
		}
	}
	return matched
}

func matchUARule(ua string, rule SuspiciousUARule) bool {
	haystack := ua
	needle := rule.Pattern
	if !rule.CaseSensitive && rule.MatchType != "regex" {
		haystack = strings.ToLower(ua)
		needle = strings.ToLower(rule.Pattern)
	}
	switch rule.MatchType {
	case "contains":
		return strings.Contains(haystack, needle)
	case "prefix":
		return strings.HasPrefix(haystack, needle)
	case "suffix":
		return strings.HasSuffix(haystack, needle)
	case "exact":
		return haystack == needle
	case "regex":
		if rule.CompiledRegex != nil {
			return rule.CompiledRegex.MatchString(ua)
		}
		pattern := rule.Pattern
		if !rule.CaseSensitive && !strings.HasPrefix(pattern, "(?i)") {
			pattern = "(?i)" + pattern
		}
		re, err := regexp.Compile(pattern)
		return err == nil && re.MatchString(ua)
	default:
		return false
	}
}

// DetectProxy checks both proxy/anonymizer CIDR ranges and explicit HTTP proxy forwarding headers.
func DetectProxy(addr netip.Addr, proxyRanges []netip.Prefix, headers map[string]string) (bool, string) {
	if addr.IsValid() && netpolicy.Match(proxyRanges, addr) {
		return true, "proxy_cidr"
	}
	if len(headers) == 0 {
		return false, ""
	}
	norm := make(map[string]string, len(headers))
	for k, v := range headers {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			norm[strings.ToLower(strings.TrimSpace(k))] = trimmed
		}
	}
	for _, h := range []string{"via", "proxy-connection", "x-proxy-id", "proxy-authorization", "x-bluecoat-via"} {
		if norm[h] != "" {
			return true, "proxy_header:" + h
		}
	}
	if fwd := norm["forwarded"]; fwd != "" {
		if strings.Contains(fwd, ",") || strings.Contains(strings.ToLower(fwd), "by=") {
			return true, "proxy_header:forwarded"
		}
	}
	if xff := norm["x-forwarded-for"]; xff != "" {
		// Multiple hops across distinct IPs indicates intermediate forwarding proxies.
		parts := strings.Split(xff, ",")
		if len(parts) >= 3 {
			return true, "proxy_header:multi_hop_xff"
		}
	}
	return false, ""
}

// Classify combines GeoIP country lookup, IPv4/IPv6 classification, 10-type device classification,
// browser detection, generic bot detection, proxy detection, empty UA and suspicious UA rules.
func Classify(
	rawIP string,
	ua string,
	fallbackCountry string,
	geoCountryLookup func(netip.Addr) string,
	proxyRanges []netip.Prefix,
	uaRules []SuspiciousUARule,
	headers map[string]string,
	pageURL string,
	explicitPath string,
) Result {
	trimmedUA := strings.TrimSpace(ua)
	device, browser := netpolicy.ClassifyUserAgent(trimmedUA)
	addr, ipVer, ipScope := ClassifyIP(rawIP)
	isBot, botName, botCat := DetectBot(trimmedUA)
	matchedUA := EvaluateSuspiciousUARules(trimmedUA, uaRules)
	isProxy, proxyReason := DetectProxy(addr, proxyRanges, headers)

	country := ""
	if addr.IsValid() && geoCountryLookup != nil {
		country = strings.ToUpper(strings.TrimSpace(geoCountryLookup(addr)))
	}
	if len(country) != 2 {
		fb := strings.ToUpper(strings.TrimSpace(fallbackCountry))
		if len(fb) == 2 {
			country = fb
		} else {
			country = ""
		}
	}

	normIP := ""
	if addr.IsValid() {
		normIP = addr.String()
	}

	return Result{
		Device:              device,
		Browser:             browser,
		Country:             country,
		IPVersion:           ipVer,
		IPScope:             ipScope,
		IsBot:               isBot,
		BotName:             botName,
		BotCategory:         botCat,
		IsProxy:             isProxy,
		ProxyReason:         proxyReason,
		IsEmptyUA:           trimmedUA == "",
		IsSuspiciousUA:      len(matchedUA) > 0,
		MatchedSuspiciousUA: matchedUA,
		RequestPath:         CanonicalRequestPath(pageURL, explicitPath),
		NormalizedIP:        normIP,
	}
}
