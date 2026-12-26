package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"testing"
)

type volReceipt1768 struct {
	Data, Allocation, Note string
	Reads                  int64
}

func portableVolume1768(s *Store, id string, gen uint64) (volReceipt1768, error) {
	r, e := s.VolumeOpenReader(id, gen)
	if e != nil {
		return volReceipt1768{}, e
	}
	defer r.Close()
	h, a := sha256.New(), sha256.New()
	header := binary.BigEndian.AppendUint64([]byte("zeros3-portable-volume-v1"), uint64(r.root.Size))
	header = append(header, r.root.geo.blockLog, r.root.geo.fanLog)
	h.Write(header)
	a.Write(header)
	bs := r.root.geo.block()
	buf, zero := make([]byte, bs), make([]byte, bs)
	var read int64
	e = r.Extents(func(x VolumeExtent) error {
		end := min(x.Off+x.Len, r.root.Size)
		if end <= x.Off {
			return nil
		}
		row := binary.BigEndian.AppendUint64(nil, uint64(x.Off))
		row = binary.BigEndian.AppendUint64(row, uint64(end-x.Off))
		if x.Zero {
			a.Write(append(row, 1))
			return nil
		}
		a.Write(append(row, 0))
		for off := x.Off; off < end; off += bs {
			n := min(bs, end-off)
			got, e := r.ReadAt(buf[:n], off)
			if e != nil {
				return e
			}
			if got != int(n) {
				return fmt.Errorf("short read")
			}
			read += n
			if bytes.Equal(buf[:n], zero[:n]) {
				continue
			}
			sum := sha256.Sum256(buf[:n])
			h.Write(binary.BigEndian.AppendUint64(nil, uint64(off)))
			h.Write(sum[:])
		}
		return nil
	})
	if e != nil {
		return volReceipt1768{}, e
	}
	note := sha256.Sum256(r.root.Note)
	return volReceipt1768{hex.EncodeToString(h.Sum(nil)), hex.EncodeToString(a.Sum(nil)), hex.EncodeToString(note[:]), read}, nil
}

func TestBacklogNativeStageCompactionEquivalence1781(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	v, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	_, e = w.WriteAt(src[:128<<10], 0)
	ok(e)
	v, e = w.Commit()
	ok(e)
	ok(w.Close())
	id := newStageID()
	call := func(q StageRequest) *StageReport {
		q.Version = stageVersion
		q.Stage = id
		r, e := s.StageDo(t.Context(), q)
		ok(e)
		return r
	}
	call(StageRequest{Op: "create"})
	r := call(StageRequest{Op: "root", Root: &StageRoot{Kind: "volume", Target: v.Volume}})
	st := r.Roots[0].Staged
	// Build genuine large extents in staged root, then leave 1/16 of each.
	w, e = s.VolumeOpenWriter(st, 0)
	ok(e)
	_, e = w.WriteAt(src[1<<20:5<<20], 2<<20)
	ok(e)
	orig, e := w.Commit()
	ok(e)
	ok(w.Close())
	w, e = s.VolumeOpenWriter(st, orig.Gen)
	ok(e)
	w.keep = true
	for off := int64(2 << 20); off < 6<<20; off += 64 << 10 {
		ok(w.Discard(off+4096, 60<<10))
	}
	ok(w.WriteZeroes(12<<20, 4096))
	pre, e := w.CommitNote([]byte(`{"phase":"staged"}`))
	ok(e)
	ok(w.Close())
	extent := func(id string, g uint64) []VolumeExtent {
		r, e := s.VolumeOpenReader(id, g)
		ok(e)
		defer r.Close()
		var out []VolumeExtent
		ok(r.Extents(func(v VolumeExtent) error { out = append(out, v); return nil }))
		return out
	}
	p, e := portableVolume1768(s, st, pre.Gen)
	ok(e)
	full, _, e := s.VolumeDigest(st, pre.Gen)
	ok(e)
	ex := extent(st, pre.Gen)
	checked := call(StageRequest{Op: "check"})
	if !checked.Ready || checked.Prepared == "" {
		t.Fatal(checked)
	}
	compact, e := s.VolumeCompact(st, 25)
	ok(e)
	t.Logf("stageCompact1781 before=%d after=%d extents=%d oldBytes=%d stored=%d inUse=%d unmapped=%d", pre.Gen, compact.Root.Gen, compact.Extents, compact.Bytes, compact.Stored, compact.InUse, compact.Unmapped)
	if compact.Extents == 0 || compact.Root.Gen <= pre.Gen {
		t.Fatal("fixture did not exercise actual compaction", compact)
	}
	after, e := portableVolume1768(s, st, compact.Root.Gen)
	ok(e)
	afterFull, _, e := s.VolumeDigest(st, compact.Root.Gen)
	ok(e)
	if p != after || full != afterFull || !slices.Equal(ex, extent(st, compact.Root.Gen)) {
		t.Fatal("logical compaction delta", p, after, full == afterFull)
	}
	if pre.commit == compact.Root.commit {
		t.Fatal("physical commitment did not change")
	}
	again := call(StageRequest{Op: "check"})
	if !again.Ready || again.Prepared == checked.Prepared {
		t.Fatal("physical check token", again, checked)
	}
	if _, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared}); e == nil {
		t.Fatal("stale local token accepted")
	}
	h, e := s.VolumeRootAt(v.Volume, 0)
	ok(e)
	if h.Gen != v.Gen || h.commit != v.commit {
		t.Fatal("target moved")
	}
	call(StageRequest{Op: "commit", Prepared: again.Prepared})
	h, e = s.VolumeRootAt(v.Volume, 0)
	ok(e)
	if h.Gen != v.Gen+1 {
		t.Fatal(h.Gen)
	}
	got, e := portableVolume1768(s, v.Volume, h.Gen)
	ok(e)
	final, _, e := s.VolumeDigest(v.Volume, h.Gen)
	ok(e)
	if got != p || final != full || !slices.Equal(ex, extent(v.Volume, h.Gen)) {
		t.Fatal("native actual commit", got, p)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	got, e = portableVolume1768(s, v.Volume, h.Gen)
	ok(e)
	if got != p {
		t.Fatal("reopen", got, p)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("content-equivalent stage compaction: logical bytes, allocation extents, note and full digest equal; old exact physical Prepared refused; new exact commit succeeded")
}
