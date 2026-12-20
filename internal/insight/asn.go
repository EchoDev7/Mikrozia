package insight

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ISPInfo describes the resolved network/operator metadata for a client IP.
type ISPInfo struct {
	ASN      int    `json:"asn"`
	Name     string `json:"name"`
	LabelFa  string `json:"labelFa"`
	Country  string `json:"country"`
	LineType string `json:"lineType"` // mobile, fixed, datacenter, private, unknown
}

type ipRange struct {
	start uint32
	end   uint32
	info  ISPInfo
}

type ipRange6 struct {
	start [16]byte
	end   [16]byte
	info  ISPInfo
}

// Resolver maps IPv4/IPv6 addresses to ASN/ISP metadata using a built-in
// offline prefix table (focused on major Iranian mobile/fixed ISPs plus
// common global networks) optionally augmented by external ip2asn-v4/v6 files.
type Resolver struct {
	mu       sync.RWMutex
	ranges   []ipRange
	ranges6  []ipRange6
	byASN    map[int]ISPInfo
	extPath  string
	extPath6 string

	onlineFallbackEnabled bool
	fallbackMu            sync.RWMutex
	fallbackCache         map[uint32]ISPInfo
	fallbackInFlight      map[uint32]struct{}
	lastOnlineReq         time.Time
}

var (
	defaultResolverOnce sync.Once
	defaultResolver     *Resolver
)

// DefaultResolver returns the process-wide offline ASN/ISP resolver.
func DefaultResolver() *Resolver {
	defaultResolverOnce.Do(func() {
		r := NewResolver()
		// Optionally enrich from an offline iptoasn TSV / TSV.GZ file if present on the persistent mount.
		for _, path := range []string{
			"/etc/x-ui/geodata/ip2asn-v4.tsv.gz",
			"/etc/x-ui/geodata/ip2asn-v4.tsv",
			"bin/ip2asn-v4.tsv.gz",
			"bin/ip2asn-v4.tsv",
		} {
			if _, err := os.Stat(path); err == nil {
				_ = r.LoadIP2ASNAuto(path)
				break
			}
		}
		for _, path := range []string{
			"/etc/x-ui/geodata/ip2asn-v6.tsv.gz",
			"/etc/x-ui/geodata/ip2asn-v6.tsv",
			"bin/ip2asn-v6.tsv.gz",
			"bin/ip2asn-v6.tsv",
		} {
			if _, err := os.Stat(path); err == nil {
				_ = r.LoadIP2ASNV6Auto(path)
				break
			}
		}
		r.onlineFallbackEnabled = true
		defaultResolver = r
	})
	return defaultResolver
}

// NewResolver builds a Resolver preloaded with built-in Iranian & common ISP CIDRs.
func NewResolver() *Resolver {
	r := &Resolver{
		byASN:            make(map[int]ISPInfo, len(knownASNs)),
		fallbackCache:    make(map[uint32]ISPInfo),
		fallbackInFlight: make(map[uint32]struct{}),
	}
	for asn, info := range knownASNs {
		r.byASN[asn] = info
	}
	for _, entry := range builtinCIDRs {
		if p, err := netip.ParsePrefix(entry.cidr); err == nil && p.Addr().Is4() {
			start, end := prefixToRange4(p)
			info := r.infoForASN(entry.asn)
			r.ranges = append(r.ranges, ipRange{start: start, end: end, info: info})
		}
	}
	r.sortRanges()
	return r
}

func (r *Resolver) infoForASN(asn int) ISPInfo {
	if info, ok := r.byASN[asn]; ok {
		return info
	}
	return ISPInfo{
		ASN:      asn,
		Name:     "AS" + strconv.Itoa(asn),
		LabelFa:  "AS" + strconv.Itoa(asn),
		Country:  "ZZ",
		LineType: "unknown",
	}
}

