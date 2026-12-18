package cmd

import (
	"fmt"
	"os"

	"static-oss-deploy/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is injected at build time via -ldflags "-X cmd.version=<ver>".
var version = "1.0.0"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "static-oss-deploy",
		Short:   viper.GetString("app.description"),
		Version: version,
		Run: func(cmd *cobra.Command, args []string) {
			if banner := viper.GetString("app.banner"); banner != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\n", banner)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "🌈 %s!\n\n", viper.GetString("app.welcome"))
			_ = cmd.Help()
		},
	}
	root.SetVersionTemplate("{{with .Name}}{{printf \"%s \" .}}{{end}}{{printf \"version %s\" .Version}}\n")
	return root
}

var rootCmd = newRootCmd()

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	if err := config.InitConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading config:", err)
		os.Exit(1)
	}
	rootCmd.Short = viper.GetString("app.description")
}
