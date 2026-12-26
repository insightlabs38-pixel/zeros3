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
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeSelectivePatchFrame1893(t *testing.T) {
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
					expected = w.stockAppend1854(expected, false, &begun)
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
				// The real patchMaker.run writes each frame immediately and
				// reuses only that frame buffer, rather than concatenating.
				for i, w := range ws {
					t.Logf("packed=%t frame=%d raw=%v xz=%v", packed, i, [3]int{len(w.raw[0]), len(w.raw[1]), len(w.raw[2])}, [3]int{len(w.xz[0]), len(w.xz[1]), len(w.xz[2])})
				}
				need := sha256.Sum256(expected)
				for _, warm := range []bool{false, true} {
					for pair := 0; pair < 3; pair++ {
						for arm := 0; arm < 2; arm++ {
							mode := (pair + arm) % 2
							var buf []byte
							if warm {
								var b [3]bool
								for _, w := range ws {
									buf = w.stockAppend1854(buf[:0], false, &b)
								}
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							var ru0, ru1 syscall.Rusage
							ok(syscall.Getrusage(syscall.RUSAGE_SELF, &ru0))
							start := time.Now()
							var hash [32]byte
							var direct int
							for i := 0; i < 24; i++ {
								if !warm {
									buf = nil
								}
								var b [3]bool
								h := sha256.New()
								for _, w := range ws {
									n := len(w.xz[0]) + len(w.xz[1]) + len(w.xz[2])
									use := mode == 1
									if use {
										if n >= 8192 {
											direct++
										}
										buf = w.append(buf[:0], false, &b)
									} else {
										buf = w.stockAppend1854(buf[:0], false, &b)
									}
									h.Write(buf)
								}
								copy(hash[:], h.Sum(nil))
								if hash != need || b != begun {
									t.Fatal("production topology exact")
								}
							}
							elapsed := time.Since(start)
							ok(syscall.Getrusage(syscall.RUSAGE_SELF, &ru1))
							runtime.ReadMemStats(&z)
							cpu := ru1.Utime.Nano() + ru1.Stime.Nano() - ru0.Utime.Nano() - ru0.Stime.Nano()
							t.Logf("packed=%t warm=%t mode=%d pair=%d direct=%d ns/op=%d cpu/op=%d alloc/op=%d sha=%x", packed, warm, mode, pair, direct, elapsed.Nanoseconds()/24, cpu/24, (z.TotalAlloc-a.TotalAlloc)/24, hash)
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

func TestBacklogNativeSelectivePatchBoundaries1893(t *testing.T) {
	for _, n := range []int{0, 1, 8191, 8192, 8193, 16384} {
		for _, plain := range []bool{false, true} {
			for mask := 0; mask < 8; mask++ {
				w := patchMade{n: 65536, src: 4096, srcN: 65536, adler: 0xeabe3301, fresh: true}
				for i := 0; i < 3; i++ {
					w.raw[i] = bytes.Repeat([]byte{byte(i + 1)}, 200+i)
				}
				if n > 0 {
					w.xz[0] = bytes.Repeat([]byte{0x31}, n-n/3)
					w.xz[1] = bytes.Repeat([]byte{0x42}, n/3)
				}
				var a, b [3]bool
				for i := range a {
					a[i] = mask&(1<<i) != 0
					b[i] = a[i]
				}
				p := []byte("prefix")
				x := w.stockAppend1854(bytes.Clone(p), plain, &a)
				y := w.append(bytes.Clone(p), plain, &b)
				if !bytes.Equal(x, y) || a != b {
					t.Fatalf("exact packed boundary n=%d plain=%v mask=%d", n, plain, mask)
				}
			}
		}
	}
}
