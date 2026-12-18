package insight

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"
)

// GeoInfo describes the cached province/city for a verified subscriber /24.
type GeoInfo struct {
	Prefix24   string `json:"prefix24"`
	Country    string `json:"country"`
	Province   string `json:"province"`
	ProvinceFa string `json:"provinceFa"`
	City       string `json:"city"`
	UpdatedAt  int64  `json:"updatedAt"`
}

// GeoResolver resolves verified subscriber IPv4 /24 prefixes to Province/City
// (with Persian labels for all 31 Iranian provinces) using a non-blocking,
// rate-limited background lookup cached in memory + SQLite (30-day TTL).
type GeoResolver struct {
	mu          sync.RWMutex
	cache       map[string]GeoInfo
	inFlight    map[string]struct{}
	lastReq     time.Time
	onPersist   func(GeoInfo)
	hydrated    bool
	lookupAllow bool
}

var defaultGeoResolver = &GeoResolver{
	cache:       make(map[string]GeoInfo),
	inFlight:    make(map[string]struct{}),
	lookupAllow: true,
}

// DefaultGeoResolver returns the process-wide subscriber GeoIP resolver.
func DefaultGeoResolver() *GeoResolver {
	return defaultGeoResolver
}

// SetPersistHook registers a callback to save newly resolved /24 entries in SQLite.
func (g *GeoResolver) SetPersistHook(fn func(GeoInfo)) {
	g.mu.Lock()
	g.onPersist = fn
	g.mu.Unlock()
}

// HydrateOnce loads cached /24 GeoIP entries from SQLite once at startup.
func (g *GeoResolver) HydrateOnce(loader func() []GeoInfo) {
	g.mu.Lock()
	if g.hydrated {
		g.mu.Unlock()
		return
	}
	g.hydrated = true
	g.mu.Unlock()

	items := loader()
	if len(items) == 0 {
		return
	}
	g.mu.Lock()
	for _, it := range items {
		if it.Prefix24 != "" {
			if norm := NormalizeProvince(it.Province); norm != "" {
				it.Province = norm
				if fa := IranProvinceFa(norm); fa != "" {
					it.ProvinceFa = fa
				}
			}
			g.cache[it.Prefix24] = it
		}
	}
	g.mu.Unlock()
}

// Lookup returns the cached GeoInfo for rawIP (or empty GeoInfo while a
// non-blocking background lookup is enqueued for verified subscriber IPs).
func (g *GeoResolver) Lookup(rawIP string) GeoInfo {
	p24, ipStr, ok := ipv4Prefix24(rawIP)
	if !ok {
		return GeoInfo{}
	}
	g.mu.RLock()
	info, found := g.cache[p24]
	g.mu.RUnlock()
	if found {
		// Retry failed/empty cache entries after 5 minutes so transient
		// provider timeouts or rate limits do not stick permanently.
		if info.Province != "" || time.Now().Unix()-info.UpdatedAt < 300 {
			return info
		}
	}
	g.enqueue(p24, ipStr)
	return GeoInfo{}
}

func (g *GeoResolver) enqueue(p24, ipStr string) {
	// Never spawn background external HTTP GeoIP lookups during unit tests:
	// stray goroutines can outlive a test and race with the next test's DB setup.
	if testing.Testing() {
		return
	}
	g.mu.Lock()
	if !g.lookupAllow {
		g.mu.Unlock()
		return
	}
	if info, ok := g.cache[p24]; ok && (info.Province != "" || time.Now().Unix()-info.UpdatedAt < 300) {
		g.mu.Unlock()
		return
	}
	if _, busy := g.inFlight[p24]; busy || len(g.inFlight) >= 4 {
		g.mu.Unlock()
		return
	}
	// Light pacing to stay well within free-tier GeoIP provider rate limits.
	if time.Since(g.lastReq) < 600*time.Millisecond {
		g.mu.Unlock()
		return
	}
	g.lastReq = time.Now()
	g.inFlight[p24] = struct{}{}
	g.mu.Unlock()

	go func() {
		defer func() {
			g.mu.Lock()
			delete(g.inFlight, p24)
			g.mu.Unlock()
		}()
		info, ok := fetchGeoIP(p24, ipStr)
		if !ok {
			info = GeoInfo{Prefix24: p24, UpdatedAt: time.Now().Unix()}
		}
		g.mu.Lock()
		if len(g.cache) > 4096 {
			g.cache = make(map[string]GeoInfo, 256)
		}
		g.cache[p24] = info
		hook := g.onPersist
		g.mu.Unlock()
		if ok && hook != nil {
			hook(info)
		}
	}()
}

