package service

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/config"
)

const (
	subThemesDirName = "sub_templates"
	maxSubThemeBytes = 512 * 1024 // 512 KB
)

var validSubThemeNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

// SubThemeInfo describes a saved custom subscription page template inside the
// persistent data mount (<DBFolder>/sub_templates/<name>/).
type SubThemeInfo struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
	UpdatedAt int64  `json:"updatedAt"`
}

// SubThemeListResponse is returned by GET /panel/api/setting/subThemes.
type SubThemeListResponse struct {
	RootDir string         `json:"rootDir"`
	Themes  []SubThemeInfo `json:"themes"`
}

// SubThemeContent is returned by GET /panel/api/setting/subThemes/content.
type SubThemeContent struct {
	Name string `json:"name"`
	Path string `json:"path"`
	HTML string `json:"html"`
}

// SubThemePreviewResponse is returned by POST /panel/api/setting/subThemes/preview.
type SubThemePreviewResponse struct {
	RenderedHTML string `json:"renderedHtml"`
}

// SubThemeService manages custom subscription HTML templates under the persistent
// Mikrozia data mount so themes survive RouterOS container updates.
type SubThemeService struct{}

// RootDir returns the persistent directory where custom subscription themes are stored
// (e.g. /etc/x-ui/sub_templates on RouterOS Container).
func (s *SubThemeService) RootDir() string {
	return filepath.Join(config.GetDBFolderPath(), subThemesDirName)
}

func validateSubThemeName(raw string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if !validSubThemeNameRe.MatchString(name) {
		return "", fmt.Errorf("invalid theme name %q: use 1-48 lowercase letters, digits, '-' or '_'", raw)
	}
	return name, nil
}

func (s *SubThemeService) resolveThemeDir(name string) (string, error) {
	cleanName, err := validateSubThemeName(name)
	if err != nil {
		return "", err
	}
	root := filepath.Clean(s.RootDir())
	target := filepath.Clean(filepath.Join(root, cleanName))
	if target == root || !strings.HasPrefix(target, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid theme path")
	}
	return target, nil
}

func validateSubThemeHTML(html string) error {
	if strings.TrimSpace(html) == "" {
		return fmt.Errorf("theme HTML must not be empty")
	}
	if len(html) > maxSubThemeBytes {
		return fmt.Errorf("theme HTML exceeds maximum size (%d KB)", maxSubThemeBytes/1024)
	}
	if _, err := template.New("sub").Parse(html); err != nil {
		return fmt.Errorf("Go html/template syntax error: %w", err)
	}
	return nil
}

// List returns all valid custom theme directories under RootDir().
func (s *SubThemeService) List() (*SubThemeListResponse, error) {
	root := s.RootDir()
	res := &SubThemeListResponse{
		RootDir: root,
		Themes:  []SubThemeInfo{},
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return res, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !validSubThemeNameRe.MatchString(name) {
			continue
		}
		dirPath := filepath.Join(root, name)
		var foundFile string
		var info os.FileInfo
		for _, candidate := range []string{"index.html", "sub.html"} {
			if fi, statErr := os.Stat(filepath.Join(dirPath, candidate)); statErr == nil && !fi.IsDir() {
				foundFile = candidate
				info = fi
				break
			}
		}
		if foundFile == "" || info == nil {
			continue
		}
		res.Themes = append(res.Themes, SubThemeInfo{
			Name:      name,
			Path:      dirPath + "/",
			FileName:  foundFile,
			SizeBytes: info.Size(),
			UpdatedAt: info.ModTime().Unix(),
		})
	}
	sort.Slice(res.Themes, func(i, j int) bool {
		return res.Themes[i].Name < res.Themes[j].Name
	})
	return res, nil
}

// GetContent reads the HTML file of a named theme.
func (s *SubThemeService) GetContent(name string) (*SubThemeContent, error) {
	dirPath, err := s.resolveThemeDir(name)
	if err != nil {
		return nil, err
	}
	for _, candidate := range []string{"index.html", "sub.html"} {
		data, readErr := os.ReadFile(filepath.Join(dirPath, candidate))
		if readErr == nil {
			return &SubThemeContent{
				Name: filepath.Base(dirPath),
				Path: dirPath + "/",
				HTML: string(data),
			}, nil
		}
	}
	return nil, fmt.Errorf("theme %q not found", name)
}

