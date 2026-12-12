//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1901CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func ma1901FixtureTar(t *testing.T, source []byte, n int) []byte {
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

func TestMA1901RepRootLoader(t *testing.T) {
	defer func() { ma1901Mode = 0 }()
	src, e := os.ReadFile(os.Getenv("MA1901_CORPUS"))
	mustOK(t, e)
	for _, n := range []int{1, 16, 64} {
		t.Run(fmt.Sprintf("tar-members-%d", n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			s.setRepMode(repModePrefer)
			mustOK(t, s.CreateBucket("b"))
			name := "archive.tar"
			obj := ma1901FixtureTar(t, src, n)
			_, e = s.PutObject("b", name, obj, "application/x-tar", nil)
			mustOK(t, e)
			manifest, _ := repManifestOf(t, s, "b", name)
			rootPath := s.repRootPath(manifest.manifestUUID)
			f, e := os.Stat(rootPath)
			mustOK(t, e)
			raw, e := os.ReadFile(rootPath)
			mustOK(t, e)
			root, e := s.loadRepRoot(manifest.manifestUUID)
			mustOK(t, e)
			expected, e := root.marshal()
			mustOK(t, e)
			if !bytes.Equal(raw, expected) {
				t.Fatal("canonical root differs")
			}
			var wantReport []byte
			h, sig := newTestServerAndSignerFor(t, s)
			for rep := range 3 {
				for k := range 4 {
					mode := [...]int{0, 3, 4, 6}[(rep+k)%4]
					ma1901Mode = mode
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1901CPU(t)
					for range 60 {
						r, e := s.loadRepRoot(manifest.manifestUUID)
						mustOK(t, e)
						if len(r.Descs) != len(root.Descs) || r.Rep != root.Rep {
							t.Fatal("loaded identity differs")
						}
					}
					cpu = ma1901CPU(t) - cpu
					runtime.ReadMemStats(&z)
					result, e := s.Verify(true)
					mustOK(t, e)
					if !result.OK() || result.RepresentationsVerified < 1 {
						t.Fatal("physical verification", result)
					}
					stamp, e := json.Marshal(result)
					mustOK(t, e)
					if wantReport == nil {
						wantReport = stamp
					} else if !bytes.Equal(wantReport, stamp) {
						t.Fatal("report differed")
					}
					check, e := s.loadRepRoot(manifest.manifestUUID)
					mustOK(t, e)
					roundTrip, e := check.marshal()
					mustOK(t, e)
					if !bytes.Equal(roundTrip, raw) {
						t.Fatal("root remarshal differed")
					}
					for _, off := range []int{333, len(obj)/2 - 67, len(obj) - 4096} {
						q := httptest.NewRequest(http.MethodGet, "/b/"+name, nil)
						q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
						signTestRequest(t, q, sig, "/b/"+name, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), obj[off:off+4096]) {
							t.Fatal("signed range changed", w.Code)
						}
					}
					t.Logf("MA1901 row lane=tar-%d rep=%d mode=%d root_bytes=%d descs=%d alloc=%d cpu_ns=%d", n, rep, mode, f.Size(), len(root.Descs), z.TotalAlloc-a.TotalAlloc, cpu)
				}
			}
		})
	}
	t.Run("wide-metadata-only", func(t *testing.T) {
		const n = 3000
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		defer s.Close()
		id := "00000000-0000-0000-0000-000000000001"
		r := repRoot{ManifestUUID: id, Descs: map[[32]byte]*repDesc{}}
		for i := range n {
			var v [8]byte
			binary.LittleEndian.PutUint64(v[:], uint64(i))
			refs := []repChunkRef{{SHA: sha256.Sum256(v[:]), Len: repDirectMax}, {SHA: sha256.Sum256(append(v[:], 42)), Len: 8192}}
			r.Descs[refs[0].SHA] = &repDesc{Size: repDirectMax + 8192, Refs: refs}
		}
		raw, e := r.marshal()
		mustOK(t, e)
		path := s.repRootPath(id)
		mustOK(t, os.MkdirAll(filepath.Dir(path), 0700))
		mustOK(t, os.WriteFile(path, raw, 0600))
		for rep := range 3 {
			for k := range 4 {
				mode := [...]int{0, 3, 4, 6}[(rep+k)%4]
				ma1901Mode = mode
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma1901CPU(t)
				for range 18 {
					r, e := s.loadRepRoot(id)
					mustOK(t, e)
					if len(r.Descs) != n {
						t.Fatal("descriptor count changed")
					}
				}
				cpu = ma1901CPU(t) - cpu
				runtime.ReadMemStats(&z)
				result, e := s.loadRepRoot(id)
				mustOK(t, e)
				stable, e := result.marshal()
				mustOK(t, e)
				if !bytes.Equal(stable, raw) {
					t.Fatal("wide metadata lost descriptor bytes")
				}
				t.Logf("MA1901 row lane=wide rep=%d mode=%d root_bytes=%d descs=%d alloc=%d cpu_ns=%d", rep, mode, len(raw), n, z.TotalAlloc-a.TotalAlloc, cpu)
			}
		}
	})
}
