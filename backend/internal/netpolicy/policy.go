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

// ClassifyUserAgent returns a coarse device category and browser family for analytics
// and security policy classification.
// Supported devices: desktop, mobile, tablet, console, tv, car browser,
// smart display, camera, portable media player, unknown.
func ClassifyUserAgent(ua string) (device, browser string) {
	lower := strings.ToLower(strings.TrimSpace(ua))
	switch {
	case lower == "":
		device = "unknown"
	case strings.Contains(lower, "tesla/") || strings.Contains(lower, "qtcarbrowser") || strings.Contains(lower, "carbrowser") || strings.Contains(lower, "android auto") || strings.Contains(lower, "applecarplay") || strings.Contains(lower, "qnx car"):
		device = "car browser"
	case strings.Contains(lower, "echo show") || strings.Contains(lower, "nest hub") || strings.Contains(lower, "smartdisplay") || strings.Contains(lower, "smart display") || strings.Contains(lower, "lenovo smart display") || strings.Contains(lower, "facebookexternalhit") == false && strings.Contains(lower, "portal/"):
		device = "smart display"
	case strings.Contains(lower, "gopro") || strings.Contains(lower, "nikon") || strings.Contains(lower, "canon") || strings.Contains(lower, "sony dsc") || strings.Contains(lower, "hikvision") || strings.Contains(lower, "dahua") || strings.Contains(lower, "camera/"):
		device = "camera"
	case strings.Contains(lower, "ipod") || strings.Contains(lower, "zune") || strings.Contains(lower, "walkman") || strings.Contains(lower, "cowon") || strings.Contains(lower, "archos") || strings.Contains(lower, "sansa") || strings.Contains(lower, "portable media player"):
		device = "portable media player"
	case strings.Contains(lower, "playstation") || strings.Contains(lower, "ps5") || strings.Contains(lower, "ps4") || strings.Contains(lower, "ps3") || strings.Contains(lower, "ps vita") || strings.Contains(lower, "xbox") || strings.Contains(lower, "nintendo") || strings.Contains(lower, "steam deck"):
		device = "console"
	case strings.Contains(lower, "smarttv") || strings.Contains(lower, "smart-tv") || strings.Contains(lower, "googletv") || strings.Contains(lower, "appletv") || strings.Contains(lower, "apple tv") || strings.Contains(lower, "firetv") || strings.Contains(lower, "fire tv") || strings.Contains(lower, "roku") || strings.Contains(lower, "hbbtv") || strings.Contains(lower, "netcast") || strings.Contains(lower, "vidaa") || strings.Contains(lower, "bravia") || strings.Contains(lower, "crkey") || strings.Contains(lower, "web0s") || strings.Contains(lower, "android tv") || (strings.Contains(lower, "tizen") && !strings.Contains(lower, "mobile")) || (strings.Contains(lower, "aft") && strings.Contains(lower, "build")):
		device = "tv"
	case strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") || strings.Contains(lower, "kindle") || strings.Contains(lower, "silk/") || strings.Contains(lower, "playbook") || strings.Contains(lower, "sm-t") || (strings.Contains(lower, "android") && !strings.Contains(lower, "mobile")):
		device = "tablet"
	case strings.Contains(lower, "mobile") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android") || strings.Contains(lower, "windows phone") || strings.Contains(lower, "iemobile") || strings.Contains(lower, "blackberry") || strings.Contains(lower, "opera mini") || strings.Contains(lower, "kaios"):
		device = "mobile"
	case strings.Contains(lower, "windows nt") || strings.Contains(lower, "macintosh") || strings.Contains(lower, "mac os x") || strings.Contains(lower, "x11") || strings.Contains(lower, "linux x86_64") || strings.Contains(lower, "linux i686") || strings.Contains(lower, "cros") || strings.Contains(lower, "freebsd"):
		device = "desktop"
	default:
		device = "unknown"
	}
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edga/") || strings.Contains(lower, "edgios/"):
		browser = "edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "opera"
	case strings.Contains(lower, "samsungbrowser/"):
		browser = "samsung"
	case strings.Contains(lower, "chrome/") || strings.Contains(lower, "crios/"):
		browser = "chrome"
	case strings.Contains(lower, "firefox/") || strings.Contains(lower, "fxios/"):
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
