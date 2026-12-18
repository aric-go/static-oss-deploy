package config

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

// siteYAML is the config skeleton written by init. It is embedded verbatim:
// the file on disk is valid YAML with `oss` commented out, so `sod init` with
// no arguments produces something a human can fill in by hand.
//
//go:embed assets/site.yaml
var siteYAML string

const (
	ossPlaceholder = "# oss: oss://<bucket>/apps/gh_pages/<site>/"
	emptyProfile   = `profile: ""`
	defaultDist    = "dist: ./dist"
)

// TemplateValues overrides the skeleton lines; an empty field keeps the default.
type TemplateValues struct {
	OSS     string
	Profile string
	Dist    string
}

// RenderTemplate returns the config bytes for the given values.
func RenderTemplate(v TemplateValues) []byte {
	out := siteYAML
	if v.OSS != "" {
		out = strings.Replace(out, ossPlaceholder, "oss: "+v.OSS, 1)
	}
	if v.Profile != "" {
		out = strings.Replace(out, emptyProfile, `profile: "`+v.Profile+`"`, 1)
	}
	if v.Dist != "" && v.Dist != "./dist" {
		out = strings.Replace(out, defaultDist, "dist: "+v.Dist, 1)
	}
	return []byte(out)
}

// WriteSite writes the config to path; it refuses to overwrite unless force.
func WriteSite(path string, v TemplateValues, force bool) error {
	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists (pass --force to overwrite)", path)
		}
	}
	return os.WriteFile(path, RenderTemplate(v), 0o644)
}