func (r *Resolver) sortRanges() {
	sort.Slice(r.ranges, func(i, j int) bool {
		if r.ranges[i].start != r.ranges[j].start {
			return r.ranges[i].start < r.ranges[j].start
		}
		// Prefer more specific (shorter span) range first when start matches.
		return (r.ranges[i].end - r.ranges[i].start) < (r.ranges[j].end - r.ranges[j].start)
	})
}

func prefixToRange4(p netip.Prefix) (uint32, uint32) {
	p = p.Masked()
	b := p.Addr().As4()
	start := binary.BigEndian.Uint32(b[:])
	bits := p.Bits()
	if bits == 0 {
		return 0, ^uint32(0)
	}
	mask := ^uint32(0) << (32 - bits)
	end := start | ^mask
	return start, end
}

// LoadIP2ASNTSV loads an offline iptoasn.com tab-separated file
// (start_ip \t end_ip \t asn \t country \t description) into the resolver.
func (r *Resolver) LoadIP2ASNTSV(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var loaded []ipRange
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 5 {
			continue
		}
		startIP, err1 := netip.ParseAddr(strings.TrimSpace(fields[0]))
		endIP, err2 := netip.ParseAddr(strings.TrimSpace(fields[1]))
		asn, err3 := strconv.Atoi(strings.TrimSpace(fields[2]))
		if err1 != nil || err2 != nil || err3 != nil || !startIP.Is4() || !endIP.Is4() || asn <= 0 {
			continue
		}
		s4 := startIP.As4()
		e4 := endIP.As4()
		info, known := knownASNs[asn]
		if !known {
			desc := strings.TrimSpace(fields[4])
			if desc == "" || strings.EqualFold(desc, "Not routed") {
				continue
			}
			country := strings.ToUpper(strings.TrimSpace(fields[3]))
			if len(country) != 2 {
				country = "ZZ"
			}
			info = ISPInfo{
				ASN:      asn,
				Name:     truncateLabel(desc, 48),
				LabelFa:  truncateLabel(desc, 48),
				Country:  country,
				LineType: guessLineType(desc),
			}
		}
		loaded = append(loaded, ipRange{
			start: binary.BigEndian.Uint32(s4[:]),
			end:   binary.BigEndian.Uint32(e4[:]),
			info:  info,
		})
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if len(loaded) == 0 {
		return nil
	}
	r.mu.Lock()
	r.ranges = append(r.ranges, loaded...)
	r.extPath = path
	r.sortRanges()
	r.mu.Unlock()
	return nil
}

// Lookup resolves a raw IP string (or host:port) to ISPInfo.
func (r *Resolver) Lookup(rawIP string) ISPInfo {
	clean := strings.TrimSpace(rawIP)
	if host, _, ok := strings.Cut(clean, ":"); ok && strings.Count(clean, ":") == 1 {
		clean = host
	}
	clean = strings.Trim(clean, "[]")
	addr, err := netip.ParseAddr(clean)
	if err != nil {
		return ISPInfo{Name: "Unknown", LabelFa: "نامشخص", Country: "ZZ", LineType: "unknown"}
	}
	addr = addr.Unmap()
	if addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsMulticast() || isCGNAT4(addr) {
		return ISPInfo{Name: "Local / Private", LabelFa: "شبکه محلی", Country: "ZZ", LineType: "private"}
	}
	if !addr.Is4() {
		if addr.Is6() {
			b6 := addr.As16()
			r.mu.RLock()
			idx6 := sort.Search(len(r.ranges6), func(i int) bool {
				return bytes.Compare(r.ranges6[i].start[:], b6[:]) > 0
			})
			for i := idx6 - 1; i >= 0 && i >= idx6-16; i-- {
				cand := r.ranges6[i]
				if bytes.Compare(b6[:], cand.start[:]) >= 0 && bytes.Compare(b6[:], cand.end[:]) <= 0 {
					r.mu.RUnlock()
					return cand.info
				}
			}
			r.mu.RUnlock()
		}
		return ISPInfo{Name: "IPv6 Network", LabelFa: "شبکه IPv6", Country: "ZZ", LineType: "unknown"}
	}

	b := addr.As4()
	val := binary.BigEndian.Uint32(b[:])

	r.mu.RLock()
	defer r.mu.RUnlock()

	idx := sort.Search(len(r.ranges), func(i int) bool {
		return r.ranges[i].start > val
	})
	// Walk backwards from idx-1 to find the most specific enclosing range.
	var best *ipRange
	bestSpan := ^uint32(0)
	for i := idx - 1; i >= 0 && i >= idx-32; i-- {
		cand := r.ranges[i]
		if val >= cand.start && val <= cand.end {
			span := cand.end - cand.start
			if best == nil || span < bestSpan {
				c := cand
				best = &c
				bestSpan = span
			}
		} else if cand.end < val && idx-i > 8 {
			break
		}
	}
	if best != nil {
		return best.info
	}
	prefix24 := binary.BigEndian.Uint32([]byte{b[0], b[1], b[2], 0})
	r.fallbackMu.RLock()
	cached, ok := r.fallbackCache[prefix24]
	r.fallbackMu.RUnlock()
	if ok {
		return cached
	}
	r.enqueueOnlineFallback(addr)
	return ISPInfo{
		ASN:      0,
		Name:     "Other / Unknown ISP",
		LabelFa:  "سایر اپراتورها",
		Country:  "ZZ",
		LineType: "unknown",
	}
}

