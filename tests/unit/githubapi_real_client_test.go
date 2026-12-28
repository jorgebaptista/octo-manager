package githubapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-github/v67/github"
	"github.com/jorgebaptista/octo-manager/internal/githubapi"
)

// newFakeGitHub returns a real client that talks to a local server standing in for GitHub.
func newFakeGitHub(t *testing.T, mux *http.ServeMux) *githubapi.RealGitHubClient {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL + "/")
	if err != nil {
		t.Fatalf("failed to parse the server URL: %v", err)
	}
	gh := github.NewClient(nil)
	gh.BaseURL = base
	return githubapi.NewRealGitHubClient(gh)
}

func respond(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()
	w.WriteHeader(status)
	if _, err := fmt.Fprint(w, body); err != nil {
		t.Errorf("failed to write the response: %v", err)
	}
}

func TestRealClient_CreateRepo_PicksTheOwnersEndpoint(t *testing.T) {
	tests := map[string]struct{ owner, wantPath string }{
		"own account":               {"octocat", "/user/repos"},
		"own account, other casing": {"OctoCat", "/user/repos"},
		"organisation":              {"my-org", "/orgs/my-org/repos"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var gotPath string
			mux := http.NewServeMux()
			mux.HandleFunc("GET /user", func(w http.ResponseWriter, _ *http.Request) {
				respond(t, w, http.StatusOK, `{"login":"octocat"}`)
			})
			mux.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				respond(t, w, http.StatusCreated, `{"name":"new-repo"}`)
			})

			repo, err := newFakeGitHub(t, mux).CreateRepoForOwner(context.Background(), tc.owner, "new-repo")
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if gotPath != tc.wantPath {
				t.Errorf("expected a request to %s, got %s", tc.wantPath, gotPath)
			}
			if repo.GetName() != "new-repo" {
				t.Errorf("expected new-repo, got %q", repo.GetName())
			}
		})
	}
}

func TestRealClient_ListRepos_ReadsEveryPage(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/repos", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			respond(t, w, http.StatusOK, `[{"name":"second-page"}]`)
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<http://%s/user/repos?page=2>; rel="next"`, r.Host))
		respond(t, w, http.StatusOK, `[{"name":"first-page"}]`)
	})

	repos, err := newFakeGitHub(t, mux).ListReposForOwner(context.Background(), "octocat")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("expected 2 repositories, got %d", len(repos))
	}
}

func TestRealClient_DeleteRepo_WorksBeyondTheFirstPage(t *testing.T) {
	deleted := false
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/repos", func(w http.ResponseWriter, _ *http.Request) {
		respond(t, w, http.StatusOK, `[{"name":"first-page"}]`)
	})
	mux.HandleFunc("DELETE /repos/octocat/old-repo", func(w http.ResponseWriter, _ *http.Request) {
		deleted = true
		w.WriteHeader(http.StatusNoContent)
	})

	if err := newFakeGitHub(t, mux).DeleteRepoForOwner(context.Background(), "octocat", "old-repo"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !deleted {
		t.Error("expected the repository to be deleted")
	}
}

func TestRealClient_DeleteRepo_NotFound(t *testing.T) {
	err := newFakeGitHub(t, http.NewServeMux()).DeleteRepoForOwner(context.Background(), "octocat", "missing")
	if err == nil || err.Error() != "repository not found" {
		t.Fatalf("expected 'repository not found', got %v", err)
	}
}
