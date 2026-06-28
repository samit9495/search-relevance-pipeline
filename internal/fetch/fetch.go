// Package fetch concurrently retrieves URLs using a bounded worker pool with
// context-aware cancellation — the data-ingestion stage of the pipeline.
package fetch

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL  string
	Body string
	Err  error
}

type Fetcher struct {
	Client      *http.Client
	Concurrency int
}

func New(concurrency int) *Fetcher {
	return &Fetcher{
		Client:      &http.Client{Timeout: 10 * time.Second},
		Concurrency: concurrency,
	}
}

// FetchAll retrieves every URL concurrently and returns results in the same
// order as the input. At most Concurrency requests run at once.
func (f *Fetcher) FetchAll(ctx context.Context, urls []string) []Result {
	concurrency := f.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}

	results := make([]Result, len(urls))
	jobs := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = f.fetchOne(ctx, urls[i])
			}
		}()
	}

	for i := range urls {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func (f *Fetcher) fetchOne(ctx context.Context, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	resp, err := f.Client.Do(req)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	return Result{URL: url, Body: string(body)}
}
