// Package index builds an in-memory inverted index plus the document-length
// statistics BM25 ranking needs.
package index

import "github.com/samit9495/search-relevance-pipeline/internal/tokenize"

type Document struct {
	ID    string
	Title string
	URL   string
	Text  string
}

type Index struct {
	docs        map[string]Document
	docLen      map[string]int
	postings    map[string]map[string]int // term -> docID -> term frequency
	totalDocLen int
}

func New() *Index {
	return &Index{
		docs:     make(map[string]Document),
		docLen:   make(map[string]int),
		postings: make(map[string]map[string]int),
	}
}

// Add indexes a document. Title and body are tokenized together.
func (idx *Index) Add(doc Document) {
	tokens := tokenize.Tokenize(doc.Title + " " + doc.Text)
	idx.docs[doc.ID] = doc
	idx.docLen[doc.ID] = len(tokens)
	idx.totalDocLen += len(tokens)
	for _, term := range tokens {
		if idx.postings[term] == nil {
			idx.postings[term] = make(map[string]int)
		}
		idx.postings[term][doc.ID]++
	}
}

func (idx *Index) NumDocs() int { return len(idx.docs) }

func (idx *Index) Doc(id string) (Document, bool) {
	d, ok := idx.docs[id]
	return d, ok
}

func (idx *Index) DocLen(id string) int { return idx.docLen[id] }

func (idx *Index) AvgDocLen() float64 {
	if len(idx.docs) == 0 {
		return 0
	}
	return float64(idx.totalDocLen) / float64(len(idx.docs))
}

// Postings returns docID -> term frequency for a term (nil if absent).
func (idx *Index) Postings(term string) map[string]int { return idx.postings[term] }
