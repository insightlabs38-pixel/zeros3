package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBacklogProtectedTierInventory2822(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("ordinary"))
	must(s.KeepVersions("ordinary"))
	_, e = s.PutObject("ordinary", "kept", raw[:65536], "application/octet-stream", nil)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTree := func(old *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile("/source", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree body")
		}
		must(f.Close())
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	writeVol := func(old *VolumeRoot, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(old.Volume, old.Gen)
		must(e)
		n, e := w.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume body")
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	_, e = s.PutObject("ordinary", "old", raw[:2<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.PutObject("ordinary", "old", raw[2<<20:4<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.PutObject("ordinary", "large", raw[4<<20:8<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "ordinary"}, s.publishSnapshotData)
	must(e)
	tr = writeTree(tr, raw[1<<20:(1<<20)+65536])
	vr = writeVol(vr, raw[2<<20:(2<<20)+65536])
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "protected-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:ordinary"}})
	must(e)
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprint("domain", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("native closure incomplete")
		}
		return r.liveSet(), nil
	}
	sync := func() {
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
	}
	sync()
	before, e := s.recoveryState()
	must(e)
	if len(before.Settings.Owners) != 1 {
		t.Fatal("actual owner missing from source")
	}
	// Later live edits differ from the exact protected generation.
	_, e = s.PutObject("ordinary", "later", raw[:8192], "", nil)
	must(e)
	_ = writeTree(tr, raw[3<<20:(3<<20)+65536])
	_ = writeVol(vr, raw[4<<20:(4<<20)+65536])
	live, e := s.recoveryState()
	must(e)
	if reflect.DeepEqual(before.Roots, live.Roots) {
		t.Fatal("live state did not change")
	}
	for _, ds := range [][]string{domains, domains[:2]} {
		target := filepath.Join(dir, fmt.Sprintf("restore-%d", len(ds)))
		rr, v, e := protectRestore(t.Context(), ds, "", target)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		full, e := OpenStoreShared(target)
		must(e)
		oracle, e := full.recoveryState()
		must(e)
		must(full.Close())
		if !reflect.DeepEqual(before.Roots, oracle.Roots) || !reflect.DeepEqual(before.Settings, oracle.Settings) {
			t.Fatalf("before and protected restore differ: prior=%+v restored=%+v", before.Roots, oracle.Roots)
		}
		places, _, e := protRestorePlaces(ds, "")
		must(e)
		src, e := openMendSource(places)
		must(e)
		if src.g.JournalSeq != oracle.JournalSeq {
			t.Fatal("exact protected generation seq")
		}
		for _, mode := range []string{"metadata-tier", "metadata-tier-segments", "all-nonpack"} {
			stage := t.TempDir()
			var files, skipped int
			var logical, excluded int64
			at := time.Now()
			for _, ent := range src.ents {
				top, _, _ := strings.Cut(ent.path, "/")
				p := filepath.Join(stage, ent.path)
				if ent.kind == protEntDir {
					must(os.MkdirAll(p, 0700))
					continue
				}
				skip := ent.kind == protEntPack
				if mode != "all-nonpack" {
					switch top {
					case "chunks", "packs", "bodies", "representations":
						skip = true
					case "tiers":
						skip = filepath.Base(ent.path) != "TIER.json"
					}
					if mode == "metadata-tier" && top == segDirName {
						skip = true
					}
				}
				if skip {
					skipped++
					excluded += ent.size
					continue
				}
				must(os.MkdirAll(filepath.Dir(p), 0700))
				f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				must(e)
				var off int64
				for _, row := range ent.rows {
					if row.pack != 0 {
						b, e := src.r.piece(row.pack, row.sum)
						must(e)
						if int64(len(b)) != row.n {
							t.Fatal("digest-proven row length")
						}
						n, e := f.WriteAt(b, off)
						must(e)
						if n != len(b) {
							t.Fatal(io.ErrShortWrite)
						}
					}
					off += row.n
				}
				if off != ent.size {
					t.Fatal("metadata extent")
				}
				must(f.Truncate(ent.size))
				must(f.Close())
				files++
				logical += ent.size
			}
			project, e := OpenStoreShared(stage)
			if e != nil {
				t.Logf("domains=%d mode=%s files=%d omitted=%d bytes=%d excluded=%d full-restored=%d open refusal=%v", len(ds), mode, files, skipped, logical, excluded, rr.Bytes, e)
				continue
			}
			owners, e := project.Owners(false)
			if e != nil || len(owners.Damaged) > 0 {
				t.Logf("domains=%d mode=%s owner metadata refusal=%v damaged=%v", len(ds), mode, e, func() any {
					if owners == nil {
						return nil
					}
					return owners.Damaged
				}())
				must(project.Close())
				continue
			}
			got, e := project.recoveryState()
			if e != nil {
				t.Logf("domains=%d mode=%s files=%d omitted=%d bytes=%d excluded=%d full-restored=%d state refusal=%v", len(ds), mode, files, skipped, logical, excluded, rr.Bytes, e)
				must(project.Close())
				continue
			}
			equal := got.Store == oracle.Store && got.JournalSeq == oracle.JournalSeq && reflect.DeepEqual(got.Roots, oracle.Roots) && reflect.DeepEqual(got.Settings, oracle.Settings)
			t.Logf("domains=%d mode=%s files=%d omitted=%d bytes=%d excluded=%d full-restored=%d exact-inventory=%t roots=%d wall=%s", len(ds), mode, files, skipped, logical, excluded, rr.Bytes, equal, len(got.Roots), time.Since(at))
			if !equal {
				t.Errorf("projection differed mode=%s got=%+v oracle=%+v", mode, got.Roots, oracle.Roots)
			}
			must(project.Close())
		}
		src.r.close()
		places.close()
	}
}
