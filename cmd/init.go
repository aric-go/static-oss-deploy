package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sod/internal/config"
	"sod/internal/profile"

	"github.com/spf13/cobra"
)

type initOptions struct {
	configPath string
	oss        string
	profile    string
	dist       string
	force      bool
}

func newInitCmd() *cobra.Command {
	opt := initOptions{}
	cmd := &cobra.Command{
		Use:     "init [oss-uri]",
		Aliases: []string{"i"},
		Short:   "Write a .sod.yaml config file",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(cmd, opt, args)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&opt.configPath, "config", "c", "", "config file to write (default .sod.yaml)")
	f.StringVarP(&opt.oss, "oss", "o", "", "target uri, e.g. oss://bucket/apps/gh_pages/my-docs/")
	f.StringVarP(&opt.profile, "profile", "P", "", "aliyun CLI profile name (default: current)")
	f.StringVarP(&opt.dist, "dist", "d", "./dist", "build output directory")
	f.BoolVarP(&opt.force, "force", "f", false, "overwrite an existing config file")
	return cmd
}

func runInit(cmd *cobra.Command, opt initOptions, args []string) error {
	out := cmd.OutOrStdout()
	path := opt.configPath
	if path == "" {
		path = config.DefaultConfigName
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fail(2, "%v", err)
	}

	oss := opt.oss
	if len(args) == 1 {
		oss = args[0]
	}
	if oss == "" {
		if !isTerminal(os.Stdin) {
			return fail(2, "oss uri is required: sod init oss://<bucket>/<prefix>/")
		}
		oss, err = promptOSS(cmd, os.Stdin)
		if err != nil {
			return fail(2, "%v", err)
		}
	}
	loc, err := config.ParseOSS(strings.TrimSpace(oss))
	if err != nil {
		return fail(2, "%v", err)
	}

	if opt.profile != "" {
		if _, err := profile.Load(opt.profile); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %v\n", err)
		}
	}

	values := config.TemplateValues{
		OSS:     loc.String(),
		Profile: opt.profile,
		Dist:    opt.dist,
	}
	if err := config.WriteSite(abs, values, opt.force); err != nil {
		return fail(2, "%v", err)
	}
	fmt.Fprintf(out, "created %s\n", abs)
	fmt.Fprintf(out, "next: sod deploy -n   (dry run)\n")
	return nil
}

func promptOSS(cmd *cobra.Command, in *os.File) (string, error) {
	reader := bufio.NewReader(in)
	for attempt := 0; attempt < 3; attempt++ {
		fmt.Fprintf(cmd.OutOrStdout(), "oss uri (oss://bucket/apps/gh_pages/<site>/): ")
		line, err := reader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return "", fmt.Errorf("no oss uri provided")
		}
		if _, err := config.ParseOSS(strings.TrimSpace(line)); err == nil {
			return line, nil
		} else {
			fmt.Fprintf(cmd.ErrOrStderr(), "  %v\n", err)
		}
	}
	return "", fmt.Errorf("no valid oss uri after 3 attempts")
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
