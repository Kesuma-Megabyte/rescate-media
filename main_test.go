package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDiskImageAndJPEGIntegrity(t *testing.T) {
	d, e := os.ReadFile("demostracion.img")
	if e != nil {
		t.Fatal(e)
	}
	list, e := findJPEG(d)
	if e != nil || len(list) != 2 {
		t.Fatalf("expected two JPEGs, got %v %v", list, e)
	}
	for _, s := range list {
		m, e := jpeg.Decode(bytes.NewReader(d[s.start:s.end]))
		if e != nil || m.Bounds() != image.Rect(0, 0, 48, 30) {
			t.Fatalf("bad jpeg: %v", e)
		}
	}
	bad := append([]byte{0xff, 0xd8, 0xff, 0xe0, 0xff, 0xff}, d[list[0].start:list[0].end-2]...)
	got, _ := findJPEG(bad)
	if len(got) != 0 {
		t.Fatalf("truncated jpeg accepted: %v", got)
	}
}

func TestLocalUIAndDownload(t *testing.T) {
	const host = "127.0.0.1:1234"
	const token = "test"
	h := localHandler(host, token)
	check := func(method, path string, data []byte, origin, auth string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "http://"+host+path, bytes.NewReader(data))
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if auth != "" {
			req.Header.Set("X-Local-Token", auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d", method, path, w.Code, want)
		}
		return w
	}
	home := check("GET", "/", nil, "", "", http.StatusOK).Body.String()
	if !strings.Contains(home, "Rescate Media") || !strings.Contains(home, "content=\"test\"") {
		t.Fatal("invalid home page")
	}
	check("GET", "/style.css", nil, "", "", 200)
	check("GET", "/app.js", nil, "", "", 200)
	check("GET", "/logo.png", nil, "", "", 200)
	d, e := os.ReadFile("demostracion.img")
	if e != nil {
		t.Fatal(e)
	}
	check("POST", "/recover", d, "", "", 403)
	check("POST", "/recover", d, "null", token, 403)
	check("POST", "/recover", nil, "http://"+host, token, 413)
	check("POST", "/recover", []byte{0, 0, 0}, "http://"+host, token, 204)
	w := check("POST", "/recover", d, "http://"+host, token, 200)
	if w.Header().Get("X-Recovered-Count") != "2" {
		t.Fatal("unexpected count")
	}
	zr, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if e != nil || len(zr.File) != 2 {
		t.Fatalf("unexpected ZIP: %v", e)
	}
	list, _ := findJPEG(d)
	for i, f := range zr.File {
		in, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(in)
		_ = in.Close()
		if e != nil || !bytes.Equal(b, d[list[i].start:list[i].end]) {
			t.Fatal("JPEG differs from source")
		}
	}
}
