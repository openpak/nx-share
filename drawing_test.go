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