// Save validates and writes <RootDir>/<name>/index.html atomically.
func (s *SubThemeService) Save(name, html string) (*SubThemeInfo, error) {
	dirPath, err := s.resolveThemeDir(name)
	if err != nil {
		return nil, err
	}
	if err := validateSubThemeHTML(html); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create theme directory: %w", err)
	}
	targetFile := filepath.Join(dirPath, "index.html")
	tmpFile := targetFile + ".tmp"
	if err := os.WriteFile(tmpFile, []byte(html), 0o644); err != nil {
		return nil, fmt.Errorf("failed to write theme file: %w", err)
	}
	if err := os.Rename(tmpFile, targetFile); err != nil {
		_ = os.Remove(tmpFile)
		return nil, fmt.Errorf("failed to finalize theme file: %w", err)
	}
	// Remove legacy sub.html if present so index.html is unambiguous.
	_ = os.Remove(filepath.Join(dirPath, "sub.html"))

	return &SubThemeInfo{
		Name:      filepath.Base(dirPath),
		Path:      dirPath + "/",
		FileName:  "index.html",
		SizeBytes: int64(len(html)),
		UpdatedAt: time.Now().Unix(),
	}, nil
}

// Delete removes a managed theme directory under RootDir().
func (s *SubThemeService) Delete(name string) (string, error) {
	dirPath, err := s.resolveThemeDir(name)
	if err != nil {
		return "", err
	}
	if _, statErr := os.Stat(dirPath); os.IsNotExist(statErr) {
		return "", fmt.Errorf("theme %q not found", name)
	}
	if err := os.RemoveAll(dirPath); err != nil {
		return "", fmt.Errorf("failed to delete theme: %w", err)
	}
	return dirPath + "/", nil
}

// RenderPreview executes the provided Go html/template with realistic sample
// subscription data so operators can verify the exact rendered output safely.
func (s *SubThemeService) RenderPreview(html, lang string) (*SubThemePreviewResponse, error) {
	if err := validateSubThemeHTML(html); err != nil {
		return nil, err
	}
	tmpl, err := template.New("sub").Parse(html)
	if err != nil {
		return nil, fmt.Errorf("Go html/template syntax error: %w", err)
	}

	now := time.Now()
	isEn := strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "en")
	announce := "به سرویس ما خوش آمدید. برای دریافت آخرین سرورها لینک اشتراک را به\u200cروزرسانی کنید."
	datepicker := "jalali"
	subTitle := "اشتراک نمونه — Mikrozia"
	if isEn {
		announce = "Welcome! Refresh your subscription periodically for the latest nodes."
		datepicker = "gregorian"
		subTitle = "Mikrozia VPN — Demo User"
	}

	sample := map[string]any{
		"sId":           "demo-sub-8f2a9c41",
		"enabled":       true,
		"isOnline":      true,
		"download":      "12.40 GB",
		"upload":        "3.60 GB",
		"total":         "50.00 GB",
		"used":          "16.00 GB",
		"remained":      "34.00 GB",
		"expire":        now.Add(18 * 24 * time.Hour).Unix(),
		"lastOnline":    now.Add(-2 * time.Minute).UnixMilli(),
		"downloadByte":  int64(13314398617),
		"uploadByte":    int64(3865470566),
		"totalByte":     int64(53687091200),
		"subUrl":        "https://sub.example.com:2096/sub/demo-sub-8f2a9c41",
		"subJsonUrl":    "https://sub.example.com:2096/json/demo-sub-8f2a9c41",
		"subClashUrl":   "https://sub.example.com:2096/clash/demo-sub-8f2a9c41",
		"subTitle":      subTitle,
		"subSupportUrl": "https://t.me/mikrozia_support",
		"subUpdates":    12,
		"links": []string{
			"vless://11111111-2222-3333-4444-555555555555@de.example.com:443?security=reality&type=tcp#Germany-Reality",
			"vless://11111111-2222-3333-4444-555555555555@nl.example.com:443?security=reality&type=tcp#Netherlands-Reality",
		},
		"emails":     []string{"demo@example.com", "demo@example.com"},
		"announce":   announce,
		"datepicker": datepicker,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, sample); err != nil {
		return nil, fmt.Errorf("template execution error: %w", err)
	}
	return &SubThemePreviewResponse{RenderedHTML: buf.String()}, nil
}
