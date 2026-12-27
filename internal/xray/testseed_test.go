package xray

import (
	"encoding/json"
	"testing"
)

func TestParseVLESSTestseed_RejectsZeroRandomBounds(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want bool
	}{
		{"valid float64 slice", []any{float64(900), float64(500), float64(900), float64(256)}, true},
		{"valid json.Number slice", []any{json.Number("900"), json.Number("500"), json.Number("900"), json.Number("256")}, true},
		{"valid uint32 slice", []uint32{900, 500, 900, 256}, true},
		{"zero index 1 panics rand.Int", []any{float64(900), float64(0), float64(900), float64(256)}, false},
		{"zero index 3 panics rand.Int", []any{float64(900), float64(500), float64(900), float64(0)}, false},
		{"too short", []any{float64(900), float64(500), float64(900)}, false},
		{"negative value", []any{float64(-1), float64(500), float64(900), float64(256)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseVLESSTestseed(tc.in)
			if (got != nil) != tc.want {
				t.Fatalf("parseVLESSTestseed(%v) = %v, want non-nil=%v", tc.in, got, tc.want)
			}
		})
	}
}