func truncateLabel(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return strings.TrimSpace(s[:maxLen])
}

// isCGNAT4 reports whether addr falls inside RFC 6598 Shared Address Space
// (100.64.0.0/10, i.e. 100.64.0.0 – 100.127.255.255).
func isCGNAT4(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	b := addr.As4()
	return b[0] == 100 && b[1] >= 64 && b[1] <= 127
}

// GuessLineType infers "mobile", "datacenter", or "fixed" from an ASN/org description.
func GuessLineType(desc string) string {
	return guessLineType(desc)
}

func guessLineType(desc string) string {
	low := strings.ToLower(desc)
	switch {
	case strings.Contains(low, "mobile") || strings.Contains(low, "cellular") || strings.Contains(low, "mci") || strings.Contains(low, "irancell") || strings.Contains(low, "rightel"):
		return "mobile"
	case strings.Contains(low, "amazon") || strings.Contains(low, "aws") || strings.Contains(low, "google") ||
		strings.Contains(low, "cloudflare") || strings.Contains(low, "hetzner") || strings.Contains(low, "digitalocean") ||
		strings.Contains(low, "ovh") || strings.Contains(low, "censys") || strings.Contains(low, "akamai") ||
		strings.Contains(low, "linode") || strings.Contains(low, "microsoft") || strings.Contains(low, "tencent") ||
		strings.Contains(low, "ucloud") || strings.Contains(low, "shadowserver") || strings.Contains(low, "driftnet") ||
		strings.Contains(low, "scaleway") || strings.Contains(low, "ionos") || strings.Contains(low, "netcup") ||
		strings.Contains(low, "zenlayer") || strings.Contains(low, "godaddy") || strings.Contains(low, "colocrossing") ||
		strings.Contains(low, "hydra") || strings.Contains(low, "modat") || strings.Contains(low, "hyonix") ||
		strings.Contains(low, "arbor") || strings.Contains(low, "rethem") || strings.Contains(low, "vultr") ||
		strings.Contains(low, "contabo") || strings.Contains(low, "alibaba") || strings.Contains(low, "oracle") ||
		strings.Contains(low, "hosting") || strings.Contains(low, "datacenter") || strings.Contains(low, "cloud") ||
		strings.Contains(low, "vps") || strings.Contains(low, "dmzhost") || strings.Contains(low, "expresshost") ||
		strings.Contains(low, "hostroyale") || strings.Contains(low, "selectel") || strings.Contains(low, "hurricane electric") ||
		strings.Contains(low, "sharktech") || strings.Contains(low, "m247") || strings.Contains(low, "mevspace") ||
		strings.Contains(low, "latitude.sh") || strings.Contains(low, "qwarta") || strings.Contains(low, "gsl networks") ||
		strings.Contains(low, "dedicated") || strings.Contains(low, "colocation") || strings.Contains(low, "leaseweb") ||
		strings.Contains(low, "choopa") || strings.Contains(low, "quadranet") || strings.Contains(low, "psychz") ||
		strings.Contains(low, "frantech") || strings.Contains(low, "buyvm") || strings.Contains(low, "racknerd") ||
		strings.Contains(low, "melbicom") || strings.Contains(low, "aeza") || strings.Contains(low, "stark industries") ||
		strings.Contains(low, "datacamp") || strings.Contains(low, "cdn77") || strings.Contains(low, "fastly") ||
		strings.Contains(low, "kamatera") || strings.Contains(low, "upcloud") || strings.Contains(low, "exoscale") ||
		strings.Contains(low, "server") || strings.Contains(low, "host"):
		return "datacenter"
	default:
		return "fixed"
	}
}

