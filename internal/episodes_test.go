package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListEpisodesBuildsQueryParams(t *testing.T) {
	t.Parallel()

	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]Episode{})
	}))
	defer ts.Close()

	cfg := NewConfig(ts.URL, "test-key")
	_, err := cfg.ListEpisodes("2", true, true, true, true)
	if err != nil {
		t.Fatalf("ListEpisodes returned error: %v", err)
	}

	for _, want := range []string{
		"status=2",
		"includeTranscript=true",
		"includeChapters=true",
		"includeDownloads=true",
		"includePeople=true",
	} {
		if !strings.Contains(gotQuery, want) {
			t.Fatalf("raw query %q does not contain %q", gotQuery, want)
		}
	}
}
