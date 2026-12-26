package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
	"time"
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
func TestBacklogNativeTypedStagePortable1768(t *testing.T) {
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
	var local string
	fixed := time.Unix(1700000000, 1234).UTC()
	for arm := range 2 {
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
		id := newStageID()
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id})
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
		if arm == 0 {
			baseV, stageV, hugeV, baseT, stageT, full, local = bvr, svr, hv, bt, stg, sf, checked.Prepared
		} else {
			if bvr != baseV || svr != stageV || hv != hugeV || bt != baseT || stg != stageT || sf != full || local == checked.Prepared {
				t.Fatal("portable semantics", bvr, baseV, svr, stageV, hv, hugeV, bt == baseT, stg == stageT, sf == full)
			}
			// Explicit allocated zeros do not alter logical bytes but are a real
			// allocation-state change for sparse consumers.
			vw, e = s.VolumeOpenWriter(sv, vv.Gen)
			ok(e)
			ok(vw.WriteZeroes(8<<20, 4096))
			zz, e := vw.CommitNote([]byte("{\"state\":\"stage\"}"))
			ok(e)
			ok(vw.Close())
			zp, e := portableVolume1768(s, sv, zz.Gen)
			ok(e)
			zf, _, e := s.VolumeDigest(sv, zz.Gen)
			ok(e)
			if zp.Data != svr.Data || zp.Allocation == svr.Allocation || zf != sf {
				t.Fatal("zero vs hole", zp, svr)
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
	}
}
