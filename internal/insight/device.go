package insight

import (
	"regexp"
	"strings"
)

// ClientDeviceInfo captures a detected client application + device/OS profile
// observed from subscription headers or User-Agent strings (including apps
// that do not send X-HWID).
type ClientDeviceInfo struct {
	App         string `json:"app,omitempty"`
	DeviceModel string `json:"deviceModel,omitempty"`
	DeviceOs    string `json:"deviceOs,omitempty"`
	OsVersion   string `json:"osVersion,omitempty"`
	LastSeen    int64  `json:"lastSeen"`
}

var (
	reAndroidUA = regexp.MustCompile(`(?i)Android\s+([0-9]+(?:\.[0-9]+)*)`)
	reIOSUA     = regexp.MustCompile(`(?i)(?:iPhone OS|CPU OS|iOS)[/\s]+([0-9]+(?:[._][0-9]+)*)`)
	reSamsungSM = regexp.MustCompile(`\b(SM-[A-Z0-9]{4,10})\b`)
	rePixelUA   = regexp.MustCompile(`\b(Pixel\s+[0-9a-zA-Z]+(?:\s+(?:Pro|XL|a))?)\b`)
)

// appleModelNames maps common Apple hardware identifiers reported in
// X-Device-Model headers to human-readable marketing names.
var appleModelNames = map[string]string{
	"iPhone12,1": "iPhone 11",
	"iPhone12,3": "iPhone 11 Pro",
	"iPhone12,5": "iPhone 11 Pro Max",
	"iPhone12,8": "iPhone SE (2nd gen)",
	"iPhone13,1": "iPhone 12 mini",
	"iPhone13,2": "iPhone 12",
	"iPhone13,3": "iPhone 12 Pro",
	"iPhone13,4": "iPhone 12 Pro Max",
	"iPhone14,2": "iPhone 13 Pro",
	"iPhone14,3": "iPhone 13 Pro Max",
	"iPhone14,4": "iPhone 13 mini",
	"iPhone14,5": "iPhone 13",
	"iPhone14,6": "iPhone SE (3rd gen)",
	"iPhone14,7": "iPhone 14",
	"iPhone14,8": "iPhone 14 Plus",
	"iPhone15,2": "iPhone 14 Pro",
	"iPhone15,3": "iPhone 14 Pro Max",
	"iPhone15,4": "iPhone 15",
	"iPhone15,5": "iPhone 15 Plus",
	"iPhone16,1": "iPhone 15 Pro",
	"iPhone16,2": "iPhone 15 Pro Max",
	"iPhone17,1": "iPhone 16 Pro",
	"iPhone17,2": "iPhone 16 Pro Max",
	"iPhone17,3": "iPhone 16",
	"iPhone17,4": "iPhone 16 Plus",
	"iPhone17,5": "iPhone 16e",
}

// HumanizeDeviceModel converts raw hardware identifiers (such as Apple
// "iPhone13,4" or Samsung "SM-S918B") into cleaner display names while
// preserving unknown model strings unchanged.
func HumanizeDeviceModel(raw string) string {
	m := strings.TrimSpace(raw)
	if m == "" {
		return ""
	}
	if pretty, ok := appleModelNames[m]; ok {
		return pretty
	}
	upper := strings.ToUpper(m)
	if strings.HasPrefix(upper, "SM-") {
		return "Samsung " + upper
	}
	return m
}

// ParseDeviceFromHeaders extracts app, OS, OS version, and device model from
// subscription request headers (X-Device-OS, X-Ver-OS, X-Device-Model) and
// falls back to User-Agent parsing for apps that do not send HWID headers.
func ParseDeviceFromHeaders(ua, deviceOS, osVersion, deviceModel string) ClientDeviceInfo {
	info := ClientDeviceInfo{
		App:         ParseClientApp(ua),
		DeviceOs:    normalizeDeviceOS(deviceOS),
		OsVersion:   strings.TrimSpace(osVersion),
		DeviceModel: HumanizeDeviceModel(deviceModel),
	}
	lower := toLowerASCII(ua)

	// Infer OS from User-Agent if X-Device-OS was omitted.
	if info.DeviceOs == "" {
		switch {
		case containsASCII(lower, "android"):
			info.DeviceOs = "Android"
		case containsASCII(lower, "iphone") || containsASCII(lower, "ipad") || containsASCII(lower, "ios") || containsASCII(lower, "darwin"):
			info.DeviceOs = "iOS"
		case containsASCII(lower, "windows"):
			info.DeviceOs = "Windows"
		case containsASCII(lower, "macintosh") || containsASCII(lower, "macos") || containsASCII(lower, "mac os"):
			info.DeviceOs = "macOS"
		case containsASCII(lower, "linux"):
			info.DeviceOs = "Linux"
		}
	}

	// Infer OS from single-platform VPN clients when UA carries no OS token.
	if info.DeviceOs == "" {
		switch info.App {
		case "v2rayNG", "NekoBox", "sing-box Android", "MahsaNG":
			info.DeviceOs = "Android"
		case "Shadowrocket", "Streisand", "FoXray", "sing-box iOS", "Loon", "Stash", "Quantumult X", "FairVPN":
			info.DeviceOs = "iOS"
		case "v2rayN":
			info.DeviceOs = "Windows"
		}
	}

	// Extract OS version from User-Agent if X-Ver-OS was omitted.
	if info.OsVersion == "" && ua != "" {
		if m := reAndroidUA.FindStringSubmatch(ua); len(m) == 2 {
			info.OsVersion = m[1]
		} else if m := reIOSUA.FindStringSubmatch(ua); len(m) == 2 {
			info.OsVersion = strings.ReplaceAll(m[1], "_", ".")
		}
	}

	// Extract device model from User-Agent if X-Device-Model was omitted.
	if info.DeviceModel == "" && ua != "" {
		if m := reSamsungSM.FindStringSubmatch(ua); len(m) == 2 {
			info.DeviceModel = HumanizeDeviceModel(m[1])
		} else if m := rePixelUA.FindStringSubmatch(ua); len(m) == 2 {
			info.DeviceModel = strings.TrimSpace(m[1])
		} else if containsASCII(lower, "samsung") {
			info.DeviceModel = "Samsung"
		} else if containsASCII(lower, "ipad") {
			info.DeviceModel = "iPad"
		} else if containsASCII(lower, "iphone") {
			info.DeviceModel = "iPhone"
		}
	}

	return info
}

func normalizeDeviceOS(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	switch toLowerASCII(s) {
	case "ios":
		return "iOS"
	case "android":
		return "Android"
	case "macos", "osx", "darwin":
		return "macOS"
	case "windows", "win", "win32", "win64":
		return "Windows"
	case "linux":
		return "Linux"
	default:
		return s
	}
}
