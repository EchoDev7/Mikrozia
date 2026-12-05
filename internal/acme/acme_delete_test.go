package acme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManagerDeleteRemovesDomainArtifacts(t *testing.T) {
	root := t.TempDir()
	accountHome := filepath.Join(root, ".acme.sh")
	certRoot := root
	mgr := NewManager(Options{AccountHome: accountHome, CertRoot: certRoot})

	const domain = "app.example.com"
	for _, p := range []string{
		filepath.Join(certRoot, domain, "fullchain.pem"),
		filepath.Join(certRoot, domain, "privkey.pem"),
		filepath.Join(accountHome, domain+"_ecc", domain+".cer"),
		filepath.Join(accountHome, metaDir, domain+".meta"),
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := mgr.Delete("../evil"); err == nil {
		t.Fatal("expected error for invalid domain")
	}
	if err := mgr.Delete(domain); err != nil {
		t.Fatalf("Delete(%q) failed: %v", domain, err)
	}
	for _, p := range []string{
		filepath.Join(certRoot, domain),
		filepath.Join(accountHome, domain+"_ecc"),
		filepath.Join(accountHome, metaDir, domain+".meta"),
	} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed, stat err = %v", p, err)
		}
	}
}