type cidrASN struct {
	cidr string
	asn  int
}

// CanonicalISP returns the curated English/Persian display metadata for a
// known ASN (e.g. major Iranian ISPs), allowing historical buckets and events
// to adopt cleaner canonical labels without resetting telemetry history.
func CanonicalISP(asn int) (ISPInfo, bool) {
	if asn <= 0 {
		return ISPInfo{}, false
	}
	info, ok := knownASNs[asn]
	return info, ok
}

// CleanISPName strips redundant RIPE/ARIN handle prefixes (e.g. "COGENT-174 - ",
// "AS-SHATELMOBILE ", "IR-THR-PTE ", "awasr Awaser Oman LLC", "YOTTASRC YottaSrc")
// and noisy corporate legal suffixes from raw iptoasn descriptions so any new
// or non-curated ISP name worldwide renders cleanly in the matrix and cards.
func CleanISPName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return s
	}
	// Strip "HANDLE - Organization Name" prefixes (e.g. "COGENT-174 - Cogent Communications, LLC").
	if left, right, ok := strings.Cut(s, " - "); ok && len(strings.TrimSpace(right)) >= 4 && !strings.Contains(left, " ") {
		s = strings.TrimSpace(right)
	}
	// Strip leading RIPE/ARIN handle tokens like "AS-SHATELMOBILE " or "IR-THR-PTE ".
	fields := strings.Fields(s)
	if len(fields) >= 2 && isRawASNHandle(fields[0]) {
		fields = fields[1:]
		s = strings.Join(fields, " ")
	}
	// Strip duplicate handle token when first word is a short prefix/alias of the second
	// (e.g. "awasr Awaser Oman LLC", "YOTTASRC YottaSrc", "shabakieh-Esfahan Shabakieh Isfahan...").
	if len(fields) >= 2 {
		f0 := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(fields[0]))
		f1 := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(fields[1]))
		if f0 == f1 || (len(f0) >= 4 && (strings.HasPrefix(f1, f0[:4]) || strings.HasPrefix(f0, f1))) {
			s = strings.Join(fields[1:], " ")
		}
	}
	// Trim trailing legal/corporate boilerplate so long official names stay readable.
	for _, suffix := range []string{
		" Private Joint Stock Company",
		" Public Joint Stock Company",
		" (Private Joint Stock)",
		" (PJSC)",
		" (PJS)",
		", LLC",
		" LLC",
		", Inc.",
		" Inc.",
		", Ltd.",
		" Ltd.",
		" PJSC",
		" PJS",
		" Co.",
		" GmbH",
		" S.A.",
		" B.V.",
	} {
		if len(s) > len(suffix)+3 && strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix)) {
			s = strings.TrimSpace(s[:len(s)-len(suffix)])
		}
	}
	s = strings.TrimRight(strings.TrimSpace(s), ",-")
	return truncateLabel(s, 42)
}

