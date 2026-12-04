package cmd

import (
	"fmt"
	"os"

	"github.com/givensuman/gh-tag/api"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	var skipPrompt bool

	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a tag from the remote repository",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			repo, err := CurrentRepo()
			if err != nil {
				return err
			}

			if !skipPrompt {
				ok, err := confirm(os.Stdin, os.Stderr, fmt.Sprintf("Delete tag %q from %s/%s?", name, repo.Owner, repo.Repo))
				if err != nil {
					return err
				}

				if !ok {
					fmt.Println("Aborted.")
					return nil
				}
			}

			if err := api.DeleteTag(repo.Owner, repo.Repo, name); err != nil {
				return fmt.Errorf("failed to delete remote tag: %w", err)
			}

			fmt.Printf("Deleted remote tag %s\n", name)

			return nil
		},
	}

	cmd.Flags().BoolVarP(&skipPrompt, "confirm", "y", false, "Skip confirmation prompt")

	return cmd
}
