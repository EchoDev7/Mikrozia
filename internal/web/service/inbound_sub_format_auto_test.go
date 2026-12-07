package service

import (
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

func TestEnsureSubscriptionFormatsForProtocol(t *testing.T) {
	setupSettingTestDB(t)
	ss := &SettingService{}

	// Standard share-link protocols should leave JSON and Clash disabled.
	ensureSubscriptionFormatsForProtocol(model.VLESS)
	if v, err := ss.GetSubJsonEnable(); err != nil || v {
		t.Fatalf("VLESS should not auto-enable subJsonEnable, got %v err=%v", v, err)
	}
	if v, err := ss.GetSubClashEnable(); err != nil || v {
		t.Fatalf("VLESS should not auto-enable subClashEnable, got %v err=%v", v, err)
	}

	// MASQUE requires JSON subscription + auto-detect.
	ensureSubscriptionFormatsForProtocol(model.MASQUE)
	if v, err := ss.GetSubJsonEnable(); err != nil || !v {
		t.Fatalf("MASQUE should auto-enable subJsonEnable, got %v err=%v", v, err)
	}
	if v, err := ss.GetSubJsonAutoDetect(); err != nil || !v {
		t.Fatalf("MASQUE should auto-enable subJsonAutoDetect, got %v err=%v", v, err)
	}
	if v, err := ss.GetSubClashEnable(); err != nil || v {
		t.Fatalf("MASQUE should not auto-enable subClashEnable, got %v err=%v", v, err)
	}

	// AmneziaWG / WireGuard / TUIC require Clash YAML + auto-detect for Clash/Karing clients.
	ensureSubscriptionFormatsForProtocol(model.AmneziaWG)
	if v, err := ss.GetSubClashEnable(); err != nil || !v {
		t.Fatalf("AmneziaWG should auto-enable subClashEnable, got %v err=%v", v, err)
	}
	if v, err := ss.GetSubClashAutoDetect(); err != nil || !v {
		t.Fatalf("AmneziaWG should auto-enable subClashAutoDetect, got %v err=%v", v, err)
	}
}
