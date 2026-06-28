# search-relevance-pipeline

A small, **concurrent search-relevancy pipeline** in Go: fetch sources with a bounded worker pool, build an **inverted index**, and rank with **BM25**, served over HTTP.

It's modelled on the kind of work [DuckDuckGo](https://duckduckgo.com) describes on its Backend team — *"sophisticated data-processing pipelines that maintain search relevancy"* — and is built privacy-first: it ranks content and **never logs or stores the user's query**.

> Companion project: [`private-ai-answer-gateway`](../private-ai-answer-gateway) (Node.js/TypeScript) — a citation-grounded AI answer gateway that can consume the ranked `results` this service returns as its `sources`.

## What it demonstrates

| Area | Where |
|------|-------|
| **Go concurrency** | bounded worker pool with goroutines + channels + `context` cancellation (`internal/fetch`) |
| **Search relevancy** | inverted index + BM25 ranking with length normalization (`internal/index`, `internal/rank`) |
| **Clean architecture** | small, independently tested packages composed in `internal/pipeline` |
| **Production hygiene** | graceful shutdown, table-driven tests, `go vet` + `-race` in CI (`cmd/server`, CI) |

## Quick start

```bash
go test ./...        # all packages, run with -race in CI
go run ./cmd/server  # starts on :8090 with a seeded corpus
```

Query it:

```bash
curl -s 'localhost:8090/search?q=go+concurrency+goroutines&limit=3' | jq
```

```json
{
  "query": "go concurrency goroutines",
  "results": [
    { "id": "go-concurrency", "title": "Concurrency in Go", "url": "https://go.dev/tour/concurrency", "score": 3.12 },
    { "id": "inverted-index", "title": "Inverted index", "url": "https://example.com/inverted-index", "score": 0.41 }
  ]
}
```

## API

- `GET /healthz` → `{"status":"ok"}`
- `GET /search?q=<query>&limit=<n>` → ranked results `[{id, title, url, score}]`

## How ranking works

BM25 scores each document by how often query terms appear (term frequency, with saturation via `k1`) weighted by how rare each term is across the corpus (inverse document frequency), normalized by document length (`b`). See `internal/rank/bm25.go`.

## Layout

```
cmd/server          HTTP server, graceful shutdown, seeded corpus
internal/fetch      concurrent, context-aware URL fetcher (worker pool)
internal/tokenize   shared tokenizer (index + query use the same one)
internal/index      inverted index + document-length stats
internal/rank       Okapi BM25 ranking
internal/pipeline   index + rank composed into a search engine
internal/corpus     built-in seed documents
```

## Tech

Go 1.26 · standard library only (no third-party deps) · Docker (distroless) · GitHub Actions CI.

## License

MIT
