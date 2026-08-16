package main

import (
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

// result 是单次探测的结果。
type result struct {
	url     string
	ok      bool
	latency time.Duration
	code    int
	err     error
}

func main() {
	timeout := 5 * time.Second
	if len(os.Args) < 2 {
		fmt.Println("用法: pathprobe http://a http://b ...")
		os.Exit(2)
	}
	urls := os.Args[1:]

	results := probeAll(urls, timeout)
	sort.Slice(results, func(i, j int) bool {
		return results[i].url < results[j].url
	})

	var failed int
	for _, r := range results {
		if r.ok {
			fmt.Printf("%-40s %v  (%d)\n", r.url, r.latency, r.code)
		} else {
			failed++
			fmt.Printf("%-40s FAIL  %v\n", r.url, r.err)
		}
	}
	if failed > 0 {
		os.Exit(1)
	}
}

// probeAll 并发探测所有 URL，每个单独超时。
func probeAll(urls []string, timeout time.Duration) []result {
	var wg sync.WaitGroup
	ch := make(chan result, len(urls))
	client := &http.Client{Timeout: timeout}

	for _, u := range urls {
		u := u
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			resp, err := client.Get(u)
			lat := time.Since(start)
			if err != nil {
				ch <- result{url: u, ok: false, err: err}
				return
			}
			resp.Body.Close()
			ch <- result{url: u, ok: true, latency: lat, code: resp.StatusCode}
		}()
	}
	wg.Wait()
	close(ch)

	out := make([]result, 0, len(urls))
	for r := range ch {
		out = append(out, r)
	}
	return out
}
