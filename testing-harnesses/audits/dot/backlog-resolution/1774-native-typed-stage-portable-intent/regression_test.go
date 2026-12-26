package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type portableObject1736 struct {
	SHA, ETag, Type string
	Size            int64
	Metadata        []metadataKV
}
type portableChange1736 struct {
	Name, Action  string
	Before, After *portableObject1736
}

// Normalize the visible metadata representation the same way the portable
// contract specifies: nil and empty metadata both mean no user metadata.
func oracleMetadata1736(in []metadataKV) []metadataKV {
	if len(in) == 0 {
		return nil
	}
	out := slices.Clone(in)
	slices.SortFunc(out, func(a, b metadataKV) int {
		if k := strings.Compare(a.Key, b.Key); k != 0 {
			return k
		}
		return strings.Compare(a.Value, b.Value)
	})
	return out
}
func intent1736(s *Store, id string) (string, error) {
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	if e != nil {
		return "", e
	}
	base := map[string]*portableObject1736{}
	for _, sc := range r.Scopes {
		v, e := s.SnapshotOpenView(sc.Base)
		if e != nil {
			return "", e
		}
		bucket, prefix := sc.split()
		for _, x := range v.d.Entries {
			if !strings.HasPrefix(x.Key, prefix) {
				continue
			}
			f, e := v.open(&x)
			if e != nil {
				v.Close()
				return "", e
			}
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(f, 0, f.Size))
			if e != nil {
				v.Close()
				return "", e
			}
			if hex.EncodeToString(h.Sum(nil)) != f.sm.man.ObjectSHA256 {
				v.Close()
				return "", fmt.Errorf("base object digest")
			}
			base[bucket+"/"+x.Key] = &portableObject1736{f.sm.man.ObjectSHA256, f.sm.man.ETag, f.sm.man.ContentType, f.Size, oracleMetadata1736(f.sm.man.Metadata)}
		}
		v.Close()
	}
	changes := map[string]portableChange1736{}
	var rows []StageRow
	if e = s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }); e != nil {
		return "", e
	}
	for _, x := range rows {
		if x.Deleted {
			changes[x.Name] = portableChange1736{x.Name, "delete", base[x.Name], nil}
		}
	}
	for _, x := range rows {
		if x.Deleted {
			continue
		}
		_, m, e := s.HeadObject(stagePrefix+id, x.Name)
		if e != nil {
			return "", e
		}
		_, b, e := s.GetObject(stagePrefix+id, x.Name)
		if e != nil {
			return "", e
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != m.ObjectSHA256 {
			return "", fmt.Errorf("staged object digest")
		}
		changes[x.Name] = portableChange1736{x.Name, "write", base[x.Name], &portableObject1736{m.ObjectSHA256, m.ETag, m.ContentType, m.TotalLength, oracleMetadata1736(m.Metadata)}}
	}
	for _, sc := range r.Scopes {
		if !sc.Whole {
			continue
		}
		bucket, prefix := sc.split()
		for name, b := range base {
			k := bucket + "/" + prefix
			if !strings.HasPrefix(name, k) {
				continue
			}
			if _, ok := changes[name]; !ok {
				changes[name] = portableChange1736{name, "keep", b, b}
			}
		}
	}
	var out []portableChange1736
	for _, k := range slices.Sorted(maps.Keys(changes)) {
		out = append(out, changes[k])
	}
	type scope struct {
		Path  string
		Whole bool
	}
	var scopes []scope
	for _, sc := range r.Scopes {
		scopes = append(scopes, scope{sc.Scope, sc.Whole})
	}
	slices.SortFunc(scopes, func(a, b scope) int { return strings.Compare(a.Path, b.Path) })
	encoded, e := json.Marshal(struct {
		Scope []scope
		Rows  []portableChange1736
	}{scopes, out})
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte("zeros3/portable-stage-intent/v1\x00"), encoded...))), nil
}
func TestBacklogNativeReplicatedStageIntent1736(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, whole := range []bool{false, true} {
		var stores []*Store
		var prepared, intents []string
		id := newStageID()
		for j := range 2 {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			stores = append(stores, s)
			ok(s.CreateBucket("fixture"))
			for _, k := range []string{"replace", "delete", "unchanged"} {
				_, e = s.PutObject("fixture", k, []byte("base-"+k), "application/octet-stream", nil)
				ok(e)
			}
			st, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
			ok(e)
			edit := StageRequest{Version: stageVersion, Op: "edit", Stage: id, Delete: []string{"s3://fixture/delete"}}
			if whole {
				edit.Whole = "s3://fixture/"
			}
			_, e = s.StageDo(t.Context(), edit)
			ok(e)
			_, e = s.PutObject(st.Bucket, "fixture/replace", []byte("new replacement"), "text/plain", nil)
			ok(e)
			_, e = s.PutObject(st.Bucket, "fixture/new", []byte("new file"), "application/octet-stream", nil)
			ok(e)
			checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			if !checked.Ready {
				t.Fatal(checked.Refused)
			}
			portable, e := intent1736(s, id)
			ok(e)
			receipt, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			if receipt.Portable != portable || receipt.LocalPrepared != checked.Prepared || receipt.Changes != 3 {
				t.Fatal("native portable receipt", receipt, portable, checked.Prepared)
			}
			prepared = append(prepared, checked.Prepared)
			intents = append(intents, portable)
			t.Logf("stage1736 whole=%t store=%d native=%s portable=%s", whole, j, checked.Prepared, portable)
		}
		if prepared[0] == prepared[1] || intents[0] != intents[1] {
			t.Fatal("unexpected native/portable identity")
		}
		b := stores[1]
		_, e := b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "text/plain", nil)
		ok(e)
		changed, e := intent1736(b, id)
		ok(e)
		changedNative, e := b.PortableStageIntent(t.Context(), id)
		ok(e)
		if changedNative.Portable != changed {
			t.Fatal("metadata receipt", changedNative)
		}
		if changed == intents[0] {
			t.Fatal("metadata difference ignored")
		}
		_, e = b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "application/octet-stream", nil)
		ok(e)
		restored, e := intent1736(b, id)
		ok(e)
		restoredNative, e := b.PortableStageIntent(t.Context(), id)
		ok(e)
		if restoredNative.Portable != restored {
			t.Fatal("restored receipt")
		}
		if restored != intents[0] {
			t.Fatal("restored portable identity")
		}
		for _, s := range stores {
			checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
			ok(e)
			for k, want := range map[string]string{"replace": "new replacement", "new": "new file", "unchanged": "base-unchanged"} {
				_, b, e := s.GetObject("fixture", k)
				ok(e)
				if string(b) != want {
					t.Fatal("actual commit bytes", k)
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		}
	}

	t.Run("concurrent", func(t *testing.T) {
		ok := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		s, e := OpenStore(t.TempDir())
		ok(e)
		defer s.Close()
		ok(s.CreateBucket("fixture"))
		_, e = s.PutObject("fixture", "value", []byte("base"), "", nil)
		ok(e)
		id := newStageID()
		cr, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
		ok(e)
		_, e = s.PutObject(cr.Bucket, "fixture/value", []byte("initial"), "", nil)
		ok(e)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e = s.PortableStageIntent(ctx, id); !errors.Is(e, context.Canceled) {
			t.Fatal("cancel")
		}
		var wg sync.WaitGroup
		errs := make(chan error, 1)
		wg.Go(func() {
			for i := range 96 {
				if _, err := s.PutObject(cr.Bucket, "fixture/value", []byte(fmt.Sprintf("change-%d", i)), "", nil); err != nil {
					errs <- err
					return
				}
			}
			errs <- nil
		})
		for range 96 {
			p, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			if p.Changes != 1 || len(p.Portable) != 64 || len(p.LocalPrepared) != 64 {
				t.Fatal("captured cut")
			}
		}
		wg.Wait()
		ok(<-errs)
		receipt, e := s.PortableStageIntent(t.Context(), id)
		ok(e)
		checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if !checked.Ready || checked.Prepared != receipt.LocalPrepared {
			t.Fatal("final local cut")
		}
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
		ok(e)
		_, b, e := s.GetObject("fixture", "value")
		ok(e)
		if string(b) != "change-95" {
			t.Fatal("acknowledged write lost")
		}
		if _, e = s.PortableStageIntent(t.Context(), id); e == nil {
			t.Fatal("committed receipt")
		}
		h, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		typed := newStageID()
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: typed})
		ok(e)
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "root", Stage: typed, Root: &StageRoot{Kind: "volume", Target: h.Volume}})
		ok(e)
		typedReceipt, e := s.PortableStageIntent(t.Context(), typed)
		ok(e)
		if len(typedReceipt.Typed) != 1 || typedReceipt.Typed[0].Kind != "volume" || typedReceipt.Typed[0].Before.Data == "" || typedReceipt.Typed[0].After.Data == "" {
			t.Fatal("typed root omitted", typedReceipt)
		}
		typedCheck, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: typed})
		ok(e)
		if !typedCheck.Ready || typedCheck.Prepared != typedReceipt.LocalPrepared {
			t.Fatal("typed local prepared", typedReceipt, typedCheck)
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		t.Log("portable1736 concurrent96 acknowledged writes/receipts; exact final local token/commit and typed receipt")
	})
}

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
func TestBacklogNativeTypedStageIntent1774(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	var baseV, stageV, hugeV volReceipt1768
	var baseT, stageT [32]byte
	var full [32]byte
	var local, portable string
	fixed := time.Unix(1700000000, 1234).UTC()
	for arm := range 2 {
		armed, fired := false, false
		var late func()
		testHook = func(point string) {
			if point == hookPortableStageTypedCut && armed && !fired {
				fired = true
				late()
			}
		}
		s, e := OpenStore(t.TempDir())
		ok(e)
		makeVol := func(size int64) *VolumeRoot {
			h, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
			ok(e)
			for _, off := range []int64{0, size - (128 << 10)} {
				if arm == 0 {
					_, e = w.WriteAt(src[:65536], off)
					ok(e)
				} else {
					for i := range 16 {
						_, e = w.WriteAt(src[i*4096:(i+1)*4096], off+int64(i)*4096)
						ok(e)
					}
				}
			}
			h, e = w.Commit()
			ok(e)
			ok(w.Close())
			return h
		}
		v := makeVol(32 << 20)
		huge := makeVol(1 << 40)
		hv, e := portableVolume1768(s, huge.Volume, huge.Gen)
		ok(e)
		hr, e := s.typedRoot(volumeKind, huge.Volume, huge.Gen)
		ok(e)
		hm, e := s.portableStageRoot(t.Context(), hr)
		ok(e)
		if hm.Data != hv.Data || hm.Allocation != hv.Allocation || hm.Note != hv.Note {
			t.Fatal("huge native portable receipt", hm, hv)
		}

		if hv.Reads > 128<<10 {
			t.Fatal("sparse read budget", hv)
		}
		tree, e := s.FileTreeCreate()
		ok(e)
		w, e := s.FileTreeOpen(tree.Tree, tree.Gen)
		ok(e)
		text := "base tree"
		ok(w.Apply(&FileTreeOp{Op: "put", Path: "file", Text: &text}))
		ok(w.Link("file", "alias"))
		ok(w.SetXattr("file", "user.test", []byte("value")))
		for _, p := range []string{"file", "."} {
			ok(w.SetAttr(p, FileTreeAttr{Mtime: &fixed}))
		}
		tree, e = w.Commit()
		ok(e)
		ok(w.Close())
		ok(s.CreateBucket("fixture"))
		_, e = s.PutObject("fixture", "key", []byte("base object"), "", nil)
		ok(e)
		id := newStageID()
		created, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
		ok(e)
		_, e = s.PutObject(created.Bucket, "fixture/key", []byte("staged object"), "", map[string]string{"test": "typed"})
		ok(e)
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "volume", Target: v.Volume}})
		ok(e)
		rep, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "tree", Target: tree.Tree}})
		ok(e)
		sv, st := rep.Roots[0].Staged, rep.Roots[1].Staged
		vw, e := s.VolumeOpenWriter(sv, 0)
		ok(e)
		_, e = vw.WriteAt(src[1<<20:(1<<20)+8192], 4<<20)
		ok(e)
		vv, e := vw.CommitNote([]byte("{\"state\":\"stage\"}"))
		ok(e)
		ok(vw.Close())
		w, e = s.FileTreeOpen(st, 0)
		ok(e)
		text = "staged tree"
		ok(w.Apply(&FileTreeOp{Op: "put", Path: "file", Text: &text}))
		ok(w.SetXattr("file", "user.test", []byte("changed")))
		for _, p := range []string{"file", "."} {
			ok(w.SetAttr(p, FileTreeAttr{Mtime: &fixed}))
		}
		tt, e := w.Commit()
		ok(e)
		ok(w.Close())
		bvr, e := portableVolume1768(s, v.Volume, v.Gen)
		ok(e)
		svr, e := portableVolume1768(s, sv, vv.Gen)
		ok(e)
		sf, _, e := s.VolumeDigest(sv, vv.Gen)
		ok(e)
		digestTree := func(id string, g uint64) [32]byte {
			r, e := s.FileTreeOpenReader(id, g)
			ok(e)
			defer r.Close()
			sum, e := r.Digest()
			ok(e)
			return sum
		}
		bt, stg := digestTree(tree.Tree, tree.Gen), digestTree(st, tt.Gen)
		checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if !checked.Ready || checked.Prepared == "" {
			t.Fatal(checked)
		}
		receipt, e := s.PortableStageIntent(t.Context(), id)
		ok(e)
		if receipt.LocalPrepared != checked.Prepared || len(receipt.Typed) != 2 {
			t.Fatal(receipt, checked)
		}
		if receipt.Typed[0].Before.Data != bvr.Data || receipt.Typed[0].After.Data != svr.Data || receipt.Typed[0].Before.Allocation != bvr.Allocation || receipt.Typed[0].After.Allocation != svr.Allocation || receipt.Typed[1].Before.Data != hex.EncodeToString(bt[:]) || receipt.Typed[1].After.Data != hex.EncodeToString(stg[:]) {
			t.Fatal("typed portable reference", receipt)
		}

		if arm == 0 {
			baseV, stageV, hugeV, baseT, stageT, full, local = bvr, svr, hv, bt, stg, sf, checked.Prepared
			portable = receipt.Portable
		} else {
			if bvr != baseV || svr != stageV || hv != hugeV || bt != baseT || stg != stageT || sf != full || local == checked.Prepared || portable != receipt.Portable {
				t.Fatal("portable semantics", bvr, baseV, svr, stageV, hv, hugeV, bt == baseT, stg == stageT, sf == full)
			}
			// Explicit allocated zeros do not alter logical bytes but are a real
			// allocation-state change for sparse consumers.
			var zz *VolumeRoot
			late = func() {
				vw, e = s.VolumeOpenWriter(sv, vv.Gen)
				ok(e)
				ok(vw.WriteZeroes(8<<20, 4096))
				zz, e = vw.CommitNote([]byte("{\"state\":\"stage\"}"))
				ok(e)
				ok(vw.Close())
			}
			armed = true
			old, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			armed = false
			if !fired || old.Portable != portable || old.LocalPrepared != checked.Prepared {
				t.Fatal("typed late cut", old)
			}

			zp, e := portableVolume1768(s, sv, zz.Gen)
			ok(e)
			zf, _, e := s.VolumeDigest(sv, zz.Gen)
			ok(e)
			if zp.Data != svr.Data || zp.Allocation == svr.Allocation || zf != sf {
				t.Fatal("zero vs hole", zp, svr)
			}
			changed, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			if changed.Portable == portable || changed.Typed[0].After.Data != svr.Data || changed.Typed[0].After.Allocation != zp.Allocation {
				t.Fatal("typed allocation change invisible", changed)
			}

			w, e = s.FileTreeOpen(st, tt.Gen)
			ok(e)
			ok(w.SetXattr("file", "user.test", []byte("different")))
			tt, e = w.Commit()
			ok(e)
			ok(w.Close())
			if digestTree(st, tt.Gen) == stg {
				t.Fatal("metadata change invisible")
			}
		}
		verify, e := s.Verify(true)
		ok(e)
		if !verify.OK() {
			t.Fatal(verify.Issues)
		}
		t.Logf("typed1768 arm=%d local_prepared=%s small_data_reads=%d huge_data_reads=%d", arm, checked.Prepared, svr.Reads, hv.Reads)
		ok(s.Close())
		testHook = nil
	}
}
