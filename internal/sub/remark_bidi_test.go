package sub

import (
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/xray"
)

func TestIsolateRTLRemark(t *testing.T) {
	t.Run("pure English remark is untouched", func(t *testing.T) {
		in := "Germany | 📊41.60GB | ⏳12D"
		if got := isolateRTLRemark(in); got != in {
			t.Fatalf("isolateRTLRemark(%q) = %q, want untouched", in, got)
		}
	})

	t.Run("Persian info-node remark isolates LTR tokens and pipe separator", func(t *testing.T) {
		ctx := remarkContext{
			client: model.Client{Email: "user1"},
			stats: xray.ClientTraffic{
				Total:      50 * 1024 * 1024 * 1024,
				Down:       1630 * 1024 * 1024,
				ExpiryTime: time.Now().Add(23*24*time.Hour + 2*time.Hour).UnixMilli(),
			},
		}
		got := expandRemarkVars("📊 {{INBOUND}} | باقیمانده: {{TRAFFIC_LEFT}} | {{DAYS_LEFT}} روز", ctx)
		want := "\u2067 باقیمانده: \u206648.41GB\u2069 \u200F| \u206623\u2069 روز\u2069"
		if got != want {
			t.Fatalf("expandRemarkVars Persian info-node =\n got: %q\nwant: %q", got, want)
		}
	})

	t.Run("Persian template with inbound and Jalali date isolates all LTR runs", func(t *testing.T) {
		in := "📅 Germany | باقیمانده: 41.60GB | انقضا: 1405/06/10"
		want := "\u2067📅 \u2066Germany\u2069 \u200F| باقیمانده: \u206641.60GB\u2069 \u200F| انقضا: \u20661405/06/10\u2069\u2069"
		if got := isolateRTLRemark(in); got != want {
			t.Fatalf("isolateRTLRemark =\n got: %q\nwant: %q", got, want)
		}
	})

	t.Run("Persian remark without tokens is still wrapped in RLI..PDI", func(t *testing.T) {
		got := expandRemarkVars("⛔ اشتراک شما به پایان رسید — برای تمدید پیام دهید", remarkContext{})
		want := "\u2067⛔ اشتراک شما به پایان رسید — برای تمدید پیام دهید\u2069"
		if got != want {
			t.Fatalf("expandRemarkVars pure Persian = %q, want %q", got, want)
		}
	})

	t.Run("idempotent when called twice", func(t *testing.T) {
		once := isolateRTLRemark("باقیمانده: 48.37GB | 23 روز")
		twice := isolateRTLRemark(once)
		if once != twice {
			t.Fatalf("isolateRTLRemark not idempotent: once=%q twice=%q", once, twice)
		}
	})
}
