package main

import (
	"archive/zip"
	"bytes"
	"errors"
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
	"unsafe"
)

type ma3792CountingPlain struct {
	body  io.ReaderAt
	total *atomic.Int64
}

func (r ma3792CountingPlain) ReadAt(p []byte, off int64) (int, error) {
	r.total.Add(int64(len(p)))
	return r.body.ReadAt(p, off)
}

func TestMA3792StoredWhole(t *testing.T) {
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
				return ma3792CountingPlain{b, &plainReads}, nil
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
			rounds := 1
			if os.Getenv("MA3792_RACE") == "1" {
				rounds = 1
			}
			for j, q := range ranges {
				for r := 0; r < rounds; r++ {
					arms := []int{0}
					if r%2 == 1 {
						arms = []int{0}
					}
					for _, m := range arms {
						var out bytes.Buffer
						out.Grow(int(q[1]))
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						plain0 := plainReads.Load()
						start := time.Now()
						mustOK(t, zipReadRange(c, q[0], q[1], &out))
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !bytes.Equal(out.Bytes(), data[q[0]:q[0]+q[1]]) {
							t.Fatal("ZIP bytes changed")
						}
						t.Logf("MA3792 price big=%t shape=%d r=%d arm=%d requested=%d ns=%d bytes=%d allocs=%d requestedPlain=%d", big, j, r, m, q[1], ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, plainReads.Load()-plain0)
					}
				}
			}
			t.Log("MA3792 exact: whole and clipped ZIP ranges match byte-for-byte")
		})
	}
}

type ma3792ShortReader struct{}

func (ma3792ShortReader) ReadAt(p []byte, off int64) (int, error) { return min(len(p), 1), io.EOF }
func TestMA3792WriteFailure(t *testing.T) {
	for _, m := range []int{0} {
		var w bytes.Buffer
		body := &zipAhead{ra: ma3792ShortReader{}, size: 24 << 20}
		e := zipWrite(nil, 0, &zipSeg{kind: zipSegStored}, body, 0, 18<<20, &w)
		if !errors.Is(e, errRepShort) || w.Len() != 0 {
			t.Fatalf("mode %d: short input escaped to writer: %d %v", m, w.Len(), e)
		}
	}
	t.Log("MA3792 exact: no output from a short stored segment; same error class")
}

func TestMA3792PressureWheels(t *testing.T) {
	for _, label := range []string{"pydantic-core", "sqlglot"} {
		t.Run(label, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", label+".whl"))
			mustOK(t, e)
			env, c, _, done := f34ZipCall(t, newAuthLab(t), "wheel", raw)
			defer done()
			cap := int64(20808)
			if label == "sqlglot" {
				cap = 25504
			}
			for _, pressure := range []bool{true, false} {
				budget := int64(32 << 20)
				if pressure {
					budget = cap
				}
				env.Cache = newRepReadCache(budget)
				var rejected int
				segs, e := zipParseRejectedBacking(c, &rejected)
				mustOK(t, e)
				if (rejected > 0) != pressure {
					t.Fatal("archive was not on requested admission path")
				}
				key := -1
				for i, z := range segs {
					if len(z.index) == 0 || len(z.units) < 2 || z.outLen < 256 {
						continue
					}
					sk, e := repIRParseSkeleton(z.skel, int(max(z.plainLen, 1)))
					mustOK(t, e)
					if sk.Codec != repIRPred {
						continue
					}
					var m int64
					for _, u := range z.units {
						m += int64(len(u))
					}
					cost := int64(len(z.skel)) + 224*int64(len(sk.Blocks)) + 80*int64(len(sk.Units)) + 4096
					if cost > cap/4 || m+int64(len(z.units))*int64(unsafe.Sizeof([]byte(nil))) > 4096 {
						continue
					}
					if pressure && (m == 0 || m > int64(rejected)/4) {
						continue
					}
					if key < 0 || z.outLen > segs[key].outLen {
						key = i
					}
				}
				if key < 0 {
					t.Fatal("no qualifying authentic seeker")
				}
				q := segs[key]
				seek, e := zipSeekRejectedBacking(c, key, &q, rejected)
				mustOK(t, e)
				if seek == nil {
					t.Fatal("missing exact restart structure")
				}
				for i, old := range q.units {
					now, e := seek.unit(c, i)
					mustOK(t, e)
					if !bytes.Equal(old, now) {
						t.Fatal("unit bytes changed")
					}
					if len(old) > 0 && (unsafe.SliceData(now) != unsafe.SliceData(old)) != pressure {
						t.Fatal("wrong expected unit ownership")
					}
				}
				off, n := q.out+q.outLen/5, min(4096, q.outLen/5)
				env.Cache = newRepReadCache(budget)
				f34Range(t, c, raw, off, n)
				f34Range(t, c, raw, off+1, min(n, 99))
			}
			t.Log("MA3792 exact: authentic clips and unit bytes; rejected detached, admitted shared")
		})
	}
	// A larger otherwise eligible backing is not by itself permission to copy.
	u := [][]byte{make([]byte, 4050), make([]byte, 512)}
	if got := zipDetachedSeekUnits(u, 1<<20); unsafe.SliceData(got[0]) != unsafe.SliceData(u[0]) {
		t.Fatal("overbudget copy")
	}
}

func TestMA3792Signed(t *testing.T) {
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	raw := b8Zip(t, tree)
	l.put("rel/a.zip", raw)
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	if b8Optimize(t, l, p).Failed != 0 {
		t.Fatal("optimizer did not publish fixture")
	}
	forms := b8Forms(t, l)
	var key string
	var form *authRecord
	for _, name := range []string{"rel/a.zip", "rel/b.zip"} {
		f := forms[name]
		if f == nil || f.Root == nil || f.Form != authFormRep {
			continue
		}
		w, e := l.s.repRootReplay(f.Root)
		mustOK(t, e)
		if w.zipSeek {
			key, form = name, f
			break
		}
	}
	if form == nil {
		t.Fatal("fixture did not publish an authoritative indexed ZIP")
	}
	raw = l.want[key]
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	before, fall := l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
	for _, a := range []int{0, 47, 256, 3807, len(raw) / 2, len(raw) - 4096} {
		size := min(4096, len(raw)-a)
		if size <= 0 {
			t.Fatal("fixture range missing")
		}
		l.s.repCache().purge()
		h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+key, nil)
		h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+size-1))
		res, e := ts.Client().Do(h)
		mustOK(t, e)
		got, e := io.ReadAll(res.Body)
		mustOK(t, e)
		mustOK(t, res.Body.Close())
		if res.StatusCode != http.StatusPartialContent || !bytes.Equal(got, raw[a:a+size]) {
			t.Fatal("authority signed ZIP bytes changed")
		}
	}
	if l.s.auth.rangeReads.Load()-before != 6 || l.s.auth.fallbacks.Load() != fall {
		t.Fatal("did not isolate signed authority route")
	}
	t.Log("MA3792 exact: cold-cache signed indexed ZIP ranges")
}
