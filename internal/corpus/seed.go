// Package corpus provides a small built-in document set so the server runs and
// returns meaningful results out of the box.
package corpus

import "github.com/samit9495/search-relevance-pipeline/internal/index"

func Seed() []index.Document {
	return []index.Document{
		{ID: "go-concurrency", Title: "Concurrency in Go", URL: "https://go.dev/tour/concurrency", Text: "Go makes concurrency approachable with goroutines and channels. A goroutine is a lightweight thread; channels let goroutines communicate and synchronize safely."},
		{ID: "bm25", Title: "Okapi BM25", URL: "https://en.wikipedia.org/wiki/Okapi_BM25", Text: "BM25 is a ranking function used by search engines to estimate the relevance of documents to a search query based on term frequency and inverse document frequency."},
		{ID: "rag", Title: "Retrieval-Augmented Generation", URL: "https://example.com/rag", Text: "Retrieval-augmented generation grounds a language model's answer in retrieved documents, improving accuracy and enabling citations to sources."},
		{ID: "privacy-search", Title: "Privacy-preserving search", URL: "https://example.com/privacy", Text: "Privacy-preserving search returns relevant results without tracking users, storing queries, or building advertising profiles."},
		{ID: "inverted-index", Title: "Inverted index", URL: "https://example.com/inverted-index", Text: "An inverted index maps each term to the documents that contain it, enabling fast full-text search over large corpora."},
	}
}
