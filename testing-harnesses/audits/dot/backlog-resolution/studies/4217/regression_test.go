package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogNativeLASPhysical4217(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type rec struct {
		Header, Payload, Size int64
		User, SHA             string
		ID                    uint16
	}
	type phys struct {
		Version                                                             string
		Format, RawFlag                                                     uint8
		Compressed                                                          bool
		Header, PointOffset, PointEnd, VLRend, EVLRStart, EVLREnd, Waveform int64
		PointSize                                                           int
		Points, LegacyCount, ExtendedCount                                  uint64
		Compatibility                                                       []string
		ScaleBits, OffsetBits                                               string
		VLRS, EVLRS                                                         []rec
		Selected                                                            []struct {
			Off, Size int64
			SHA       string
			Point     *uint64
		}
	}
	type item struct {
		File, SourceSHA, PhysicalError string
		Size                           int64
		Physical                       *phys
	}
	var a struct{ Rows []item }
	var d []item
	p, e := os.ReadFile("/tmp/zs-resume/studies/4215/out/result.json")
	must(e)
	must(json.Unmarshal(p, &a))
	p, e = os.ReadFile("/tmp/zs-resume/studies/4216/out/physical.json")
	must(e)
	must(json.Unmarshal(p, &d))
	if len(a.Rows) != 64 || len(d) != 15 {
		t.Fatal("source inventory")
	}
	type fixture struct {
		item item
		raw  []byte
		path string
		h    [32]byte
	}
	var fs []fixture
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for j, items := range [][]item{a.Rows, d} {
		for _, x := range items {
			dir := os.Getenv("ZS4215_INPUT")
			if j == 1 {
				dir = os.Getenv("ZS4216_INPUT")
			}
			b, e := os.ReadFile(filepath.Join(dir, x.File))
			must(e)
			h := sha256.Sum256(b)
			if fmt.Sprintf("%x", h) != x.SourceSHA || int64(len(b)) != x.Size {
				t.Fatal("source")
			}
			path := fmt.Sprintf("/fixture-%d", len(fs))
			op := FileTreeOp{Op: "put", Path: path, Data: b}
			must(w.Apply(&op))
			fs = append(fs, fixture{x, b, path, h})
		}
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	l := LASPhysicalLimits{SourceBytes: 64 << 20, PointRecords: 1 << 24, PointBytes: 65535, VLRs: 4096, EVLRs: 4096}
	checkRecs := func(got []LASPhysicalRecordSpan, expected []rec, raw []byte) {
		if len(got) != len(expected) {
			t.Fatal("record count")
		}
		for i, x := range got {
			y := expected[i]
			if x.Header != y.Header || x.Payload != y.Payload || x.Size != y.Size || x.ID != y.ID || fmt.Sprintf("%x", x.User) != y.User || fmt.Sprintf("%x", sha256.Sum256(raw[x.Payload:x.Payload+x.Size])) != y.SHA {
				t.Fatal("physical descriptor")
			}
		}
	}
	valid, rejected, selected, rows, compressed, compat := 0, 0, 0, 0, 0, 0
	var held *LASPhysicalView
	var hold fixture
	for _, x := range fs {
		v, e := s.FileTreeOpenLASPhysical(ctx, root.Tree, root.Gen, x.path, root.Commitment(), x.h, int64(len(x.raw)), l)
		if x.item.Physical == nil {
			if e == nil {
				v.Close()
				t.Fatal("invalid physical input accepted", x.item.File)
			}
			rejected++
			continue
		}
		must(e)
		valid++
		q, e := v.Layout()
		must(e)
		a := x.item.Physical
		if fmt.Sprintf("%d.%d", q.Major, q.Minor) != a.Version || q.Format != a.Format || q.RawFlag != a.RawFlag || q.Compressed != a.Compressed || q.Header != a.Header || q.PointOffset != a.PointOffset || q.PointEnd != a.PointEnd || q.PointBytes != a.PointSize || q.Points != a.Points || q.LegacyCount != a.LegacyCount || q.ExtendedCount != a.ExtendedCount || q.VLRend != a.VLRend || q.EVLRstart != a.EVLRStart || q.EVLRend != a.EVLREnd || q.Waveform != a.Waveform || q.CompatibleLegacyCount != (len(a.Compatibility) > 0) {
			t.Fatalf("layout %s actual=%+v expected=%+v", x.item.File, q, a)
		}
		var scale, offset [24]byte
		for i := range q.ScaleBits {
			binary.LittleEndian.PutUint64(scale[i*8:], q.ScaleBits[i])
			binary.LittleEndian.PutUint64(offset[i*8:], q.OffsetBits[i])
		}
		if fmt.Sprintf("%x", scale) != a.ScaleBits || fmt.Sprintf("%x", offset) != a.OffsetBits {
			t.Fatal("raw scales")
		}
		checkRecs(q.VLRs, a.VLRS, x.raw)
		checkRecs(q.EVLRs, a.EVLRS, x.raw)
		if q.CompatibleLegacyCount {
			compat++
		}
		if q.Compressed {
			compressed++
			if b, e := v.ReadPoint(ctx, 0); e == nil || b != nil {
				t.Fatal("LAZ raw ordinal")
			}
		}
		for _, r := range a.Selected {
			b := make([]byte, r.Size)
			n, e := v.ReadAt(b, r.Off)
			must(e)
			if int64(n) != r.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
				t.Fatal("physical selected", x.item.File)
			}
			selected++
			if r.Point != nil {
				p, e := v.ReadPoint(ctx, *r.Point)
				must(e)
				if !bytes.Equal(p, b) {
					t.Fatal("point raw identity")
				}
				rows++
			}
		}
		if b, e := v.ReadPoint(ctx, q.Points); e == nil || b != nil {
			t.Fatal("point end")
		}
		if held == nil && !q.Compressed && q.Points > 0 && len(q.VLRs) > 0 {
			held = v
			hold = x
			ll, _ := v.Layout()
			ll.VLRs[0].Size++
			again, e := v.Layout()
			must(e)
			if again.VLRs[0].Size == ll.VLRs[0].Size {
				t.Fatal("returned directory alias")
			}
			continue
		}
		must(v.Close())
	}
	if held == nil || valid != 76 || rejected != 3 || compat != 10 || compressed != 17 {
		t.Fatal("inventory", valid, rejected, compat, compressed)
	}
	// Original immutable generation remains pinned across later ordinary file-tree update.
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	op := FileTreeOp{Op: "put", Path: hold.path, Data: []byte("replacement")}
	must(w.Apply(&op))
	_, e = w.Commit()
	must(e)
	must(w.Close())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			off := int64(len(hold.raw) * i / 8)
			n := min(int64(4096), int64(len(hold.raw))-off)
			b := make([]byte, n)
			k, e := held.ReadAt(b, off)
			if e != nil || int64(k) != n || !bytes.Equal(b, hold.raw[off:off+n]) {
				t.Error("pinned generation")
			}
		}(i)
	}
	wg.Wait()
	c, cancel := context.WithCancel(ctx)
	cancel()
	if b, e := held.ReadPoint(c, 0); e == nil || b != nil {
		t.Fatal("cancel")
	}
	must(held.Close())
	if _, e := held.Layout(); e == nil {
		t.Fatal("closed layout")
	}
	bad := hold.h
	bad[0] ^= 1
	if x, e := s.FileTreeOpenLASPhysical(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), bad, int64(len(hold.raw)), l); e == nil {
		x.Close()
		t.Fatal("wrong source")
	}
	tight := l
	tight.SourceBytes = int64(len(hold.raw)) - 1
	if x, e := s.FileTreeOpenLASPhysical(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), hold.h, int64(len(hold.raw)), tight); e == nil {
		x.Close()
		t.Fatal("source cap")
	}
	tight = l
	tight.VLRs = 0
	if x, e := s.FileTreeOpenLASPhysical(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), hold.h, int64(len(hold.raw)), tight); e == nil {
		x.Close()
		t.Fatal("descriptor cap")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual+derived sources=%d physicallyValid=%d rejected=%d compatible=%d compressed=%d physicalSelections=%d rawRows=%d", len(fs), valid, rejected, compat, compressed, selected, rows)
}
