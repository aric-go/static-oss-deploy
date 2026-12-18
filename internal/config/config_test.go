package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestInitConfig(t *testing.T) {
	viper.Reset()
	if err := InitConfig(); err != nil {
		t.Fatalf("InitConfig() error = %v", err)
	}
	if got := viper.GetString("app.welcome"); got == "" {
		t.Error("app.welcome should be non-empty after InitConfig")
	}
}
