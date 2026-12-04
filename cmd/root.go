// Package cmd defines the root command and shared
// functionality for the gh-tag CLI tool.
package cmd

import (
	"fmt"
	"os"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/spf13/cobra"
)

var rootRepo string

// version is set at release time with -ldflags.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "gh-tag",
	Version: version,
	Short:   "Manage GitHub tags remotely",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		if rootRepo != "" {
			return os.Setenv("GH_REPO", rootRepo)
		}

		return nil
	},
}

// RepoContext holds resolved owner/repo for subcommands.
type RepoContext struct {
	Host  string
	Owner string
	Repo  string
}

// CurrentRepo resolves the owner and repo from the current git remote,
// or from GH_REPO environment variable.
func CurrentRepo() (RepoContext, error) {
	r, err := repository.Current()
	if err != nil {
		return RepoContext{}, fmt.Errorf("could not determine repository: %w", err)
	}

	// api.DefaultRESTClient ignores the repository's host and uses GH_HOST,
	// so set it to keep requests on the same server as the repository.
	if err := os.Setenv("GH_HOST", r.Host); err != nil {
		return RepoContext{}, fmt.Errorf("could not set repository host: %w", err)
	}

	return RepoContext{Host: r.Host, Owner: r.Owner, Repo: r.Name}, nil
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&rootRepo, "repo", "", "Repository to use (owner/repo), overrides git remote detection")
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newCreateCmd())
	rootCmd.AddCommand(newDeleteCmd())
	rootCmd.AddCommand(newViewCmd())
}
