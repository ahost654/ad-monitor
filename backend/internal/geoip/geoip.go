package geoip

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"sort"
	"strings"

	"github.com/oschwald/maxminddb-golang"
)

//go:embed data/geoip.csv.gz
var embeddedGeoIPGZ []byte

type v4Entry struct {
	start   uint32
	end     uint32
	bits    uint8
	country [2]byte
}

type v6Entry struct {
	start   [16]byte
	end     [16]byte
	bits    uint8
	country [2]byte
}

// Lookup provides thread-safe local country detection for IPv4 and IPv6 addresses.
type Lookup interface {
	Country(addr netip.Addr) string
	Close() error
	EntryCount() int
}

// CIDRDB stores sorted IPv4 and IPv6 CIDR intervals in memory for fast binary search lookup.
type CIDRDB struct {
	v4     []v4Entry
	v6     []v6Entry
	source string
}

// Open loads a local GeoIP database from path (.mmdb, .csv, or .csv.gz).
// When path is empty, it loads the embedded RIR-derived local CIDR database.
func Open(path string) (Lookup, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return OpenEmbedded()
	}
	if strings.HasSuffix(strings.ToLower(path), ".mmdb") {
		reader, err := maxminddb.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open mmdb geoip: %w", err)
		}
		return &mmdbLookup{reader: reader}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open geoip db: %w", err)
	}
	defer f.Close()
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("gzip geoip db: %w", err)
		}
		defer gz.Close()
		return ParseCSV(gz, path)
	}
	return ParseCSV(f, path)
}

// OpenEmbedded loads the built-in local RIR CIDR database shipped with the binary.
func OpenEmbedded() (*CIDRDB, error) {
	gz, err := gzip.NewReader(bytes.NewReader(embeddedGeoIPGZ))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	return ParseCSV(gz, "embedded:geoip.csv.gz")
}

// ParseCSV parses CIDR,COUNTRY_CODE lines into an indexed CIDRDB.
func ParseCSV(r io.Reader, source string) (*CIDRDB, error) {
	db := &CIDRDB{source: source}
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cidrStr, ccStr, ok := strings.Cut(line, ",")
		if !ok {
			continue
		}
		cc := strings.ToUpper(strings.TrimSpace(ccStr))
		if len(cc) != 2 {
			continue
		}
		prefix, err := netip.ParsePrefix(strings.TrimSpace(cidrStr))
		if err != nil {
			continue
		}
		prefix = prefix.Masked()
		addr := prefix.Addr()
		if addr.Is4() {
			start := binary.BigEndian.Uint32(addr.AsSlice())
			hostBits := 32 - prefix.Bits()
			var mask uint32
			if hostBits == 32 {
				mask = ^uint32(0)
			} else if hostBits > 0 {
				mask = (uint32(1) << hostBits) - 1
			}
			db.v4 = append(db.v4, v4Entry{
				start:   start,
				end:     start | mask,
				bits:    uint8(prefix.Bits()),
				country: [2]byte{cc[0], cc[1]},
			})
		} else if addr.Is6() {
			start := addr.As16()
			end := lastV6Addr(start, prefix.Bits())
			db.v6 = append(db.v6, v6Entry{
				start:   start,
				end:     end,
				bits:    uint8(prefix.Bits()),
				country: [2]byte{cc[0], cc[1]},
			})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Slice(db.v4, func(i, j int) bool {
		if db.v4[i].start != db.v4[j].start {
			return db.v4[i].start < db.v4[j].start
		}
		return db.v4[i].bits < db.v4[j].bits
	})
	sort.Slice(db.v6, func(i, j int) bool {
		cmp := bytes.Compare(db.v6[i].start[:], db.v6[j].start[:])
		if cmp != 0 {
			return cmp < 0
		}
		return db.v6[i].bits < db.v6[j].bits
	})
	return db, nil
}

func lastV6Addr(start [16]byte, prefixBits int) [16]byte {
	end := start
	for bit := prefixBits; bit < 128; bit++ {
		byteIdx := bit / 8
		bitInByte := uint(7 - (bit % 8))
		end[byteIdx] |= 1 << bitInByte
	}
	return end
}

// Country returns the ISO-3166-1 alpha-2 country code for addr, or "" if unknown/private.
func (db *CIDRDB) Country(addr netip.Addr) string {
	if db == nil || !addr.IsValid() {
		return ""
	}
	addr = addr.Unmap()
	if addr.Is4() {
		ip := binary.BigEndian.Uint32(addr.AsSlice())
		idx := sort.Search(len(db.v4), func(i int) bool {
			return db.v4[i].start > ip
		})
		var bestBits uint8
		var bestCC string
		// Scan backwards slightly in case a shorter covering prefix starts earlier.
		for i := idx - 1; i >= 0 && i >= idx-16; i-- {
			if ip >= db.v4[i].start && ip <= db.v4[i].end && db.v4[i].bits >= bestBits {
				bestBits = db.v4[i].bits
				bestCC = string(db.v4[i].country[:])
			}
			if db.v4[i].end < ip && bestCC != "" {
				break
			}
		}
		return bestCC
	}
	if addr.Is6() {
		ip := addr.As16()
		idx := sort.Search(len(db.v6), func(i int) bool {
			return bytes.Compare(db.v6[i].start[:], ip[:]) > 0
		})
		var bestBits uint8
		var bestCC string
		for i := idx - 1; i >= 0 && i >= idx-16; i-- {
			if bytes.Compare(ip[:], db.v6[i].start[:]) >= 0 && bytes.Compare(ip[:], db.v6[i].end[:]) <= 0 && db.v6[i].bits >= bestBits {
				bestBits = db.v6[i].bits
				bestCC = string(db.v6[i].country[:])
			}
			if bytes.Compare(db.v6[i].end[:], ip[:]) < 0 && bestCC != "" {
				break
			}
		}
		return bestCC
	}
	return ""
}

func (db *CIDRDB) Close() error { return nil }

func (db *CIDRDB) EntryCount() int {
	if db == nil {
		return 0
	}
	return len(db.v4) + len(db.v6)
}

type mmdbLookup struct {
	reader *maxminddb.Reader
}

type mmdbCountryRecord struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	RegisteredCountry struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"registered_country"`
}

func (m *mmdbLookup) Country(addr netip.Addr) string {
	if m == nil || m.reader == nil || !addr.IsValid() {
		return ""
	}
	ip := net.IP(addr.Unmap().AsSlice())
	var rec mmdbCountryRecord
	if err := m.reader.Lookup(ip, &rec); err != nil {
		return ""
	}
	if len(rec.Country.ISOCode) == 2 {
		return strings.ToUpper(rec.Country.ISOCode)
	}
	if len(rec.RegisteredCountry.ISOCode) == 2 {
		return strings.ToUpper(rec.RegisteredCountry.ISOCode)
	}
	return ""
}

func (m *mmdbLookup) Close() error {
	if m == nil || m.reader == nil {
		return nil
	}
	return m.reader.Close()
}

func (m *mmdbLookup) EntryCount() int {
	if m == nil || m.reader == nil {
		return 0
	}
	return int(m.reader.Metadata.NodeCount)
}
