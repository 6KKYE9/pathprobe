package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbeAll(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer ok.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer bad.Close()

	results := probeAll([]string{ok.URL, bad.URL, "http://127.0.0.1:1"}, 2*time.Second)
	if len(results) != 3 {
		t.Fatalf("应有 3 个结果，实际 %d", len(results))
	}
	byURL := make(map[string]result)
	for _, r := range results {
		byURL[r.url] = r
	}
	if !byURL[ok.URL].ok {
		t.Fatal("好的服务器该 ok")
	}
	if !byURL[bad.URL].ok {
		t.Fatal("500 也算连通（ok），只是 code 不同")
	}
	if byURL["http://127.0.0.1:1"].ok {
		t.Fatal("连不上的该 FAIL")
	}
}

func TestProbeAllEmpty(t *testing.T) {
	if got := probeAll(nil, time.Second); len(got) != 0 {
		t.Fatal("空输入应返回空")
	}
}
