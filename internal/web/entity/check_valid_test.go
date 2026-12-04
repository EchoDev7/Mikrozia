package entity

import (
	"strings"
	"testing"
)

func TestCheckValidSmtpFrom(t *testing.T) {
	base := func() *AllSetting {
		return &AllSetting{WebPort: 2053, SubPort: 2096}
	}

	for _, v := range []string{"", "panel@example.com"} {
		s := base()
		s.SmtpFrom = v
		if err := s.CheckValid(); err != nil {
			t.Errorf("CheckValid with smtpFrom=%q: unexpected error %v", v, err)
		}
	}

	for _, v := range []string{
		"not-an-address",
		"panel@example.com\r\nBcc: evil@example.com",
		"a@b\nSubject: injected",
	} {
		s := base()
		s.SmtpFrom = v
		if err := s.CheckValid(); err == nil {
			t.Errorf("CheckValid with smtpFrom=%q: want error, got nil", v)
		}
	}
}

func TestCheckValidWildcardListenPortConflict(t *testing.T) {
	s := &AllSetting{WebPort: 2053, SubPort: 2053, SubListen: ""}
	if err := s.CheckValid(); err == nil {
		t.Error("CheckValid must reject SubPort equal to WebPort since panel binds all interfaces")
	}

	samePortSpecificSub := &AllSetting{WebPort: 2053, SubPort: 2053, SubListen: "192.168.1.1"}
	if err := samePortSpecificSub.CheckValid(); err == nil {
		t.Error("CheckValid must reject SubPort equal to WebPort even with specific SubListen")
	}

	ok := &AllSetting{WebPort: 2053, SubPort: 2096, SubListen: "192.168.1.1"}
	if err := ok.CheckValid(); err != nil {
		t.Errorf("distinct WebPort and SubPort should be allowed: %v", err)
	}
}

// The trusted-proxy list rejects a malformed entry and names both the list and
// the offending value.
func TestCheckValidTrustedProxyCIDRs(t *testing.T) {
	base := func() *AllSetting {
		return &AllSetting{WebPort: 2053, SubPort: 2096}
	}

	s := base()
	s.TrustedProxyCIDRs = "127.0.0.1/32, bogus"
	err := s.CheckValid()
	if err == nil || !strings.Contains(err.Error(), "trusted proxy CIDR is not valid: bogus") {
		t.Errorf("trustedProxyCIDRs error = %v, want it to name the trusted-proxy list and the bad entry", err)
	}

	for _, v := range []string{"", "203.0.113.10", "198.51.100.0/24", " 203.0.113.10 , 2001:db8::/32 ", "203.0.113.10,,"} {
		s := base()
		s.TrustedProxyCIDRs = v
		if err := s.CheckValid(); err != nil {
			t.Errorf("trustedProxyCIDRs=%q: unexpected error %v", v, err)
		}
	}
}

// A schedule the scheduler cannot parse used to be saved anyway, and the report
// or sync job then silently never ran.
func TestCheckValidSchedules(t *testing.T) {
	set := map[string]func(*AllSetting, string){
		"tgRunTime":      func(s *AllSetting, v string) { s.TgRunTime = v },
		"discordRunTime": func(s *AllSetting, v string) { s.DiscordRunTime = v },
		"ldapSyncCron":   func(s *AllSetting, v string) { s.LdapSyncCron = v },
	}
	for name, apply := range set {
		for _, v := range []string{"", "@daily", "30 8 * * *", "0 30 8 * * *", "@every 1m"} {
			s := &AllSetting{WebPort: 2053, SubPort: 2096}
			apply(s, v)
			if err := s.CheckValid(); err != nil {
				t.Errorf("%s=%q: unexpected error %v", name, v, err)
			}
		}
		s := &AllSetting{WebPort: 2053, SubPort: 2096}
		apply(s, "every morning")
		err := s.CheckValid()
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s=%q: want an error naming %s, got %v", name, "every morning", name, err)
		}
	}
}
