package main

// Cross-scope cases of the DF140 to DF143 group: what one contribution's state or writer means to another.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// Parity beside the store moves with it and stays in use; the sealed source takes no protection write.
func TestDF143HandoffCarriesLocalProtection(t *testing.T) {
	l := newDF141Lab(t, 0, 4, 2)
	src, dst := l.dir, filepath.Join(t.TempDir(), "D")
	before := l.status(t)
	if before.Covered != before.Packs || before.Packs == 0 {
		t.Fatalf("fixture: %+v", before)
	}
	if _, err := HandoffSeal(src); err != nil {
		t.Fatal(err)
	}
	if _, _, err := protectRepair(context.Background(), src, nil); !errors.Is(err, errHandedOff) {
		t.Fatalf("protect repair on a sealed source: %v", err)
	}
	if lock, err := acquireStoreLock(src, true); !errors.Is(err, errHandedOff) { // what protect init and sync take first
		lock.release()
		t.Fatalf("exclusive lock on a sealed source: %v", err)
	}
	df142Move(t, src, dst)
	l.dir = dst
	if st := l.status(t); !st.Owner || st.Covered != before.Covered || st.Packs != before.Packs {
		t.Fatalf("after the move %+v, before %+v", st, before)
	}
	if rep := l.sync(t); rep.Encoded.Packs != 0 || rep.Retired != 0 || rep.Uncovered != 0 || len(rep.Bad) != 0 {
		t.Fatalf("the moved sets are not current: %+v", rep)
	}
	pack := l.packs(t)[0]
	df141Overwrite(t, pack, 9000, bytes.Repeat([]byte{0xa5}, 3000))
	if rep, ok := l.repair(t); !ok || rep.RepairedPacks != 1 {
		t.Fatalf("repair at the destination: %+v, verified %v", rep, ok)
	}
	l.exact(t)
}

