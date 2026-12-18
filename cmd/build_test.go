package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sod/internal/config"
)

func TestRunBuild(t *testing.T) {
	dir := t.TempDir()
	site := &config.Site{Path: filepath.Join(dir, config.DefaultConfigName), Build: `printf "hi" > out.txt`}

	var out, errOut bytes.Buffer
	if err := runBuild(&out, &errOut, site); err != nil {
		t.Fatalf("runBuild: %v\nstdout:%s\nstderr:%s", err, out.String(), errOut.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	if err != nil {
		t.Fatalf("read out.txt: %v", err)
	}
	if string(data) != "hi" {
		t.Errorf("out.txt = %q", data)
	}
}

func TestRunBuildFailure(t *testing.T) {
	dir := t.TempDir()
	site := &config.Site{Path: filepath.Join(dir, config.DefaultConfigName), Build: `echo boom >&2; exit 3`}

	var out, errOut bytes.Buffer
	err := runBuild(&out, &errOut, site)
	if err == nil {
		t.Fatal("runBuild ignored a non-zero exit")
	}
	if !strings.Contains(errOut.String(), "boom") {
		t.Errorf("build stderr not forwarded: %q", errOut.String())
	}
}

func TestDeployStopsWhenBuildFails(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	cfg := "oss: oss://mt-elp-beta/apps/gh_pages/x/\nbuild: \"exit 3\"\n"
	if err := os.WriteFile(filepath.Join(dir, config.DefaultConfigName), []byte(cfg), 0o644); err != nil {
		t.Fatalf("seed config: %v", err)
	}

	var out, errOut bytes.Buffer
	err := runDeploy(&out, &errOut, deployOptions{})
	if err == nil {
		t.Fatal("deploy continued after a failed build")
	}
	if code := exitCodeOf(err); code != 5 {
		t.Errorf("exit code = %d, want 5 (err: %v)", code, err)
	}
	if strings.Contains(out.String(), "profile") {
		t.Errorf("deploy went past the build step:\n%s", out.String())
	}
}
