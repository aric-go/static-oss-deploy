package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultConfigName is looked up in the working directory when -c is absent.
const DefaultConfigName = ".sod.yaml"

// DefaultDist is used when the config has no dist field.
const DefaultDist = "./dist"

// DefaultExclude applies when the config has no exclude field. An explicit
// empty list (exclude: []) disables exclusion entirely.
var DefaultExclude = []string{"**/*.map", "**/.DS_Store"}

var bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// Location is a bucket plus a normalized prefix (no leading slash, trailing slash).
type Location struct {
	Bucket string
	Prefix string
}

func (l Location) String() string { return "oss://" + l.Bucket + "/" + l.Prefix }

// Segments counts the prefix path segments.
func (l Location) Segments() int {
	return len(strings.Split(strings.Trim(l.Prefix, "/"), "/"))
}

// Site mirrors .sod.yaml. Unknown keys are rejected at parse time.
type Site struct {
	OSS     string   `yaml:"oss"`
	Profile string   `yaml:"profile"`
	Dist    string   `yaml:"dist"`
	Build   string   `yaml:"build"`
	Exclude []string `yaml:"exclude"`

	Path string   `yaml:"-"`
	Loc  Location `yaml:"-"`
}

// Load reads path (or ./DefaultConfigName) and validates it.
func Load(path string) (*Site, error) {
	if path == "" {
		path = DefaultConfigName
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve config path: %w", err)
	}
	f, err := os.Open(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config not found: %s (create it or pass -c)", abs)
		}
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	var site Site
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(&site); err != nil {
		return nil, fmt.Errorf("parse %s: %w", abs, err)
	}

	site.Path = abs
	if strings.TrimSpace(site.OSS) == "" {
		return nil, fmt.Errorf("%s: oss is required", abs)
	}
	if site.Loc, err = ParseOSS(site.OSS); err != nil {
		return nil, fmt.Errorf("%s: %w", abs, err)
	}
	if site.Dist == "" {
		site.Dist = DefaultDist
	}
	if !filepath.IsAbs(site.Dist) {
		site.Dist = filepath.Join(filepath.Dir(abs), site.Dist)
	}
	if site.Exclude == nil {
		site.Exclude = append([]string(nil), DefaultExclude...)
	}
	return &site, nil
}

// ParseOSS turns oss://bucket/prefix into a Location.
func ParseOSS(raw string) (Location, error) {
	if !strings.HasPrefix(raw, "oss://") {
		return Location{}, fmt.Errorf("oss must start with oss://, got %q", raw)
	}
	bucket, prefix, _ := strings.Cut(strings.TrimPrefix(raw, "oss://"), "/")
	if bucket == "" {
		return Location{}, errors.New("oss uri has an empty bucket")
	}
	if !bucketPattern.MatchString(bucket) {
		return Location{}, fmt.Errorf("invalid bucket %q (3-63 chars: lowercase letters, digits, dashes)", bucket)
	}

	var segments []string
	for _, seg := range strings.Split(prefix, "/") {
		if seg == "" {
			continue
		}
		if seg == "." || seg == ".." {
			return Location{}, fmt.Errorf("prefix must not contain %q", seg)
		}
		segments = append(segments, seg)
	}
	// A shallow prefix would let --prune reach objects outside the site.
	if len(segments) < 3 {
		return Location{}, fmt.Errorf("prefix needs at least 3 path segments (e.g. apps/gh_pages/my-docs), got %q", prefix)
	}
	return Location{Bucket: bucket, Prefix: strings.Join(segments, "/") + "/"}, nil
}
