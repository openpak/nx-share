package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDrawingRelay(t *testing.T) {
	path := "/_openpak/s3/" + strings.Repeat("a", 64)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != path || string(b) != "drawing" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("wrong relay request")
		}
		if r.Method == "POST" {
			http.Redirect(w, r, "/internal", 302)
			return
		}
		w.Header().Set("ETag", "test")
	}))
	defer backend.Close()
	s := &server{splatURL: backend.URL}
	s.init()
	for _, tc := range []struct {
		method, path string
		code         int
	}{{"PUT", path, 200}, {"POST", path, 502}, {"GET", path, 404}, {"PUT", path + "/../../internal", 404}, {"PUT", path + "?x", 404}} {
		r := httptest.NewRequest(tc.method, "https://"+host+tc.path, strings.NewReader("drawing"))
		r.Header.Set("Authorization", "private")
		r.Header.Set("Cookie", "secret")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.code || w.Code == 200 && w.Header().Get("ETag") != "test" {
			t.Fatal(w.Code)
		}
	}
}

type relayRoundTrip func(*http.Request) (*http.Response, error)

func (f relayRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTitleUploadDestinations(t *testing.T) {
	for slug, target := range map[string]string{"wonder": "openpak-wonder:21015", "jamboree": "openpak-super-mario-party-jamboree:21101"} {
		path := "/_openpak/" + slug + "/" + strings.Repeat("a", 64)
		s := &server{uploadTransport: relayRoundTrip(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != target || r.URL.Path != path || r.Header.Get("Authorization") != "" {
				t.Fatal("incorrect relay")
			}
			return &http.Response{StatusCode: 204, Body: http.NoBody}, nil
		})}
		s.init()
		req := httptest.NewRequest("PUT", "https://"+host+path, strings.NewReader("bytes"))
		req.Header.Set("Authorization", "private")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
}

func TestDrawingDownloadRelay(t *testing.T) {
	path := "/_openpak/s3/dl/" + strings.Repeat("b", 64)
	redirectPath := "/_openpak/s3/dl/" + strings.Repeat("c", 64)
	hugePath := "/_openpak/s3/dl/" + strings.Repeat("d", 64)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected download relay request: %s %s", r.Method, r.URL.Path)
		}
		switch r.URL.Path {
		case path:
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", `"dl-etag"`)
			_, _ = w.Write([]byte("attachment-payload"))
		case redirectPath:
			http.Redirect(w, r, "/internal", http.StatusFound)
		case hugePath:
			_, _ = w.Write(make([]byte, (256<<10)+1))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer backend.Close()
	s := &server{splatURL: backend.URL}
	s.init()

	// Valid download streams payload and headers without forwarding secrets.
	req := httptest.NewRequest(http.MethodGet, "https://"+host+path, nil)
	req.Header.Set("Authorization", "private")
	req.Header.Set("Cookie", "secret")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "attachment-payload" ||
		w.Header().Get("ETag") != `"dl-etag"` ||
		w.Header().Get("Content-Type") != "application/octet-stream" ||
		w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("download got code=%d body=%q headers=%v", w.Code, w.Body.String(), w.Header())
	}

	// Reject non-GET, query strings, traversal, redirects, and oversized payloads.
	for _, tc := range []struct {
		method, p string
		code      int
	}{
		{http.MethodPut, path, 404},
		{http.MethodGet, path + "?foo=1", 404},
		{http.MethodGet, "/_openpak/s3/dl/short", 404},
		{http.MethodGet, redirectPath, 502},
		{http.MethodGet, hugePath, 502},
	} {
		r := httptest.NewRequest(tc.method, "https://"+host+tc.p, nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, r)
		if rec.Code != tc.code {
			t.Fatalf("%s %s: got %d want %d", tc.method, tc.p, rec.Code, tc.code)
		}
	}
}
