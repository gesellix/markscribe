package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shurcooL/githubv4"
)

// TestQueryGitHubResetsNullFields makes sure a null field in a later
// response does not keep the value from an earlier response, since the
// query structs are package-level and reused between calls.
func TestQueryGitHubResetsNullFields(t *testing.T) {
	responses := []string{
		`{"data":{"repository":{"nameWithOwner":"o/first","description":"first description"}}}`,
		`{"data":{"repository":{"nameWithOwner":"o/second","description":null}}}`,
	}
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, responses[calls])
		calls++
	}))
	defer srv.Close()

	oldClient := gitHubClient
	gitHubClient = githubv4.NewEnterpriseClient(srv.URL, srv.Client())
	defer func() { gitHubClient = oldClient }()

	var q struct {
		Repository struct {
			NameWithOwner githubv4.String
			Description   githubv4.String
		} `graphql:"repository(owner:\"o\", name:\"r\")"`
	}

	if err := queryGitHub(&q, nil); err != nil {
		t.Fatal(err)
	}
	if q.Repository.Description != "first description" {
		t.Fatalf("first call: description = %q, want %q", q.Repository.Description, "first description")
	}

	if err := queryGitHub(&q, nil); err != nil {
		t.Fatal(err)
	}
	if q.Repository.NameWithOwner != "o/second" {
		t.Fatalf("second call: nameWithOwner = %q, want %q", q.Repository.NameWithOwner, "o/second")
	}
	if q.Repository.Description != "" {
		t.Errorf("second call: description = %q, want empty (null must not keep the previous value)", q.Repository.Description)
	}
}
