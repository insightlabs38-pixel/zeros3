package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma4282Scoped atomic.Bool

type ma4282Writer struct {
	h         http.Header
	want      []byte
	pos, code int
	same      bool
}

func (w *ma4282Writer) Header() http.Header  { return w.h }
func (w *ma4282Writer) WriteHeader(code int) { w.code = code }
func (w *ma4282Writer) Write(p []byte) (int, error) {
	if w.pos+len(p) > len(w.want) || !bytes.Equal(p, w.want[w.pos:w.pos+len(p)]) {
		w.same = false
	}
	w.pos += len(p)
	return len(p), nil
}
func ma4282CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4282SignedPaths(t *testing.T) {
	defer ma4282Scoped.Store(false)
	d := os.Getenv("ZEROS3_MA4282_DIR")
	var files []struct {
		File, Sha256  string
		Size, Columns int
	}
	m, e := os.ReadFile(filepath.Join(d, "manifest.json"))
	mustOK(t, e)
	mustOK(t, json.Unmarshal(m, &files))
	if len(files) != 2 {
		t.Fatal("missing independent live typed fixtures")
	}
	for _, f := range files {
		t.Run(f.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(d, "data", f.File))
			mustOK(t, e)
			if len(raw) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.Sha256 {
				t.Fatal("wrong file digest")
			}
			end := int64(len(raw))
			footer := end - 8 - int64(binary.LittleEndian.Uint32(raw[end-8:end-4]))
			l := &repLab{t: t, dir: t.TempDir(), mode: repModePrefer, want: map[string][]byte{}}
			l.open()
			t.Cleanup(l.close)
			l.s.rep.hardCodecs.Store(true)
			mustOK(t, l.s.CreateBucket("b"))
			l.put(f.File, raw)
			l.offline(func() {})
			l.s.SetAuthorityCache(0)
			l.s.SetWindowCache(0)
			ent, _ := l.manifest(f.File)
			root := repMustRoot(t, l.s, ent.manifestUUID)
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			rec, e := repSCparquetParsedRecipe(c)
			mustOK(t, e)
			if len(rec.Cols) != f.Columns {
				t.Fatal("wrong served representation")
			}
			var typed []repPQSeg
			for _, s := range rec.Segs {
				if s.Kind == repPQSegData {
					typed = append(typed, s)
				}
			}
			if len(typed) < 100 {
				t.Fatal("not real typed pages")
			}
			srv, signer := newTestServerAndSignerFor(t, l.s)
			type input struct {
				req    *http.Request
				data   []byte
				status int
			}
			makeReq := func(a, n int64, whole bool) input {
				req := mustSignedRequest(t, signer, http.MethodGet, "http://test.invalid/b/"+f.File, nil)
				req.RequestURI = req.URL.RequestURI()
				code := 200
				if !whole {
					code = 206
					req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+n-1))
				}
				return input{req: req, data: raw[a : a+n], status: code}
			}
			do := func(r input) bool {
				w := &ma4282Writer{h: make(http.Header), want: r.data, same: true}
				srv.ServeHTTP(w, r.req)
				return w.same && w.pos == len(r.data) && w.code == r.status
			}
			rounds := 6
			if testRace {
				rounds = 1
			}
			for _, pick := range []struct {
				name      string
				low, span int64
			}{
				{"metadata", footer + 128, 512},
				{"column", typed[len(typed)/3].Off, min(4096, typed[len(typed)/3].Total)},
				{"wide", typed[len(typed)/2].Off, min(256<<10, end-typed[len(typed)/2].Off)},
			} {
				repeat := 16
				if testRace {
					repeat = 2
				}
				for r := range rounds {
					for a := range 2 {
						v := (a + r) & 1
						runtime.GC()
						var b, after runtime.MemStats
						runtime.ReadMemStats(&b)
						cp, st := ma4282CPU(t), time.Now()
						var last *repPQRecipe
						for range repeat {
							last, e = repSCparquetParsedSelect(c, v == 1, pick.low, pick.low+pick.span)
							mustOK(t, e)
						}
						wall, cpu := time.Since(st).Nanoseconds(), ma4282CPU(t)-cp
						runtime.ReadMemStats(&after)
						if last == nil || last.Size != end || len(last.Segs) != len(rec.Segs) {
							t.Fatal("direct parse identity")
						}
						runtime.KeepAlive(last)
						t.Logf("MA4282 direct cols=%d group=%s round=%d arm=%d n=%d cpu_ns=%d wall_ns=%d alloc=%d calls=%d", f.Columns, pick.name, r, v, repeat, cpu, wall, after.TotalAlloc-b.TotalAlloc, after.Mallocs-b.Mallocs)
					}
				}
			}
			for _, cache := range []int64{0, repReadCacheBytes} {
				for _, group := range []string{"metadata", "column", "mixed", "whole"} {
					for _, workers := range []int{1, 8} {
						if group == "whole" && workers != 1 {
							continue
						}
						testN := 16
						if group == "whole" {
							testN = 2
						}
						if testRace {
							testN = min(testN, workers+1)
						}
						var req []input
						for i := range testN {
							s := typed[(i*1901+53)%len(typed)]
							q := makeReq(s.Off, min(4096, s.Total), false)
							switch group {
							case "metadata":
								if i%2 == 0 {
									q = makeReq(footer+int64(i*137), 512, false)
								} else {
									q = makeReq(end-8, 8, false)
								}
							case "mixed":
								switch i % 4 {
								case 0:
									q = makeReq(end-4096, 4096, false)
								case 1:
									q = makeReq(s.Off, min(256<<10, end-s.Off), false)
								case 2:
									q = makeReq(footer+128, 4096, false)
								}
							case "whole":
								q = makeReq(0, end, true)
							}
							req = append(req, q)
						}
						for r := range rounds {
							for a := range 2 {
								v := (a + r) & 1
								l.s.rep.rc.Store(newRepReadCache(cache))
								ma4282Scoped.Store(v == 1)
								for _, q := range req[:min(2, len(req))] {
									if !do(q) {
										t.Fatal("warm-up exact")
									}
								}
								runtime.GC()
								rr, ww := l.s.rep.rangeReads.Load(), l.s.rep.reads.Load()
								var b, after runtime.MemStats
								runtime.ReadMemStats(&b)
								cp, st := ma4282CPU(t), time.Now()
								var wg sync.WaitGroup
								for w := range workers {
									wg.Add(1)
									go func() {
										defer wg.Done()
										for j := w; j < len(req); j += workers {
											if !do(req[j]) {
												t.Errorf("exact signed body mismatch %s %d", group, j)
											}
										}
									}()
								}
								wg.Wait()
								elapsed, cpu := time.Since(st).Nanoseconds(), ma4282CPU(t)-cp
								runtime.ReadMemStats(&after)
								got := l.s.rep.rangeReads.Load() - rr
								if group == "whole" {
									got = l.s.rep.reads.Load() - ww
								}
								if group != "whole" && got != int64(len(req)) {
									t.Fatal("native typed request path missed", group, got, len(req))
								}
								t.Logf("MA4282 signed cols=%d cache=%d group=%s workers=%d round=%d arm=%d n=%d typed=%d cpu_ns=%d wall_ns=%d alloc=%d calls=%d", f.Columns, cache, group, workers, r, v, len(req), got, cpu, elapsed, after.TotalAlloc-b.TotalAlloc, after.Mallocs-b.Mallocs)
							}
						}
					}
				}
			}
			t.Logf("MA4282 exact fixture=%s", f.File)
		})
	}
}
