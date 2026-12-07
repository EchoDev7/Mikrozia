package insight

import (
	"testing"
	"time"
)

func TestResolver_BuiltinIranianISPs(t *testing.T) {
	r := NewResolver()

	cases := []struct {
		ip       string
		wantASN  int
		wantLine string
	}{
		{"5.115.10.20", 197207, "mobile"},   // MCI
		{"5.122.44.88", 44244, "mobile"},    // IranCell
		{"2.180.12.34", 58224, "fixed"},     // TCI
		{"94.182.10.5", 31549, "fixed"},     // Shatel
		{"46.225.10.2", 43754, "fixed"},     // Asiatech
		{"13.49.5.18", 16509, "datacenter"}, // AWS Stockholm
		{"172.16.10.2", 0, "private"},       // Container private IP
	}
	for _, tc := range cases {
		got := r.Lookup(tc.ip)
		if got.ASN != tc.wantASN || got.LineType != tc.wantLine {
			t.Errorf("Lookup(%q) = (ASN=%d, LineType=%q, Name=%q), want (ASN=%d, LineType=%q)",
				tc.ip, got.ASN, got.LineType, got.Name, tc.wantASN, tc.wantLine)
		}
	}
}

func TestComputeScore(t *testing.T) {
	// Insufficient samples (<3)
	ins := ComputeScore(MetricsInput{Samples: 2, HealthySamples: 2})
	if ins.Status != StatusInsufficient {
		t.Fatalf("expected insufficient for 2 samples, got %s", ins.Status)
	}

	// Healthy path
	ok := ComputeScore(MetricsInput{Samples: 20, HealthySamples: 19, UnrepliedSamples: 0, EarlyDropSamples: 1})
	if ok.Status != StatusHealthy || ok.Score < 90 {
		t.Fatalf("expected healthy >=90, got %+v", ok)
	}

	// Blocked UDP/TCP path (high unreplied + switch-away)
	bad := ComputeScore(MetricsInput{Samples: 20, HealthySamples: 2, UnrepliedSamples: 15, EarlyDropSamples: 3, SwitchAwayCount: 8})
	if bad.Status != StatusBlocked || bad.Score >= 45 {
		t.Fatalf("expected blocked <45, got %+v", bad)
	}
}

func TestSwitchAwayTracker(t *testing.T) {
	tr := NewSwitchAwayTracker(30 * time.Second)
	t0 := time.Date(2026, 12, 7, 21, 0, 0, 0, time.UTC)
	mci := knownASNs[197207]

	if ev := tr.Observe("user1", 1, 443, mci, t0); ev != nil {
		t.Fatalf("expected nil on first observation, got %+v", ev)
	}
	// User switches from inbound 1 -> inbound 5 within 12 seconds.
	ev := tr.Observe("user1", 5, 8443, mci, t0.Add(12*time.Second))
	if ev == nil || ev.AbandonedInboundID != 1 || ev.NewInboundID != 5 || ev.ISP.ASN != 197207 {
		t.Fatalf("expected switch-away from 1->5 on MCI, got %+v", ev)
	}
	// Switching after window (>30s) should NOT count as switch-away.
	if ev2 := tr.Observe("user1", 7, 2083, mci, t0.Add(2*time.Minute)); ev2 != nil {
		t.Fatalf("expected nil after window expiry, got %+v", ev2)
	}
}
