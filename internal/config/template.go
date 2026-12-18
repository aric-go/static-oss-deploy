package config

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

//go:embed assets/site.yaml.tmpl
var siteTemplate string

// TemplateValues fills the init template.
type TemplateValues struct {
	OSS     string
	Profile string
	Dist    string
}

// RenderTemplate returns the config bytes for the given values.
func RenderTemplate(v TemplateValues) []byte {
	out := siteTemplate
	out = strings.ReplaceAll(out, "{{OSS}}", v.OSS)
	out = strings.ReplaceAll(out, "{{PROFILE}}", `"`+v.Profile+`"`)
	out = strings.ReplaceAll(out, "{{DIST}}", v.Dist)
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
