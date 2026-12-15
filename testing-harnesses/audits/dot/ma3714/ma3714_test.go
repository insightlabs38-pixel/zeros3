package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type ma3714CountingPlain struct {
	body  io.ReaderAt
	total *atomic.Int64
}

func (r ma3714CountingPlain) ReadAt(p []byte, off int64) (int, error) {
	r.total.Add(int64(len(p)))
	return r.body.ReadAt(p, off)
}

func TestMA3714StoredWhole(t *testing.T) {
	wheel, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", "pydantic-core.whl"))
	mustOK(t, e)
	for _, big := range []bool{false, true} {
		t.Run(fmt.Sprint(big), func(t *testing.T) {
			var raw bytes.Buffer
			zw := zip.NewWriter(&raw)
			for i := 0; i < 37; i++ {
				method := uint16(zip.Deflate)
				if i%3 == 0 {
					method = zip.Store
				}
				w, e := zw.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("entries/%03d.bin", i), Method: method})
				mustOK(t, e)
				multi := 1
				part := wheel[i*1000 : i*1000+500]
				if i == 18 && big {
					part = wheel
					multi = 11
				}
				for range multi {
					_, e = w.Write(part)
					mustOK(t, e)
				}
			}
			mustOK(t, zw.Close())
			data := raw.Bytes()
			t.Logf("MA3714 fixture family=native-%t hash=%x", big, sha256.Sum256(data))
			l := newAuthLab(t)
			_, c, _, done := f34ZipCall(t, l, "stored", data)
			defer done()
			var plainReads atomic.Int64
			body := c.env.Body
			c.env.Body = func(id [32]byte, size int64) (io.ReaderAt, error) {
				b, e := body(id, size)
				if e != nil {
					return nil, e
				}
				return ma3714CountingPlain{b, &plainReads}, nil
			}
			s, e := zipParse(c)
			mustOK(t, e)
			fat := -1
			for i, seg := range s {
				if seg.kind == zipSegStored && seg.outLen >= zipAheadBytes {
					fat = i
				}
			}
			if big != (fat >= 0) {
				t.Fatal("incorrect stored geometry")
			}
			ranges := [][2]int64{{0, int64(len(data))}, {130, 1700}}
			if big {
				ranges = append(ranges, [2]int64{s[fat].out + 400, s[fat].outLen - 800}, [2]int64{s[fat].out - 64, 4096}, [2]int64{s[fat].out + s[fat].outLen/2, 4096}, [2]int64{s[fat].out + s[fat].outLen - 4096, 8192})
			}
			for j, q := range ranges {
				var out bytes.Buffer
				out.Grow(int(q[1]))
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				before := plainReads.Load()
				start := time.Now()
				mustOK(t, zipReadRange(c, q[0], q[1], &out))
				ns := time.Since(start).Nanoseconds()
				demand := plainReads.Load() - before
				runtime.ReadMemStats(&b)
				if !bytes.Equal(out.Bytes(), data[q[0]:q[0]+q[1]]) {
					t.Fatal("ZIP bytes changed")
				}
				t.Logf("MA3714 price family=native-%t shape=%d request=%d ns=%d bytes=%d demand=%d", big, j, q[1], ns, b.TotalAlloc-a.TotalAlloc, demand)
			}
			t.Log("MA3714 exact: whole and clipped ZIP ranges match byte-for-byte")
		})
	}
}

func TestMA3714SignedArchive(t *testing.T) {
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	l.put("rel/a.zip", b8Zip(t, tree))
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	out := b8Optimize(t, l, p)
	if out.Failed != 0 {
		t.Fatal("optimizer did not publish the fixture")
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	whole0, range0, fall0 := l.s.auth.reads.Load(), l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
	proved, signed := 0, 0
	for k, r := range b8Forms(t, l) {
		if r.Form != authFormRep || r.Root == nil {
			continue
		}
		need, e := l.s.repRootReplay(r.Root)
		mustOK(t, e)
		if !need.canon || !need.codec || !need.zipSeek {
			continue
		}
		proved++
		data := l.want[k]
		t.Logf("MA3714 fixture family=signed-%s hash=%x", k, sha256.Sum256(data))
		for shape, q := range [][2]int{{0, len(data)}, {0, 4096}, {53, 100}, {len(data) / 2, 4096}, {len(data) - 4096, 4096}} {
			for range 2 {
				h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+k, nil)
				code := http.StatusOK
				if q[1] != len(data) {
					h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[0]+q[1]-1))
					code = http.StatusPartialContent
				}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				resp, e := ts.Client().Do(h)
				mustOK(t, e)
				b, e := io.ReadAll(resp.Body)
				mustOK(t, e)
				mustOK(t, resp.Body.Close())
				if resp.StatusCode != code || !bytes.Equal(b, data[q[0]:q[0]+q[1]]) {
					t.Fatal("signed ZIP bytes or status changed")
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&after)
				t.Logf("MA3714 price family=signed-%s shape=%d request=%d ns=%d bytes=%d demand=-1", k, shape, q[1], elapsed, after.TotalAlloc-before.TotalAlloc)
				signed++
			}
		}
	}
	if proved < 1 {
		t.Fatal("fixture had no proved indexed ZIP representation")
	}
	if l.s.auth.reads.Load()-whole0 != int64(2*proved) ||
		l.s.auth.rangeReads.Load()-range0 != int64(8*proved) ||
		l.s.auth.fallbacks.Load() != fall0 {
		t.Fatal("signed requests did not exercise the actual authority ZIP path")
	}
	t.Logf("MA3714 exact: %d signed whole or interior responses over %d actual ZIP representations", signed, proved)
}
