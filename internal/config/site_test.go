package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOSS(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Location
		wantErr bool
	}{
		{name: "canonical", raw: "oss://mt-elp-beta/apps/gh_pages/my-docs/", want: Location{Bucket: "mt-elp-beta", Prefix: "apps/gh_pages/my-docs/"}},
		{name: "no trailing slash", raw: "oss://mt-elp-beta/apps/gh_pages/my-docs", want: Location{Bucket: "mt-elp-beta", Prefix: "apps/gh_pages/my-docs/"}},
		{name: "extra slashes", raw: "oss://mt-elp-beta//apps//gh_pages/my-docs//", want: Location{Bucket: "mt-elp-beta", Prefix: "apps/gh_pages/my-docs/"}},
		{name: "wrong scheme", raw: "https://mt-elp-beta/apps/gh_pages/x", wantErr: true},
		{name: "no scheme", raw: "mt-elp-beta/apps/gh_pages/x", wantErr: true},
		{name: "empty bucket", raw: "oss:///apps/gh_pages/x", wantErr: true},
		{name: "uppercase bucket", raw: "oss://Mt-Elp/apps/gh_pages/x", wantErr: true},
		{name: "bucket too short", raw: "oss://ab/apps/gh_pages/x", wantErr: true},
		{name: "empty prefix", raw: "oss://mt-elp-beta", wantErr: true},
		{name: "shallow prefix", raw: "oss://mt-elp-beta/apps/x", wantErr: true},
		{name: "dot segment", raw: "oss://mt-elp-beta/apps/../x/y", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOSS(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseOSS(%q) = %+v, want error", tt.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseOSS(%q) error = %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("ParseOSS(%q) = %+v, want %+v", tt.raw, got, tt.want)
			}
			if n := got.Segments(); n < 3 {
				t.Errorf("Segments() = %d, want >= 3", n)
			}
		})
	}
}

func writeSite(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, DefaultConfigName)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		dir := t.TempDir()
		path := writeSite(t, dir, "oss: oss://mt-elp-beta/apps/gh_pages/my-docs/\n")
		site, err := Load(path)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if site.Dist != filepath.Join(dir, "dist") {
			t.Errorf("Dist = %q, want %q", site.Dist, filepath.Join(dir, "dist"))
		}
		if len(site.Exclude) != len(DefaultExclude) {
			t.Errorf("Exclude = %v, want defaults %v", site.Exclude, DefaultExclude)
		}
		if site.Loc.String() != "oss://mt-elp-beta/apps/gh_pages/my-docs/" {
			t.Errorf("Loc = %q", site.Loc.String())
		}
	})

	t.Run("empty exclude disables filtering", func(t *testing.T) {
		dir := t.TempDir()
		path := writeSite(t, dir, "oss: oss://mt-elp-beta/apps/gh_pages/my-docs/\nexclude: []\n")
		site, err := Load(path)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if len(site.Exclude) != 0 {
			t.Errorf("Exclude = %v, want empty", site.Exclude)
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		dir := t.TempDir()
		path := writeSite(t, dir, "oss: oss://mt-elp-beta/apps/gh_pages/my-docs/\nkeep: 5\n")
		if _, err := Load(path); err == nil {
			t.Fatal("Load accepted an unknown field")
		}
	})

	t.Run("missing oss", func(t *testing.T) {
		dir := t.TempDir()
		path := writeSite(t, dir, "profile: mt-elp-beta\n")
		if _, err := Load(path); err == nil {
			t.Fatal("Load accepted a config without oss")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
			t.Fatal("Load accepted a missing file")
		}
	})
}

func TestLoadBuildCommand(t *testing.T) {
	dir := t.TempDir()
	path := writeSite(t, dir, "oss: oss://mt-elp-beta/apps/gh_pages/x/\nbuild: pnpm build\n")
	site, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if site.Build != "pnpm build" {
		t.Errorf("build = %q", site.Build)
	}

	path = writeSite(t, dir, "oss: oss://mt-elp-beta/apps/gh_pages/y/\n")
	site, err = Load(path)
	if err != nil {
		t.Fatalf("Load without build: %v", err)
	}
	if site.Build != "" {
		t.Errorf("build = %q, want empty", site.Build)
	}
}

func TestWriteSite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultConfigName)
	values := TemplateValues{OSS: "oss://mt-elp-beta/apps/gh_pages/x/", Profile: "mt-elp-beta", Dist: "./dist"}

	if err := WriteSite(path, values, false); err != nil {
		t.Fatalf("WriteSite: %v", err)
	}
	site, err := Load(path)
	if err != nil {
		t.Fatalf("Load written config: %v", err)
	}
	if site.Loc.Prefix != "apps/gh_pages/x/" || site.Profile != "mt-elp-beta" {
		t.Errorf("unexpected site: %+v", site)
	}
	if err := WriteSite(path, values, false); err == nil {
		t.Error("WriteSite overwrote an existing file")
	}
	if err := WriteSite(path, values, true); err != nil {
		t.Errorf("WriteSite --force: %v", err)
	}
}
