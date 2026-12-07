package insight

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadIP2ASNAutoGzip(t *testing.T) {
	dir := t.TempDir()
	gzPath := filepath.Join(dir, "ip2asn-v4.tsv.gz")
	f, err := os.Create(gzPath)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	_, _ = gz.Write([]byte("198.51.100.0\t198.51.100.255\t64512\tDE\tTEST-CUSTOM-ISP\n"))
	_ = gz.Close()
	_ = f.Close()

	r := NewResolver()
	if err := r.LoadIP2ASNAuto(gzPath); err != nil {
		t.Fatalf("LoadIP2ASNAuto failed: %v", err)
	}
	if !r.ExternalLoaded() {
		t.Fatalf("expected ExternalLoaded() == true")
	}
	info := r.Lookup("198.51.100.42")
	if info.ASN != 64512 || info.Name != "TEST-CUSTOM-ISP" || info.Country != "DE" {
		t.Fatalf("unexpected lookup result: %+v", info)
	}
	// Built-in Iranian CIDRs must remain intact after external load.
	mci := r.Lookup("5.112.10.20")
	if mci.ASN != 197207 {
		t.Fatalf("expected built-in MCI ASN 197207 to stay intact, got %+v", mci)
	}

	// Verify IPv6 gzip loading & lookup too.
	gz6Path := filepath.Join(dir, "ip2asn-v6.tsv.gz")
	f6, err := os.Create(gz6Path)
	if err != nil {
		t.Fatal(err)
	}
	gz6 := gzip.NewWriter(f6)
	_, _ = gz6.Write([]byte("2001:db8:100::\t2001:db8:100:ffff:ffff:ffff:ffff:ffff\t197207\tIR\tMCI-IPV6\n"))
	_ = gz6.Close()
	_ = f6.Close()
	if err := r.LoadIP2ASNV6Auto(gz6Path); err != nil {
		t.Fatalf("LoadIP2ASNV6Auto failed: %v", err)
	}
	v6Info := r.Lookup("2001:db8:100::42")
	if v6Info.ASN != 197207 || v6Info.Country != "IR" {
		t.Fatalf("expected IPv6 MCI lookup, got %+v", v6Info)
	}
}

func TestEventStoreAndSubFetchRetry(t *testing.T) {
	es := NewEventStore()
	isp := ISPInfo{ASN: 197207, Name: "MCI (Hamrah-e Aval)", Country: "IR", LineType: "mobile"}
	now := time.Now()

	if es.ObserveSubFetch("5.112.1.2", "sub1", "Happ/2.3.1 (iOS)", isp, now) {
		t.Fatalf("1st fetch should not trigger retry")
	}
	if es.ObserveSubFetch("5.112.1.2", "sub1", "Happ/2.3.1 (iOS)", isp, now.Add(20*time.Second)) {
		t.Fatalf("2nd fetch should not trigger retry")
	}
	if !es.ObserveSubFetch("5.112.1.2", "sub1", "Happ/2.3.1 (iOS)", isp, now.Add(45*time.Second)) {
		t.Fatalf("3rd fetch within 5m should trigger sub_retry signal")
	}
	if app := es.LookupClientApp("5.112.1.2"); app != "Happ" {
		t.Fatalf("expected detected client app Happ, got %q", app)
	}

	es.Record(ConnectionEvent{
		Timestamp:   now.Unix(),
		NodeId:      0,
		NodeName:    "Local",
		InboundId:   7,
		Port:        443,
		Protocol:    "vless",
		ASN:         197207,
		ISPName:     isp.Name,
		ClientEmail: "alice",
		ClientIP:    "5.112.1.2",
		Signal:      "healthy",
		Bytes:       12345,
	})
	evs := es.Query(0, 7, 197207, "", 24, 10)
	if len(evs) != 1 || evs[0].ClientApp != "Happ" || evs[0].ClientEmail != "alice" {
		t.Fatalf("expected enriched event with Happ app, got %+v", evs)
	}
}
