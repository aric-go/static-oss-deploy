package cmd

import (
	"errors"
	"fmt"
	"io"
	"time"

	"sod/internal/config"
	"sod/internal/profile"
	"sod/internal/publish"
	"sod/internal/scan"

	"github.com/spf13/cobra"
)

// exitError carries an exit code up to Execute.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

func fail(code int, format string, a ...any) error {
	return &exitError{code: code, err: fmt.Errorf(format, a...)}
}

func exitCodeOf(err error) int {
	var ce *exitError
	if errors.As(err, &ce) {
		return ce.code
	}
	if code := publish.ExitCode(err); code != 0 {
		return code
	}
	return 1
}

type deployOptions struct {
	configPath  string
	profileName string
	dryRun      bool
	prune       bool
	force       bool
	noBuild     bool
}

func newDeployCmd() *cobra.Command {
	opt := deployOptions{}
	cmd := &cobra.Command{
		Use:     "deploy",
		Aliases: []string{"d", "dp"},
		Short:   "Publish the built static site to the OSS prefix in .sod.yaml",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDeploy(cmd.OutOrStdout(), cmd.ErrOrStderr(), opt)
		},
	}
	f := cmd.Flags()
	f.BoolVarP(&opt.dryRun, "dry-run", "n", false, "print the plan without writing anything")
	f.BoolVarP(&opt.prune, "prune", "p", false, "delete remote objects that no longer exist locally")
	f.BoolVarP(&opt.force, "force", "f", false, "skip the prune size guard")
	f.BoolVar(&opt.noBuild, "no-build", false, "skip the build command from the config")
	f.StringVarP(&opt.configPath, "config", "c", "", "config file (default .sod.yaml)")
	f.StringVarP(&opt.profileName, "profile", "P", "", "aliyun CLI profile (default: config value, then current)")
	return cmd
}

func runDeploy(out, errOut io.Writer, opt deployOptions) error {
	start := time.Now()

	site, err := config.Load(opt.configPath)
	if err != nil {
		return fail(2, "%v", err)
	}
	fmt.Fprintf(out, "sod deploy → %s\n", site.Loc)
	if site.Build != "" && !opt.noBuild {
		fmt.Fprintf(out, "  build: %s\n", site.Build)
		if err := runBuild(out, errOut, site); err != nil {
			return fail(5, "%v", err)
		}
	}
	matcher, err := scan.NewMatcher(site.Exclude)
	if err != nil {
		return fail(2, "%v", err)
	}
	local, err := scan.Dir(site.Dist, matcher)
	if err != nil {
		return fail(2, "scan %s: %v", site.Dist, err)
	}
	if len(local.Files) == 0 {
		return fail(2, "no files to deploy in %s", site.Dist)
	}

	name := opt.profileName
	if name == "" {
		name = site.Profile
	}
	prof, err := profile.Load(name)
	if err != nil {
		return fail(2, "%v", err)
	}
	endpoint, err := prof.EndpointURL()
	if err != nil {
		return fail(2, "%v", err)
	}

	fmt.Fprintf(out, "  profile %s · %d files · %s local\n", prof.Name, len(local.Files), humanBytes(totalSize(local.Files)))
	if len(local.Symlinks) > 0 {
		fmt.Fprintf(out, "  warning: %d symlinks skipped (not followed): %v\n", len(local.Symlinks), preview(local.Symlinks, 3))
	}

	client, err := publish.NewOSSClient(endpoint, prof.AK, prof.SK, prof.STSToken, site.Loc.Bucket, site.Loc.Prefix)
	if err != nil {
		return fail(2, "%v", err)
	}
	remote, err := client.List(site.Loc.Prefix)
	if err != nil {
		return fail(publish.ExitCode(err), "list %s: %v", site.Loc, err)
	}

	plan := publish.BuildPlan(local.Files, remote)
	fmt.Fprintf(out, "  added %d · changed %d · unchanged %d · remote-only %d\n",
		len(plan.Added), len(plan.Changed), len(plan.Unchanged), len(plan.Extra))

	if n, err := scan.CheckAbsoluteRefs(site.Dist); err == nil && n > 0 {
		fmt.Fprintf(out, "  warning: %s/index.html has %d root-absolute reference(s); set the build base to /%s or those assets will 404\n",
			site.Dist, n, site.Loc.Prefix)
	}
	if unknown := unknownTypes(local.Files); len(unknown) > 0 {
		fmt.Fprintf(out, "  warning: unknown content type (application/octet-stream): %v\n", preview(unknown, 5))
	}

	var candidates []publish.Object
	if opt.prune {
		candidates, err = publish.PruneCandidates(plan, len(local.Files), opt.force)
		if err != nil {
			return fail(2, "%v", err)
		}
	}

	if opt.dryRun {
		printDryRun(out, plan, candidates)
		return nil
	}

	upload := plan.UploadFiles()
	if len(upload) > 0 {
		fmt.Fprintf(out, "  uploading %d files (%s) …\n", len(upload), humanBytes(plan.Bytes()))
		if _, err := publish.Upload(client, upload, publish.DefaultConcurrency); err != nil {
			return fail(publish.ExitCode(err), "%v", err)
		}
	}

	if len(candidates) > 0 {
		fmt.Fprintf(out, "  deleting %d remote objects …\n", len(candidates))
		if err := publish.Prune(client, candidates); err != nil {
			return fail(publish.ExitCode(err), "%v", err)
		}
	}

	fmt.Fprintf(out, "✓ done: %d uploaded, %d deleted, %d skipped, %s in %s\n",
		len(upload), len(candidates), len(plan.Unchanged), humanBytes(plan.Bytes()), time.Since(start).Round(time.Millisecond))
	return nil
}

func printDryRun(out io.Writer, plan publish.Plan, candidates []publish.Object) {
	files := plan.UploadFiles()
	fmt.Fprintf(out, "[dry-run] would upload %d files (%s)\n", len(files), humanBytes(plan.Bytes()))
	for _, f := range previewFiles(files, 20) {
		fmt.Fprintf(out, "  + %s (%s)\n", f.RelPath, humanBytes(f.Size))
	}
	if len(files) > 20 {
		fmt.Fprintf(out, "  … %d more\n", len(files)-20)
	}
	if len(candidates) > 0 {
		fmt.Fprintf(out, "[dry-run] would delete %d objects\n", len(candidates))
		for i, o := range candidates {
			if i == 20 {
				fmt.Fprintf(out, "  … %d more\n", len(candidates)-20)
				break
			}
			fmt.Fprintf(out, "  - %s (%s)\n", o.Key, humanBytes(o.Size))
		}
	}
}

func previewFiles(files []scan.File, n int) []scan.File {
	if len(files) <= n {
		return files
	}
	return files[:n]
}

func preview(items []string, n int) []string {
	if len(items) <= n {
		return items
	}
	return append(append([]string(nil), items[:n]...), "…")
}

func totalSize(files []scan.File) int64 {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	return total
}

func unknownTypes(files []scan.File) []string {
	var out []string
	for _, f := range files {
		if !f.KnownType {
			out = append(out, f.RelPath)
		}
	}
	return out
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
