package sub

import (
	"bytes"
	"strings"
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

func TestInjectCustomThemeFeedbackWidget(t *testing.T) {
	t.Run("injects before closing body tag", func(t *testing.T) {
		raw := []byte(`<!doctype html><html dir="rtl" lang="fa"><body><main>Aurora</main></body></html>`)
		out := injectCustomThemeFeedbackWidget(raw)
		if !bytes.Contains(out, []byte(`id="mkz-fb-btn"`)) {
			t.Fatalf("expected feedback button to be injected")
		}
		if !bytes.Contains(out, []byte(`'/feedback'`)) {
			t.Fatalf("expected /feedback endpoint call to be injected")
		}
		if !strings.HasSuffix(string(out), "</body></html>") {
			t.Fatalf("expected closing body/html tags to remain at end")
		}
	})

	t.Run("skips when custom theme already handles feedback", func(t *testing.T) {
		raw := []byte(`<html><body><button onclick="fetch('/feedback')">Custom</button></body></html>`)
		out := injectCustomThemeFeedbackWidget(raw)
		if !bytes.Equal(raw, out) {
			t.Fatalf("expected custom theme with /feedback to be untouched")
		}
	})

	t.Run("no-op when body tag missing", func(t *testing.T) {
		raw := []byte(`<div>fragment</div>`)
		out := injectCustomThemeFeedbackWidget(raw)
		if !bytes.Equal(raw, out) {
			t.Fatalf("expected fragment without </body> to be untouched")
		}
	})
}

func TestSortSubConfigEntriesPreservesIspHealthOrder(t *testing.T) {
	// Endpoints arrived in ISP-Health + Diversity order: id=17 (Sweden TCP), id=1 (US TCP), id=16 (Sweden UDP)
	// even though their DB sortIndex/id order would put id=1 first.
	entries := []subConfigEntry{
		{kind: 0, sortIndex: 0, id: 17},
		{kind: 0, sortIndex: 0, id: 1},
		{kind: 0, sortIndex: 0, id: 16},
		{kind: 1, sortIndex: -1000000, id: 0}, // Auto Smart balancer
		{kind: 1, sortIndex: 5, id: 2},        // Custom balancer
	}

	got := sortSubConfigEntries(append([]subConfigEntry(nil), entries...), true)
	wantOrder := []struct {
		kind int
		id   int
	}{
		{1, 0},  // Auto Smart first
		{0, 17}, // #1 ISP Health
		{0, 1},  // #2 Diversity-Aware backup
		{0, 16}, // #3
		{1, 2},  // Custom balancer after endpoints
	}
	if len(got) != len(wantOrder) {
		t.Fatalf("len=%d want %d", len(got), len(wantOrder))
	}
	for i, w := range wantOrder {
		if got[i].kind != w.kind || got[i].id != w.id {
			t.Fatalf("slot %d = (kind=%d,id=%d), want (kind=%d,id=%d)", i, got[i].kind, got[i].id, w.kind, w.id)
		}
	}

	// Legacy mode (ispHealthSort=false) still sorts endpoints by (sortIndex, id).
	legacy := sortSubConfigEntries(append([]subConfigEntry(nil), entries...), false)
	if legacy[0].kind != 1 || legacy[0].id != 0 {
		t.Fatalf("legacy[0] = (kind=%d,id=%d), want Auto Smart", legacy[0].kind, legacy[0].id)
	}
	if legacy[1].id != 1 || legacy[2].id != 16 || legacy[3].id != 17 {
		t.Fatalf("legacy endpoint ids = [%d,%d,%d], want [1,16,17]", legacy[1].id, legacy[2].id, legacy[3].id)
	}
}

func TestGenRemarkBestBadgeSuffixPreservesLeadingFlag(t *testing.T) {
	svc := &SubService{
		ispBestBadge:  true,
		ispBestRemark: "🇸🇪 Hysteria2-UDP-443",
	}
	ib := &model.Inbound{Remark: "🇸🇪 Hysteria2-UDP-443"}
	got := svc.genRemark(ib, "", "", "")
	if got != "🇸🇪 Hysteria2-UDP-443 ⭐" {
		t.Fatalf("genRemark = %q, want %q", got, "🇸🇪 Hysteria2-UDP-443 ⭐")
	}
}
