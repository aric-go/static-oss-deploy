package config

import (
	"embed"

	"github.com/spf13/viper"
)

//go:embed assets/strings.yml
var assetsFS embed.FS

// InitConfig reads the embedded strings.yml into viper.
func InitConfig() error {
	f, err := assetsFS.Open("assets/strings.yml")
	if err != nil {
		return err
	}
	defer f.Close()
	viper.SetConfigType("yaml")
	return viper.ReadConfig(f)
}
