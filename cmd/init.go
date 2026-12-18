package cmd

import (
	"fmt"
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
		Aliases: []string{"i", "in"},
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
	oss = strings.TrimSpace(oss)

	// No target given: write an editable skeleton instead of prompting.
	var loc config.Location
	if oss != "" {
		loc, err = config.ParseOSS(oss)
		if err != nil {
			return fail(2, "%v", err)
		}
	}

	if opt.profile != "" {
		if _, err := profile.Load(opt.profile); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %v\n", err)
		}
	}

	values := config.TemplateValues{
		Profile: opt.profile,
		Dist:    opt.dist,
	}
	if oss != "" {
		values.OSS = loc.String()
	}
	if err := config.WriteSite(abs, values, opt.force); err != nil {
		return fail(2, "%v", err)
	}
	fmt.Fprintf(out, "created %s\n", abs)
	if oss == "" {
		fmt.Fprintf(out, "next: set oss in %s, then run sod deploy -n\n", filepath.Base(abs))
	} else {
		fmt.Fprintf(out, "next: sod deploy -n   (dry run)\n")
	}
	return nil
}
