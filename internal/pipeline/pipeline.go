// Package pipeline wires indexing and ranking into a small search engine.
package pipeline

import (
	"github.com/samit9495/search-relevance-pipeline/internal/index"
	"github.com/samit9495/search-relevance-pipeline/internal/rank"
)

type Engine struct {
	idx *index.Index
}

// Build indexes a corpus and returns a ready-to-query engine.
func Build(docs []index.Document) *Engine {
	idx := index.New()
	for _, d := range docs {
		idx.Add(d)
	}
	return &Engine{idx: idx}
}

type SearchHit struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	URL   string  `json:"url"`
	Score float64 `json:"score"`
}

// Search returns up to limit relevance-ranked hits for the query.
func (e *Engine) Search(query string, limit int) []SearchHit {
	ranked := rank.BM25(e.idx, query)
	hits := make([]SearchHit, 0, limit)
	for _, r := range ranked {
		if limit > 0 && len(hits) >= limit {
			break
		}
		doc, ok := e.idx.Doc(r.DocID)
		if !ok {
			continue
		}
		hits = append(hits, SearchHit{ID: doc.ID, Title: doc.Title, URL: doc.URL, Score: r.Score})
	}
	return hits
}
