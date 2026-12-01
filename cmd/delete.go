package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/givensuman/gh-tag/api"
)

func newDeleteCmd() *cobra.Command {
	var confirm bool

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

			if !confirm {
				fmt.Fprintf(os.Stderr, "Delete tag %q from %s/%s? [y/N] ", name, repo.Owner, repo.Repo)
				var response string
				_, err := fmt.Fscan(os.Stdin, &response)
				if err != nil {
					return fmt.Errorf("failed to read confirmation response: %w", err)
				}

				if response != "y" && response != "Y" {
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

	cmd.Flags().BoolVarP(&confirm, "confirm", "y", false, "Skip confirmation prompt")

	return cmd
}
