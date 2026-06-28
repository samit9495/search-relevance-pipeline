package fetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchAllPreservesOrderAndBodies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "body for %s", r.URL.Path)
	}))
	defer srv.Close()

	urls := []string{
		srv.URL + "/a",
		srv.URL + "/b",
		srv.URL + "/c",
		srv.URL + "/d",
	}

	results := New(2).FetchAll(context.Background(), urls)

	if len(results) != len(urls) {
		t.Fatalf("got %d results, want %d", len(results), len(urls))
	}
	for i, path := range []string{"/a", "/b", "/c", "/d"} {
		if results[i].Err != nil {
			t.Fatalf("result %d error: %v", i, results[i].Err)
		}
		want := "body for " + path
		if results[i].Body != want {
			t.Fatalf("result %d body = %q, want %q", i, results[i].Body, want)
		}
	}
}

func TestFetchAllReportsErrors(t *testing.T) {
	// Port 0 on an unreachable scheme yields a transport error per URL.
	results := New(1).FetchAll(context.Background(), []string{"http://127.0.0.1:0/x"})
	if len(results) != 1 || results[0].Err == nil {
		t.Fatalf("expected a fetch error, got %+v", results)
	}
}
