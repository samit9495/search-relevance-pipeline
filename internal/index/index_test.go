package index

import "testing"

func TestIndexAddAndStats(t *testing.T) {
	idx := New()
	idx.Add(Document{ID: "d1", Title: "Paris", Text: "Paris is the capital of France."})
	idx.Add(Document{ID: "d2", Title: "Berlin", Text: "Berlin is the capital of Germany."})

	if idx.NumDocs() != 2 {
		t.Fatalf("NumDocs = %d, want 2", idx.NumDocs())
	}

	// "capital" appears in both documents.
	capital := idx.Postings("capital")
	if len(capital) != 2 {
		t.Fatalf("postings for 'capital' = %d docs, want 2", len(capital))
	}

	// "paris" appears in d1 twice (title + body).
	if got := idx.Postings("paris")["d1"]; got != 2 {
		t.Fatalf("tf(paris, d1) = %d, want 2", got)
	}

	if idx.AvgDocLen() <= 0 {
		t.Fatalf("AvgDocLen = %f, want > 0", idx.AvgDocLen())
	}
}

func TestUnknownTermHasNoPostings(t *testing.T) {
	idx := New()
	idx.Add(Document{ID: "d1", Text: "hello world"})
	if idx.Postings("missing") != nil {
		t.Fatalf("expected nil postings for unknown term")
	}
}
