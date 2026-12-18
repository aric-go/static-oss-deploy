package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"sod/internal/config"
)

func runInitCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	root := newRootCmd()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(append([]string{"init"}, args...))
	err := root.Execute()
	return buf.String(), err
}

func TestInitWritesConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	if _, err := runInitCmd(t, "oss://mt-elp-beta/apps/gh_pages/my-docs", "-P", "mt-elp-beta"); err != nil {
		t.Fatalf("init: %v", err)
	}
	site, err := config.Load("")
	if err != nil {
		t.Fatalf("Load after init: %v", err)
	}
	if got := site.Loc.String(); got != "oss://mt-elp-beta/apps/gh_pages/my-docs/" {
		t.Errorf("oss = %q", got)
	}
	if site.Profile != "mt-elp-beta" {
		t.Errorf("profile = %q", site.Profile)
	}
	if site.Dist != filepath.Join(dir, "dist") {
		t.Errorf("dist = %q", site.Dist)
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, config.DefaultConfigName), []byte("oss: oss://mt-elp-beta/apps/gh_pages/a/\n"), 0o644); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := runInitCmd(t, "oss://mt-elp-beta/apps/gh_pages/b/"); err == nil {
		t.Fatal("init overwrote an existing config")
	}
	if _, err := runInitCmd(t, "oss://mt-elp-beta/apps/gh_pages/b/", "-f"); err != nil {
		t.Fatalf("init --force: %v", err)
	}
	site, err := config.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if site.Loc.Prefix != "apps/gh_pages/b/" {
		t.Errorf("prefix after --force = %q", site.Loc.Prefix)
	}
}

func TestInitRejectsBadURI(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := runInitCmd(t, "oss://mt-elp-beta/apps"); err == nil {
		t.Fatal("init accepted a shallow prefix")
	}
	if _, err := os.Stat(filepath.Join(dir, config.DefaultConfigName)); !os.IsNotExist(err) {
		t.Error("config should not be written for an invalid uri")
	}
}
