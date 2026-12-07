package insight

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	ip2asnV4URL        = "https://iptoasn.com/data/ip2asn-v4.tsv.gz"
	ip2asnV6URL        = "https://iptoasn.com/data/ip2asn-v6.tsv.gz"
	ip2asnRefreshAge   = 7 * 24 * time.Hour
	ripeStatBaseURL    = "https://stat.ripe.net/data/prefix-overview/data.json?resource="
	maxFallbackEntries = 8192
)

// LoadIP2ASNAuto loads an offline iptoasn.com TSV or gzipped TSV (.tsv.gz)
// into the resolver without dropping the built-in Iranian/global CIDRs.
func (r *Resolver) LoadIP2ASNAuto(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var reader io.Reader = f
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		reader = gz
	}
	return r.loadIP2ASNReader(reader, path)
}

func (r *Resolver) loadIP2ASNReader(reader io.Reader, sourceLabel string) error {
	var loaded []ipRange
	sc := bufio.NewScanner(reader)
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
	// Replace previous external ranges while preserving built-in Iranian/global CIDRs.
	base := make([]ipRange, 0, len(builtinCIDRs)+len(loaded))
	for _, entry := range builtinCIDRs {
		if p, err := netip.ParsePrefix(entry.cidr); err == nil && p.Addr().Is4() {
			start, end := prefixToRange4(p)
			base = append(base, ipRange{start: start, end: end, info: r.infoForASN(entry.asn)})
		}
	}
	r.ranges = append(base, loaded...)
	r.extPath = sourceLabel
	r.sortRanges()
	r.mu.Unlock()
	return nil
}

// SyncIP2ASNDatabase ensures cacheDir/ip2asn-v4.tsv.gz is downloaded and
// refreshed at most once every 7 days. Failures are non-fatal (built-in CIDRs
// continue working offline).
func (r *Resolver) SyncIP2ASNDatabase(ctx context.Context, cacheDir string) error {
	if strings.TrimSpace(cacheDir) == "" {
		return nil
	}
	target := filepath.Join(cacheDir, "ip2asn-v4.tsv.gz")
	if st, err := os.Stat(target); err == nil && st.Size() > 1024 && time.Since(st.ModTime()) < ip2asnRefreshAge {
		if r.ExternalLoaded() {
			return nil
		}
		return r.LoadIP2ASNAuto(target)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}

	dlCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, ip2asnV4URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("iptoasn status %d", resp.StatusCode)
	}

	tmp := target + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(resp.Body, 25*1024*1024))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || n < 1024 {
		_ = os.Remove(tmp)
		if copyErr != nil {
			return copyErr
		}
		return fmt.Errorf("iptoasn download truncated (%d bytes)", n)
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	v4Err := r.LoadIP2ASNAuto(target)
	// Also sync IPv6 ASN table (non-fatal if unavailable).
	_ = r.SyncIP2ASNV6Database(ctx, cacheDir)
	return v4Err
}

// LoadIP2ASNV6Auto loads an offline iptoasn.com IPv6 TSV or .tsv.gz file.
func (r *Resolver) LoadIP2ASNV6Auto(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var reader io.Reader = f
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		reader = gz
	}

	var loaded []ipRange6
	sc := bufio.NewScanner(reader)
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
		if err1 != nil || err2 != nil || err3 != nil || !startIP.Is6() || !endIP.Is6() || asn <= 0 {
			continue
		}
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
		loaded = append(loaded, ipRange6{
			start: startIP.As16(),
			end:   endIP.As16(),
			info:  info,
		})
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if len(loaded) == 0 {
		return nil
	}
	sort.Slice(loaded, func(i, j int) bool {
		return bytes.Compare(loaded[i].start[:], loaded[j].start[:]) < 0
	})
	r.mu.Lock()
	r.ranges6 = loaded
	r.extPath6 = path
	r.mu.Unlock()
	return nil
}

