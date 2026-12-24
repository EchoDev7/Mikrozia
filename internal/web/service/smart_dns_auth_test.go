package service

import (
	"context"
	"net"
	"path/filepath"
	"slices"
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database"
)

func TestSmartDnsDynamicAuth_Phase1AndPhase2EndToEnd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mikrozia_dyn_auth_test.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	svc := &SmartDnsService{ctrlPort: smartDnsDefaultCtrlPort}
	ctx := context.Background()

	// 1. Create a Magic Link token for a PS5 user.
	tok, err := svc.CreateAuthToken("Majid PS5 Home", 30)
	if err != nil {
		t.Fatalf("CreateAuthToken failed: %v", err)
	}
	if tok.ID == "" || len(tok.Token) < 32 || !tok.Enabled {
		t.Fatalf("unexpected token fields: %+v", tok)
	}

	// 2. Activate first home IP -> must immediately appear in EffectiveAllowedClients AND SNI Proxy!
	res1, err := svc.ActivateMagicToken(ctx, tok.Token, "5.120.10.20")
	if err != nil {
		t.Fatalf("ActivateMagicToken(first IP) failed: %v", err)
	}
	if !res1.Changed || res1.ActivatedIP != "5.120.10.20" {
		t.Fatalf("unexpected activate result: %+v", res1)
	}

	st := svc.GetSettings()
	eff := svc.EffectiveAllowedClients(st)
	if !slices.Contains(eff, "5.120.10.20") || !slices.Contains(eff, "127.0.0.1") {
		t.Fatalf("expected 5.120.10.20 and static 127.0.0.1 in EffectiveAllowedClients, got %v", eff)
	}
	if !svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.10.20"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to immediately allow activated Magic Link IP 5.120.10.20")
	}

	// 3. Simulate modem reboot (IP changes to 5.120.99.88) -> old IP must be revoked immediately!
	res2, err := svc.ActivateMagicToken(ctx, tok.Token, "5.120.99.88")
	if err != nil {
		t.Fatalf("ActivateMagicToken(rotated IP) failed: %v", err)
	}
	if !res2.Changed || res2.PreviousIP != "5.120.10.20" || res2.ActivatedIP != "5.120.99.88" {
		t.Fatalf("unexpected rotated result: %+v", res2)
	}
	eff = svc.EffectiveAllowedClients(st)
	if slices.Contains(eff, "5.120.10.20") {
		t.Fatalf("expected old IP 5.120.10.20 to be revoked after rotation, got %v", eff)
	}
	if !slices.Contains(eff, "5.120.99.88") {
		t.Fatalf("expected new IP 5.120.99.88 in EffectiveAllowedClients, got %v", eff)
	}
	if svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.10.20"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to reject rotated-out IP 5.120.10.20")
	}
	if !svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.99.88"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to allow rotated-in IP 5.120.99.88")
	}

	// 4. Disable token -> must revoke IP and reject re-activation.
	if err := svc.ToggleAuthToken(ctx, tok.ID, false); err != nil {
		t.Fatalf("ToggleAuthToken(false) failed: %v", err)
	}
	if svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.99.88"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to reject IP after token was disabled")
	}
	if _, err := svc.ActivateMagicToken(ctx, tok.Token, "5.120.99.88"); err == nil {
		t.Fatal("expected disabled token activation to fail")
	}
	if _, err := svc.ActivateMagicToken(ctx, "invalid-token-00000000000000000000", "5.120.99.88"); err == nil {
		t.Fatal("expected invalid token activation to fail")
	}

	// 5. Re-enable and then delete token -> must cleanly remove from state and allowlist.
	if err := svc.ToggleAuthToken(ctx, tok.ID, true); err != nil {
		t.Fatalf("ToggleAuthToken(true) failed: %v", err)
	}
	if !svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.99.88"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to allow IP again after token re-enabled")
	}
	if err := svc.DeleteAuthToken(ctx, tok.ID); err != nil {
		t.Fatalf("DeleteAuthToken failed: %v", err)
	}
	if svc.getSniProxy().isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.99.88"), Port: 50000}) {
		t.Fatal("expected SNI Proxy to reject IP after token deletion")
	}
	if len(svc.GetDynamicAuth().Tokens) != 0 {
		t.Fatalf("expected 0 tokens after deletion")
	}
}

func TestSmartDnsPresets_CatalogIntegrity(t *testing.T) {
	presets := GetSmartDnsPresets()
	if len(presets) < 11 {
		t.Fatalf("expected at least 11 curated Smart DNS service packs, got %d", len(presets))
	}
	seenID := make(map[string]bool)
	validCats := map[string]bool{"console": true, "gaming": true, "ai_dev": true, "streaming": true}
	for _, p := range presets {
		if p.ID == "" || seenID[p.ID] {
			t.Fatalf("duplicate or empty preset ID: %q", p.ID)
		}
		seenID[p.ID] = true
		if !validCats[p.Category] {
			t.Fatalf("invalid category %q on preset %s", p.Category, p.ID)
		}
		if p.NameEn == "" || p.NameFa == "" || p.DescEn == "" || p.DescFa == "" {
			t.Fatalf("missing bilingual metadata on preset %s", p.ID)
		}
		if len(p.Domains) == 0 {
			t.Fatalf("preset %s has no domains", p.ID)
		}
	}
}