func isRawASNHandle(tok string) bool {
	if len(tok) < 4 || !strings.Contains(tok, "-") {
		return false
	}
	hasUpper := false
	for _, r := range tok {
		if r >= 'a' && r <= 'z' {
			return false
		}
		if r >= 'A' && r <= 'Z' {
			hasUpper = true
		}
	}
	return hasUpper && (strings.HasPrefix(tok, "AS-") || strings.Count(tok, "-") >= 2)
}

// knownASNs holds canonical English & Persian display labels for major Iranian
// mobile/fixed ISPs plus common global networks.
var knownASNs = map[int]ISPInfo{
	197207: {ASN: 197207, Name: "MCI (Hamrah-e Aval)", LabelFa: "همراه اول (MCI)", Country: "IR", LineType: "mobile"},
	44244:  {ASN: 44244, Name: "IranCell (MTN)", LabelFa: "ایرانسل (IranCell)", Country: "IR", LineType: "mobile"},
	57218:  {ASN: 57218, Name: "Rightel", LabelFa: "رایتل (Rightel)", Country: "IR", LineType: "mobile"},
	// Additional Iranian, regional, and global operators & datacenters
	58224:  {ASN: 58224, Name: "TCI (Mokhaberat)", LabelFa: "مخابرات (TCI)", Country: "IR", LineType: "fixed"},
	56402:  {ASN: 56402, Name: "Didehban Net", LabelFa: "دیده\u200cبان\u200cنت (Didehban)", Country: "IR", LineType: "fixed"},
	44400:  {ASN: 44400, Name: "Asre Telecom", LabelFa: "عصر تلکام", Country: "IR", LineType: "fixed"},
	44208:  {ASN: 44208, Name: "Armaghan", LabelFa: "ارمغان (Armaghan)", Country: "IR", LineType: "fixed"},
	60976:  {ASN: 60976, Name: "Ariana / FCP", LabelFa: "آریانا (FCP)", Country: "IR", LineType: "fixed"},
	205647: {ASN: 205647, Name: "Tose'h Fanavari (TCI)", LabelFa: "مخابرات (TCI)", Country: "IR", LineType: "fixed"},
	9121:   {ASN: 9121, Name: "Turk Telekom", LabelFa: "ترک تلکام (Turk Telekom)", Country: "TR", LineType: "fixed"},
	16135:  {ASN: 16135, Name: "Turkcell", LabelFa: "ترکسل (Turkcell)", Country: "TR", LineType: "mobile"},
	5384:   {ASN: 5384, Name: "Etisalat UAE", LabelFa: "اتصالات امارات (Etisalat)", Country: "AE", LineType: "mobile"},
	15802:  {ASN: 15802, Name: "du UAE", LabelFa: "دو امارات (du)", Country: "AE", LineType: "mobile"},
	25019:  {ASN: 25019, Name: "STC Saudi", LabelFa: "STC عربستان", Country: "SA", LineType: "mobile"},
	3320:   {ASN: 3320, Name: "Deutsche Telekom", LabelFa: "دویچه تلکام (DTAG)", Country: "DE", LineType: "fixed"},
	3209:   {ASN: 3209, Name: "Vodafone Germany", LabelFa: "وودافون آلمان", Country: "DE", LineType: "fixed"},
	7922:   {ASN: 7922, Name: "Comcast Xfinity", LabelFa: "Comcast Xfinity", Country: "US", LineType: "fixed"},
	7018:   {ASN: 7018, Name: "AT&T", LabelFa: "AT&T", Country: "US", LineType: "fixed"},
	701:    {ASN: 701, Name: "Verizon", LabelFa: "Verizon", Country: "US", LineType: "fixed"},
	14061:  {ASN: 14061, Name: "DigitalOcean", LabelFa: "دیجیتال\u200cاوشن (DigitalOcean)", Country: "US", LineType: "datacenter"},
	16276:  {ASN: 16276, Name: "OVHcloud", LabelFa: "OVHcloud", Country: "FR", LineType: "datacenter"},
	63949:  {ASN: 63949, Name: "Akamai / Linode", LabelFa: "لینود (Akamai)", Country: "US", LineType: "datacenter"},
	20473:  {ASN: 20473, Name: "Vultr", LabelFa: "ولتر (Vultr)", Country: "US", LineType: "datacenter"},
	8075:   {ASN: 8075, Name: "Microsoft Azure", LabelFa: "مایکروسافت (Azure)", Country: "US", LineType: "datacenter"},
	31898:  {ASN: 31898, Name: "Oracle Cloud", LabelFa: "اوراکل (OCI)", Country: "US", LineType: "datacenter"},
	51167:  {ASN: 51167, Name: "Contabo", LabelFa: "کونتابو (Contabo)", Country: "DE", LineType: "datacenter"},
	12880:  {ASN: 12880, Name: "ITC / TIC", LabelFa: "زیرساخت (TIC)", Country: "IR", LineType: "fixed"},
	31549:  {ASN: 31549, Name: "Shatel", LabelFa: "شاتل (Shatel)", Country: "IR", LineType: "fixed"},
	34369:  {ASN: 34369, Name: "Shatel Mobile", LabelFa: "شاتل موبایل", Country: "IR", LineType: "mobile"},
	34696:  {ASN: 34696, Name: "Shatel Mobile", LabelFa: "شاتل موبایل", Country: "IR", LineType: "mobile"},
	43754:  {ASN: 43754, Name: "Asiatech", LabelFa: "آسیاتک (Asiatech)", Country: "IR", LineType: "fixed"},
	16322:  {ASN: 16322, Name: "ParsOnline", LabelFa: "پارس\u200cآنلاین", Country: "IR", LineType: "fixed"},
	48434:  {ASN: 48434, Name: "HiWEB", LabelFa: "های\u200cوب (HiWEB)", Country: "IR", LineType: "fixed"},
	50810:  {ASN: 50810, Name: "MobinNet", LabelFa: "مبین\u200cنت (MobinNet)", Country: "IR", LineType: "fixed"},
	41689:  {ASN: 41689, Name: "SabaNet", LabelFa: "صبانت (SabaNet)", Country: "IR", LineType: "fixed"},
	48159:  {ASN: 48159, Name: "Pishgaman", LabelFa: "پیشگامان (Pishgaman)", Country: "IR", LineType: "fixed"},
	49100:  {ASN: 49100, Name: "Pishgaman", LabelFa: "پیشگامان (Pishgaman)", Country: "IR", LineType: "fixed"},
	42337:  {ASN: 42337, Name: "Respina", LabelFa: "رسپینا (Respina)", Country: "IR", LineType: "fixed"},
	25184:  {ASN: 25184, Name: "Afranet", LabelFa: "افرانت (Afranet)", Country: "IR", LineType: "fixed"},
	206065: {ASN: 206065, Name: "FDI (Fanava)", LabelFa: "فناوا (FDI)", Country: "IR", LineType: "fixed"},
	51468:  {ASN: 51468, Name: "Zitel", LabelFa: "زیتل (Zitel)", Country: "IR", LineType: "fixed"},
	204834: {ASN: 204834, Name: "Shabakieh Isfahan", LabelFa: "شبکیه اصفهان", Country: "IR", LineType: "fixed"},
	212661: {ASN: 212661, Name: "Vodafone Oman", LabelFa: "وودافون عمان (Vodafone)", Country: "OM", LineType: "mobile"},
	204170: {ASN: 204170, Name: "Awaser Oman", LabelFa: "اواصر عمان (Awaser)", Country: "OM", LineType: "fixed"},
	213535: {ASN: 213535, Name: "YottaSrc", LabelFa: "YottaSrc", Country: "US", LineType: "datacenter"},
	9009:   {ASN: 9009, Name: "M247 Europe", LabelFa: "M247 Europe", Country: "RO", LineType: "datacenter"},
	6939:   {ASN: 6939, Name: "Hurricane Electric", LabelFa: "Hurricane Electric", Country: "US", LineType: "datacenter"},
	50340:  {ASN: 50340, Name: "Selectel", LabelFa: "Selectel", Country: "RU", LineType: "datacenter"},
	46844:  {ASN: 46844, Name: "Sharktech", LabelFa: "Sharktech", Country: "US", LineType: "datacenter"},
	396356: {ASN: 396356, Name: "Latitude.sh", LabelFa: "Latitude.sh", Country: "US", LineType: "datacenter"},
	201814: {ASN: 201814, Name: "MEVSPACE", LabelFa: "MEVSPACE", Country: "PL", LineType: "datacenter"},
	48090:  {ASN: 48090, Name: "DMZHOST", LabelFa: "DMZHOST", Country: "NL", LineType: "datacenter"},
	197574: {ASN: 197574, Name: "ExpressHost", LabelFa: "ExpressHost", Country: "GB", LineType: "datacenter"},
	197769: {ASN: 197769, Name: "VPS Dedicated", LabelFa: "VPS Dedicated", Country: "NL", LineType: "datacenter"},
	203020: {ASN: 203020, Name: "HostRoyale", LabelFa: "HostRoyale", Country: "IN", LineType: "datacenter"},
	50214:  {ASN: 50214, Name: "QWARTA", LabelFa: "QWARTA", Country: "RU", LineType: "datacenter"},
	137409: {ASN: 137409, Name: "GSL Networks", LabelFa: "GSL Networks", Country: "AU", LineType: "datacenter"},
	174:    {ASN: 174, Name: "Cogent", LabelFa: "Cogent", Country: "US", LineType: "fixed"},
	21928:  {ASN: 21928, Name: "T-Mobile USA", LabelFa: "T-Mobile USA", Country: "US", LineType: "mobile"},
	13335:  {ASN: 13335, Name: "Cloudflare", LabelFa: "کلودفلر (Cloudflare)", Country: "US", LineType: "datacenter"},
	16509:  {ASN: 16509, Name: "Amazon AWS", LabelFa: "آمازون (AWS)", Country: "US", LineType: "datacenter"},
	24940:  {ASN: 24940, Name: "Hetzner", LabelFa: "هتزنر (Hetzner)", Country: "DE", LineType: "datacenter"},
	15169:  {ASN: 15169, Name: "Google", LabelFa: "گوگل (Google)", Country: "US", LineType: "datacenter"},
}

