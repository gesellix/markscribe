package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shurcooL/githubv4"
)

// Repositories without a description come back as null. They must not inherit
// the description of the repository decoded before them.
func TestRecentReleasesDoesNotLeakDescriptions(t *testing.T) {
	descriptions := map[string]interface{}{
		"me/first":  "First description",
		"me/second": nil,
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "application/json")

		if strings.Contains(req.Query, "contributionsCollection") {
			var repos []string
			for _, n := range []string{"me/first", "me/second"} {
				repos = append(repos, fmt.Sprintf(`{"repository":{"nameWithOwner":%q,"url":"https://github.com/%s","description":null,"isPrivate":false},"contributions":{"edges":[{"node":{"occurredAt":"2026-11-01T00:00:00Z"}}]}}`, n, n))
			}
			fmt.Fprintf(w, `{"data":{"user":{"contributionsCollection":{"commitContributionsByRepository":[%s]}}}}`, strings.Join(repos, ","))
			return
		}

		name := fmt.Sprintf("%v/%v", req.Variables["owner"], req.Variables["name"])
		desc, _ := json.Marshal(descriptions[name])
		fmt.Fprintf(w, `{"data":{"repository":{"nameWithOwner":%q,"url":"https://github.com/%s","description":%s,"isPrivate":false,"releases":{"nodes":[{"name":"v1","tagName":"v1","publishedAt":"2026-11-02T00:00:00Z","url":"https://github.com/%s/releases/tag/v1","isPrerelease":false,"isDraft":false}]}}}}`, name, name, desc, name)
	}))
	defer srv.Close()

	oldClient, oldUser := gitHubClient, username
	defer func() { gitHubClient, username = oldClient, oldUser }()
	gitHubClient = githubv4.NewEnterpriseClient(srv.URL, srv.Client())
	username = "me"

	got := map[string]string{}
	for _, r := range recentReleases(10) {
		got[r.Name] = r.Description
	}
	if got["me/first"] != "First description" {
		t.Errorf("me/first description = %q, want %q", got["me/first"], "First description")
	}
	if d, ok := got["me/second"]; !ok || d != "" {
		t.Errorf("me/second description = %q (present: %v), want empty", d, ok)
	}
}