func ipv4Prefix24(rawIP string) (string, string, bool) {
	clean := strings.TrimSpace(rawIP)
	if host, _, ok := strings.Cut(clean, ":"); ok && strings.Count(clean, ":") == 1 {
		clean = host
	}
	addr, err := netip.ParseAddr(strings.Trim(clean, "[]"))
	if err != nil {
		return "", "", false
	}
	addr = addr.Unmap()
	if !addr.Is4() || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() {
		return "", "", false
	}
	b := addr.As4()
	return fmt.Sprintf("%d.%d.%d.0/24", b[0], b[1], b[2]), addr.String(), true
}

func fetchGeoIP(p24, ipStr string) (GeoInfo, bool) {
	if info, ok := fetchGeoIPFromIPAPI(p24, ipStr); ok {
		return info, true
	}
	if info, ok := fetchGeoIPFromIPWhoIs(p24, ipStr); ok {
		return info, true
	}
	return fetchGeoIPFromIPAPICo(p24, ipStr)
}

func buildGeoInfo(p24, country, region, city string) (GeoInfo, bool) {
	prov := NormalizeProvince(region)
	if prov == "" {
		prov = NormalizeProvince(city)
	}
	if prov == "" {
		return GeoInfo{}, false
	}
	provFa := IranProvinceFa(prov)
	if provFa == "" {
		provFa = prov
	}
	return GeoInfo{
		Prefix24:   p24,
		Country:    strings.ToUpper(strings.TrimSpace(country)),
		Province:   prov,
		ProvinceFa: provFa,
		City:       strings.TrimSpace(city),
		UpdatedAt:  time.Now().Unix(),
	}, true
}

func fetchGeoIPFromIPAPI(p24, ipStr string) (GeoInfo, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := "http://ip-api.com/json/" + ipStr + "?fields=status,countryCode,regionName,city"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GeoInfo{}, false
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return GeoInfo{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GeoInfo{}, false
	}
	var payload struct {
		Status      string `json:"status"`
		CountryCode string `json:"countryCode"`
		RegionName  string `json:"regionName"`
		City        string `json:"city"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&payload); err != nil {
		return GeoInfo{}, false
	}
	if payload.Status != "success" {
		return GeoInfo{}, false
	}
	return buildGeoInfo(p24, payload.CountryCode, payload.RegionName, payload.City)
}

// fetchGeoIPFromIPWhoIs is an HTTPS fallback when ip-api.com is rate-limited or unreachable.
func fetchGeoIPFromIPWhoIs(p24, ipStr string) (GeoInfo, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := "https://ipwho.is/" + ipStr
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GeoInfo{}, false
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return GeoInfo{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GeoInfo{}, false
	}
	var payload struct {
		Success     bool   `json:"success"`
		CountryCode string `json:"country_code"`
		Region      string `json:"region"`
		City        string `json:"city"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&payload); err != nil {
		return GeoInfo{}, false
	}
	if !payload.Success {
		return GeoInfo{}, false
	}
	return buildGeoInfo(p24, payload.CountryCode, payload.Region, payload.City)
}

