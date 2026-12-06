package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"sync"
)

const stepBytes = 8 << 20
const jpegLimit = 16 << 20
const bytesLimit = 96 << 20
const photoLimit = 1000

var (
	errAdmin       = errors.New("admin")
	errSource      = errors.New("sourceError")
	errDestination = errors.New("destinationError")
	errSpace       = errors.New("spaceError")
	errSave        = errors.New("saveError")
)

type readCloserAt interface {
	io.ReaderAt
	io.Closer
}
type volume struct {
	Reader readCloserAt
	Size   int64
	Disk   uint32
}
type photo struct {
	Offset int64
	Data   []byte
}
type driveInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Bytes uint64 `json:"bytes"`
}

func validLetter(s string) bool { return len(s) == 1 && s[0] >= 'D' && s[0] <= 'Z' }

func scanVolume(ctx context.Context, r io.ReaderAt, size int64, progress func(int64, int)) ([]photo, string) {
	buf := make([]byte, stepBytes+jpegLimit)
	bufLen := 0
	var lastEnd int64
	var results []photo
	stored := 0
	for base := int64(0); base < size; base += stepBytes {
		if ctx.Err() != nil {
			return nil, "cancelled"
		}
		if base == 0 {
			bufLen = 0
		} else {
			bufLen = copy(buf, buf[stepBytes:bufLen])
		}
		required := min(int64(len(buf)), size-base)
		var broken bool
		if int64(bufLen) < required {
			got, err := r.ReadAt(buf[bufLen:required], base+int64(bufLen))
			bufLen += got
			broken = (int64(bufLen) < required) || (err != nil && !errors.Is(err, io.EOF))
		}
		d := buf[:bufLen]
		start := int(max(0, lastEnd-base))
		attempts := 0
		for start < min(bufLen, stepBytes) {
			off := bytes.Index(d[start:], soi)
			if off < 0 {
				break
			}
			a := start + off
			if a >= stepBytes {
				break
			}
			if ctx.Err() != nil {
				return nil, "cancelled"
			}
			start = a + 2
			attempts++
			if attempts > 10000 {
				return results, "limit"
			}
			e, ok := jpegEnd(d[:min(len(d), a+jpegLimit)], a)
			if !ok {
				continue
			}
			conf, err := jpeg.DecodeConfig(bytes.NewReader(d[a:e]))
			if err != nil || conf.Width < 1 || conf.Height < 1 || conf.Width > 20000 || conf.Height > 20000 {
				continue
			}
			if stored+e-a > bytesLimit || len(results) >= photoLimit {
				return results, "limit"
			}
			results = append(results, photo{Offset: base + int64(a), Data: bytes.Clone(d[a:e])})
			stored += e - a
			start = e
			lastEnd = base + int64(e)
		}
		progress(base+min(int64(stepBytes), int64(bufLen)), len(results))
		if broken {
			return results, "partial"
		}
		if int64(bufLen) <= stepBytes {
			break
		}
	}
	return results, ""
}

type driveStatus struct {
	State   string `json:"state"`
	Message string `json:"message,omitempty"`
	Path    string `json:"path,omitempty"`
	Count   int    `json:"count"`
	Scanned int64  `json:"scanned"`
	Total   int64  `json:"total"`
}
type driveJob struct {
	mu     sync.Mutex
	status driveStatus
	disk   uint32
	photos []photo
	cancel context.CancelFunc
}

func (j *driveJob) snapshot() driveStatus { j.mu.Lock(); defer j.mu.Unlock(); return j.status }

type driveDeps struct {
	list func() []driveInfo
	open func(string) (volume, error)
	save func(uint32, []photo) (string, error)
}

func driveAPI(deps driveDeps) http.HandlerFunc {
	j := driveJob{status: driveStatus{State: "idle"}}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		reply := func(code int, v any) { w.WriteHeader(code); _ = json.NewEncoder(w).Encode(v) }
		switch {
		case r.Method == "GET" && r.URL.Path == "/sd/list":
			reply(200, deps.list())
		case r.Method == "GET" && r.URL.Path == "/sd/status":
			reply(200, j.snapshot())
		case r.Method == "POST" && r.URL.Path == "/sd/start":
			var req struct {
				ID string `json:"id"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&req) != nil || !validLetter(req.ID) {
				reply(400, map[string]string{"message": "sourceError"})
				return
			}
			j.mu.Lock()
			if j.status.State == "running" || j.status.State == "saving" {
				j.mu.Unlock()
				reply(409, map[string]string{"message": "busy"})
				return
			}
			ctx, cancel := context.WithCancel(context.Background())
			j.status = driveStatus{State: "running"}
			j.cancel = cancel
			j.photos = nil
			j.mu.Unlock()
			go func() {
				defer cancel()
				src, err := deps.open(req.ID)
				if err != nil {
					j.mu.Lock()
					defer j.mu.Unlock()
					j.status = driveStatus{State: "error", Message: err.Error()}
					return
				}
				defer src.Reader.Close()
				j.mu.Lock()
				j.disk = src.Disk
				j.status.Total = src.Size
				j.mu.Unlock()
				f, reason := scanVolume(ctx, src.Reader, src.Size, func(at int64, n int) { j.mu.Lock(); j.status.Scanned = at; j.status.Count = n; j.mu.Unlock() })
				j.mu.Lock()
				defer j.mu.Unlock()
				j.photos = f
				j.status.State = "done"
				j.status.Message = reason
				j.status.Count = len(f)
				if reason == "cancelled" {
					j.status.State = "cancelled"
				}
			}()
			reply(202, j.snapshot())
		case r.Method == "POST" && r.URL.Path == "/sd/cancel":
			j.mu.Lock()
			if j.status.State == "running" && j.cancel != nil {
				j.cancel()
			}
			j.mu.Unlock()
			reply(200, j.snapshot())
		case r.Method == "POST" && r.URL.Path == "/sd/restore":
			j.mu.Lock()
			if j.status.State != "done" || len(j.photos) == 0 || j.status.Path != "" {
				j.mu.Unlock()
				reply(409, map[string]string{"message": "notReady"})
				return
			}
			j.status.State = "saving"
			f, d := j.photos, j.disk
			j.mu.Unlock()
			loc, err := deps.save(d, f)
			j.mu.Lock()
			j.status.State = "done"
			if loc != "" {
				j.status.Path = loc
			}
			if err != nil {
				j.status.Message = err.Error()
			}
			snap := j.status
			j.mu.Unlock()
			reply(200, snap)
		default:
			reply(404, map[string]string{"message": "sourceError"})
		}
	}
}

func guardedDriveHandler(host, token string, base http.Handler, deps driveDeps) http.Handler {
	sd := driveAPI(deps)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/sd/") {
			base.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host || !validToken(r.Header.Get("X-Local-Token"), token) ||
			(r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) ||
			(r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(403)
			_, _ = io.WriteString(w, `{"message":"accessError"}`)
			return
		}
		sd(w, r)
	})
}
