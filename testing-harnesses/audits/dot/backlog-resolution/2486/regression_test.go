package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogProtectedOwnerReplica2486(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	home := t.TempDir()
	root := filepath.Join(home, "source")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 3; i++ {
		dir := filepath.Join(home, fmt.Sprintf("source%d", i))
		must(os.Mkdir(dir, 0700))
		ds = append(ds, dir)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: ds, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	cfg, e := readProtectConfig(root)
	must(e)
	aux := &protPlaces{all: []protPlace{{dir: filepath.Join(home, "unused"), local: true}}}
	for i := 0; i < 3; i++ {
		p := filepath.Join(home, fmt.Sprintf("aux%d", i))
		must(os.MkdirAll(filepath.Join(p, "tmp"), 0700))
		aux.all = append(aux.all, protPlace{dir: p, group: fmt.Sprint(i)})
	}
	writer := &protPieces{s: s, mp: aux, cfg: cfg, rep: &protMetaReport{}, comp: protMetaCompressor(), have: map[[32]byte]uint64{}, next: 1, buf: make([]byte, protMetaPiece), dirty: map[int]bool{}}
	defer func() {
		if writer.b != nil {
			writer.b.Abort()
		}
	}()
	var owners []string
	add := func(n int) {
		for i := len(owners); i < n; i++ {
			b := fmt.Sprintf("data-%03d", i)
			must(s.CreateBucket(b))
			at := i * 32768
			_, e := s.PutObject(b, "actual-source", raw[at:at+32768], "application/octet-stream", nil)
			must(e)
			o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%03d", i)})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:" + b}})
			must(e)
			owners = append(owners, o.ID)
		}
	}
	stage := func(label string, expectedOwners int) {
		before, e := s.recoveryState()
		must(e)
		if len(before.Settings.Owners) != expectedOwners {
			t.Fatal("actual owner count", len(before.Settings.Owners))
		}
		start := time.Now()
		rep, e := s.protectSync(context.Background(), 0, func() (*liveSet, error) {
			r, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !r.OK() {
				return nil, fmt.Errorf("native closure")
			}
			return r.liveSet(), nil
		}, nil)
		must(e)
		captureWall := time.Since(start)
		if rep.Meta == nil || !rep.Meta.Published {
			t.Fatal("actual native source generation", rep.Meta)
		}
		restoredPath := filepath.Join(home, "restored-"+label)
		full, vr, e := protectRestore(context.Background(), ds, "", restoredPath)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		x, e := OpenStoreShared(restoredPath)
		must(e)
		plan, e := x.recoveryState()
		must(e)
		plan.Taken = before.Taken
		expected, e := plan.seal()
		must(e)
		orig, e := before.seal()
		must(e)
		if !bytes.Equal(orig, expected) {
			t.Fatal("independent complete captured plan")
		}
		actual := map[[32]byte][]byte{}
		ids, e := x.rootIDs(fileTreeKind)
		must(e)
		for _, id := range ids {
			if !isOwnerID(id) {
				continue
			}
			r, e := x.FileTreeRootAt(id, 0)
			must(e)
			needs, e := x.ftNeeds(r, nil)
			must(e)
			for _, n := range needs {
				if b, ok := actual[n.sha]; ok {
					if len(b) != int(n.length) {
						t.Fatal("owner length differs")
					}
					continue
				}
				b, e := x.casRead(n.sha)
				must(e)
				if len(b) != int(n.length) || sha256.Sum256(b) != n.sha {
					t.Fatal("native owner closure proof")
				}
				actual[n.sha] = b
			}
		}
		must(x.Close())
		writer.rep = &protMetaReport{}
		writer.dirty = map[int]bool{}
		var ents []protMetaEnt
		var payload int64
		begin := time.Now()
		var order [][32]byte
		for sum := range actual {
			order = append(order, sum)
		}
		slices.SortFunc(order, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
		for _, sum := range order {
			b := actual[sum]
			ent := protMetaEnt{kind: protEntFile, path: protChunkRel(sum), mode: 0600, size: int64(len(b))}
			payload += int64(len(b))
			for off := 0; off < len(b); off += protMetaPiece {
				row, e := writer.put(b[off:min(len(b), off+protMetaPiece)])
				must(e)
				ent.rows = append(ent.rows, row)
			}
			ents = append(ents, ent)
		}
		slices.SortFunc(ents, func(a, b protMetaEnt) int { return strings.Compare(a.path, b.path) })
		newPayload := writer.rep.NewBytes
		var table []protGenPiece
		var tableBytes int64
		must(encodeProtTable(ents, func(b []byte) error {
			tableBytes += int64(len(b))
			r, e := writer.put(b)
			table = append(table, protGenPiece{hex.EncodeToString(r.sum[:]), r.n, r.pack})
			return e
		}))
		must(writer.finish())
		copyWall := time.Since(begin)
		synthetic := &protGeneration{Packs: slices.Clone(writer.packs), Table: table, NextPack: writer.next}
		sets, e := scanProtSets(aux)
		must(e)
		pr := newProtPieceReader(synthetic, sets, aux)
		defer pr.close()
		decoded, e := pr.table()
		must(e)
		if !slices.EqualFunc(ents, decoded, func(a, b protMetaEnt) bool { return a.same(&b) }) {
			t.Fatal("replica table exact roundtrip")
		}
		selectDs := ds
		if label == "one" || label == "churn" {
			selectDs = ds[:2]
		}
		pl, _, e := protRestorePlaces(selectDs, "")
		must(e)
		defer pl.close()
		m, e := openMendSource(pl)
		must(e)
		defer m.r.close()
		if m.g.Seq != full.Seq || m.g.JournalSeq != plan.JournalSeq || m.g.StoreID != plan.Store {
			t.Fatal("captured generation binding")
		}
		scratch := filepath.Join(home, "scratch-"+label)
		must(os.Mkdir(scratch, 0700))
		for _, ent := range m.ents {
			p := filepath.Join(scratch, ent.path)
			if ent.kind == protEntDir {
				must(os.MkdirAll(p, 0700))
				continue
			}
			if ent.kind != protEntFile {
				continue
			}
			top, _, _ := strings.Cut(ent.path, "/")
			switch top {
			case "FORMAT.json", tierPolicyFileName, protConfigName, "manifests", "snapshots", snapshotPagesDir, "journal", volumesDir, fileTreesDir:
			case "tiers":
				if filepath.Base(ent.path) != tierMarkerName {
					continue
				}
			default:
				continue
			}
			b, e := m.bytes(&ent)
			must(e)
			if int64(len(b)) != ent.size {
				t.Fatal("metadata length")
			}
			must(os.MkdirAll(filepath.Dir(p), 0700))
			must(os.WriteFile(p, b, 0600))
		}
		must(os.WriteFile(filepath.Join(scratch, "LOCK"), nil, 0600))
		for _, ent := range decoded {
			p := filepath.Join(scratch, ent.path)
			must(os.MkdirAll(filepath.Dir(p), 0700))
			var out []byte
			for _, r := range ent.rows {
				b, e := pr.piece(r.pack, r.sum)
				must(e)
				if int64(len(b)) != r.n {
					t.Fatal("auxiliary piece length")
				}
				out = append(out, b...)
			}
			h := sha256.Sum256(out)
			if int64(len(out)) != ent.size || ent.path != protChunkRel(h) || !bytes.Equal(out, actual[h]) {
				t.Fatal("auxiliary full digest/bytes")
			}
			must(os.WriteFile(p, out, 0600))
		}
		y, e := OpenStoreShared(scratch)
		must(e)
		got, e := y.recoveryState()
		must(e)
		must(y.Close())
		got.Taken = plan.Taken
		wire, e := got.seal()
		must(e)
		if !bytes.Equal(wire, expected) {
			t.Fatal("complete independent owner plan via protected closure copy", plan.compare(got))
		}
		var helper, metaHelper, allocated int64
		for _, r := range pr.open {
			helper += r.read
		}
		for _, r := range m.r.open {
			metaHelper += r.read
		}
		for _, p := range aux.all[1:] {
			es, e := os.ReadDir(p.dir)
			must(e)
			for _, ent := range es {
				if !ent.IsDir() {
					allocated += allocatedBytes(filepath.Join(p.dir, ent.Name()))
				}
			}
		}
		t.Logf("stage=%s owners=%d sourceGeneration=%d sourceGenSHA=%s sourceDomains=%d ownerChunks=%d payload=%d newPayload=%d nativeTable=%d newPayloadAndTable=%d incrementalProtectedWritten=%d totalAuxAllocated=%d copyWall=%s captureWall=%s nativeMetadataHelper=%d auxHelper=%d fullRestoreHelper=%d", label, expectedOwners, m.g.Seq, m.g.Sum, len(selectDs), len(actual), payload, newPayload, tableBytes, writer.rep.NewBytes, writer.rep.Encoded.Written, allocated, copyWall, captureWall, metaHelper, helper, full.HelperBytes)
		must(os.RemoveAll(scratch))
		must(os.RemoveAll(restoredPath))
	}
	add(1)
	stage("one", 1)
	add(32)
	stage("32", 32)
	add(128)
	stage("128", 128)
	for i := 0; i < 16; i++ {
		_, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: owners[i], Name: fmt.Sprintf("renamed-%03d", i)})
		must(e)
	}
	stage("churn", 128)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
