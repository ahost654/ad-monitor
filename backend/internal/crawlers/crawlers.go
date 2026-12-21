package crawlers

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"net"
	"net/netip"
	"strings"
	"time"
)

//go:embed data/crawlers.csv
var embeddedCrawlersCSV []byte

// DNSResolver abstracts reverse/forward DNS lookups for FCrDNS crawler verification.
type DNSResolver interface {
	LookupAddr(ctx context.Context, addr string) ([]string, error)
	LookupHost(ctx context.Context, host string) ([]string, error)
}

type netDNSResolver struct{}

func (netDNSResolver) LookupAddr(ctx context.Context, addr string) ([]string, error) {
	return net.DefaultResolver.LookupAddr(ctx, addr)
}

func (netDNSResolver) LookupHost(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}

// Verifier validates claimed Google and Facebook crawler identity against verified IP ownership
// (official CIDR allocations and optional Forward-Confirmed Reverse DNS). User-Agent strings alone
// never grant exemption.
type Verifier struct {
	googlePrefixes   []netip.Prefix
	facebookPrefixes []netip.Prefix
	EnableFCrDNS     bool
	DNS              DNSResolver
	DNSTimeout       time.Duration
}

// NewVerifier initializes a Verifier loaded with the embedded official Google and Meta/Facebook
// crawler CIDR ranges.
func NewVerifier(enableFCrDNS bool) *Verifier {
	v := &Verifier{
		EnableFCrDNS: enableFCrDNS,
		DNS:          netDNSResolver{},
		DNSTimeout:   500 * time.Millisecond,
	}
	v.loadCSV(embeddedCrawlersCSV)
	return v
}

func (v *Verifier) loadCSV(raw []byte) {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		provider, cidrStr, ok := strings.Cut(line, ",")
		if !ok {
			continue
		}
		prefix, err := netip.ParsePrefix(strings.TrimSpace(cidrStr))
		if err != nil {
			continue
		}
		prefix = prefix.Masked()
		switch strings.ToLower(strings.TrimSpace(provider)) {
		case "google":
			v.googlePrefixes = append(v.googlePrefixes, prefix)
		case "facebook":
			v.facebookPrefixes = append(v.facebookPrefixes, prefix)
		}
	}
}

var googleCrawlerTokens = []string{
	"googlebot",
	"adsbot-google",
	"mediapartners-google",
	"apis-google",
	"feedfetcher-google",
	"google-read-aloud",
	"duplexweb-google",
	"google-inspectiontool",
	"storebot-google",
	"googleother",
	"google-safety",
}

var facebookCrawlerTokens = []string{
	"facebookexternalhit",
	"facebot",
	"meta-externalagent",
	"meta-externalfetcher",
	"facebookcatalog",
}

// ClaimedProvider returns "google" or "facebook" if the User-Agent claims one of those
// crawlers, or "" otherwise.
func ClaimedProvider(ua string) string {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return ""
	}
	for _, tok := range googleCrawlerTokens {
		if strings.Contains(lower, tok) {
			return "google"
		}
	}
	for _, tok := range facebookCrawlerTokens {
		if strings.Contains(lower, tok) {
			return "facebook"
		}
	}
	return ""
}

// Verify confirms that a visitor claiming a Google or Facebook crawler User-Agent actually
// originates from verified IP ownership belonging to that exact provider.
func (v *Verifier) Verify(ctx context.Context, ua string, addr netip.Addr) (provider string, verified bool) {
	provider = ClaimedProvider(ua)
	if provider == "" || !addr.IsValid() {
		return provider, false
	}
	addr = addr.Unmap()

	var prefixes []netip.Prefix
	if v != nil {
		switch provider {
		case "google":
			prefixes = v.googlePrefixes
		case "facebook":
			prefixes = v.facebookPrefixes
		}
	}
	for _, p := range prefixes {
		if p.Contains(addr) {
			return provider, true
		}
	}

	if v != nil && v.EnableFCrDNS && v.DNS != nil && isPublicVerifiable(addr) {
		if v.verifyFCrDNS(ctx, provider, addr) {
			return provider, true
		}
	}
	return provider, false
}

func (v *Verifier) verifyFCrDNS(ctx context.Context, provider string, addr netip.Addr) bool {
	timeout := v.DNSTimeout
	if timeout <= 0 {
		timeout = 500 * time.Millisecond
	}
	dnsCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	names, err := v.DNS.LookupAddr(dnsCtx, addr.String())
	if err != nil || len(names) == 0 {
		return false
	}
	for _, name := range names {
		normalized := strings.ToLower(strings.TrimSpace(name))
		if !strings.HasSuffix(normalized, ".") {
			normalized += "."
		}
		if !matchesProviderHostname(provider, normalized) {
			continue
		}
		hosts, err := v.DNS.LookupHost(dnsCtx, strings.TrimSuffix(normalized, "."))
		if err != nil {
			continue
		}
		for _, h := range hosts {
			if resolved, err := netip.ParseAddr(h); err == nil && resolved.Unmap() == addr {
				return true
			}
		}
	}
	return false
}

func matchesProviderHostname(provider, fqdn string) bool {
	switch provider {
	case "google":
		return strings.HasSuffix(fqdn, ".googlebot.com.") ||
			strings.HasSuffix(fqdn, ".google.com.") ||
			strings.HasSuffix(fqdn, ".gae.googleusercontent.com.")
	case "facebook":
		return strings.HasSuffix(fqdn, ".fbsv.net.") ||
			strings.HasSuffix(fqdn, ".tfbnw.net.") ||
			strings.HasSuffix(fqdn, ".facebook.com.")
	default:
		return false
	}
}

func isPublicVerifiable(addr netip.Addr) bool {
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return false
	}
	return true
}

// PrefixCounts returns the number of loaded verified IP prefixes per provider.
func (v *Verifier) PrefixCounts() (googleCount, facebookCount int) {
	if v == nil {
		return 0, 0
	}
	return len(v.googlePrefixes), len(v.facebookPrefixes)
}
