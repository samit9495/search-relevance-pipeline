package pipeline

import (
	"testing"

	"github.com/samit9495/search-relevance-pipeline/internal/index"
)

func corpus() []index.Document {
	return []index.Document{
		{ID: "d1", Title: "Go concurrency", URL: "https://example.com/go", Text: "Goroutines and channels power concurrency in Go."},
		{ID: "d2", Title: "Python data", URL: "https://example.com/py", Text: "Python is popular for data science."},
		{ID: "d3", Title: "Postgres", URL: "https://example.com/pg", Text: "PostgreSQL handles concurrency with MVCC."},
	}
}

func TestSearchReturnsRankedHits(t *testing.T) {
	engine := Build(corpus())
	hits := engine.Search("go goroutines concurrency", 10)

	if len(hits) == 0 {
		t.Fatal("expected hits")
	}
	if hits[0].ID != "d1" {
		t.Fatalf("top hit = %s, want d1", hits[0].ID)
	}
	if hits[0].URL != "https://example.com/go" {
		t.Fatalf("top hit URL = %s, want the go doc URL", hits[0].URL)
	}
}

func TestSearchRespectsLimit(t *testing.T) {
	engine := Build(corpus())
	hits := engine.Search("concurrency", 1)
	if len(hits) != 1 {
		t.Fatalf("got %d hits, want 1", len(hits))
	}
}
