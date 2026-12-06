package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type testDisk struct{ *bytes.Reader }

func (testDisk) Close() error { return nil }
func testCard(t *testing.T) ([]byte, []byte) {
	t.Helper()
	var f bytes.Buffer
	if e := jpeg.Encode(&f, image.NewRGBA(image.Rect(0, 0, 24, 16)), nil); e != nil {
		t.Fatal(e)
	}
	disk := make([]byte, stepBytes+8192)
	copy(disk[stepBytes-30:], f.Bytes())
	return disk, f.Bytes()
}
func TestVolumeReadsAcrossWindow(t *testing.T) {
	d, f := testCard(t)
	var scanned int64
	results, why := scanVolume(context.Background(), bytes.NewReader(d), int64(len(d)), func(n int64, _ int) { scanned = n })
	if why != "" || len(results) != 1 || scanned != int64(len(d)) || results[0].Offset != stepBytes-30 || !bytes.Equal(results[0].Data, f) {
		t.Fatalf("unexpected scan reason=%q count=%d scanned=%d", why, len(results), scanned)
	}
	ctx, c := context.WithCancel(context.Background())
	c()
	results, why = scanVolume(ctx, bytes.NewReader(d), int64(len(d)), func(int64, int) {})
	if why != "cancelled" || len(results) != 0 {
		t.Fatal("cancellation not honored")
	}
}
func TestDriveWorkflowAndReadOnlyBoundary(t *testing.T) {
	d, f := testCard(t)
	var opened, saved atomic.Int32
	deps := driveDeps{list: func() []driveInfo { return []driveInfo{{ID: "E", Label: "TEST", Bytes: uint64(len(d))}} },
		open: func(id string) (volume, error) {
			if id != "E" {
				return volume{}, errSource
			}
			opened.Add(1)
			return volume{testDisk{bytes.NewReader(d)}, int64(len(d)), 7}, nil
		},
		save: func(origin uint32, images []photo) (string, error) {
			if origin != 7 || len(images) != 1 || !bytes.Equal(images[0].Data, f) {
				return "", fmt.Errorf("unexpected output")
			}
			saved.Add(1)
			return `C:\Rescate-prueba`, nil
		}}
	h := guardedDriveHandler("localhost:3456", "secret", http.NotFoundHandler(), deps)
	query := func(method, path, body, token string) (int, []byte) {
		req := httptest.NewRequest(method, "http://localhost:3456"+path, bytes.NewBufferString(body))
		req.Header.Set("X-Local-Token", token)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}
	if code, _ := query("GET", "/sd/list", "", "wrong"); code != 403 {
		t.Fatal(code)
	}
	if code, b := query("GET", "/sd/list", "", "secret"); code != 200 || !bytes.Contains(b, []byte("TEST")) {
		t.Fatal(code, string(b))
	}
	if code, _ := query("POST", "/sd/start", `{"id":"C"}`, "secret"); code != 400 {
		t.Fatal(code)
	}
	if code, _ := query("POST", "/sd/restore", "{}", "secret"); code != 409 {
		t.Fatal(code)
	}
	if code, _ := query("POST", "/sd/start", `{"id":"E"}`, "secret"); code != 202 {
		t.Fatal(code)
	}
	started := time.Now()
	for {
		_, body := query("GET", "/sd/status", "", "secret")
		var status driveStatus
		if e := json.Unmarshal(body, &status); e != nil {
			t.Fatal(e)
		}
		if status.State == "done" {
			if status.Count != 1 || saved.Load() != 0 || opened.Load() != 1 {
				t.Fatal(status)
			}
			break
		}
		if time.Since(started) > 3*time.Second {
			t.Fatal(status)
		}
		time.Sleep(time.Millisecond)
	}
	if code, b := query("POST", "/sd/restore", "{}", "secret"); code != 200 || !bytes.Contains(b, []byte("Rescate-prueba")) || saved.Load() != 1 {
		t.Fatal(code, string(b))
	}
	if code, _ := query("POST", "/sd/restore", "{}", "secret"); code != 409 {
		t.Fatal(code)
	}
}
