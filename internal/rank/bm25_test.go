package rank

import (
	"testing"

	"github.com/samit9495/search-relevance-pipeline/internal/index"
)

func buildIndex() *index.Index {
	idx := index.New()
	idx.Add(index.Document{ID: "d1", Title: "Go concurrency", Text: "Goroutines and channels make concurrency in Go simple and powerful."})
	idx.Add(index.Document{ID: "d2", Title: "Python", Text: "Python is a popular language for data science and scripting."})
	idx.Add(index.Document{ID: "d3", Title: "Databases", Text: "PostgreSQL is a relational database with strong concurrency support."})
	return idx
}

func TestBM25RanksMostRelevantFirst(t *testing.T) {
	results := BM25(buildIndex(), "go concurrency goroutines")
	if len(results) == 0 {
		t.Fatal("expected results, got none")
	}
	if results[0].DocID != "d1" {
		t.Fatalf("top result = %s, want d1", results[0].DocID)
	}
}

func TestBM25ScoresDescend(t *testing.T) {
	results := BM25(buildIndex(), "concurrency")
	for i := 1; i < len(results); i++ {
		if results[i-1].Score < results[i].Score {
			t.Fatalf("results not sorted descending at %d: %v", i, results)
		}
	}
}

func TestBM25NoMatch(t *testing.T) {
	results := BM25(buildIndex(), "kubernetes")
	if len(results) != 0 {
		t.Fatalf("expected no results for unmatched query, got %d", len(results))
	}
}
