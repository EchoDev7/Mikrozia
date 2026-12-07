package routeros

import "testing"

func TestParseRouterOSPingTimeMs(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"18ms", 18, true},
		{"14ms230us", 14, true},
		{"750us", 1, true},
		{"timeout", 0, false},
		{"", 0, false},
	}
	for _, tc := range cases {
		got, ok := parseRouterOSPingTimeMs(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseRouterOSPingTimeMs(%q) = (%d, %v), want (%d, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
