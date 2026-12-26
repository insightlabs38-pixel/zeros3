package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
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

func TestBacklogNativeStageCompactionEquivalence1794(t *testing.T) {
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
	// Use actual native multi-block extent boundaries; retain half so the
	// automatic fold shrink (<=25%) does not remove every partial chunk.
	rd, e := s.VolumeOpenReader(st, orig.Gen)
	ok(e)
	parts, e := rd.view.rows(uint64(2<<20)>>rd.root.geo.blockLog, uint64(6<<20)>>rd.root.geo.blockLog)
	ok(e)
	ok(rd.Close())
	w, e = s.VolumeOpenWriter(st, orig.Gen)
	ok(e)
	w.keep = true
	var cuts int
	for _, r := range parts {
		if r.kind == volData && r.n >= 2 && r.whole() {
			n := r.n / 2
			off := int64(r.end()-n) << w.view.geo.blockLog
			ok(w.Discard(off, int64(n)<<w.view.geo.blockLog))
			cuts++
		}
	}
	if cuts == 0 {
		t.Fatal("no native multiblock extents")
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
	compact, e := s.VolumeCompact(st, 75)
	ok(e)
	t.Logf("stageCompact1794 before=%d after=%d extents=%d oldBytes=%d stored=%d inUse=%d unmapped=%d", pre.Gen, compact.Root.Gen, compact.Extents, compact.Bytes, compact.Stored, compact.InUse, compact.Unmapped)
	if compact.Extents == 0 || compact.Root.Gen <= pre.Gen {
		t.Fatal("fixture did not exercise actual compaction", compact)
	}
	after, e := portableVolume1768(s, st, compact.Root.Gen)
	ok(e)
	afterFull, _, e := s.VolumeDigest(st, compact.Root.Gen)
	ok(e)
	if p != after || compact.RecoveredWorkingState || compact.PublishedRecovered || full != afterFull || !slices.Equal(ex, extent(st, compact.Root.Gen)) {
		t.Fatal("logical compaction delta", p, after, full == afterFull)
	}
	t.Logf("metadata note preserved=%t before=%s after=%s", p.Note == after.Note, p.Note, after.Note)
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
	if got != after || final != full || !slices.Equal(ex, extent(v.Volume, h.Gen)) {
		t.Fatal("native actual commit", got, p)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	got, e = portableVolume1768(s, v.Volume, h.Gen)
	ok(e)
	if got != after {
		t.Fatal("reopen", got, p)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("content-equivalent stage compaction: logical bytes/allocation/full digest equal, note invariant separately observed; old exact physical Prepared refused; new exact commit succeeded")
}

func TestBacklogNativeCompactionRecovery1794(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const off = 12 << 20
	const pending = "acknowledged-after-head"
	if os.Getenv("ZS_COMPACT_LOG_CHILD_1794") == "1" {
		s, e := OpenStore(os.Getenv("ZS_COMPACT_LOG_STORE_1794"))
		ok(e)
		d, e := s.VolumeOpenSession(os.Getenv("ZS_COMPACT_LOG_VOL_1794"), 0, [16]byte{})
		ok(e)
		_, e = d.WriteAt([]byte(pending), off)
		ok(e)
		ok(d.Flush())
		os.Exit(73)
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, sparse := range []bool{true, false} {
		t.Run(fmt.Sprint(sparse), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			v, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			_, e = w.WriteAt(src[1<<20:5<<20], 2<<20)
			ok(e)
			v, e = w.Commit()
			ok(e)
			ok(w.Close())
			if sparse {
				rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
				ok(e)
				parts, e := rd.view.rows(uint64(2<<20)>>rd.root.geo.blockLog, uint64(6<<20)>>rd.root.geo.blockLog)
				ok(e)
				ok(rd.Close())
				w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
				ok(e)
				w.keep = true
				var cuts int
				for _, r := range parts {
					if r.kind == volData && r.n >= 2 && r.whole() {
						n := r.n / 2
						off := int64(r.end()-n) << w.view.geo.blockLog
						ok(w.Discard(off, int64(n)<<w.view.geo.blockLog))
						cuts++
					}
				}
				if cuts == 0 {
					t.Fatal("no native multiblock extents")
				}
				v, e = w.Commit()
				ok(e)
				ok(w.Close())
			}
			oldGen := v.Gen
			oldDigest, _, e := s.VolumeDigest(v.Volume, oldGen)
			ok(e)
			ok(s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCompactionRecovery1794$")
			cmd.Env = append(os.Environ(), "ZS_COMPACT_LOG_CHILD_1794=1", "ZS_COMPACT_LOG_STORE_1794="+dir, "ZS_COMPACT_LOG_VOL_1794="+v.Volume)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(dir)
			ok(e)
			defer s.Close()
			head, e := s.VolumeRootAt(v.Volume, 0)
			ok(e)
			if head.Gen != oldGen {
				t.Fatal("unexpected checkpoint before compact", head.Gen, oldGen)
			}
			cmp, e := s.VolumeCompact(v.Volume, 75)
			ok(e)
			r, e := s.VolumeOpenReader(v.Volume, cmp.Root.Gen)
			ok(e)
			buf := make([]byte, len(pending))
			_, e = r.ReadAt(buf, off)
			ok(e)
			ok(r.Close())
			before, _, e := s.VolumeDigest(v.Volume, oldGen)
			ok(e)
			if before != oldDigest {
				t.Fatal("old generation changed")
			}
			t.Logf("compactRecovery1794 sparse=%t before=%d after=%d extents=%d pendingVisible=%t", sparse, oldGen, cmp.Root.Gen, cmp.Extents, string(buf) == pending)
			if sparse {
				if !cmp.RecoveredWorkingState || !cmp.PublishedRecovered || cmp.Root.Gen <= oldGen || cmp.Extents == 0 || string(buf) != pending {
					t.Fatal("expected actual compaction of recovered working state", cmp, string(buf))
				}
			} else {
				if !cmp.RecoveredWorkingState || cmp.PublishedRecovered || cmp.Root.Gen != oldGen || cmp.Extents != 0 || string(buf) == pending {
					t.Fatal("unexpected no-op compaction behavior", cmp, string(buf))
				}
				d, e := s.VolumeOpenSession(v.Volume, 0, [16]byte{})
				ok(e)
				_, e = d.ReadAt(buf, off)
				ok(e)
				if string(buf) != pending {
					t.Fatal("flushed edits lost", buf)
				}
				ok(d.Close())
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
