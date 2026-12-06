package service

import (
	"strings"
	"testing"
)

func TestSubThemeServiceLifecycleAndValidation(t *testing.T) {
	t.Setenv("XUI_DB_FOLDER", t.TempDir())
	svc := &SubThemeService{}

	// Empty initially.
	list, err := svc.List()
	if err != nil {
		t.Fatalf("List empty: %v", err)
	}
	if len(list.Themes) != 0 {
		t.Fatalf("expected 0 themes, got %d", len(list.Themes))
	}

	// Reject path traversal & invalid names.
	for _, bad := range []string{"", "../escape", "a/b", ".hidden", "Upper Case"} {
		if _, err := svc.Save(bad, "<html>{{ .subTitle }}</html>"); err == nil {
			t.Fatalf("expected error for invalid theme name %q", bad)
		}
	}

	// Reject invalid Go html/template syntax.
	if _, err := svc.Save("broken", "<html>{{ if .enabled }}missing end</html>"); err == nil {
		t.Fatalf("expected template syntax error")
	}

	// Reject oversized HTML.
	if _, err := svc.Save("huge", strings.Repeat("a", maxSubThemeBytes+1)); err == nil {
		t.Fatalf("expected size limit error")
	}

	// Save valid theme.
	html := "<!doctype html><html><body><h1>{{ .subTitle }}</h1><p>{{ .used }} / {{ .total }}</p></body></html>"
	info, err := svc.Save("my-dark-theme", html)
	if err != nil {
		t.Fatalf("Save valid theme: %v", err)
	}
	if info.Name != "my-dark-theme" || !strings.HasSuffix(info.Path, "/sub_templates/my-dark-theme/") {
		t.Fatalf("unexpected saved info: %+v", info)
	}

	// List & GetContent.
	list, err = svc.List()
	if err != nil || len(list.Themes) != 1 || list.Themes[0].Name != "my-dark-theme" {
		t.Fatalf("unexpected List after Save: err=%v list=%+v", err, list)
	}
	content, err := svc.GetContent("my-dark-theme")
	if err != nil || content.HTML != html {
		t.Fatalf("GetContent mismatch: err=%v content=%+v", err, content)
	}

	// RenderPreview executes Go template with sample data (both en & fa).
	preview, err := svc.RenderPreview(html, "en")
	if err != nil {
		t.Fatalf("RenderPreview: %v", err)
	}
	if !strings.Contains(preview.RenderedHTML, "Mikrozia VPN") || !strings.Contains(preview.RenderedHTML, "16.00 GB / 50.00 GB") {
		t.Fatalf("unexpected preview output: %s", preview.RenderedHTML)
	}

	// Delete removes the theme cleanly.
	deletedPath, err := svc.Delete("my-dark-theme")
	if err != nil || deletedPath != info.Path {
		t.Fatalf("Delete failed: err=%v path=%q", err, deletedPath)
	}
	list, err = svc.List()
	if err != nil || len(list.Themes) != 0 {
		t.Fatalf("expected 0 themes after delete: err=%v list=%+v", err, list)
	}
}
