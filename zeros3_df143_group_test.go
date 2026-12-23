package main

// Cross-scope cases of the DF140 to DF143 group: what one contribution's state or writer means to another.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
