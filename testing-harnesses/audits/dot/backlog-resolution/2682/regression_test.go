package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProgramAgeCost2682(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780"
	old, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	current, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	type pair struct {
		name       string
		a, b       []byte
		controlled bool
	}
	pairs := []pair{{"actual-engine-source", old[:4<<20], current[:4<<20], false}}
	for _, name := range []string{"gofmt", "link"} {
		sub := "bin"
		if name == "link" {
			sub = "pkg/tool/linux_amd64"
		}
		a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/toolchain/go", sub, name))
		must(e)
		b, e := os.ReadFile(filepath.Join(root, "zs-go128rc1/go", sub, name))
		must(e)
		pairs = append(pairs, pair{"actual-" + name, a[:min(len(a), 4<<20)], b[:min(len(b), 4<<20)], false})
	}
	a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/input-blobs.pack"))
	must(e)
	b, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack"))
	must(e)
	pairs = append(pairs, pair{"actual-Git-pack", a, b, false})
	a = bytes.Clone(current[:2<<20])
	b = bytes.Clone(a)
	for i := 32; i < len(b)-4; i += 257 {
		b[i] ^= 1
		b[i+1] ^= 2
	}
	pairs = append(pairs, pair{"controlled-diagonal", a, b, true})
	for _, c := range pairs {
		t.Run(c.name, func(t *testing.T) {
			bs, ts := sha256.Sum256(c.a), sha256.Sum256(c.b)
			t.Logf("original input SHA=%x/%x bytes=%d/%d controlled=%t", bs, ts, len(c.a), len(c.b), c.controlled)
			index, e := dwDcoreBuildIndex([][]byte{c.a}, dwDcoreDefaultParams())
			must(e)
			ops := xdFromDw(index.Match(c.b))
			blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: c.a}}, ops, c.b, ts, xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true})
			must(e)
			h, more, e := xdParseHeader(blob)
			must(e)
			if more {
				t.Fatal("incomplete native envelope")
			}
			// Write real native immutable program pieces, publish actual delta with proof.
			store, e := OpenStore(t.TempDir())
			must(e)
			defer store.Close()
			must(store.CreateBucket("fixture"))
			_, e = store.PutObject("fixture", "base", c.a, "", nil)
			must(e)
			_, e = store.PutObject("fixture", "target", c.b, "", nil)
			must(e)
			_, bm, e := store.HeadObject("fixture", "base")
			must(e)
			must(store.authEnsurePin(&authObj{sha: bs, man: bm, bucket: "fixture", key: "base"}))
			pieces, e := store.authWritePieces(t.Context(), blob)
			must(e)
			rec := &authRecord{SHA: ts, Size: int64(len(c.b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
			_, _, e = store.authProve(rec, 4)
			must(e)
			must(store.authPublish(rec))
			var programs []*xdProg
			for i, f := range h.frames {
				p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
				must(e)
				programs = append(programs, p)
			}
			cache := newXDProgCache(64 << 20)
			for i, p := range programs {
				if p == nil {
					continue
				}
				got, e := cache.load(xdProgKey{prog: ts, frame: int32(i)}, true, func() (*xdProg, error) { return p, nil })
				must(e)
				if got != p {
					t.Fatal("initial cache admission")
				}
			}
			for rep := 0; rep < 5; rep++ {
				for arm0 := 0; arm0 < 3; arm0++ {
					arm := (arm0 + rep) % 3
					var m0, m1 runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&m0)
					at := time.Now()
					var actualRead, reads int64
					for iter := 0; iter < 10; iter++ {
						if arm == 0 {
							for i, p := range programs {
								if p == nil {
									continue
								}
								got, e := cache.load(xdProgKey{prog: ts, frame: int32(i)}, true, func() (*xdProg, error) { t.Fatal("unexpected cache miss"); return nil, nil })
								must(e)
								if got != p {
									t.Fatal("cache identity")
								}
							}
							continue
						}
						// Actual independent complete piece proofs from local native CAS.
						// All envelope pieces cover the header/context and frame payloads.
						verified := make([]byte, 0, len(blob))
						handles := &packHandles{}
						for _, p := range pieces {
							data, e := store.casReadH(p.SHA, nil, handles)
							must(e)
							if int64(len(data)) != p.Len {
								t.Fatal("native piece proof")
							}
							verified = append(verified, data...)
							actualRead += p.Len
							reads++
						}
						handles.close()
						if !bytes.Equal(verified, blob) {
							t.Fatal("exact envelope")
						}
						if arm == 2 {
							hh, more, e := xdParseHeader(verified)
							must(e)
							if more {
								t.Fatal("header")
							}
							for i, f := range hh.frames {
								p, e := xdLowerFrame(&hh, i, verified[f.poff:f.poff+f.plen], nil)
								must(e)
								if (p == nil) != (programs[i] == nil) || p != nil && !xdProgSame(p, programs[i]) {
									t.Fatal("exact fresh lowered")
								}
							}
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					t.Logf("rep=%d arm=%d frames=%d pieces=%d actual reread=%d reads=%d wall=%s alloc=%d", rep, arm, len(programs), len(pieces), actualRead, reads, wall, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
			_, got, e := store.GetObject("fixture", "target")
			must(e)
			if !bytes.Equal(got, c.b) {
				t.Fatal("actual target")
			}
			v, e := store.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
