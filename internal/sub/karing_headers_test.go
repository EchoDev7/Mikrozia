package sub

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestKaringISPHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := &SUBController{}

	t.Run("karing user-agent receives isp branding headers", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/sub/test", nil)
		c.Request.Header.Set("User-Agent", "Karing/1.1.0 (iOS)")

		ctrl.ApplyCommonHeaders(
			c,
			"upload=0; download=0; total=0; expire=0",
			"12",
			"میکروزیا VPN",
			"https://t.me/mikrozia_support",
			"https://portal.example.com",
			"",
			false,
			"",
			false,
		)

		if got, want := rec.Header().Get("isp-name"), url.PathEscape("میکروزیا VPN"); got != want {
			t.Fatalf("isp-name = %q, want %q", got, want)
		}
		if got, want := rec.Header().Get("isp-url"), "https://portal.example.com"; got != want {
			t.Fatalf("isp-url = %q, want %q", got, want)
		}
		if got, want := rec.Header().Get("isp-faq"), "https://t.me/mikrozia_support"; got != want {
			t.Fatalf("isp-faq = %q, want %q", got, want)
		}
	})

	t.Run("non-karing user-agent does not receive isp headers", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/sub/test", nil)
		c.Request.Header.Set("User-Agent", "v2rayNG/1.8.5")

		ctrl.ApplyCommonHeaders(
			c,
			"upload=0; download=0; total=0; expire=0",
			"12",
			"Mikrozia VPN",
			"https://t.me/mikrozia_support",
			"https://portal.example.com",
			"",
			false,
			"",
			false,
		)

		if got := rec.Header().Get("isp-name"); got != "" {
			t.Fatalf("unexpected isp-name for non-Karing client: %q", got)
		}
		if got := rec.Header().Get("isp-url"); got != "" {
			t.Fatalf("unexpected isp-url for non-Karing client: %q", got)
		}
		if got := rec.Header().Get("isp-faq"); got != "" {
			t.Fatalf("unexpected isp-faq for non-Karing client: %q", got)
		}
	})
}
