package duckduckgo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Links that are dropped (unsafe schemes, DuckDuckGo's own pages, ads) must
// not use up the caller's result budget.
func TestSearchSkippedLinksDoNotConsumeResultBudget(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "unsafe.html"))
	}))
	defer server.Close()

	results, err := newTestClient(server.URL).Search(context.Background(), "q", 1)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 || results[0].URL != "https://safe.example/page" {
		t.Fatalf("results = %+v, want the one safe result", results)
	}
}

func TestParseSimpleResultsSkippedBlocksDoNotConsumeResultBudget(t *testing.T) {
	block := func(target, title string) string {
		return `<div class="result__body"><a class="result__a" href="/l/?uddg=` + target + `">` + title + `</a></div>`
	}
	page := strings.Join([]string{
		"<html><body>",
		block("https%3A%2F%2Fduckduckgo.com%2Fy.js", "Ad"),
		block("https%3A%2F%2Fa.example%2F", "A"),
		block("https%3A%2F%2Fb.example%2F", "B"),
		"</body></html>",
	}, "\n")

	results := parseSimpleResults(page, 2)
	if len(results) != 2 || results[0].Title != "A" || results[1].Title != "B" {
		t.Fatalf("results = %+v, want A and B", results)
	}
}
