package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

const ispSubProfilesSettingKey = "ispSubProfiles"

// IspSubProfile defines per-ASN (or global ASN=0) client-side anti-DPI
// overrides (Fragment, UDP Noise, XMUX, FinalMask) dynamically injected into
// Xray JSON subscriptions based on the subscriber's detected ISP ASN.
type IspSubProfile struct {
	ID      string `json:"id"`
	ASN     int    `json:"asn"`     // 0 = global fallback profile
	Name    string `json:"name"`    // Human-readable label (e.g. "Strict Mobile DPI (AS197207)")
	Enabled bool   `json:"enabled"` // Whether active for dynamic injection

	FragmentEnabled  bool   `json:"fragmentEnabled"`
	FragmentPackets  string `json:"fragmentPackets"`  // e.g. "tlshello" or "1-3"
	FragmentLength   string `json:"fragmentLength"`   // e.g. "10-20"
	FragmentInterval string `json:"fragmentInterval"` // e.g. "10-20"

	NoiseEnabled bool   `json:"noiseEnabled"`
	NoiseType    string `json:"noiseType"`   // "rand" | "str" | "base64"
	NoisePacket  string `json:"noisePacket"` // e.g. "10-20"
	NoiseDelay   string `json:"noiseDelay"`  // e.g. "10-16"

	XmuxEnabled   bool   `json:"xmuxEnabled"`
	XmuxMaxConc   string `json:"xmuxMaxConc"`   // e.g. "8-16"
	XmuxCMaxReuse string `json:"xmuxCMaxReuse"` // e.g. "32-64"
	XmuxHMaxReq   string `json:"xmuxHMaxReq"`   // e.g. "600-900"

	FinalMaskJSON string `json:"finalMaskJson,omitempty"`
}

// GetIspSubProfiles loads all configured Per-ISP subscription profiles from the
// settings table. Missing or empty values safely return an empty slice.
func (s *IspHealthService) GetIspSubProfiles() ([]IspSubProfile, error) {
	db := database.GetDB()
	if db == nil {
		return []IspSubProfile{}, nil
	}
	var st model.Setting
	if err := db.Where("key = ?", ispSubProfilesSettingKey).First(&st).Error; err != nil {
		return []IspSubProfile{}, nil
	}
	raw := strings.TrimSpace(st.Value)
	if raw == "" {
		return []IspSubProfile{}, nil
	}
	var profiles []IspSubProfile
	if err := json.Unmarshal([]byte(raw), &profiles); err != nil {
		return []IspSubProfile{}, nil
	}
	if profiles == nil {
		return []IspSubProfile{}, nil
	}
	return profiles, nil
}

// SaveIspSubProfiles validates and persists the Per-ISP subscription profiles
// list losslessly in the settings table.
func (s *IspHealthService) SaveIspSubProfiles(profiles []IspSubProfile) ([]IspSubProfile, error) {
	cleaned := make([]IspSubProfile, 0, len(profiles))
	seenIDs := make(map[string]bool, len(profiles))

	for i, p := range profiles {
		if p.ASN < 0 {
			return nil, fmt.Errorf("invalid ASN %d: must be >= 0", p.ASN)
		}
		p.ID = strings.TrimSpace(p.ID)
		if p.ID == "" || seenIDs[p.ID] {
			p.ID = fmt.Sprintf("isp-prof-%d-%d", p.ASN, i+1)
		}
		seenIDs[p.ID] = true

		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			if p.ASN == 0 {
				p.Name = "Global Fallback Profile"
			} else {
				p.Name = fmt.Sprintf("AS%d Profile", p.ASN)
			}
		}

		p.FragmentPackets = strings.TrimSpace(p.FragmentPackets)
		p.FragmentLength = strings.TrimSpace(p.FragmentLength)
		p.FragmentInterval = strings.TrimSpace(p.FragmentInterval)
		if p.FragmentEnabled {
			if p.FragmentPackets == "" {
				p.FragmentPackets = "tlshello"
			}
			if p.FragmentLength == "" {
				p.FragmentLength = "10-20"
			}
			if p.FragmentInterval == "" {
				p.FragmentInterval = "10-20"
			}
		}

		p.NoiseType = strings.TrimSpace(p.NoiseType)
		p.NoisePacket = strings.TrimSpace(p.NoisePacket)
		p.NoiseDelay = strings.TrimSpace(p.NoiseDelay)
		if p.NoiseEnabled {
			switch p.NoiseType {
			case "rand", "str", "base64":
			default:
				p.NoiseType = "rand"
			}
			if p.NoisePacket == "" {
				p.NoisePacket = "10-20"
			}
			if p.NoiseDelay == "" {
				p.NoiseDelay = "10-16"
			}
		}

		p.XmuxMaxConc = strings.TrimSpace(p.XmuxMaxConc)
		p.XmuxCMaxReuse = strings.TrimSpace(p.XmuxCMaxReuse)
		p.XmuxHMaxReq = strings.TrimSpace(p.XmuxHMaxReq)

		p.FinalMaskJSON = strings.TrimSpace(p.FinalMaskJSON)
		if p.FinalMaskJSON != "" {
			var obj map[string]any
			if err := json.Unmarshal([]byte(p.FinalMaskJSON), &obj); err != nil || obj == nil {
				return nil, fmt.Errorf("profile %q has invalid FinalMask JSON object: %w", p.Name, err)
			}
		}

		cleaned = append(cleaned, p)
	}

	encoded, err := json.Marshal(cleaned)
	if err != nil {
		return nil, err
	}
	var settingSvc SettingService
	if err := settingSvc.saveSetting(ispSubProfilesSettingKey, string(encoded)); err != nil {
		return nil, err
	}
	return cleaned, nil
}

// ResolveIspSubProfile returns the best enabled profile for a subscriber ASN:
// exact ASN match takes priority over the global fallback (ASN == 0).
func ResolveIspSubProfile(profiles []IspSubProfile, asn int) *IspSubProfile {
	var fallback *IspSubProfile
	for i := range profiles {
		p := &profiles[i]
		if !p.Enabled {
			continue
		}
		if asn > 0 && p.ASN == asn {
			return p
		}
		if p.ASN == 0 && fallback == nil {
			fallback = p
		}
	}
	return fallback
}
