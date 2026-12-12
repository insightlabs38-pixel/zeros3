package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMA2072ColdSignedDictionaryViews(t *testing.T) {
	root := os.Getenv("LR631_CORPUS")
	published, primed, checks := 0, 0, 0
	defer ma2072Mode.Store(false)
	for familyIndex, family := range []string{"curl", "nginx", "zstd"} {
		t.Run(family, func(t *testing.T) {
			paths, e := filepath.Glob(filepath.Join(root, family+"-*.tar.gz"))
			if e != nil || len(paths) != 4 {
				t.Fatal("official corpus required")
			}
			a, b, c := lr651Tar(t, paths[1]), lr651Tar(t, paths[2]), lr651Tar(t, paths[3])
			var names []string
			for k, newest := range c {
				if len(newest) > 64<<10 && len(a[k]) > 64<<10 && len(b[k]) > 64<<10 && !bytes.Equal(a[k], b[k]) && !bytes.Equal(b[k], newest) {
					names = append(names, k)
				}
			}
			slices.SortFunc(names, func(a, b string) int {
				if n := len(c[b]) - len(c[a]); n != 0 {
					return n
				}
				return strings.Compare(a, b)
			})
			if len(names) == 0 {
				t.Fatal("changed release source member required")
			}
			name := names[0]
			l := newAuthLab(t)
			for i, data := range [][]byte{a[name], b[name], c[name]} {
				l.put(fmt.Sprintf("v%d", i), data)
			}
			p := df16Policy(true, true, true)
			p.FrameSpan = 16 << 10
			p.FrameProgram = 12 << 10
			p.FrameAltSpan = 48 << 10
			p.FrameAltProgram = 32 << 10
			rep := l.optimize(p)
			if rep.Failed != 0 {
				t.Fatal(rep)
			}
			perFamily, perPrimed := 0, 0
			for _, target := range l.want {
				rec, e := l.s.authLoad(sha256.Sum256(target))
				if e != nil {
					t.Fatal(e)
				}
				if rec == nil || rec.Form != authFormDelta {
					continue
				}
				pay, e := l.s.casRead(rec.Pieces[0].SHA)
				if e != nil {
					t.Fatal(e)
				}
				if len(pay) < 5 || string(pay[:4]) != xdMagic {
					continue
				}
				h, more, e := xdParseHeader(pay)
				if e != nil || more {
					t.Fatal("frame header", e)
				}
				perFamily++
				for _, f := range h.frames {
					if f.mode&xdModeDict != 0 {
						perPrimed++
					}
				}
			}
			published += perFamily
			primed += perPrimed
			signed := func() {
				service, sig := newTestServerAndSignerFor(t, l.s)
				srv := httptest.NewServer(service)
				defer srv.Close()
				for _, key := range []string{"v0", "v1", "v2"} {
					want := l.want[key]
					for _, n := range []int{0, 4096, 16 << 10} {
						hdr := map[string]string{}
						slice, code := want, http.StatusOK
						if n > 0 {
							off := min(16380, len(want)-n)
							hdr["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
							slice, code = want[off:off+n], http.StatusPartialContent
						}
						resp := doSignedRequest(t, srv.Client(), srv.URL, sig, http.MethodGet, "/b/"+key, nil, hdr)
						got, e := io.ReadAll(resp.Body)
						resp.Body.Close()
						if e != nil || resp.StatusCode != code || !bytes.Equal(got, slice) {
							t.Fatalf("exact signed read %s %d: status %d, error %v", key, n, resp.StatusCode, e)
						}
						checks++
					}
				}
			}

			l.reclaim()
			for rep := range 5 {
				for arm := range 2 {
					borrow := (rep+arm+familyIndex)%2 != 0
					ma2072Mode.Store(borrow)
					l.close()
					l.open()
					ma2072Borrow.Store(0)
					ma2072Reads.Store(0)
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					c, start := ma2072CPU(t), time.Now()
					signed()
					cpu, wall := ma2072CPU(t)-c, time.Since(start)
					runtime.ReadMemStats(&n)
					seen, hits := ma2072Reads.Load(), ma2072Borrow.Load()
					if hits > seen || !borrow && hits != 0 {
						t.Fatal("invalid view counters", hits, seen)
					}
					t.Logf("MA2072 row family=%s pair=%d view=%t alloc=%d cpu=%d wall=%d dictionaries=%d borrowed=%d", family, rep, borrow, n.TotalAlloc-m.TotalAlloc, cpu, wall.Nanoseconds(), seen, hits)
				}
			}
			l.verifyOK("signed release after paired cold reopen")

			t.Logf("MA2072 signed family=%s file=%q applied=%d framed=%d dictionary_frames=%d", family, name, rep.Applied, perFamily, perPrimed)
		})
	}
	if checks != 270 || published == 0 || primed == 0 {
		t.Fatalf("must exercise published primed envelopes: signed=%d framed=%d dictionary_frames=%d", checks, published, primed)
	}
}

func ma2072CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
