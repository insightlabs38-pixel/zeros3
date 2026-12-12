//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1893CPU(t *testing.T) int64 {
	var b syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &b))
	return b.Utime.Nano() + b.Stime.Nano()
}
func TestMA1893RepresentationInventory(t *testing.T) {
	defer func() { ma1893Mode = 0 }()
	source, e := os.ReadFile(os.Getenv("MA1893_CORPUS"))
	mustOK(t, e)
	for _, p := range []struct {
		name      string
		keys, tar int
	}{
		{"none", 1536, 0}, {"sparse", 1536, 8}, {"dense", 64, 32},
	} {
		t.Run(p.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			check := map[string][]byte{}
			s.setRepMode(repModeOff)
			for i := range p.keys {
				k := fmt.Sprintf("flat-%05d", i)
				off := (i * 65521) % (len(source) - 8192)
				data := bytes.Clone(source[off : off+8192])
				binary.LittleEndian.PutUint64(data[:8], uint64(i))
				_, e := s.PutObject("b", k, data, "application/octet-stream", nil)
				mustOK(t, e)
				if i == 0 || i+1 == p.keys {
					check[k] = data
				}
			}
			s.setRepMode(repModePrefer)
			for i := range p.tar {
				k := fmt.Sprintf("tar-%05d.tar", i)
				off := (i * 31931) % (len(source) - (640 << 10))
				obj := ma1892FixtureTar(t, source[off:off+(640<<10)], 2)
				obj = bytes.Clone(obj)
				// Change only member payload, leaving tar framing untouched.
				binary.LittleEndian.PutUint64(obj[1024:1032], uint64(i))
				_, e := s.PutObject("b", k, obj, "application/x-tar", nil)
				mustOK(t, e)
				if i == 0 {
					check[k] = obj
				}
			}
			roots, e := s.repRootFiles()
			mustOK(t, e)
			if len(roots) != p.tar {
				t.Fatalf("routes=%d want %d", len(roots), p.tar)
			}
			h, sig := newTestServerAndSignerFor(t, s)
			var golden []byte
			for rep := range 3 {
				for step := range 2 {
					mode := (rep + step) % 2
					ma1893Mode = mode
					runtime.GC()
					ma1893Opens.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := ma1893CPU(t)
					ver, e := s.Verify(true)
					mustOK(t, e)
					cpu = ma1893CPU(t) - cpu
					wall := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !ver.OK() || ver.RepresentationsVerified != p.tar {
						t.Fatal(ver)
					}
					j, e := json.Marshal(ver)
					mustOK(t, e)
					if golden == nil {
						golden = j
					} else if !bytes.Equal(j, golden) {
						t.Fatal("complete Verify report changed")
					}
					for k, v := range check {
						uri := "/b/" + k
						off := min(8777, len(v)-4096)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), v[off:off+4096]) {
							t.Fatal("signed range differs", k, w.Code)
						}
					}
					t.Logf("MA1893 row lane=%s rep=%d mode=%d roots=%d opens=%d wall_ns=%d cpu_ns=%d alloc=%d", p.name, rep, mode, len(roots), ma1893Opens.Load(), wall, cpu, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
func ma1892FixtureTar(t *testing.T, source []byte, n int) []byte {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for i := range n {
		width := 320 << 10
		off := (i * 313579) % (len(source) - width)
		d := source[off : off+width]
		mustOK(t, w.WriteHeader(&tar.Header{Name: fmt.Sprintf("member-%05d.txt", i), Size: int64(width), Mode: 0644}))
		_, e := w.Write(d)
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return b.Bytes()
}
