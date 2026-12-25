package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func vc384Put(s *Store, k string, b []byte) (*objectEntry, error) {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
	if e != nil {
		return nil, e
	}
	return s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
}
func TestBacklogVolumeCompose384Ranges(t *testing.T) {
	cldr, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	a, b := cldr[1<<20:2<<20], elf[2<<20:3<<20]
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ae, e := vc384Put(s, "a", a)
	if e != nil {
		t.Fatal(e)
	}
	be, e := vc384Put(s, "b", b)
	if e != nil {
		t.Fatal(e)
	}
	lit := []byte("literal bytes")
	es := []VolumeComposeExtent{
		{Offset: 0, Length: int64(len(lit)), Literal: lit},
		{Offset: int64(len(lit)), Length: 512<<10 + 5, Object: &VolumeComposeObject{Bucket: "b", Key: "a", ManifestSHA256: ae.manifestSHA256, Offset: 7}},
		{Offset: int64(len(lit)) + 512<<10 + 5, Length: 3, Literal: []byte("end")},
		{Offset: 2<<20 + 111, Length: 256 << 10, Object: &VolumeComposeObject{Bucket: "b", Key: "b", ManifestSHA256: be.manifestSHA256, Offset: 117}},
	}
	want := make([]byte, 4<<20)
	copy(want, lit)
	copy(want[len(lit):], a[7:7+512<<10+5])
	copy(want[es[2].Offset:], []byte("end"))
	copy(want[es[3].Offset:], b[117:117+256<<10])
	var roots []*VolumeRoot
	for _, g := range []VolumeGeometry{{Block: 4096, Fanout: 64}, {Block: 16384, Fanout: 64}} {
		r, e := s.VolumeCompose(int64(len(want)), g, es)
		if e != nil || r.Root == nil {
			t.Fatal(e)
		}
		if r.ReferencedBytes == 0 || r.CopiedObjectBytes == 0 || r.LiteralBytes != int64(len(lit)+3) || r.ReferencedBytes+r.CopiedObjectBytes+r.LiteralBytes+r.HoleBytes != int64(len(want)) {
			t.Fatal("composition counters", r)
		}
		sum, _, e := s.VolumeDigest(r.Root.Volume, r.Root.Gen)
		if e != nil || sum != sha256.Sum256(want) {
			t.Fatal("exact composition", e)
		}
		roots = append(roots, r.Root)
	}
	// Version identity is a mandatory witness; stale and malformed requests
	// cannot publish a partially assembled volume.
	if _, e = vc384Put(s, "a", b); e != nil {
		t.Fatal(e)
	}
	if r, e := s.VolumeCompose(int64(len(want)), VolumeGeometry{Block: 4096, Fanout: 64}, es); r.Root != nil || !errors.Is(e, errVolumeConflict) {
		t.Fatal("stale composition", e)
	}
	bad := []VolumeComposeExtent{{Offset: 0, Length: 8, Literal: make([]byte, 8)}, {Offset: 7, Length: 1, Literal: []byte{1}}}
	if r, e := s.VolumeCompose(4096, VolumeGeometry{Block: 4096, Fanout: 64}, bad); r.Root != nil || !errors.Is(e, errVolumeRange) {
		t.Fatal("overlap", e)
	}
	if r, e := s.VolumeCompose(4096, VolumeGeometry{Block: 4096, Fanout: 64}, []VolumeComposeExtent{{Offset: 0, Length: 4096, Object: &VolumeComposeObject{Bucket: "b", Key: "b", ManifestSHA256: be.manifestSHA256, Offset: int64(len(b)) - 1}}}); r.Root != nil || !errors.Is(e, errVolumeRange) {
		t.Fatal("source range", e)
	}
	vols, e := s.Volumes()
	if e != nil || len(vols) != 2 {
		t.Fatal("failed partially published root", vols, e)
	}
	// Remove all source namespace and historical roots; ordinary volume root
	// reachability alone must preserve the exact composed content.
	for _, k := range []string{"a", "b"} {
		if e = s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	zero := 0
	pr, e := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
	if e != nil || pr.VersionsPruned < 3 {
		t.Fatal("source history pruning", e, pr)
	}
	if _, e = gcCollect(dir, true); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, r := range roots {
		sum, _, e := s.VolumeDigest(r.Volume, r.Gen)
		if e != nil || sum != sha256.Sum256(want) {
			t.Fatal("volume root lost after source GC", e)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
func TestBacklogVolumeCompose384Authoritative(t *testing.T) {
	l := authHistoryLab(t, 384, 4, 700000)
	l.migrate(AuthPolicy{MinSaving: 0.05})
	l.reclaim()
	retired, _ := g1Retired(t, l)
	if len(retired) == 0 {
		t.Fatal("fixture did not retire source chunks")
	}
	var fallback int64
	for key, want := range l.want {
		ent, e := l.s.lookupObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		res, e := l.s.VolumeCompose(int64(len(want)), VolumeGeometry{Block: 4096, Fanout: 64}, []VolumeComposeExtent{{Offset: 0, Length: int64(len(want)), Object: &VolumeComposeObject{Bucket: "b", Key: key, ManifestSHA256: ent.manifestSHA256}}})
		if e != nil || res.Root == nil {
			t.Fatal(e)
		}
		fallback += res.CopiedObjectBytes
		sum, _, e := l.s.VolumeDigest(res.Root.Volume, res.Root.Gen)
		if e != nil || sum != sha256.Sum256(want) {
			t.Fatal("exact virtual source", key, e)
		}
	}
	if fallback == 0 {
		t.Fatal("no authoritative fallback")
	}
	l.exact("composed")
	l.verifyOK("composed")
}
