package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/triage"
	"github.com/spf13/cobra"
)

func newRepoDuplicatesCmd(app *App) *cobra.Command {
	var file, check, remote string
	var jsonOut bool
	cmd := &cobra.Command{Use: "duplicates", Short: "Inspect independent clones also declared as catalog children; never remove data", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		p, err := repo.DiscoverPortfolio(cmd.Context(), file, app.Cfg.DiscoveryRoots())
		if err != nil {
			return err
		}
		service, err := newTriageServiceWithCoverage(app, true)
		if err != nil {
			return err
		}
		report, err := service.InspectDuplicates(cmd.Context(), p, check, remote)
		if err != nil {
			return err
		}
		if jsonOut {
			return json.NewEncoder(app.Out).Encode(report)
		}
		writeDuplicates(app.Out, report)
		return nil
	}}
	catalogFlags(cmd, &file, &jsonOut)
	cmd.Flags().StringVar(&check, "check-remote", "", "Query advertised refs for one listed absolute clone path only")
	cmd.Flags().StringVar(&remote, "remote", "", "Configured fetch remote name for --check-remote (required with multiple remotes)")
	return cmd
}

func observedBytes(n *int64) string {
	if n == nil {
		return "unknown"
	}
	return fmt.Sprintf("%d B", *n)
}

func writeDuplicates(w io.Writer, r triage.DuplicateReport) {
	line := func(format string, args ...any) { fmt.Fprintln(w, triage.SafeText(fmt.Sprintf(format, args...))) }
	line("%d possible duplicate clones. %s", len(r.Duplicates), r.Limitations)
	for _, msg := range r.Diagnostics {
		line("! %s", msg)
	}
	for _, d := range r.Duplicates {
		line("%s  %s", d.Repo, d.Path)
		for _, m := range d.Memberships {
			line("  in %s (%s) → %s [%s]", m.Superproject, m.Root, m.Path, m.State)
		}
		if u := d.Usage; u != nil {
			line("  checkout %d B · private Git %s · shared Git %s", u.CheckoutBytes, observedBytes(u.PrivateGitBytes), observedBytes(u.SharedGitBytes))
		}
		for _, msg := range d.Diagnostics {
			line("  ! %s", msg)
		}
		for _, c := range d.Checkouts {
			state := "unknown"
			if c.Status != nil {
				state = fmt.Sprintf("%s · changed %d · untracked %d", c.Status.Branch, c.Status.Changed, c.Status.Untracked)
				if c.Status.Detached {
					state = "detached HEAD · " + state
				}
			}
			ignored := "unknown"
			if c.IgnoredCount != nil {
				ignored = fmt.Sprint(*c.IgnoredCount)
			}
			line("  %s · %s · tasks %d · sessions %d · ignored %s", c.Path, state, c.Tasks, c.Sessions, ignored)
			if len(c.Findings) > 0 {
				line("    %s", strings.Join(c.Findings, ", "))
			}
			for _, f := range c.Ignored {
				line("    ignored %s (%d B)", f.Path, f.Bytes)
			}
		}
		stamp := ""
		if !d.Refs.CheckedAt.IsZero() {
			stamp = d.Refs.CheckedAt.Format(time.RFC3339)
		}
		line("  refs %s %s %s %s", d.Refs.State, d.Refs.Remote, stamp, d.Refs.Diagnostic)
		for _, ref := range d.Refs.Refs {
			line("    %s %s · %s %s", ref.Name, ref.OID, ref.Comparison, ref.RemoteOID)
		}
	}
}
