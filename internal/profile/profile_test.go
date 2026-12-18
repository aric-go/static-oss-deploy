package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = `{
  "current": "beta",
  "profiles": [
    {"name": "beta", "mode": "AK", "access_key_id": "AK1", "access_key_secret": "SK1", "region_id": "cn-hangzhou"},
    {"name": "sts", "mode": "StsToken", "access_key_id": "AK2", "access_key_secret": "SK2", "sts_token": "T2", "region_id": "cn-beijing"},
    {"name": "nokey", "mode": "AK", "region_id": "cn-hangzhou"},
    {"name": "stsnokey", "mode": "StsToken", "access_key_id": "AK3", "access_key_secret": "SK3", "region_id": "cn-hangzhou"}
  ]
}`

func write(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestLoadFrom(t *testing.T) {
	path := write(t, fixture)

	t.Run("current", func(t *testing.T) {
		p, err := LoadFrom(path, "")
		if err != nil {
			t.Fatalf("LoadFrom: %v", err)
		}
		if p.Name != "beta" || p.AK != "AK1" || p.SK != "SK1" {
			t.Errorf("unexpected profile: %+v", p)
		}
		ep, err := p.EndpointURL()
		if err != nil {
			t.Fatalf("EndpointURL: %v", err)
		}
		if ep != "https://oss-cn-hangzhou.aliyuncs.com" {
			t.Errorf("endpoint = %q", ep)
		}
	})

	t.Run("sts", func(t *testing.T) {
		p, err := LoadFrom(path, "sts")
		if err != nil {
			t.Fatalf("LoadFrom: %v", err)
		}
		if p.STSToken != "T2" || p.Region != "cn-beijing" {
			t.Errorf("unexpected profile: %+v", p)
		}
	})

	t.Run("missing key", func(t *testing.T) {
		if _, err := LoadFrom(path, "nokey"); err == nil {
			t.Fatal("expected error for profile without keys")
		}
	})

	t.Run("sts without token", func(t *testing.T) {
		if _, err := LoadFrom(path, "stsnokey"); err == nil {
			t.Fatal("expected error for StsToken profile without token")
		}
	})

	t.Run("unknown profile", func(t *testing.T) {
		_, err := LoadFrom(path, "nope")
		if err == nil {
			t.Fatal("expected error for unknown profile")
		}
		if !strings.Contains(err.Error(), "beta, sts, nokey, stsnokey") {
			t.Errorf("error should list available profiles, got %v", err)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := LoadFrom(filepath.Join(t.TempDir(), "none.json"), ""); err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("no current profile", func(t *testing.T) {
		path := write(t, `{"profiles": []}`)
		if _, err := LoadFrom(path, ""); err == nil {
			t.Fatal("expected error when no current profile")
		}
	})
}
