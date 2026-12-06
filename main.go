package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

//go:embed index.html app.js style.css logo.png scan.js demostracion.img
var assets embed.FS

const maxImage = 64 * 1024 * 1024
const maxCandidates = 10000

var soi = []byte{0xff, 0xd8}

type span struct{ start, end int }

// jpegEnd recognizes contiguous baseline and progressive JPEG structures.
func jpegEnd(d []byte, start int) (int, bool) {
	i := start + 2
	components := 0
	scanned := false
	for i < len(d) {
		if d[i] != 0xff {
			return 0, false
		}
		for i < len(d) && d[i] == 0xff {
			i++
		}
		if i >= len(d) {
			return 0, false
		}
		marker := d[i]
		i++
		if marker == 0xd9 {
			return i, scanned
		}
		if !(marker == 0xc0 || marker == 0xc2 || marker == 0xc4 || marker == 0xda || marker == 0xdb || marker == 0xdd || marker == 0xfe || (marker >= 0xe0 && marker <= 0xef)) {
			return 0, false
		}
		if i+2 > len(d) {
			return 0, false
		}
		n := int(binary.BigEndian.Uint16(d[i : i+2]))
		if n < 2 || n > len(d)-i {
			return 0, false
		}
		end := i + n
		if marker == 0xc0 || marker == 0xc2 {
			if components != 0 || n < 8 {
				return 0, false
			}
			components = int(d[i+7])
			if components < 1 || components > 4 || n != 8+3*components || binary.BigEndian.Uint16(d[i+3:i+5]) == 0 || binary.BigEndian.Uint16(d[i+5:i+7]) == 0 {
				return 0, false
			}
		}
		if marker != 0xda {
			i = end
			continue
		}
		if components == 0 || n < 6 {
			return 0, false
		}
		count := int(d[i+2])
		if count < 1 || count > components || n != 6+2*count {
			return 0, false
		}
		j := end
		next := false
		for j < len(d) {
			k := bytes.IndexByte(d[j:], 0xff)
			if k < 0 {
				return 0, false
			}
			at := j + k
			j = at + 1
			for j < len(d) && d[j] == 0xff {
				j++
			}
			if j == len(d) {
				return 0, false
			}
			marker = d[j]
			if marker == 0 || (marker >= 0xd0 && marker <= 0xd7) {
				j++
				continue
			}
			if at == end {
				return 0, false
			}
			i = at
			next = true
			break
		}
		if !next {
			return 0, false
		}
		scanned = true
	}
	return 0, false
}

func findJPEG(d []byte) ([]span, error) {
	var result []span
	for i, count := 0, 0; i < len(d); {
		skip := bytes.Index(d[i:], soi)
		if skip < 0 {
			break
		}
		at := i + skip
		count++
		if count > maxCandidates {
			return nil, fmt.Errorf("too many candidates")
		}
		if end, ok := jpegEnd(d, at); ok {
			result = append(result, span{at, end})
			i = end
		} else {
			i = at + 2
		}
	}
	return result, nil
}

var pages = map[string]struct{ name, mime string }{
	"/":          {"index.html", "text/html; charset=utf-8"},
	"/app.js":    {"app.js", "application/javascript; charset=utf-8"},
	"/style.css": {"style.css", "text/css; charset=utf-8"},
	"/logo.png":  {"logo.png", "image/png"},
	"/scan.js":   {"scan.js", "application/javascript; charset=utf-8"},
	"/demo.img":  {"demostracion.img", "application/octet-stream"},
}

func validToken(input, token string) bool {
	return subtle.ConstantTimeCompare([]byte(input), []byte(token)) == 1
}

func localHandler(host, token string) http.Handler {
	slots := make(chan struct{}, 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		if r.Host != host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Method == "GET" {
			p, ok := pages[r.URL.Path]
			if !ok {
				http.NotFound(w, r)
				return
			}
			data, err := assets.ReadFile(p.name)
			if err != nil {
				http.Error(w, "Missing asset", 500)
				return
			}
			if r.URL.Path == "/" {
				data = bytes.ReplaceAll(data, []byte("__LOCAL_TOKEN__"), []byte(token))
			}
			w.Header().Set("Content-Type", p.mime)
			_, _ = w.Write(data)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/recover" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Origin") != "http://"+host || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Local-Token")), []byte(token)) != 1 {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.ContentLength < 1 || r.ContentLength > maxImage {
			http.Error(w, "Invalid image size", 413)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Busy", 429)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImage))
		if err != nil || int64(len(data)) != r.ContentLength {
			http.Error(w, "Invalid image", 400)
			return
		}
		list, err := findJPEG(data)
		if err != nil {
			http.Error(w, "Image rejected", 422)
			return
		}
		if len(list) == 0 {
			w.WriteHeader(204)
			return
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, s := range list {
			dst, err := zw.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("foto-%012x.jpg", s.start), Method: zip.Store})
			if err == nil {
				_, err = dst.Write(data[s.start:s.end])
			}
			if err != nil {
				http.Error(w, "Archive failed", 500)
				return
			}
		}
		if err = zw.Close(); err != nil {
			http.Error(w, "Archive failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("X-Recovered-Count", strconv.Itoa(len(list)))
		_, _ = w.Write(buf.Bytes())
	})
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "do not open the default browser")
	flag.Parse()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	var key [32]byte
	if _, err = rand.Read(key[:]); err != nil {
		log.Fatal(err)
	}
	host := listener.Addr().String()
	addr := "http://" + host + "/"
	fmt.Printf("Rescate Media\n%v\nCierra esta ventana para salir / Close this window to quit.\n", addr)
	if !*noBrowser {
		openBrowser(addr)
	}
	srv := http.Server{Handler: guardedDriveHandler(host, hex.EncodeToString(key[:]), localHandler(host, hex.EncodeToString(key[:])), driveDeps{listDrives, openSource, restorePhotos}), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Fatal(srv.Serve(listener))
}
