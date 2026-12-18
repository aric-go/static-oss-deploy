package cmd

import (
	"bytes"
	"strings"
	"testing"

	"static-oss-deploy/internal/config"

	"github.com/spf13/viper"
)

func TestRootVersionOutput(t *testing.T) {
	if err := config.InitConfig(); err != nil {
		t.Fatalf("InitConfig: %v", err)
	}
	var buf bytes.Buffer
	root := newRootCmd()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(buf.String(), "1.0.0") {
		t.Errorf("version output should contain '1.0.0', got: %q", buf.String())
	}
}

func TestRootWelcomeOutput(t *testing.T) {
	_ = config.InitConfig()
	var buf bytes.Buffer
	root := newRootCmd()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	welcome := viper.GetString("app.welcome")
	if !strings.Contains(buf.String(), welcome) {
		t.Errorf("root output should contain welcome %q, got: %q", welcome, buf.String())
	}
}