// Sets in other directories know one store directory as their writer, so such a store is refused unchanged, and the
// steps the refusal names keep the sets.
func TestDF143HandoffRefusesDomainProtection(t *testing.T) {
	l := newDF141Lab(t, 4, 2, 2)
	src, dst := l.dir, filepath.Join(t.TempDir(), "D")
	tree := df142Tree(t, src)
	if _, err := HandoffMove(src, dst, false); err == nil || !strings.Contains(err.Error(), "protect init -adopt") {
		t.Fatalf("move with sets in domains: %v", err)
	}
	if _, err := HandoffSeal(src); err == nil {
		t.Fatal("seal with sets in domains")
	}
	df142Same(t, "refused source", tree, df142Tree(t, src))
	conf := filepath.Join(src, protConfigName)
	raw := df141Read(t, conf)
	if err := os.Remove(conf); err != nil {
		t.Fatal(err)
	}
	df142Move(t, src, dst)
	if err := os.WriteFile(filepath.Join(dst, protConfigName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	l.dir = dst
	s, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.protectSync(context.Background(), 0, nil, nil); !errors.Is(err, errProtNotOwner) {
		t.Fatalf("sync before the takeover: %v", err)
	}
	s.Close()
	l.init(t, protInitOptions{K: 2, M: 2, Domains: l.doms, Adopt: true, SharedDevice: true})
	if rep := l.sync(t); rep.Encoded.Packs != 0 || rep.Retired != 0 || rep.Uncovered != 0 || rep.Kept != 0 || len(rep.Bad) != 0 {
		t.Fatalf("the taken over sets are not current: %+v", rep)
	}
	for _, p := range l.packs(t) {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if rep, ok := l.repair(t); !ok || len(rep.RebuiltPacks) == 0 {
		t.Fatalf("rebuild from the domains: %+v, verified %v", rep, ok)
	}
	l.exact(t)
}

// Appends stop at a seal, on both paths and in the client, and go on in the destination, where a retry of the last
// append before the seal still finds it.
func TestDF143AppendAcrossHandoff(t *testing.T) {
	src, dst := filepath.Join(t.TempDir(), "S"), filepath.Join(t.TempDir(), "D")
	serve := func(dir string, open func(string) (*Store, error)) (*Store, *df143Lab) {
		s, err := open(dir)
		if err != nil {
			t.Fatal(err)
		}
		srv, signer := newTestServerAndSignerFor(t, s)
		ts := httptest.NewServer(srv)
		return s, &df143Lab{t: t, srv: srv, ts: ts, signer: signer}
	}
	id := map[string]string{df143ID: "last"}
	s, l := serve(src, OpenStore)
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	want := df142Body(77, 200_000)
	if code, msg, _ := l.appendAt("log", 0, want[:150_000], nil); code != 200 {
		t.Fatal(code, msg)
	}
	if code, msg, _ := l.appendAt("log", 150_000, want[150_000:], id); code != 200 {
		t.Fatal(code, msg)
	}
	l.ts.Close()
	s.Close()
	if _, err := HandoffSeal(src); err != nil {
		t.Fatal(err)
	}
	refused := func(when string) {
		t.Helper()
		s, l := serve(src, OpenStoreShared)
		defer func() { l.ts.Close(); s.Close() }()
		if code, msg, _ := l.appendAt("log", int64(len(want)), []byte("x"), nil); code != http.StatusForbidden {
			t.Errorf("%s: append: %d %s", when, code, msg)
		}
		resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPut, zeros3AppendPath+"?bucket=b&key=log", []byte("x"),
			map[string]string{appendOffsetHeader: fmt.Sprint(len(want))})
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: native append: %d", when, resp.StatusCode)
		}
		if got := l.get("log"); !bytes.Equal(got, want) {
			t.Errorf("%s: the source reads %d bytes", when, len(got))
		}
	}
	refused("sealed")
	df142Move(t, src, dst)
	refused("handed off")
	s, l = serve(dst, OpenStore)
	defer func() { l.ts.Close(); s.Close() }()
	made := l.root("log").manifestUUID
	if code, msg, _ := l.appendAt("log", 150_000, want[150_000:], id); code != 200 || l.root("log").manifestUUID != made {
		t.Fatalf("retry in the destination: %d %s", code, msg)
	}
	if code, msg, _ := l.appendAt("log", 200_000, []byte("after"), nil); code != 200 {
		t.Fatal(code, msg)
	}
	l.check("log", append(want, "after"...))
}

// Appends retire packs quickly. Protection that maintenance keeps beside them covers what stays, drops the sets of
// what went, and gives back a pack that holds final chunks of a grown object and of a snapshot of its prefix.
func TestDF143AppendUnderProtection(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	base := t.TempDir()
	doms := []string{filepath.Join(base, "d0"), filepath.Join(base, "d1"), filepath.Join(base, "d2")}
	if err := protectInit(dir, protInitOptions{K: 2, M: 1, Domains: doms, SharedDevice: true}); err != nil {
		t.Fatal(err)
	}
	var want, prefix []byte
	var snap string
	retired := 0
	for round := range 4 {
		if s, err = openStoreWith(dir, true, true, true); err != nil {
			t.Fatal(err)
		}
		for i := range 40 {
			b := df142Body(uint64(1000*round+i), 9_000)
			if _, err := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(len(want)), size: int64(len(b))}, bytes.NewReader(b)); err != nil {
				t.Fatal(err)
			}
			want = append(want, b...)
		}
		if round == 1 {
			entries, err := s.captureSnapshotEntries("b", "")
			if err != nil {
				t.Fatal(err)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if err := s.publishSnapshot(d); err != nil {
				t.Fatal(err)
			}
			snap, prefix = d.SnapshotID, bytes.Clone(want)
		}
		s.sealSegments()
		rep, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 80, TargetBytes: 4 << 20, Compress: true})
		if err != nil || rep.Protect == nil || rep.Protect.Uncovered != 0 || len(rep.Protect.Bad) != 0 {
			t.Fatalf("round %d: %v %+v", round, err, rep.Protect)
		}
		retired += rep.Protect.Retired
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if retired == 0 {
		t.Fatal("no set was retired: the case does not cover superseded pieces")
	}
	packs := df120Packs(t, dir)
	for _, p := range packs {
		if err := os.Remove(filepath.Join(dir, p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(filepath.Join(doms[1], protDomainSub)); err != nil {
		t.Fatal(err)
	}
	rep, vr, err := protectRepair(context.Background(), dir, nil)
	if err != nil || !vr.OK() || len(rep.RebuiltPacks) == 0 {
		t.Fatalf("repair without the packs and one domain: %v %+v %+v", err, rep, vr.Issues)
	}
	if s, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, got, err := s.GetObject("b", "log"); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the object: %v", err)
	}
	if got := df143ReadSnapshot(t, s, snap, "log"); !bytes.Equal(got, prefix) {
		t.Fatal("the snapshot's prefix differs")
	}
}

// Typed volume roots move with a handoff: every generation keeps its commitment and bytes, a sealed source takes no
// volume writer, and the destination commits the next generation.
func TestDF143HandoffCarriesVolumes(t *testing.T) {
	src, vol, want := df140Fixture(t, 1433)
	dst := filepath.Join(t.TempDir(), "D")
	roots := func(dir string) map[uint64][32]byte {
		s, err := OpenStoreShared(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		m := map[uint64][32]byte{}
		for g := range want {
			r, err := s.VolumeRootAt(vol, g)
			if err != nil {
				t.Fatal(err)
			}
			m[g] = r.Commitment()
		}
		df140Exact(t, s, vol, want)
		if _, err := s.VolumeOpenWriter(vol, 0); err == nil {
			t.Fatalf("%s: a read-only open gave a volume writer", dir)
		}
		return m
	}
	before := roots(src)
	if _, err := HandoffSeal(src); err != nil {
		t.Fatal(err)
	}
	df142Refuses(t, src) // the exclusive lock and the open that every volume command which writes takes
	roots(src)
	df142Move(t, src, dst)
	df142Refuses(t, src)
	if after := roots(dst); !maps.Equal(before, after) {
		t.Fatalf("commitments differ after the move: %x, %x", before, after)
	}
	s, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	w, err := s.VolumeOpenWriter(vol, uint64(len(want)))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	next := bytes.Clone(want[uint64(len(want))])
	copy(next[123_456:], "written by the new owner")
	if _, err := w.WriteAt([]byte("written by the new owner"), 123_456); err != nil {
		t.Fatal(err)
	}
	r, err := w.Commit()
	if err != nil || r.Gen != uint64(len(want))+1 {
		t.Fatalf("commit: %+v %v", r, err)
	}
	want[r.Gen] = next
	df140Exact(t, s, vol, want)
	if vr, err := s.Verify(true); err != nil || !vr.OK() || vr.VolumeRootCount != len(want) {
		t.Fatalf("verify: %v %+v", err, vr)
	}
}

// Volume map nodes are pack records like any other: with every pack gone the domains give them back although each
// level is only known once the one above it is read. The roots themselves are outside, and status says so.
func TestDF143ProtectionRebuildsVolumes(t *testing.T) {
	dir, vol, want := df140Fixture(t, 1434)
	if _, err := compactStore(dir, authCompactOpts()); err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	doms := []string{filepath.Join(base, "d0"), filepath.Join(base, "d1"), filepath.Join(base, "d2")}
	if err := protectInit(dir, protInitOptions{K: 2, M: 1, Domains: doms, SharedDevice: true}); err != nil {
		t.Fatal(err)
	}
	keep := []uint64{1, 3, uint64(len(want))}
	// Two rounds of commits, deletions and maintenance: sets of packs whose nodes and blocks a live generation still
	// names stay; the mark behind that decision counts volumes.
	for round := range 2 {
		s, err := openStoreWith(dir, true, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if round == 1 {
			for g := range want {
				if !slices.Contains(keep, g) {
					if err := s.VolumeDeleteGeneration(vol, g); err != nil {
						t.Fatal(err)
					}
					delete(want, g)
				}
			}
		}
		s.sealSegments()
		rep, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
		if err != nil || rep.Protect == nil || rep.Protect.Uncovered != 0 || len(rep.Protect.Bad) != 0 {
			t.Fatalf("round %d: %v %+v", round, err, rep.Protect)
		}
		df140Exact(t, s, vol, want)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	st, err := protectStatus(dir)
	if err != nil || st.Covered != st.Packs || st.Outside[volumesDir] == 0 {
		t.Fatalf("status: %v %+v", err, st)
	}
	for _, p := range df120Packs(t, dir) {
		if err := os.Remove(filepath.Join(dir, p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(filepath.Join(doms[2], protDomainSub)); err != nil {
		t.Fatal(err)
	}
	rep, vr, err := protectRepair(context.Background(), dir, nil)
	if err != nil || !vr.OK() || len(rep.RebuiltPacks) == 0 {
		t.Fatalf("repair: %v %+v %+v", err, rep, vr.Issues)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	df140Exact(t, s, vol, want)
}

// Appends, volume commits and maintenance on one store at once: each keeps every byte the others share or replace.
func TestDF143AppendBesideVolumes(t *testing.T) {
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	const size = 2 << 20
	r, err := s.VolumeCreate(size, VolumeGeometry{4096, 16})
	if err != nil {
		t.Fatal(err)
	}
	vol := r.Volume
	gens := map[uint64][]byte{1: make([]byte, size)}
	var log []byte
	var wg sync.WaitGroup
	wg.Go(func() {
		cur := make([]byte, size)
		for i := range 25 {
			w, err := s.VolumeOpenWriter(vol, uint64(i+1))
			if err != nil {
				t.Error(err)
				return
			}
			b := df142Body(uint64(i%5), 16<<10) // the append stream writes the same bytes
			off := i * 7919 % (size - len(b)) &^ 4095
			copy(cur[off:], b)
			if _, err = w.WriteAt(b, int64(off)); err == nil {
				r, err = w.Commit()
			}
			w.Close()
			if err != nil {
				t.Error(err)
				return
			}
			gens[r.Gen] = bytes.Clone(cur)
			if g := r.Gen; g > 12 {
				if err := s.VolumeDeleteGeneration(vol, g-10); err != nil {
					t.Error(err)
					return
				}
				delete(gens, g-10)
			}
		}
	})
	wg.Go(func() {
		for i := range 100 {
			b := df142Body(uint64(i%5), 16<<10)
			if _, err := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(len(log)), size: int64(len(b))}, bytes.NewReader(b)); err != nil {
				t.Error(err)
				return
			}
			log = append(log, b...)
		}
	})
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	for passes, more := 0, true; more || passes < 3; passes++ {
		select {
		case <-done:
			more = false
		default:
		}
		if _, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 80, TargetBytes: 1 << 20}); err != nil {
			t.Error(err)
			break
		}
	}
	<-done
	if t.Failed() {
		return
	}
	df140Exact(t, s, vol, gens)
	if _, got, err := s.GetObject("b", "log"); err != nil || !bytes.Equal(got, log) {
		t.Fatalf("appended object: %v", err)
	}
	// An object made from a generation is appended to like any other.
	head := uint64(slices.Max(slices.Collect(maps.Keys(gens))))
	if _, err := s.VolumeExportObject(vol, head, "b", "image"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.appendObject(appendRequest{bucket: "b", key: "image", off: size, size: 4}, strings.NewReader("tail")); err != nil {
		t.Fatal(err)
	}
	if _, got, err := s.GetObject("b", "image"); err != nil || !bytes.Equal(got, append(bytes.Clone(gens[head]), "tail"...)) {
		t.Fatalf("appended export: %v", err)
	}
	if vr, err := s.Verify(true); err != nil || !vr.OK() || vr.VolumeRootCount != len(gens) {
		t.Fatalf("verify: %v %+v", err, vr)
	}
}
