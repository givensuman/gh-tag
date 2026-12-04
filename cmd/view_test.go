package cmd

import (
	"strings"
	"testing"

	"github.com/givensuman/gh-tag/api"
)

func TestWriteViewJSON(t *testing.T) {
	repo := RepoContext{Host: "github.com", Owner: "o", Repo: "r"}
	tag := api.Tag{Name: "v1"}
	tag.Commit.SHA = "abc"

	var lightweight strings.Builder
	if err := writeViewJSON(&lightweight, repo, tag, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name": "v1"`, `"sha": "abc"`, `"url": "https://github.com/o/r/releases/tag/v1"`} {
		if !strings.Contains(lightweight.String(), want) {
			t.Errorf("missing %s in %s", want, lightweight.String())
		}
	}
	if strings.Contains(lightweight.String(), "tagger") {
		t.Errorf("a lightweight tag has no tagger: %s", lightweight.String())
	}

	var annotated strings.Builder
	if err := writeViewJSON(&annotated, repo, tag, &api.TagObject{Message: "notes"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(annotated.String(), `"message": "notes"`) {
		t.Errorf("missing message: %s", annotated.String())
	}
}
