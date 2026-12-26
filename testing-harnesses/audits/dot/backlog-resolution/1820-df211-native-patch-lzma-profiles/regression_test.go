package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativePatchLZMAProfiles1820(t *testing.T) {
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
			prof := [][2]int{{16, 48}, {4, 24}, {8, 32}, {0, 0}}
			for trial := range 2 {
				for arm := range len(prof) {
					pr := prof[(trial+arm)%len(prof)]
					enc := newLZRCEncoder()
					enc.Depth, enc.Nice = pr[0], pr[1]
					var encoded []byte
					var begun [3]bool
					var tried, selected [3]int64
					st := time.Now()
					for _, w := range wins {
						if pr[0] != 0 {
							for i, q := range w.raw {
								if len(q) >= 64 && (i > 0 || lzrcWorthTrying(q)) {
									tried[i] += int64(len(q))
									z := enc.encodeLZMA2(nil, q)
									if len(z)+8 < len(q) {
										w.xz[i] = z
										selected[i] += int64(len(q))
									}
								}
							}
						}
						encoded = w.append(encoded, false, &begun)
					}
					hdr := bytes.Clone(head)
					if begun != ([3]bool{}) {
						hdr[4] |= vcdSecondary
						hdr = append(append(hdr[:5:5], vcdLZMA), hdr[5:]...)
					}
					final := append(hdr, encoded...)
					elapsed := time.Since(st)
					if pr[0] == 0 && !bytes.Equal(final, raw) {
						t.Fatal("raw frame reconstruction differs")
					}
					pp, e := openPatch(bytes.NewReader(final), int64(len(final)))
					ok(e)
					out := filepath.Join(dir, fmt.Sprintf("out-%d-%d", trial, arm))
					gotSHA, e := patchApplyFile(pp, from, "", out)
					ok(e)
					got, e := os.ReadFile(out)
					ok(e)
					if !bytes.Equal(got, want) || gotSHA != fmt.Sprintf("%x", sha256.Sum256(want)) {
						t.Fatal("native full patch differs")
					}
					ok(os.Remove(out))
					t.Logf("depth=%d nice=%d trial=%d ns=%d total_bytes=%d tried=%v selected=%v", pr[0], pr[1], trial, elapsed.Nanoseconds(), len(final), tried, selected)
				}
			}
		})
	}
}
