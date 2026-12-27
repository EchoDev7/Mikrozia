package runtime

import (
	"errors"
	"net/http"
	"testing"
)

func TestNoCrossHostRedirect_BlocksDowngradeAndCrossHost(t *testing.T) {
	mk := func(raw string) *http.Request {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, raw, nil)
		if err != nil {
			t.Fatalf("NewRequest(%q): %v", raw, err)
		}
		return req
	}

	// Same host HTTPS -> HTTPS is allowed.
	if err := NoCrossHostRedirect(mk("https://node.example:2053/b"), []*http.Request{mk("https://node.example:2053/a")}); err != nil {
		t.Fatalf("expected same-host https redirect to pass, got %v", err)
	}
	// HTTPS -> HTTP downgrade must be refused.
	if err := NoCrossHostRedirect(mk("http://node.example:2053/b"), []*http.Request{mk("https://node.example:2053/a")}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("expected https->http downgrade to return ErrUseLastResponse, got %v", err)
	}
	// Cross-host redirect must be refused.
	if err := NoCrossHostRedirect(mk("https://evil.example:2053/b"), []*http.Request{mk("https://node.example:2053/a")}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("expected cross-host redirect to return ErrUseLastResponse, got %v", err)
	}
}
