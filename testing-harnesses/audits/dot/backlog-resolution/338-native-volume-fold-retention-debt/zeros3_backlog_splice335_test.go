package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogSplice335Exact(t *testing.T) {
	r := rand.New(rand.NewPCG(335, 1))
	for round := 0; round < 200; round++ {
		var native, ref []volRow
		for i := 0; i < 400; i++ {
			start := uint64(r.IntN(512))
			n := uint64(r.IntN(16) + 1)
			kind := uint8(r.IntN(3))
			if kind == volData {
				n = 1
			}
			q := volRow{start: start, n: n, kind: kind}
			if kind == volData {
				q.sum = sha256.Sum256([]byte(fmt.Sprintf("%d/%d", round, i)))
			}
			native = volSplice(native, q)
			ref = volMerge(ref, []volRow{q})
			if !slices.Equal(native, ref) {
				t.Fatal("exact sorted canonical overlay", round, i, q, native, ref)
			}
		}
	}
}

func s335check(t *testing.T, s *Store, id string, g uint64, want []byte, states []byte) [32]byte {
	t.Helper()
	r, e := s.VolumeOpenReader(id, g)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	p := make([]byte, 1<<20)
	h := sha256.New()
	for o := 0; o < len(want); o += len(p) {
		q := p[:min(len(p), len(want)-o)]
		n, e := r.ReadAt(q, int64(o))
		if e != nil || n != len(q) || !bytes.Equal(q, want[o:o+len(q)]) {
			t.Fatal("exact native logical range", o, n, e)
		}
		h.Write(q)
	}
	got := make([]byte, len(states))
	if e = r.Extents(func(x VolumeExtent) error {
		if x.Off%4096 != 0 || x.Len%4096 != 0 || x.Off+x.Len > int64(len(want)) {
			return fmt.Errorf("unexpected extent")
		}
		v := byte(2)
		if x.Zero {
			v = 1
		}
		for i := x.Off / 4096; i < (x.Off+x.Len)/4096; i++ {
			if got[i] != 0 {
				return fmt.Errorf("duplicate extent")
			}
			got[i] = v
		}
		return nil
	}); e != nil || !bytes.Equal(got, states) {
		t.Fatal("exact native hole/zero/data geometry", e)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func TestBacklogSplice335Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 9<<20 {
		t.Fatal(e)
	}
	const size = 32 << 20
	const block = 4096
	const blocks = size / block
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			mode := []string{"ascending", "random"}[(rep+j)%2]
			t.Run(fmt.Sprintf("%s-%d", mode, rep), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				v, e := s.VolumeCreate(size, VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				want := make([]byte, size)
				states := make([]byte, blocks)
				copy(want, raw[1<<20:9<<20])
				if n, e := w.WriteAt(want[:8<<20], 0); e != nil || n != 8<<20 {
					t.Fatal(n, e)
				}
				for i := 0; i < (8<<20)/block; i++ {
					if volIsZero(want[i*block : (i+1)*block]) {
						states[i] = 1
					} else {
						states[i] = 2
					}
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				initial := v.Gen
				if mode == "ascending" { /* expected old generation retained until qualification */
				}
				w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				rng := rand.New(rand.NewPCG(uint64(rep+335), 1))
				nops := 4096
				if mode == "random" {
					nops = 16000
				}
				type op struct {
					start, n int
					zero     bool
				}
				ops := make([]op, nops)
				for i := range ops {
					if mode == "ascending" {
						ops[i] = op{2 * i, 1, i%2 == 0}
					} else {
						b := rng.IntN(blocks)
						ops[i] = op{b, min(rng.IntN(6)+1, blocks-b), rng.IntN(2) == 0}
					}
				}
				for _, x := range ops {
					for k := x.start; k < x.start+x.n; k++ {
						states[k] = 0
						if x.zero {
							states[k] = 1
						}
					}
					clear(want[x.start*block : (x.start+x.n)*block])
				}
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for _, x := range ops {
					var e error
					if x.zero {
						e = w.WriteZeroes(int64(x.start*block), int64(x.n*block))
					} else {
						e = w.Discard(int64(x.start*block), int64(x.n*block))
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&after)
				rows := len(w.pend)
				h := sha256.New()
				var b [17]byte
				for _, r := range w.pend {
					binary.LittleEndian.PutUint64(b[:8], r.start)
					binary.LittleEndian.PutUint64(b[8:16], r.n)
					b[16] = r.kind
					h.Write(b[:])
					h.Write(r.sum[:])
				}
				v, e = w.Commit()
				stats := w.LastCommit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				x := s335check(t, s, v.Volume, v.Gen, want, states)
				t.Logf("mode=%s rep=%d ops=%d rows=%d pending_sha=%x logical_sha=%x stage_wall=%s alloc_bytes=%d mallocs=%d node_bytes=%d node_new=%d root_bytes=%d overlay=%d folded=%v", mode, rep, nops, rows, h.Sum(nil), x, wall, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, stats.NodeBytes, stats.NodesNew, stats.RootBytes, stats.OverlayRows, stats.Folded)
				// Retire preceding native generations, collect and reopen. Exact head
				// bytes and allocated extent geometry must remain unchanged.
				if _, e = s.VolumeRetain(v.Volume, 1); e != nil {
					t.Fatal(e)
				}
				if _, e = s.VolumeRootAt(v.Volume, initial); e == nil {
					t.Fatal("old generation still present")
				}
				gc, e := s.gcOffline(true)
				if e != nil || !gc.LiveSetOK {
					t.Fatal("native volume collection", e, gc.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if got := s335check(t, s, v.Volume, v.Gen, want, states); got != x {
					t.Fatal("reopen digest")
				}
				p, e := s.Verify(true)
				if e != nil || !p.OK() {
					t.Fatal("native deep", e, p.Issues)
				}
			})
		}
	}
}
