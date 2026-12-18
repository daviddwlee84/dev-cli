package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/triage"
	"github.com/spf13/cobra"
)

func catalogFlags(cmd *cobra.Command, file *string, jsonOut *bool) {
	cmd.Flags().StringVar(file, "catalog", "", "Path to a schema 1 repository catalog YAML file")
	_ = cmd.MarkFlagRequired("catalog")
	cmd.Flags().BoolVar(jsonOut, "json", false, "Print a versioned JSON report")
}

func newRepoTreeCmd(app *App) *cobra.Command {
	var file string
	var jsonOut bool
	cmd := &cobra.Command{Use: "tree", Short: "Show catalog roots and locally observable gitlinks, including uninitialized children", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		p, err := repo.DiscoverPortfolio(cmd.Context(), file, app.Cfg.DiscoveryRoots())
		if err != nil {
			return err
		}
		if jsonOut {
			return json.NewEncoder(app.Out).Encode(p)
		}
		writePortfolio(app.Out, p)
		return nil
	}}
	catalogFlags(cmd, &file, &jsonOut)
	return cmd
}

func writePortfolio(w io.Writer, p repo.Portfolio) {
	for _, r := range p.Roots {
		fmt.Fprintf(w, "%s [%s · %s]\n", r.Repo, r.Kind, r.State)
		for _, path := range r.Paths {
			fmt.Fprintln(w, "  "+triage.SafeText(path))
		}
		depth := map[string]int{}
		for _, n := range r.Nodes {
			depth[n.Path] = depth[n.Parent] + 1
			details := []string{n.State}
			if !n.Expanded {
				details = append(details, "not expanded")
			}
			for _, v := range []string{n.Repo, n.Policy, n.Tier, n.Role} {
				if v != "" {
					details = append(details, v)
				}
			}
			fmt.Fprintf(w, "%s%s [%s]\n", strings.Repeat("  ", depth[n.Path]), triage.SafeText(n.Path), triage.SafeText(strings.Join(details, " · ")))
		}
	}
	for _, d := range p.Diagnostics {
		fmt.Fprintln(w, "! "+triage.SafeText(d))
	}
}