// builtinCIDRs covers the largest primary IPv4 allocations of Iranian mobile
// and fixed ISPs so Mikrozia Insight resolves Iranian operators out-of-the-box
// without requiring any external download.
var builtinCIDRs = []cidrASN{
	// MCI (Hamrah-e Aval) - AS197207
	{"5.112.0.0/12", 197207},
	{"5.208.0.0/13", 197207},
	{"5.216.0.0/14", 197207},
	{"31.56.0.0/14", 197207},
	{"37.129.0.0/16", 197207},
	{"37.148.0.0/15", 197207},
	{"37.254.0.0/15", 197207},
	{"83.120.0.0/14", 197207},
	{"89.196.0.0/14", 197207},
	{"113.203.0.0/16", 197207},
	{"151.232.0.0/13", 197207},
	{"178.131.0.0/16", 197207},
	{"188.208.0.0/14", 197207},

	// IranCell (MTN) - AS44244
	{"2.144.0.0/14", 44244},
	{"5.106.0.0/15", 44244},
	{"5.120.0.0/13", 44244},
	{"5.200.0.0/14", 44244},
	{"37.202.0.0/16", 44244},
	{"89.198.0.0/15", 44244},
	{"91.251.0.0/16", 44244},
	{"92.42.48.0/20", 44244},
	{"109.125.128.0/17", 44244},
	{"185.141.0.0/16", 44244},

	// Rightel - AS57218
	{"5.134.128.0/17", 57218},
	{"37.137.0.0/16", 57218},
	{"37.156.0.0/16", 57218},
	{"89.43.0.0/16", 57218},
	{"91.133.128.0/17", 57218},
	{"185.4.28.0/22", 57218},

	// TCI (Mokhaberat) - AS58224
	{"2.176.0.0/12", 58224},
	{"5.22.0.0/15", 58224},
	{"5.232.0.0/13", 58224},
	{"31.56.0.0/13", 58224},
	{"78.38.0.0/15", 58224},
	{"80.191.0.0/16", 58224},
	{"85.185.0.0/16", 58224},
	{"91.98.0.0/15", 58224},
	{"93.110.0.0/15", 58224},
	{"95.80.0.0/15", 58224},
	{"188.210.0.0/15", 58224},

	// Shatel - AS31549
	{"5.52.0.0/15", 31549},
	{"5.160.0.0/15", 31549},
	{"31.2.128.0/17", 31549},
	{"37.156.128.0/17", 31549},
	{"46.209.0.0/16", 31549},
	{"85.15.0.0/16", 31549},
	{"94.182.0.0/15", 31549},
	{"151.240.0.0/13", 31549},
	{"188.158.0.0/15", 31549},

	// Asiatech - AS43754
	{"5.74.0.0/15", 43754},
	{"5.126.0.0/15", 43754},
	{"31.47.32.0/19", 43754},
	{"37.98.0.0/16", 43754},
	{"46.224.0.0/14", 43754},
	{"79.127.0.0/16", 43754},
	{"91.245.224.0/19", 43754},
	{"94.184.0.0/16", 43754},
	{"185.110.188.0/22", 43754},

	// ParsOnline - AS16322
	{"5.202.0.0/15", 16322},
	{"46.100.0.0/15", 16322},
	{"80.210.0.0/16", 16322},
	{"82.99.192.0/18", 16322},
	{"91.99.0.0/16", 16322},
	{"94.101.176.0/20", 16322},

	// HiWEB - AS48434
	{"5.250.0.0/16", 48434},
	{"31.14.80.0/20", 48434},
	{"37.152.160.0/19", 48434},
	{"109.162.128.0/17", 48434},
	{"185.126.0.0/18", 48434},

	// MobinNet - AS50810
	{"5.236.0.0/14", 50810},
	{"37.255.0.0/16", 50810},
	{"46.245.0.0/16", 50810},
	{"176.102.0.0/16", 50810},

	// SabaNet - AS41689
	{"5.53.0.0/16", 41689},
	{"37.32.0.0/16", 41689},
	{"93.118.0.0/16", 41689},

	// Pishgaman - AS48159
	{"5.200.128.0/17", 48159},
	{"31.184.128.0/18", 48159},
	{"46.164.64.0/18", 48159},
	{"93.114.0.0/16", 48159},

	// Respina - AS42337
	{"5.144.128.0/18", 42337},
	{"37.27.0.0/16", 42337},
	{"185.8.172.0/22", 42337},

	// Afranet - AS25184
	{"79.175.128.0/17", 25184},
	{"185.55.224.0/22", 25184},

	// Zitel - AS51468
	{"185.208.172.0/22", 51468},
	{"185.143.232.0/22", 51468},

	// Cloudflare - AS13335
	{"104.16.0.0/12", 13335},
	{"172.64.0.0/13", 13335},
	{"162.158.0.0/15", 13335},

	// Amazon AWS (common EU/US ranges including Stockholm 13.48.0.0/14) - AS16509
	{"13.48.0.0/14", 16509},
	{"18.192.0.0/14", 16509},
	{"52.0.0.0/11", 16509},
	{"54.64.0.0/11", 16509},
}
