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
	"slices"
	"strings"
	"testing"
)

func TestMA2076RetainedFrameReceipts(t *testing.T) {
	root := os.Getenv("LR631_CORPUS")
	published, primed, checks := 0, 0, 0
	for _, family := range []string{"curl", "nginx", "zstd"} {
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
				ma2074Count.Store(true)
				defer ma2074Count.Store(false)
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
			signed()
			l.reclaim()
			l.close()
			l.open()
			signed()
			l.verifyOK("signed release after reclaim and reopen")
			t.Logf("MA2063 signed family=%s file=%q applied=%d framed=%d dictionary_frames=%d", family, name, rep.Applied, perFamily, perPrimed)
		})
	}
	for i, name := range []string{"raw", "deflate", "lzrc"} {
		var x [6]int64
		for j := range x {
			x[j] = ma2074Raw[i][j].Load()
		}
		t.Logf("MA2074 row codec=%s decoded=%d book=%d backing_if_retained=%d prefix=%d aliased=%d local_retain=%d", name, x[0], x[1], x[2], x[3], x[4], x[5])
	}

	ma2076LedgerMu.Lock()
	defer ma2076LedgerMu.Unlock()
	if ma2076Matched == 0 || ma2076Missing != 0 {
		t.Fatal("need matched local admission receipts", ma2076Matched, ma2076Missing)
	}
	t.Logf("MA2076 row matched=%d missing=%d retained_book=%d retained_backing=%d peak_body_book=%d peak_body_backing=%d", ma2076Matched, ma2076Missing, ma2076Book, ma2076Heap, ma2076PeakBook, ma2076PeakHeap)

	if checks != 54 || published == 0 || primed == 0 {
		t.Fatalf("must exercise published primed envelopes: signed=%d framed=%d dictionary_frames=%d", checks, published, primed)
	}
}
