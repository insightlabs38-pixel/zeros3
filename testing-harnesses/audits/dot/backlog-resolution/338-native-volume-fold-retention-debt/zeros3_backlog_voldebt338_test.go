package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogVolDebt338(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 9<<20 {
		t.Fatal(e)
	}
	const size = 32 << 20
	const n = 8 << 20
	const block = 4096
	base := make([]byte, size)
	copy(base, raw[1<<20:9<<20])
	originalStates := make([]byte, size/block)
	orig := map[[32]byte]bool{}
	for i := 0; i < n/block; i++ {
		p := base[i*block : (i+1)*block]
		if volIsZero(p) {
			originalStates[i] = 1
		} else {
			originalStates[i] = 2
			orig[sha256.Sum256(p)] = true
		}
	}
	order := make([]int, n/block)
	for i := range order {
		order[i] = i
	}
	rng := rand.New(rand.NewPCG(338, 30))
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	for _, pct := range []int{10, 30, 70, 95} {
		for _, force := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", pct, force), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				v, e := s.VolumeCreate(size, VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				if x, e := w.WriteAt(base[:n], 0); e != nil || x != n {
					t.Fatal(e, x)
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				oldGen := v.Gen
				want := bytes.Clone(base)
				states := bytes.Clone(originalStates)
				selected := slices.Clone(order[:len(order)*pct/100])
				slices.Sort(selected)
				w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				// Ordered contiguous runs of logical discard; the real placement and
				// current retained physical graph are left entirely native.
				for lo := 0; lo < len(selected); {
					hi := lo + 1
					for hi < len(selected) && selected[hi] == selected[hi-1]+1 {
						hi++
					}
					a, z := selected[lo], selected[hi-1]+1
					if e = w.Discard(int64(a*block), int64((z-a)*block)); e != nil {
						t.Fatal(e)
					}
					clear(want[a*block : z*block])
					clear(states[a:z])
					lo = hi
				}
				prev := volOverlayRows
				if force {
					volOverlayRows = 1
				}
				at := time.Now()
				v, e = w.Commit()
				commitWall := time.Since(at)
				volOverlayRows = prev
				stats := w.LastCommit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				if force && !stats.Folded {
					t.Fatal("force control did not fold")
				}
				headSHA := s335check(t, s, v.Volume, v.Gen, want, states)
				s335check(t, s, v.Volume, oldGen, base, originalStates)
				if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
					t.Fatal("retained physical", e)
				}
				p1, r1, b1 := s.packTotals()
				if _, e = s.VolumeRetain(v.Volume, 1); e != nil {
					t.Fatal(e)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
					t.Fatal("retired physical", e)
				}
				p2, r2, b2 := s.packTotals()
				missing := 0
				for k := range orig {
					if _, e = s.casStat(k); e != nil {
						missing++
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if got := s335check(t, s, v.Volume, v.Gen, want, states); got != headSHA {
					t.Fatal("exact after retirement")
				}
				vr, e := s.Verify(true)
				if e != nil || !vr.OK() {
					t.Fatal("native deep", e, vr.Issues)
				}
				t.Logf("discard_pct=%d force=%v actual_fold=%v native_overlay_rows=%d metadata_node_bytes=%d metadata_roots=%d commit_wall=%s old_generations_retained_pack_bytes=%d packs=%d records=%d post_retain_pack_bytes=%d packs=%d records=%d physically_missing=%d of=%d head_sha=%x", pct, force, stats.Folded, stats.OverlayRows, stats.NodeBytes, stats.RootBytes, commitWall, b1, p1, r1, b2, p2, r2, missing, len(orig), headSHA)
			})
		}
	}
}
