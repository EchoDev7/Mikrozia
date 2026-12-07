package service

import (
	"reflect"
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

func TestInboundMasqueServerExtractsClientFields(t *testing.T) {
	if got := inboundMasqueServer(string(model.VLESS), `{}`, `{}`); got != nil {
		t.Fatalf("non-masque inbound should return nil, got %+v", got)
	}

	settings := `{"address":["10.14.0.1/24"],"mtu":1280}`
	stream := `{"network":"masque","security":"tls","masqueSettings":{"path":"/.well-known/masque/ip/*/*/"},"tlsSettings":{"serverName":"app.example.com","alpn":["h3"],"settings":{"fingerprint":"chrome"}}}`

	got := inboundMasqueServer(string(model.MASQUE), settings, stream)
	if got == nil {
		t.Fatal("expected MasqueServerOption, got nil")
	}
	if got.Path != "/.well-known/masque/ip/*/*/" {
		t.Fatalf("path = %q", got.Path)
	}
	if got.SNI != "app.example.com" {
		t.Fatalf("sni = %q", got.SNI)
	}
	if !reflect.DeepEqual(got.ALPN, []string{"h3"}) {
		t.Fatalf("alpn = %v", got.ALPN)
	}
	if got.Fingerprint != "chrome" {
		t.Fatalf("fingerprint = %q", got.Fingerprint)
	}
	if got.MTU != 1280 {
		t.Fatalf("mtu = %d", got.MTU)
	}
}
