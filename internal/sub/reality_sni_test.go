package sub

import "testing"

func TestApplyShareRealityParamsPrefersPrimarySNI(t *testing.T) {
	stream := map[string]any{
		"realitySettings": map[string]any{
			"serverNames": []any{
				"aws.amazon.com",
				"1.aws-lbr.amazonaws.com",
				"amazonaws-china.com",
			},
			"shortIds": []any{"abcd1234"},
			"settings": map[string]any{
				"publicKey":   "test-public-key",
				"fingerprint": "chrome",
				"spiderX":     "/seed",
			},
		},
	}

	for i := 0; i < 20; i++ {
		params := map[string]string{}
		applyShareRealityParams(stream, params, "client-key")
		if params["sni"] != "aws.amazon.com" {
			t.Fatalf("iteration %d: expected primary sni aws.amazon.com, got %q", i, params["sni"])
		}
	}
}

func TestSubJsonRealityPrefersPrimarySNI(t *testing.T) {
	s := &SubJsonService{}
	rData := map[string]any{
		"serverNames": []any{
			"",
			"aws.amazon.com",
			"1.aws-lbr.amazonaws.com",
		},
		"shortIds": []any{"abcd1234"},
		"settings": map[string]any{
			"publicKey":   "test-public-key",
			"fingerprint": "chrome",
			"spiderX":     "/seed",
		},
	}

	for i := 0; i < 20; i++ {
		got := s.realityData(rData, "client-key")
		if got["serverName"] != "aws.amazon.com" {
			t.Fatalf("iteration %d: expected primary serverName aws.amazon.com, got %v", i, got["serverName"])
		}
	}
}
