package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"sod/internal/config"
)

// runBuild executes the site's build command in the config file's directory,
// so relative paths behave the way they do in a shell there.
func runBuild(out, errOut io.Writer, site *config.Site) error {
	start := time.Now()
	cmd := exec.Command("sh", "-c", site.Build)
	cmd.Dir = filepath.Dir(site.Path)
	cmd.Env = os.Environ()
	cmd.Stdout = out
	cmd.Stderr = errOut

	err := cmd.Run()
	fmt.Fprintf(out, "  build done in %s\n", time.Since(start).Round(time.Millisecond))
	if err != nil {
		return fmt.Errorf("build command failed: %s: %w", site.Build, err)
	}
	return nil
}
