package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativePatchFrameDirect1838(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	corpus := os.Getenv("ZS_DOT_CORPUS1820")
	if corpus == "" {
		corpus = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	}
	cases := []struct {
		name, a, b string
		ungzip     bool
	}{
		{"engine207-211", "/tmp/zs-base207/zeros3.go", "/tmp/zs-base211/zeros3.go", false},
		{"engine203-211", "/tmp/zs-base203/zeros3.go", "/tmp/zs-base211/zeros3.go", false},
		{"curl-gzip", filepath.Join(corpus, "curl-8.23.0.tar.gz"), filepath.Join(corpus, "curl-8.24.0.tar.gz"), false},
		{"curl-tar", filepath.Join(corpus, "curl-8.23.0.tar.gz"), filepath.Join(corpus, "curl-8.24.0.tar.gz"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			materialize := func(path, name string) (*os.File, []byte) {
				p, e := os.ReadFile(path)
				ok(e)
				t.Logf("input %s sha=%x bytes=%d", name, sha256.Sum256(p), len(p))
				if tc.ungzip {
					z, e := gzip.NewReader(bytes.NewReader(p))
					ok(e)
					p, e = io.ReadAll(z)
					ok(e)
					ok(z.Close())
				}
				path = filepath.Join(dir, name)
				ok(os.WriteFile(path, p, 0600))
				f, e := os.Open(path)
				ok(e)
				return f, p
			}
			from, _ := materialize(tc.a, "from")
			defer from.Close()
			to, want := materialize(tc.b, "to")
			defer to.Close()
			var body bytes.Buffer
			st := time.Now()
			head, info, e := patchCreateFiles(t.Context(), from, to, PatchOptions{Raw: true}, &body)
			ok(e)
			raw := append(bytes.Clone(head), body.Bytes()...)
			p, e := openPatch(bytes.NewReader(raw), int64(len(raw)))
			ok(e)
			var wins []patchMade
			for at := p.first; at < int64(len(raw)); {
				w, e := p.window(at)
				ok(e)
				if w.packed != 0 {
					t.Fatal("raw patch compressed")
				}
				z := patchMade{n: w.n, src: w.src, srcN: w.srcN, adler: uint32(w.adler), fresh: w.adler >= 0}
				pos := w.body
				for i, n := range w.sec {
					z.raw[i] = raw[pos : pos+n]
					pos += n
				}
				wins = append(wins, z)
				at = w.next
			}
			t.Logf("raw native plan ns=%d size=%d windows=%d literal=%d read=%d", time.Since(st).Nanoseconds(), len(raw), len(wins), info.Literal, info.Read)

			// Each input is an actual native raw patch, reconstructed using
			// exactly the native compression selection.
			enc := newLZRCEncoder()
			for i := range wins {
				for j, p := range wins[i].raw {
					if len(p) >= 64 && (j > 0 || lzrcWorthTrying(p)) {
						if x := enc.encodeLZMA2(nil, p); len(x)+8 < len(p) {
							wins[i].xz[j] = x
						}
					}
				}
			}
			for _, packed := range []bool{false, true} {
				ws := append([]patchMade(nil), wins...)
				if !packed {
					for i := range ws {
						ws[i].xz = [3][]byte{}
					}
				}
				var expected []byte
				var begun [3]bool
				for _, w := range ws {
					expected = w.stockAppend1838(expected, false, &begun)
				}
				var got []byte
				var actual [3]bool
				for _, w := range ws {
					got = w.append(got, false, &actual)
				}
				if !bytes.Equal(got, expected) || actual != begun {
					t.Fatal("native frame differs")
				}
				hdr := bytes.Clone(head)
				if begun != ([3]bool{}) {
					hdr[4] |= vcdSecondary
					hdr = append(append(hdr[:5:5], vcdLZMA), hdr[5:]...)
				}
				final := append(hdr, got...)
				pp, e := openPatch(bytes.NewReader(final), int64(len(final)))
				ok(e)
				out := filepath.Join(dir, fmt.Sprintf("out-%t", packed))
				gotSHA, e := patchApplyFile(pp, from, "", out)
				ok(e)
				contents, e := os.ReadFile(out)
				ok(e)
				if !bytes.Equal(contents, want) || gotSHA != fmt.Sprintf("%x", sha256.Sum256(want)) {
					t.Fatal("native full apply differs")
				}
				ok(os.Remove(out))
				// Alternate stock and candidate. Fresh output allocation and
				// preallocated destination are distinct scenarios.
				for _, reuse := range []bool{false, true} {
					for trial := range 3 {
						for arm := range 2 {
							stock := (trial+arm)%2 == 0
							var buf []byte
							if reuse {
								buf = make([]byte, 0, len(expected))
							}
							runtime.GC()
							var m0, m1 runtime.MemStats
							runtime.ReadMemStats(&m0)
							start := time.Now()
							for iter := range 12 {
								if reuse {
									buf = buf[:0]
								} else {
									buf = nil
								}
								var b [3]bool
								for _, w := range ws {
									if stock {
										buf = w.stockAppend1838(buf, false, &b)
									} else {
										buf = w.append(buf, false, &b)
									}
								}
								if len(buf) != len(expected) || b != begun {
									t.Fatal("framing mismatch", iter)
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&m1)
							if !bytes.Equal(buf, expected) {
								t.Fatal("framing bytes")
							}
							t.Logf("packed=%t reuse=%t stock=%t trial=%d bytes=%d ns/op=%d alloc/op=%d", packed, reuse, stock, trial, len(expected), elapsed.Nanoseconds()/12, (m1.TotalAlloc-m0.TotalAlloc)/12)
						}
					}
				}
			}
			// Both raw and normal native full planner paths remain usable.
			for _, plain := range []bool{false, true} {
				var body bytes.Buffer
				h, _, e := patchCreateFiles(t.Context(), from, to, PatchOptions{Plain: plain}, &body)
				ok(e)
				out := filepath.Join(dir, fmt.Sprintf("planner-%t", plain))
				z := append(h, body.Bytes()...)
				p, e := openPatch(bytes.NewReader(z), int64(len(z)))
				ok(e)
				_, e = patchApplyFile(p, from, fmt.Sprintf("%x", sha256.Sum256(want)), out)
				ok(e)
				v, e := os.ReadFile(out)
				ok(e)
				if !bytes.Equal(v, want) {
					t.Fatal("planner roundtrip")
				}
			}
		})
	}
}
