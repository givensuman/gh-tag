package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/givensuman/gh-tag/api"
	"github.com/spf13/cobra"
)

func newViewCmd() *cobra.Command {
	var outputJSON bool

	cmd := &cobra.Command{
		Use:   "view <name>",
		Short: "Display detailed information about a tag",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			repo, err := CurrentRepo()
			if err != nil {
				return err
			}

			tag, tagObj, err := api.GetTag(repo.Owner, repo.Repo, name)
			if err != nil {
				return err
			}

			if outputJSON {
				return writeViewJSON(os.Stdout, repo, tag, tagObj)
			}

			fmt.Printf("Tag:    %s\n", tag.Name)
			fmt.Printf("Commit: %s\n", tag.Commit.SHA)

			if tagObj != nil {
				fmt.Printf("Author: %s <%s>\n", tagObj.Tagger.Name, tagObj.Tagger.Email)
				fmt.Printf("Date:   %s\n", tagObj.Tagger.Date)

				if tagObj.Message != "" {
					fmt.Printf("\n%s\n", tagObj.Message)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&outputJSON, "json", "J", false, "Output in JSON format")

	return cmd
}

// viewOutput is the JSON form of a single tag. The tagger and message are
// present for annotated tags only.
type viewOutput struct {
	Name    string  `json:"name"`
	SHA     string  `json:"sha"`
	URL     string  `json:"url"`
	Tagger  *tagger `json:"tagger,omitempty"`
	Message string  `json:"message,omitempty"`
}

type tagger struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

func writeViewJSON(w io.Writer, repo RepoContext, tag api.Tag, tagObj *api.TagObject) error {
	out := viewOutput{Name: tag.Name, SHA: tag.Commit.SHA, URL: formatURL(repo, tag.Name)}

	if tagObj != nil {
		out.Tagger = &tagger{tagObj.Tagger.Name, tagObj.Tagger.Email, tagObj.Tagger.Date}
		out.Message = tagObj.Message
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(out)
}