// SyncIP2ASNV6Database downloads and caches ip2asn-v6.tsv.gz weekly.
func (r *Resolver) SyncIP2ASNV6Database(ctx context.Context, cacheDir string) error {
	if strings.TrimSpace(cacheDir) == "" {
		return nil
	}
	target := filepath.Join(cacheDir, "ip2asn-v6.tsv.gz")
	if st, err := os.Stat(target); err == nil && st.Size() > 1024 && time.Since(st.ModTime()) < ip2asnRefreshAge {
		r.mu.RLock()
		loaded := r.extPath6 != ""
		r.mu.RUnlock()
		if loaded {
			return nil
		}
		return r.LoadIP2ASNV6Auto(target)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	dlCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, ip2asnV6URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("iptoasn-v6 status %d", resp.StatusCode)
	}
	tmp := target + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(resp.Body, 25*1024*1024))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || n < 1024 {
		_ = os.Remove(tmp)
		if copyErr != nil {
			return copyErr
		}
		return fmt.Errorf("iptoasn-v6 download truncated (%d bytes)", n)
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return r.LoadIP2ASNV6Auto(target)
}

// ExternalLoaded reports whether an external ip2asn database has been loaded.
func (r *Resolver) ExternalLoaded() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.extPath != "" || r.extPath6 != ""
}

// RangeCount returns the total number of IPv4 + IPv6 ranges currently loaded.
func (r *Resolver) RangeCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.ranges) + len(r.ranges6)
}

// enqueueOnlineFallback triggers a non-blocking, rate-limited RIPEstat lookup
// for an unknown /24 prefix so subsequent polls resolve it immediately.
func (r *Resolver) enqueueOnlineFallback(addr netip.Addr) {
	if !addr.Is4() || !r.onlineFallbackEnabled {
		return
	}
	b := addr.As4()
	prefix24 := binary.BigEndian.Uint32([]byte{b[0], b[1], b[2], 0})

	r.fallbackMu.Lock()
	if _, seen := r.fallbackCache[prefix24]; seen {
		r.fallbackMu.Unlock()
		return
	}
	if _, inflight := r.fallbackInFlight[prefix24]; inflight {
		r.fallbackMu.Unlock()
		return
	}
	if len(r.fallbackInFlight) >= 4 {
		r.fallbackMu.Unlock()
		return
	}
	if time.Since(r.lastOnlineReq) < time.Second {
		r.fallbackMu.Unlock()
		return
	}
	r.lastOnlineReq = time.Now()
	r.fallbackInFlight[prefix24] = struct{}{}
	r.fallbackMu.Unlock()

	go func(ipStr string, p24 uint32) {
		defer func() {
			r.fallbackMu.Lock()
			delete(r.fallbackInFlight, p24)
			r.fallbackMu.Unlock()
		}()
		info, ok := fetchRIPEStatASN(ipStr)
		r.fallbackMu.Lock()
		if len(r.fallbackCache) >= maxFallbackEntries {
			r.fallbackCache = make(map[uint32]ISPInfo, 256)
		}
		if ok {
			r.fallbackCache[p24] = info
		} else {
			// Negative cache to avoid re-querying unrouted IPs.
			r.fallbackCache[p24] = ISPInfo{Name: "Unknown ISP", LabelFa: "اپراتور ناشناخته", Country: "ZZ", LineType: "unknown"}
		}
		r.fallbackMu.Unlock()
	}(addr.String(), prefix24)
}

func fetchRIPEStatASN(ipStr string) (ISPInfo, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ripeStatBaseURL+ipStr, nil)
	if err != nil {
		return ISPInfo{}, false
	}
	req.Header.Set("User-Agent", "Mikrozia-Insight/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ISPInfo{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ISPInfo{}, false
	}
	var payload struct {
		Data struct {
			ASNs []struct {
				ASN    int    `json:"asn"`
				Holder string `json:"holder"`
			} `json:"asns"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&payload); err != nil {
		return ISPInfo{}, false
	}
	if len(payload.Data.ASNs) == 0 || payload.Data.ASNs[0].ASN <= 0 {
		return ISPInfo{}, false
	}
	asn := payload.Data.ASNs[0].ASN
	if info, ok := knownASNs[asn]; ok {
		return info, true
	}
	holder := strings.TrimSpace(payload.Data.ASNs[0].Holder)
	if holder == "" {
		holder = "AS" + strconv.Itoa(asn)
	}
	return ISPInfo{
		ASN:      asn,
		Name:     truncateLabel(holder, 48),
		LabelFa:  truncateLabel(holder, 48),
		Country:  "ZZ",
		LineType: guessLineType(holder),
	}, true
}
