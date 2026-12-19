package cmd

import (
	"fmt"
	"os"

	"sod/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is injected at build time via -ldflags "-X cmd.version=<ver>".
var version = "1.0.1"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "sod",
		Short:         viper.GetString("app.description"),
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Run: func(cmd *cobra.Command, args []string) {
			if banner := viper.GetString("app.banner"); banner != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\n", banner)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "🌈 %s!\n\n", viper.GetString("app.welcome"))
			_ = cmd.Help()
		},
	}
	root.SetVersionTemplate("{{with .Name}}{{printf \"%s \" .}}{{end}}{{printf \"version %s\" .Version}}\n")
	root.AddCommand(newDeployCmd(), newInitCmd())
	return root
}

var rootCmd = newRootCmd()

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(exitCodeOf(err))
	}
}

func init() {
	if err := config.InitConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading config:", err)
		os.Exit(1)
	}
	rootCmd.Short = viper.GetString("app.description")
}
