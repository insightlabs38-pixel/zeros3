package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBacklogProtectedPackedOwner2826(t *testing.T) {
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
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "protected-owner", Note: strings.Repeat("owner-note", 400)})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:ordinary"}})
	must(e)
	s.sealSegments()
	closure, e := s.reachabilityScan(false, nil)
	must(e)
	if !closure.OK() {
		t.Fatal("native precompact closure")
	}
	_, e = s.compactLive(closure.liveSet(), compactOptions{Tier: tierHot, TargetBytes: 1 << 20, MinBytes: 1, PackSmall: true, Compress: true})
	must(e)
	head, e := s.FileTreeRootAt(owner.ID, 0)
	must(e)
	packed := 0
	for _, r := range head.refs() {
		if _, ok := s.packLookup(r.sum); ok {
			packed++
		}
	}
	if packed == 0 {
		t.Fatal("actual owner root nodes were not packed")
	}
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
		t.Fatal("actual owner")
	}
	base, _, e := makeProtectedRecoveryPlan(t.Context(), domains, "", dir, false)
	if e == nil {
		t.Fatalf("expected packed owner metadata projection refusal, got %+v", base.ProtectedCut)
	}
	t.Logf("existing metadata-only plan exact refusal with packed owner: %v", e)
	full, fullrep, e := makeProtectedRecoveryPlan(t.Context(), domains[:2], "", dir, true)
	must(e)
	if !full.ProtectedCut.DataVerified || len(full.Settings.Owners) != 1 {
		t.Fatal("full oracle")
	}
	for _, ds := range [][]string{domains, domains[:2]} {
		places, _, e := protRestorePlaces(ds, full.ProtectedCut.Set)
		must(e)
		source, e := openMendSource(places)
		must(e)
		stage := t.TempDir()
		rep, e := recoverInventoryFiles(t.Context(), source, stage, false)
		must(e)
		projected, e := OpenStoreShared(stage)
		must(e)
		ids, e := projected.rootIDs(fileTreeKind)
		must(e)
		var wanted []volRef
		for _, id := range ids {
			if !isOwnerID(id) {
				continue
			}
			r, e := projected.FileTreeRootAt(id, 0)
			must(e)
			wanted = append(wanted, r.refs()...)
		}
		must(projected.Close())
		if len(wanted) == 0 {
			t.Fatal("no actual owner references")
		}
		packs, e := scanProtSets(places)
		must(e)
		var idsToRead []string
		for _, en := range source.ents {
			if en.kind == protEntPack {
				idsToRead = append(idsToRead, handoffPackID(en.path))
			}
		}
		type currentPack struct {
			id      string
			r       *protReader
			entries []packEntry
		}
		var cur currentPack
		var helperBytes, logical, packBytes int64
		var indexes, nodes, bodyCount int
		closePack := func() {
			if cur.r != nil {
				helperBytes += cur.r.read
				cur.r.close()
				cur = currentPack{}
			}
		}
		loadPack := func(id string) error {
			closePack()
			r, _, entries, e := protSetReadAny(id, packs, places)
			if e != nil {
				return e
			}
			cur = currentPack{id, r, entries}
			indexes++
			return nil
		}
		seen := map[[32]byte]int64{}
		fetch := func(sum [32]byte, n int64) ([]byte, error) {
			path := filepath.Join(stage, protChunkRel(sum))
			check := func(b []byte) ([]byte, error) {
				if int64(len(b)) != n || sha256.Sum256(b) != sum {
					return nil, fmt.Errorf("owner chunk exact digest/length")
				}
				return b, nil
			}
			if b, e := os.ReadFile(path); e == nil {
				return check(b)
			}
			var b []byte
			var e error
			if ent := source.at(protChunkRel(sum)); ent != nil {
				b, e = source.bytes(ent)
				if e != nil {
					return nil, e
				}
			} else {
				find := func() (*packEntry, bool) {
					for i := range cur.entries {
						if cur.entries[i].sha == sum {
							return &cur.entries[i], true
						}
					}
					return nil, false
				}
				entry, ok := find()
				if !ok {
					previous := cur.id
					for _, id := range idsToRead {
						if id == previous {
							continue
						}
						if e = loadPack(id); e != nil {
							continue
						}
						if entry, ok = find(); ok {
							break
						}
					}
				}
				if !ok {
					return nil, fmt.Errorf("owner chunk absent from protected pack layouts: %x", sum)
				}
				wire := make([]byte, entry.stored)
				if _, e = cur.r.ReadAt(wire, int64(entry.off)); e != nil {
					return nil, e
				}
				b, e = decodePackPayloadD(entry.codec, wire, entry.logical, entry.sha, nil, fileDictFunc(cur.r, cur.entries), true)
				if e != nil {
					return nil, e
				}
				packBytes += int64(len(wire))
			}
			b, e = check(b)
			if e != nil {
				return nil, e
			}
			if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
				return nil, e
			}
			if e = os.WriteFile(path, b, 0600); e != nil {
				return nil, e
			}
			logical += int64(len(b))
			return b, nil
		}
		var walk func(volRef) error
		walk = func(r volRef) error {
			if n, ok := seen[r.sum]; ok {
				if n != int64(r.n) {
					return fmt.Errorf("conflicting owner node length")
				}
				return nil
			}
			bytes, e := fetch(r.sum, int64(r.n))
			if e != nil {
				return e
			}
			seen[r.sum] = int64(r.n)
			nodes++
			n, e := parseFTNode(bytes, r.level)
			if e != nil {
				return e
			}
			for _, child := range n.kids {
				if e = walk(child); e != nil {
					return e
				}
			}
			for i, k := range n.keys {
				if len(k) < 9 || k[8] != ftKindExtent || i >= len(n.vals) || len(n.vals[i]) == 0 {
					continue
				}
				ext, e := ftDecodeExtent(k, n.vals[i])
				if e != nil {
					return e
				}
				ext.chunks(func(sum [32]byte, n int64) {
					if e != nil {
						return
					}
					if old, ok := seen[sum]; ok {
						if old != n {
							e = fmt.Errorf("conflicting owner chunk length")
						}
						return
					}
					_, e = fetch(sum, n)
					if e == nil {
						seen[sum] = n
						bodyCount++
					}
				})
				if e != nil {
					return e
				}
			}
			return nil
		}
		at := time.Now()
		for _, r := range wanted {
			must(walk(r))
		}
		closePack()
		got, e := readProtectedInventory(stage, source.g)
		must(e)
		roots := append([]RecoveryRoot(nil), full.Roots...)
		for i := range roots {
			roots[i].Covered = nil
		}
		if !reflect.DeepEqual(got.Roots, roots) || !reflect.DeepEqual(got.Settings, full.Settings) || !reflect.DeepEqual(got.Roots, before.Roots) {
			t.Fatal("exact recovered owner inventory")
		}
		t.Logf("actual sealed packed owner domains=%d root refs=%d map nodes=%d body chunks=%d fetched logical=%d stored=%d actual pack helper=%d index opens=%d original metadata=%d full restore=%d wall=%s", len(ds), len(wanted), nodes, bodyCount, logical, packBytes, helperBytes, indexes, rep.Bytes, fullrep.Bytes, time.Since(at))
		source.r.close()
		places.close()
	}
}
