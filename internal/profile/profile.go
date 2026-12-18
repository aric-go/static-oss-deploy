// Package profile reads Alibaba Cloud CLI credentials from ~/.aliyun/config.json.
// It never writes credentials and never prints key material.
package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultPath is where the aliyun CLI keeps its profiles.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".aliyun", "config.json")
}

// Profile is one entry of the aliyun CLI config.
type Profile struct {
	Name     string
	Mode     string
	Region   string
	Endpoint string
	AK       string
	SK       string
	STSToken string
}

// EndpointURL returns the OSS endpoint; an explicit endpoint wins over region.
func (p Profile) EndpointURL() (string, error) {
	if p.Endpoint != "" {
		return p.Endpoint, nil
	}
	if p.Region == "" {
		return "", fmt.Errorf("profile %q has no region_id or endpoint", p.Name)
	}
	return "https://oss-" + p.Region + ".aliyuncs.com", nil
}

type fileData struct {
	Current  string `json:"current"`
	Profiles []struct {
		Name            string `json:"name"`
		Mode            string `json:"mode"`
		AccessKeyID     string `json:"access_key_id"`
		AccessKeySecret string `json:"access_key_secret"`
		STSToken        string `json:"sts_token"`
		RegionID        string `json:"region_id"`
		Endpoint        string `json:"endpoint"`
	} `json:"profiles"`
}

// Load reads the default config; name empty means the current profile.
func Load(name string) (Profile, error) {
	path := DefaultPath()
	if path == "" {
		return Profile{}, errors.New("cannot locate home directory for ~/.aliyun/config.json")
	}
	return LoadFrom(path, name)
}

// LoadFrom reads path, selecting name (or the current profile when empty).
func LoadFrom(path, name string) (Profile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Profile{}, fmt.Errorf("aliyun CLI config not found: %s (run `aliyun configure`)", path)
		}
		return Profile{}, fmt.Errorf("read %s: %w", path, err)
	}
	var data fileData
	if err := json.Unmarshal(raw, &data); err != nil {
		return Profile{}, fmt.Errorf("parse %s: %w", path, err)
	}

	want := name
	if want == "" {
		want = data.Current
	}
	if want == "" {
		return Profile{}, fmt.Errorf("%s has no current profile; pass --profile", path)
	}

	var names []string
	for _, p := range data.Profiles {
		names = append(names, p.Name)
		if p.Name != want {
			continue
		}
		prof := Profile{
			Name:     p.Name,
			Mode:     p.Mode,
			Region:   p.RegionID,
			Endpoint: p.Endpoint,
			AK:       p.AccessKeyID,
			SK:       p.AccessKeySecret,
			STSToken: p.STSToken,
		}
		if prof.AK == "" || prof.SK == "" {
			return Profile{}, fmt.Errorf("profile %q has no access key; run `aliyun configure --profile %s`", want, want)
		}
		switch strings.ToLower(prof.Mode) {
		case "", "ak":
		case "ststoken":
			if prof.STSToken == "" {
				return Profile{}, fmt.Errorf("profile %q uses StsToken mode but has no sts_token", want)
			}
		default:
			return Profile{}, fmt.Errorf("profile %q uses unsupported mode %q", want, prof.Mode)
		}
		return prof, nil
	}
	return Profile{}, fmt.Errorf("profile %q not found in %s (available: %s)", want, path, strings.Join(names, ", "))
}
