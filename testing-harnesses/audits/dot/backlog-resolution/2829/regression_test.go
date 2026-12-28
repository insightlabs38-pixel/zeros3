package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogCaptureDatasetView2829(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("exact source catalog")
	}
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source pin")
		}
		data[label] = b
	}
	home := t.TempDir()
	s, e := openStoreWith(home, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	_, e = s.PutObject("fixture", "aligned-0.h5", data["aligned-0.h5"], "", nil)
	must(e)
	tid := newUUIDv7()
	tree, e := s.FileTreeApply(tid, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "put", Path: "/aligned-1.h5", Data: data["aligned-1.h5"]}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: "/aligned-3.h5", Data: data["aligned-3.h5"]})
	})
	must(e)
	source := data["aligned-2.h5"]
	size := int64((len(source) + 4095) &^ 4095)
	vol, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	vw, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	n, e := vw.WriteAt(source, 0)
	must(e)
	if n != len(source) {
		t.Fatal("source volume")
	}
	vol, e = vw.Commit()
	must(e)
	must(vw.Close())
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "scientific-source-cut", Members: []CaptureMember{{Name: "object", Kind: "snapshot", Bucket: "fixture"}, {Name: "files", Kind: "tree", ID: tid}, {Name: "volume", Kind: "volume", ID: vol.Volume}}}
	cap, e := s.CaptureTake(req, nil)
	must(e)
	record, e := s.FileTreeOpenReader(cap.Series, cap.Generation)
	must(e)
	cr, e := captureRecordOf(record)
	must(e)
	if fmt.Sprintf("%x", record.Root().Commitment()) != cap.Commitment {
		t.Fatal("capture root commitment")
	}
	side, e := s.captureSideOf(fmt.Sprintf("%s@%d", cap.Series, cap.Generation), cr.Members)
	must(e)
	members := map[string]CaptureMember{}
	for i := range cr.Members {
		m := &cr.Members[i]
		must(s.captureHas(m))
		members[m.Name] = *m
	}
	// Changes to all live source abstractions after capture must not leak.
	_, e = s.PutObject("fixture", "aligned-0.h5", []byte("later object"), "", nil)
	must(e)
	_, e = s.FileTreeApply(tid, FileTreeApplyOptions{Expect: tree.Root.Gen}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "put", Path: "/aligned-1.h5", Data: []byte("later tree A")}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: "/aligned-3.h5", Data: []byte("later tree B")})
	})
	must(e)
	vw, e = s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	_, e = vw.WriteAt(bytes.Repeat([]byte{99}, 4096), 0)
	must(e)
	_, e = vw.Commit()
	must(e)
	must(vw.Close())
	bindings := map[string]ComposeSource{}
	for _, label := range []string{"aligned-1.h5", "aligned-3.h5"} {
		m := members["files"]
		bindings[label] = ComposeSource{Tree: m.ID, Generation: m.Generation, Commitment: m.Commitment, Path: "/" + label}
	}
	m := members["object"]
	bindings["aligned-0.h5"] = ComposeSource{Snapshot: m.ID, Key: "aligned-0.h5"}
	m = members["volume"]
	bindings["aligned-2.h5"] = ComposeSource{Volume: m.ID, Generation: m.Generation, Commitment: m.Commitment}
	start := time.Now()
	viewRoot, e := s.DatasetViewCreateProjected(t.Context(), newUUIDv7(), catalog, bindings)
	must(e)
	build := time.Since(start)
	side.hold.close()
	must(record.Close())
	// Drop only our original private capture and old source generations.
	_, e = s.CaptureDelete(cap.Series)
	must(e)
	if _, e = s.CaptureAt(cap.Series, cap.Generation, true); e == nil {
		t.Fatal("capture still retained")
	}
	if _, e = s.FileTreeRetain(tid, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.VolumeRetain(vol.Volume, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.FileTreeRootAt(tid, members["files"].Generation); e == nil {
		t.Fatal("old tree still retained")
	}
	if _, e = s.VolumeRootAt(vol.Volume, members["volume"].Generation); e == nil {
		t.Fatal("old volume still retained")
	}
	if _, e = s.readSnapshot(members["object"].ID); e == nil {
		must(s.dropSnapshot(members["object"].ID))
	}
	must(s.DeleteObject("fixture", "aligned-0.h5"))
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	gc, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
	must(e)
	if !gc.LiveSetOK {
		t.Fatal("actual GC")
	}
	must(s.Close())
	s, e = OpenStore(home)
	must(e)
	defer s.Close()
	v, e := s.DatasetViewOpen(viewRoot.Tree, viewRoot.Gen, viewRoot.Commitment())
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	refs, e := datasetCatalog(catalog)
	must(e)
	want := map[string][]byte{}
	for _, r := range refs {
		if r.url == "" {
			want[r.key] = r.data
		} else {
			want[r.key] = data[r.url][r.off : r.off+r.n]
		}
	}
	keys := v.Keys()
	nkeys := 0
	var nbytes int64
	start = time.Now()
	must(v.ReadMany(t.Context(), keys, func(k string, r io.Reader, n int64) error {
		b, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		if !bytes.Equal(b, want[k]) || n != int64(len(want[k])) {
			t.Fatal("exact original source cut", k)
		}
		nkeys++
		nbytes += n
		return nil
	}))
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("native actual cross-root capture=%s@%d %s, old tree/volume generations and snapshot retired; exact projected virtual dataset %d keys/%d bytes after GC/reopen, create=%s read=%s", cap.Series, cap.Generation, cap.Commitment, nkeys, nbytes, build, time.Since(start))
}
