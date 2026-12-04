package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeAPI answers each request with the status and body that reply returns.
func fakeAPI(t *testing.T, reply func(*http.Request) (int, string)) {
	t.Helper()

	original := newClient
	t.Cleanup(func() { newClient = original })

	newClient = func() (*api.RESTClient, error) {
		return api.NewRESTClient(api.ClientOptions{
			Host:      "github.com",
			AuthToken: "test",
			Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				status, body := reply(r)

				return &http.Response{
					StatusCode: status,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
					Request:    r,
				}, nil
			}),
		})
	}
}

func TestListTagsSearchesAndLimits(t *testing.T) {
	fakeAPI(t, func(r *http.Request) (int, string) {
		if r.URL.Query().Get("page") == "1" {
			return 200, `[{"name":"v2.0"},{"name":"v1.1"},{"name":"v1.0"}]`
		}
		return 200, `[]`
	})

	tags, err := ListTags("o", "r", 1, "v1.")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].Name != "v1.1" {
		t.Errorf("got %+v", tags)
	}
}

func TestGetTagResolvesAnnotatedTags(t *testing.T) {
	fakeAPI(t, func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/git/ref/") {
			return 200, `{"object":{"sha":"tagsha","type":"tag"}}`
		}
		return 200, `{"message":"notes","object":{"sha":"commitsha","type":"commit"}}`
	})

	tag, obj, err := GetTag("o", "r", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if tag.Commit.SHA != "commitsha" || obj == nil || obj.Message != "notes" {
		t.Errorf("got %+v, %+v", tag, obj)
	}
}

func TestDeleteTagReportsAMissingTag(t *testing.T) {
	fakeAPI(t, func(*http.Request) (int, string) {
		return 422, `{"message":"Reference does not exist"}`
	})

	err := DeleteTag("o", "r", "v9")
	if err == nil || !strings.Contains(err.Error(), `tag "v9" not found`) {
		t.Errorf("got %v", err)
	}
}

func TestEscapeRefKeepsSlashes(t *testing.T) {
	if got := escapeRef("release/v1?"); got != "release/v1%3F" {
		t.Errorf("got %q", got)
	}
}
