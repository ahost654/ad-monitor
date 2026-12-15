package netpolicy

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"unicode"
)

// ParseListEntry accepts an IP or CIDR and returns a canonical prefix.
func ParseListEntry(raw string) (netip.Prefix, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return netip.Prefix{}, fmt.Errorf("empty address")
	}
	if strings.Contains(raw, "/") {
		prefix, err := netip.ParsePrefix(raw)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid CIDR")
		}
		return prefix.Masked(), nil
	}
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("invalid IP address")
	}
	return netip.PrefixFrom(addr, addr.BitLen()).Masked(), nil
}

// Match reports whether any prefix contains the address.
func Match(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// ValidatePublicURL checks a customer website or destination URL.
// The API does not request the URL. The checks still reject local and
// non-HTTP targets so stored links cannot point at the server itself.
func ValidatePublicURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return "", fmt.Errorf("enter a valid http or https URL")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("enter a valid http or https URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("only http and https URLs are allowed")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("URLs must not include credentials")
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return "", fmt.Errorf("enter a public website URL")
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if !isPublic(addr) {
			return "", fmt.Errorf("enter a public website URL")
		}
	}
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	return parsed.String(), nil
}

func isPublic(addr netip.Addr) bool {
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return false
	}
	if addr.Is4() {
		ip := addr.As4()
		if ip[0] == 169 && ip[1] == 254 {
			return false
		}
	}
	return true
}

// ClassifyUserAgent returns a coarse device and browser family for analytics.
// The result is never used to choose a destination.
func ClassifyUserAgent(ua string) (device, browser string) {
	lower := strings.ToLower(ua)
	switch {
	case lower == "":
		device = "unknown"
	case strings.Contains(lower, "bot") || strings.Contains(lower, "spider") || strings.Contains(lower, "crawler"):
		device = "bot"
	case strings.Contains(lower, "tablet") || strings.Contains(lower, "ipad"):
		device = "tablet"
	case strings.Contains(lower, "mobile") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android"):
		device = "mobile"
	default:
		device = "desktop"
	}
	switch {
	case strings.Contains(lower, "edg/"):
		browser = "edge"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "edg/"):
		browser = "chrome"
	case strings.Contains(lower, "firefox/"):
		browser = "firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome/"):
		browser = "safari"
	default:
		browser = "other"
	}
	return device, browser
}

// ValidatePassword requires a length and a mix of letters and digits.
func ValidatePassword(password string) error {
	if len(password) < 12 || len(password) > 128 {
		return fmt.Errorf("use a password between 12 and 128 characters")
	}
	var letter, digit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			letter = true
		}
		if unicode.IsDigit(r) {
			digit = true
		}
	}
	if !letter || !digit {
		return fmt.Errorf("use at least one letter and one number")
	}
	return nil
}

// ValidateEmail performs a small syntactic check.
func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 254 || strings.ContainsAny(email, " \t") {
		return fmt.Errorf("enter a valid email address")
	}
	local, host, ok := strings.Cut(email, "@")
	if !ok || local == "" || !strings.Contains(host, ".") {
		return fmt.Errorf("enter a valid email address")
	}
	return nil
}

// NormalizeEmail stores the comparison form.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ClientIP returns the remote address, or the first forwarded address when a
// trusted reverse proxy is configured.
func ClientIP(remoteAddr, forwarded string, trusted bool) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	if !trusted || forwarded == "" {
		return host
	}
	first := strings.TrimSpace(strings.Split(forwarded, ",")[0])
	if addr, err := netip.ParseAddr(first); err == nil {
		return addr.String()
	}
	return host
}
