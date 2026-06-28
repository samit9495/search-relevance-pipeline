// Package rank scores documents against a query using Okapi BM25 — the
// relevance function behind most production search engines.
package rank

import (
	"math"
	"sort"

	"github.com/samit9495/search-relevance-pipeline/internal/index"
	"github.com/samit9495/search-relevance-pipeline/internal/tokenize"
)

// BM25 tuning constants. k1 controls term-frequency saturation; b controls
// document-length normalization.
const (
	k1 = 1.5
	b  = 0.75
)

type Result struct {
	DocID string
	Score float64
}

// BM25 returns documents ranked by relevance to the query (highest first).
// Ties are broken by DocID for deterministic output.
func BM25(idx *index.Index, query string) []Result {
	terms := tokenize.Tokenize(query)
	n := float64(idx.NumDocs())
	avg := idx.AvgDocLen()
	if avg == 0 {
		return nil
	}

	scores := make(map[string]float64)
	for _, term := range terms {
		postings := idx.Postings(term)
		df := float64(len(postings))
		if df == 0 {
			continue
		}
		idf := math.Log(1 + (n-df+0.5)/(df+0.5))
		for docID, tf := range postings {
			dl := float64(idx.DocLen(docID))
			denom := float64(tf) + k1*(1-b+b*dl/avg)
			scores[docID] += idf * (float64(tf) * (k1 + 1)) / denom
		}
	}

	results := make([]Result, 0, len(scores))
	for id, s := range scores {
		results = append(results, Result{DocID: id, Score: s})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].DocID < results[j].DocID
		}
		return results[i].Score > results[j].Score
	})
	return results
}
