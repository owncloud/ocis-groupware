package directory

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTLSConfigServerNameFromURI(t *testing.T) {
	for uri, want := range map[string]string{
		"ldap://ldap.example.org:389": "ldap.example.org",
		"ldaps://[::1]:636":           "::1",
	} {
		cfg, err := tlsConfig(Settings{URI: uri})
		if err != nil || cfg.ServerName != want || cfg.InsecureSkipVerify || cfg.RootCAs != nil {
			t.Fatalf("%s: %+v, %v", uri, cfg, err)
		}
	}
}

func TestTLSConfigInsecure(t *testing.T) {
	cfg, err := tlsConfig(Settings{URI: "ldap://h", Insecure: true})
	if err != nil || !cfg.InsecureSkipVerify {
		t.Fatalf("%+v, %v", cfg, err)
	}
}

func TestTLSConfigCACert(t *testing.T) {
	dir := t.TempDir()
	if _, err := tlsConfig(Settings{URI: "ldaps://h", CACert: filepath.Join(dir, "missing.pem")}); err == nil {
		t.Fatal("missing CA file must error")
	}
	bad := filepath.Join(dir, "bad.pem")
	if err := os.WriteFile(bad, []byte("not pem"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := tlsConfig(Settings{URI: "ldaps://h", CACert: bad}); err == nil {
		t.Fatal("non-PEM CA file must error")
	}
	good := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(good, []byte(testCA), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := tlsConfig(Settings{URI: "ldaps://h", CACert: good})
	if err != nil || cfg.RootCAs == nil {
		t.Fatalf("%+v, %v", cfg, err)
	}
}
