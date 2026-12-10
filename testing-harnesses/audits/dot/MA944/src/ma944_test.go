package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma944Mode atomic.Int64

type ma944Reads struct {
	r          io.ReaderAt
	calls, ask atomic.Int64
}

func (r *ma944Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.ask.Add(int64(len(p)))
	return r.r.ReadAt(p, off)
}
func ma944CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Stime.Usec
}
func ma944Input(t *testing.T, big int) []byte {
	t.Helper()
	one, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	two, e := os.ReadFile("../../ma849/archives/release-1.29.4.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(one))
	mustOK(t, e)
	plain := make([]byte, 256<<10)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())

	var result bytes.Buffer
	z := zip.NewWriter(&result)
	for _, fixture := range []struct {
		name string
		kind uint16
		body []byte
	}{
		{"release-curl", zip.Store, one[:min(big, len(one))]},
		{"release-nginx", zip.Store, two[:min(big, len(two))]},
		{"release-tar-prefix", zip.Deflate, plain},
		{"small-leaf", zip.Store, two[:512]},
	} {
		w, e := z.CreateHeader(&zip.FileHeader{Name: fixture.name, Method: fixture.kind})
		mustOK(t, e)
		_, e = w.Write(fixture.body)
		mustOK(t, e)
	}
	mustOK(t, z.Close())
	return result.Bytes()
}
func TestMA944StoredRange(t *testing.T) {
	for _, target := range []int{64 << 10, 4 << 20} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			data := ma944Input(t, target)
			l := newAuthLab(t)
			l.put("sample.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("sample.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			source := l.s.newRepSource(root.Descs, nil)
			defer source.close()
			r := &ma944Reads{r: canon.File}
			e0 := &repEnv{Src: source, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes), Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
				if id != canon.SHA || n != canon.Size {
					return nil, errRepMissing
				}
				return r, nil
			}}
			c, e := e0.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindZip {
				t.Fatal("expected native zip")
			}
			segs, e := zipParse(c)
			mustOK(t, e)
			var stored, deflate []zipSeg
			for _, s := range segs {
				switch s.kind {
				case zipSegStored:
					stored = append(stored, s)
				case zipSegDeflate:
					deflate = append(deflate, s)
				}
			}
			if len(stored) < 3 || len(deflate) == 0 {
				t.Fatalf("missing ZIP shapes %d/%d", len(stored), len(deflate))
			}
			for arm := range 4 {
				ma944Mode.Store(int64(arm))
				var out bytes.Buffer
				n, d, e := e0.reconstruct(root.Rep, &out)
				mustOK(t, e)
				if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(out.Bytes(), data) {
					t.Fatal("native ZIP whole replay differs")
				}
			}
			for _, lane := range []struct {
				name   string
				off, n int64
			}{
				{"stored-early", stored[0].out + 307, 4096}, {"stored-middle", stored[1].out + stored[1].outLen/2, 4096},
				{"header-to-stored", stored[0].out - 23, 4096}, {"deflate", deflate[0].out + 103, 4096},
				{"raw-directory", int64(len(data) - 42), 37}, {"tiny-stored", stored[2].out + 8, 96},
			} {
				var work bytes.Buffer
				work.Grow(int(lane.n))
				read := func() {
					work.Reset()
					mustOK(t, zipReadRange(c, lane.off, lane.n, &work))
					if !bytes.Equal(work.Bytes(), data[lane.off:lane.off+lane.n]) {
						t.Fatal("native ZIP range changed")
					}
				}
				for round := range 7 {
					for j := range 4 {
						arm := (round + j) % 4
						ma944Mode.Store(int64(arm))
						read()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						offBytes, calls := r.ask.Load(), r.calls.Load()
						const repeat = 12
						w, cpu := time.Now(), ma944CPU()
						for range repeat {
							read()
						}
						wall, cost := time.Since(w).Microseconds(), ma944CPU()-cpu
						runtime.ReadMemStats(&b)
						t.Logf("MA944 target=%d lane=%s round=%d arm=%d bytes=%d calls=%d cpu=%d wall=%d B=%d N=%d", target, lane.name, round, arm, r.ask.Load()-offBytes, r.calls.Load()-calls, cost, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma944Mode.Store(0)
}
