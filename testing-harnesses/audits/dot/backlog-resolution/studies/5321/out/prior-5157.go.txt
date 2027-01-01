package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type closureHint5157 struct {
	refs  map[[32]byte]bool
	nodes int
	raw   int64
}

func hint5157(s *Store, r *RecordsRoot) (closureHint5157, error) {
	out := closureHint5157{refs: map[[32]byte]bool{}}
	var bad error
	e := s.recNames(r.tree, map[[32]byte]bool{}, true, false, func(k byte, d [32]byte, b []byte) {
		if bad != nil {
			return
		}
		if k != recExNode || sha256.Sum256(b) != d || len(b) < 5 {
			bad = fmt.Errorf("node proof")
			return
		}
		out.refs[d] = true
		out.nodes++
		out.raw += int64(len(b))
		n, e := recMap.parse(b, b[4])
		if e != nil {
			bad = e
			return
		}
		if n.kids != nil {
			return
		}
		for _, v := range n.vals {
			if len(v) == 0 || v[0] != recFormChunked {
				continue
			}
			d, e := recDecode(v)
			if e != nil {
				bad = e
				return
			}
			for _, c := range d.chunks {
				out.refs[c.sum] = true
			}
		}
	})
	if e != nil {
		return out, e
	}
	return out, bad
}
func TestRetiredRecordPackHints5157(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	R := os.Getenv("ZS_ROOT5157")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(R, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	if len(inv) != 256 {
		t.Fatal(len(inv))
	}
	var bodies [][]byte
	for _, v := range inv {
		p, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", v.Name))
		must(e)
		h := sha256.Sum256(p)
		if len(p) != v.Bytes || hex.EncodeToString(h[:]) != v.SHA256 {
			t.Fatal(v.Name)
		}
		bodies = append(bodies, p)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	fill := func(r *RecordsRoot, ops []RecordOp) *RecordsRoot {
		x, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: ops})
		must(e)
		return x.Root
	}
	var others []*RecordsRoot
	// Unrelated retained roots with real native CAS sharing, not synthetic all-live bytes.
	for i := 0; i < 6; i++ {
		r, e := s.RecordsCreate("unrelated retained collection")
		must(e)
		var b []RecordOp
		for j := 0; j < 128; j++ {
			n := (64 + i*13 + j) % 256
			b = append(b, RecordOp{Op: "put", Key: fmt.Sprintf("retained/%d/%03d/%s", i, j, inv[n].Name), Value: bodies[n]})
		}
		others = append(others, fill(r, b))
	}
	target, e := s.RecordsCreate("expiring record history")
	must(e)
	var ops []RecordOp
	for i := 0; i < 64; i++ {
		ops = append(ops, RecordOp{Op: "put", Key: fmt.Sprintf("history/%03d", i), Value: bodies[i]})
	}
	target = fill(target, ops)
	pinned := target
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "retained-control", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "target", Kind: "records", ID: target.ID}}}, nil)
	must(e)
	for phase := 0; phase < 2; phase++ {
		var ops []RecordOp
		for j := 0; j < 32; j++ {
			n := 128 + phase*32 + j
			ops = append(ops, RecordOp{Op: "put", Key: fmt.Sprintf("history/%03d", phase*16+j), Value: bodies[n]})
		}
		if phase == 1 {
			for j := 0; j < 12; j++ {
				ops = append(ops, RecordOp{Op: "delete", Key: fmt.Sprintf("history/%03d", 52+j)})
			}
		}
		target = fill(target, ops)
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	opt := defaultCompactOptions()
	opt.TargetBytes = 1 << 20
	opt.MinBytes = 0
	opt.Compress = false
	opt.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), opt)
	must(e)
	s.sealSegments()
	for stage := 0; stage < 2; stage++ {
		if stage == 1 {
			_, e = s.CaptureDelete(cap.Series)
			must(e)
		}
		// Oracle premark is measured, but not used by retired-root metadata approach.
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		t0 := time.Now()
		pre, e := s.reachabilityScan(false, nil)
		must(e)
		if !pre.OK() {
			t.Fatal(pre.Issues)
		}
		preUses := s.packUsagesLive(pre.liveSet())
		preTime := time.Since(t0)
		runtime.ReadMemStats(&m1)
		preAlloc := m1.TotalAlloc - m0.TotalAlloc
		old := map[[2]string]int64{}
		for _, u := range preUses {
			old[[2]string{u.Tier, u.ID}] = u.DeadBytes
		}
		gens, e := s.RecordsGenerations(target.ID)
		must(e)
		if len(gens) < 2 {
			t.Fatal("no candidate roots")
		}
		hints := map[uint64]closureHint5157{}
		var nodes int
		var raw int64
		runtime.ReadMemStats(&m0)
		t0 = time.Now()
		for _, g := range gens[:len(gens)-1] {
			r, e := s.RecordsRootAt(target.ID, g)
			must(e)
			h, e := hint5157(s, r)
			must(e)
			hints[g] = h
			nodes += h.nodes
			raw += h.raw
		}
		hintTime := time.Since(t0)
		runtime.ReadMemStats(&m1)
		hintAlloc := m1.TotalAlloc - m0.TotalAlloc
		removed, e := s.RecordsRetain(target.ID, 1)
		must(e)
		if removed == 0 {
			t.Fatal("no removed")
		}
		afterG, e := s.RecordsGenerations(target.ID)
		must(e)
		actual := map[[32]byte]bool{}
		actualRemoved := 0
		for g, h := range hints {
			keep := false
			for _, v := range afterG {
				keep = keep || v == g
			}
			if keep {
				continue
			}
			actualRemoved++
			for d := range h.refs {
				actual[d] = true
			}
		}
		if removed != actualRemoved {
			t.Fatal("removed identity")
		}
		if stage == 0 {
			p, e := s.RecordsRootAt(target.ID, pinned.Gen)
			must(e)
			if p.commit != pinned.commit {
				t.Fatal("capture pin")
			}
		} else if _, e = s.RecordsRootAt(target.ID, pinned.Gen); e == nil {
			t.Fatal("released pin retained")
		}
		// Existing post-collection liveness proof is authoritative for newly dead,
		// regardless of sharing with other roots. Keep exact same physical pack state.
		t0 = time.Now()
		post, e := s.reachabilityScan(false, nil)
		must(e)
		if !post.OK() {
			t.Fatal(post.Issues)
		}
		postLive := post.liveSet()
		postUses := s.packUsagesLive(postLive)
		postTime := time.Since(t0)
		truth := map[[2]string]int64{}
		for _, u := range postUses {
			k := [2]string{u.Tier, u.ID}
			prior, ok := old[k]
			if !ok {
				t.Fatal("pack changed")
			}
			if u.DeadBytes > prior {
				truth[k] = u.DeadBytes - prior
			}
		}
		loc := s.packSnap()
		derived := map[[2]string]int64{}
		dead := 0
		t0 = time.Now()
		for d := range actual {
			if postLive.has(d) {
				continue
			}
			dead++
			if p := loc.best(&d); p != nil {
				l := p.loc()
				pi := loc.packs[l.pack]
				if !pi.open && !isPackDict(l.codec) {
					derived[[2]string{pi.tier.String(), pi.id}] += int64(l.stored)
				}
			}
		}
		compute := time.Since(t0)
		if len(derived) != len(truth) {
			t.Fatal("pack hint count", stage, derived, truth)
		}
		var total int64
		for k, n := range truth {
			if derived[k] != n {
				t.Fatal("pack hint bytes", stage, k, derived[k], n)
			}
			total += n
		}
		if stage == 1 && (dead == 0 || total == 0) {
			t.Fatal("no actual newly dead pack liveness")
		}
		t.Logf("stage=%d removed=%d candidate_meta_nodes=%d candidate_raw_bytes=%d removed_unique_refs=%d newly_dead_refs=%d packs=%d newly_dead_stored_bytes=%d full_pre_ms=%.3f pre_alloc=%d hint_ms=%.3f hint_alloc=%d hint_eval_ms=%.3f post_ms=%.3f exact=true", stage, removed, nodes, raw, len(actual), dead, len(truth), total, float64(preTime)/float64(time.Millisecond), preAlloc, float64(hintTime)/float64(time.Millisecond), hintAlloc, float64(compute)/float64(time.Millisecond), float64(postTime)/float64(time.Millisecond))
		cur, e := s.RecordsRootAt(target.ID, 0)
		must(e)
		if cur.commit != target.commit {
			t.Fatal("head changed")
		}
		for _, r := range others {
			cur, e := s.RecordsRootAt(r.ID, 0)
			must(e)
			if cur.commit != r.commit {
				t.Fatal("other live root changed")
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