// fetchGeoIPFromIPAPICo is a secondary HTTPS fallback for /24 province resolution.
func fetchGeoIPFromIPAPICo(p24, ipStr string) (GeoInfo, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := "https://ipapi.co/" + ipStr + "/json/"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GeoInfo{}, false
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return GeoInfo{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GeoInfo{}, false
	}
	var payload struct {
		Error       bool   `json:"error"`
		CountryCode string `json:"country_code"`
		Region      string `json:"region"`
		City        string `json:"city"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&payload); err != nil {
		return GeoInfo{}, false
	}
	if payload.Error {
		return GeoInfo{}, false
	}
	return buildGeoInfo(p24, payload.CountryCode, payload.Region, payload.City)
}

var diacriticReplacer = strings.NewReplacer(
	"ā", "a", "á", "a", "à", "a", "â", "a",
	"ī", "i", "í", "i", "ì", "i", "î", "i",
	"ū", "u", "ú", "u", "ù", "u", "û", "u",
	"ē", "e", "é", "e", "è", "e", "ê", "e",
	"ō", "o", "ó", "o", "ò", "o", "ô", "o",
	"š", "s", "ž", "z",
)

func normalizeProvinceKey(region string) string {
	key := diacriticReplacer.Replace(strings.ToLower(strings.TrimSpace(region)))
	key = strings.ReplaceAll(key, "-", " ")
	key = strings.TrimPrefix(key, "ostan e ")
	key = strings.TrimPrefix(key, "ostan ")
	key = strings.ReplaceAll(key, " province", "")
	key = strings.ReplaceAll(key, " ostan", "")
	return strings.TrimSpace(key)
}

// NormalizeProvince collapses variant spellings (e.g. "Ostān-e Tehrān",
// "Tehran Province") into a single canonical province name so rows do not
// show duplicate province chips.
func NormalizeProvince(region string) string {
	trimmed := strings.TrimSpace(region)
	if trimmed == "" {
		return ""
	}
	key := normalizeProvinceKey(trimmed)
	if canon, ok := iranProvincesEn[key]; ok {
		return canon
	}
	for k, canon := range iranProvincesEn {
		if strings.Contains(key, k) {
			return canon
		}
	}
	return trimmed
}

// IranProvinceFa maps English GeoIP region names to canonical Persian names
// for all 31 Iranian provinces.
func IranProvinceFa(region string) string {
	key := normalizeProvinceKey(region)
	if fa, ok := iranProvincesFa[key]; ok {
		return fa
	}
	for k, fa := range iranProvincesFa {
		if strings.Contains(key, k) {
			return fa
		}
	}
	return ""
}

var iranProvincesEn = map[string]string{
	"tehran":                    "Tehran",
	"isfahan":                   "Isfahan",
	"esfahan":                   "Isfahan",
	"fars":                      "Fars",
	"razavi khorasan":           "Razavi Khorasan",
	"khorasan e razavi":         "Razavi Khorasan",
	"east azerbaijan":           "East Azerbaijan",
	"west azerbaijan":           "West Azerbaijan",
	"alborz":                    "Alborz",
	"khuzestan":                 "Khuzestan",
	"mazandaran":                "Mazandaran",
	"gilan":                     "Gilan",
	"qom":                       "Qom",
	"kerman":                    "Kerman",
	"yazd":                      "Yazd",
	"hamadan":                   "Hamadan",
	"hamedan":                   "Hamadan",
	"kermanshah":                "Kermanshah",
	"lorestan":                  "Lorestan",
	"golestan":                  "Golestan",
	"ardabil":                   "Ardabil",
	"kurdistan":                 "Kurdistan",
	"hormozgan":                 "Hormozgan",
	"sistan and baluchestan":    "Sistan and Baluchestan",
	"bushehr":                   "Bushehr",
	"zanjan":                    "Zanjan",
	"qazvin":                    "Qazvin",
	"markazi":                   "Markazi",
	"semnan":                    "Semnan",
	"chaharmahal and bakhtiari": "Chaharmahal and Bakhtiari",
	"kohgiluyeh":                "Kohgiluyeh and Boyer-Ahmad",
	"ilam":                      "Ilam",
	"north khorasan":            "North Khorasan",
	"south khorasan":            "South Khorasan",
}

var iranProvincesFa = map[string]string{
	"tehran":                    "تهران",
	"isfahan":                   "اصفهان",
	"esfahan":                   "اصفهان",
	"fars":                      "فارس",
	"razavi khorasan":           "خراسان رضوی",
	"khorasan e razavi":         "خراسان رضوی",
	"east azerbaijan":           "آذربایجان شرقی",
	"west azerbaijan":           "آذربایجان غربی",
	"alborz":                    "البرز",
	"khuzestan":                 "خوزستان",
	"mazandaran":                "مازندران",
	"gilan":                     "گیلان",
	"qom":                       "قم",
	"kerman":                    "کرمان",
	"yazd":                      "یزد",
	"hamadan":                   "همدان",
	"hamedan":                   "همدان",
	"kermanshah":                "کرمانشاه",
	"lorestan":                  "لرستان",
	"golestan":                  "گلستان",
	"ardabil":                   "اردبیل",
	"kurdistan":                 "کردستان",
	"hormozgan":                 "هرمزگان",
	"sistan and baluchestan":    "سیستان و بلوچستان",
	"bushehr":                   "بوشهر",
	"zanjan":                    "زنجان",
	"qazvin":                    "قزوین",
	"markazi":                   "مرکزی",
	"semnan":                    "سمنان",
	"chaharmahal and bakhtiari": "چهارمحال و بختیاری",
	"kohgiluyeh":                "کهگیلویه و بویراحمد",
	"ilam":                      "ایلام",
	"north khorasan":            "خراسان شمالی",
	"south khorasan":            "خراسان جنوبی",
}
