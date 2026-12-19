package main

import (
	"io"
	"net/http"
	"regexp"
	"time"
)

// Only pass opaque upload and download capabilities to the title. Never relay applet cookies,
// authorization, caller-controlled destinations or redirects to internal services.
var (
	drawingPath         = regexp.MustCompile("^/_openpak/(s3|wonder|jamboree)/[a-f0-9]{64}$")
	drawingDownloadPath = regexp.MustCompile("^/_openpak/s3/dl/[a-f0-9]{64}$")
)

func (s *server) forwardDrawing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.RawPath != "" || r.URL.RawQuery != "" {
		http.NotFound(w, r)
		return
	}
	const max = 256 << 10
	if r.Method == http.MethodGet && drawingDownloadPath.MatchString(r.URL.Path) {
		s.forwardDrawingDownload(w, r, max)
		return
	}
	match := drawingPath.FindStringSubmatch(r.URL.Path)
	if match == nil || (r.Method != "PUT" && r.Method != "POST") {
		http.NotFound(w, r)
		return
	}
	if r.ContentLength > max {
		w.WriteHeader(413)
		return
	}
	target := s.splatURL
	switch match[1] {
	case "wonder":
		target = "http://openpak-wonder:21015"
	case "jamboree":
		target = "http://openpak-super-mario-party-jamboree:21101"
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, target+r.URL.Path, http.MaxBytesReader(w, r.Body, max))
	if err != nil {
		w.WriteHeader(502)
		return
	}
	req.ContentLength = r.ContentLength
	client := http.Client{Transport: s.uploadTransport, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		w.WriteHeader(502)
		return
	}
	if etag := res.Header.Get("ETag"); etag != "" {
		w.Header().Set("ETag", etag)
	}
	w.WriteHeader(res.StatusCode)
}

func (s *server) forwardDrawingDownload(w http.ResponseWriter, r *http.Request, max int64) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.splatURL+r.URL.Path, nil)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	client := http.Client{Transport: s.uploadTransport, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		w.WriteHeader(502)
		return
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil || int64(len(body)) > max {
		w.WriteHeader(502)
		return
	}
	if ct := res.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if etag := res.Header.Get("ETag"); etag != "" {
		w.Header().Set("ETag", etag)
	}
	w.WriteHeader(res.StatusCode)
	if res.StatusCode == http.StatusOK && len(body) > 0 {
		_, _ = w.Write(body)
	}
}
