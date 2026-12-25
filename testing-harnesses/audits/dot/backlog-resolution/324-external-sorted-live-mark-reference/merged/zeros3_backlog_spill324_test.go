package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type x324row struct {
	k [32]byte
	n int64
}

func x324write(w io.Writer, r x324row) error {
	var b [40]byte
	copy(b[:32], r.k[:])
	binary.LittleEndian.PutUint64(b[32:], uint64(r.n))
	_, e := w.Write(b[:])
	return e
}
func x324read(r io.Reader) (x324row, error) {
	var b [40]byte
	var x x324row
	_, e := io.ReadFull(r, b[:])
	if e != nil {
		return x, e
	}
	copy(x.k[:], b[:32])
	x.n = int64(binary.LittleEndian.Uint64(b[32:]))
	return x, nil
}
func x324file(dir string, rows []x324row) (string, error) {
	f, e := os.CreateTemp(dir, "tile-")
	if e != nil {
		return "", e
	}
	w := bufio.NewWriterSize(f, 32<<10)
	for _, x := range rows {
		if e = x324write(w, x); e != nil {
			f.Close()
			return "", e
		}
	}
	if e = w.Flush(); e != nil {
		f.Close()
		return "", e
	}
	return f.Name(), f.Close()
}
func x324merge(dir string, paths []string) (out string, written int64, e error) {
	type state struct {
		f  *os.File
		r  *bufio.Reader
		v  x324row
		ok bool
	}
	var in []state
	defer func() {
		for _, s := range in {
			s.f.Close()
		}
	}()
	for _, p := range paths {
		f, e := os.Open(p)
		if e != nil {
			return "", 0, e
		}
		r := bufio.NewReaderSize(f, 4096)
		v, e := x324read(r)
		if e != nil && e != io.EOF {
			f.Close()
			return "", 0, e
		}
		in = append(in, state{f, r, v, e == nil})
	}
	f, e := os.CreateTemp(dir, "merge-")
	if e != nil {
		return "", 0, e
	}
	defer f.Close()
	w := bufio.NewWriterSize(f, 32<<10)
	var prev x324row
	have := false
	for {
		best := -1
		for i, s := range in {
			if s.ok && (best < 0 || bytes.Compare(s.v.k[:], in[best].v.k[:]) < 0) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		v := in[best].v
		if have && v.k == prev.k {
			if v.n != prev.n {
				return "", written, fmt.Errorf("different length")
			}
		} else {
			if e = x324write(w, v); e != nil {
				return "", written, e
			}
			written += 40
			prev, have = v, true
		}
		in[best].v, e = x324read(in[best].r)
		if e != nil && e != io.EOF {
			return "", written, e
		}
		in[best].ok = e == nil
	}
	if e = w.Flush(); e != nil {
		return "", written, e
	}
	return f.Name(), written, nil
}
func x324build(dir string, tbl *digestTable) (string, int64, error) {
	var runs []string
	var written int64
	tile := make([]x324row, 0, 1024)
	for i, k := range tbl.keys {
		tile = append(tile, x324row{k, tbl.lens[i]})
		if len(tile) == cap(tile) || i == len(tbl.keys)-1 {
			slices.SortFunc(tile, func(a, b x324row) int { return bytes.Compare(a.k[:], b.k[:]) })
			p, e := x324file(dir, tile)
			if e != nil {
				return "", written, e
			}
			runs = append(runs, p)
			written += int64(len(tile) * 40)
			tile = tile[:0]
		}
	}
	if len(runs) == 0 {
		p, e := x324file(dir, nil)
		return p, 0, e
	}
	for len(runs) > 1 {
		var next []string
		for i := 0; i < len(runs); i += 8 {
			group := runs[i:min(i+8, len(runs))]
			if len(group) == 1 {
				next = append(next, group[0])
				continue
			}
			p, n, e := x324merge(dir, group)
			if e != nil {
				return "", written, e
			}
			written += n
			next = append(next, p)
			for _, s := range group {
				if e = os.Remove(s); e != nil {
					return "", written, e
				}
			}
		}
		runs = next
	}
	return runs[0], written, nil
}

type x324cursor struct {
	f       *os.File
	r       *bufio.Reader
	v       x324row
	ok      bool
	last    [32]byte
	have    bool
	rewinds int
	read    int64
}

func x324open(p string) (*x324cursor, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	x := &x324cursor{f: f, r: bufio.NewReaderSize(f, 32<<10)}
	e = x.next()
	if e != nil {
		f.Close()
		return nil, e
	}
	return x, nil
}
func (x *x324cursor) next() error {
	v, e := x324read(x.r)
	if e == io.EOF {
		x.ok = false
		return nil
	}
	if e != nil {
		return e
	}
	x.v, x.ok = v, true
	x.read += 40
	return nil
}
func (x *x324cursor) has(k [32]byte) (bool, error) {
	if x.have && bytes.Compare(k[:], x.last[:]) < 0 {
		if _, e := x.f.Seek(0, 0); e != nil {
			return false, e
		}
		x.r.Reset(x.f)
		x.rewinds++
		if e := x.next(); e != nil {
			return false, e
		}
	}
	x.last, x.have = k, true
	for x.ok && bytes.Compare(x.v.k[:], k[:]) < 0 {
		if e := x.next(); e != nil {
			return false, e
		}
	}
	return x.ok && x.v.k == k, nil
}
func x324point(f *os.File, rows int, k [32]byte) (bool, int, error) {
	lo, hi := 0, rows
	reads := 0
	var b [40]byte
	for lo < hi {
		mid := (lo + hi) / 2
		if _, e := f.ReadAt(b[:], int64(mid)*40); e != nil {
			return false, reads, e
		}
		reads++
		c := bytes.Compare(b[:32], k[:])
		if c < 0 {
			lo = mid + 1
		} else if c > 0 {
			hi = mid
		} else {
			return true, reads, nil
		}
	}
	return false, reads, nil
}

type x324usage struct{ rec, stored, logical, manRec, manLogical int64 }

func x324mark(t *testing.T, s *Store, base, label string) {
	t.Helper()
	rr, e := s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() || rr.tbl == nil || rr.manTbl == nil {
		t.Fatal("actual mark", e, rr.Issues)
	}
	dir, e := os.MkdirTemp(base, "spill324-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	at := time.Now()
	c, cb, e := x324build(dir, rr.tbl)
	if e != nil {
		t.Fatal(e)
	}
	m, mb, e := x324build(dir, rr.manTbl)
	if e != nil {
		t.Fatal(e)
	}
	build := time.Since(at)
	var alloc int64
	for _, item := range []struct {
		p string
		t *digestTable
	}{{c, rr.tbl}, {m, rr.manTbl}} {
		f, e := os.Open(item.p)
		if e != nil {
			t.Fatal(e)
		}
		r := bufio.NewReader(f)
		var prev [32]byte
		for i := 0; i < item.t.len(); i++ {
			v, e := x324read(r)
			if e != nil {
				t.Fatal(e)
			}
			pos := item.t.find(v.k)
			if pos < 0 || item.t.lens[pos] != v.n || i > 0 && bytes.Compare(prev[:], v.k[:]) >= 0 {
				t.Fatal("exact spill")
			}
			prev = v.k
		}
		if _, e = x324read(r); e != io.EOF {
			t.Fatal("trailing exact result", e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		alloc += st.Sys().(*syscall.Stat_t).Blocks * 512
		f.Close()
	}
	live := rr.liveSet()
	st := s.packSnap()
	at = time.Now()
	native := s.packUsagesLive(live)
	stock := time.Since(at)
	at = time.Now()
	cc, e := x324open(c)
	if e != nil {
		t.Fatal(e)
	}
	defer cc.f.Close()
	mc, e := x324open(m)
	if e != nil {
		t.Fatal(e)
	}
	defer mc.f.Close()
	out := make([]x324usage, len(st.packs))
	for k, loc := range st.primaries() {
		if st.packs[loc.pack].open || isPackDict(loc.codec) {
			continue
		}
		a, e := cc.has(*k)
		if e != nil {
			t.Fatal(e)
		}
		b, e := mc.has(*k)
		if e != nil {
			t.Fatal(e)
		}
		if a || b {
			v := &out[loc.pack]
			v.rec++
			v.stored += int64(loc.stored)
			v.logical += int64(loc.logical)
			if b {
				v.manRec++
				v.manLogical += int64(loc.logical)
			}
		}
	}
	sweep := time.Since(at)
	for _, v := range native {
		if st.packs[v.idx].open {
			continue
		}
		want := x324usage{int64(v.LiveRecords), v.LiveBytes, v.LiveLogicalBytes, int64(v.LiveManifestRecords), v.LiveManifestLogicalBytes}
		if out[v.idx] != want {
			t.Fatal("exact native pack usage", v.idx)
		}
	}
	// Use exactly the existing global locator merge, even when all levels are
	// memory-backed, as a reference consumer for the sorted spill.
	mc2, e := x324open(m)
	if e != nil {
		t.Fatal(e)
	}
	defer mc2.f.Close()
	cc2, e := x324open(c)
	if e != nil {
		t.Fatal(e)
	}
	defer cc2.f.Close()
	merged := make([]x324usage, len(st.packs))
	var visitErr error
	at = time.Now()
	st.primariesMerged(func(k *[32]byte, loc packLoc) bool {
		if st.packs[loc.pack].open || isPackDict(loc.codec) {
			return true
		}
		a, e := cc2.has(*k)
		if e != nil {
			visitErr = e
			return false
		}
		b, e := mc2.has(*k)
		if e != nil {
			visitErr = e
			return false
		}
		if a || b {
			v := &merged[loc.pack]
			v.rec++
			v.stored += int64(loc.stored)
			v.logical += int64(loc.logical)
			if b {
				v.manRec++
				v.manLogical += int64(loc.logical)
			}
		}
		return true
	})
	mergedWall := time.Since(at)
	if visitErr != nil {
		t.Fatal(visitErr)
	}
	if !slices.Equal(merged, out) || cc2.rewinds+mc2.rewinds != 0 {
		t.Fatal("exact global merged usage or order")
	}
	t.Logf("base=%s actual_sorted_merge=%s cursor_bytes=%d rewinds=%d ordinary_bytes=%d ordinary_rewinds=%d levels=%d", label, mergedWall, cc2.read+mc2.read, cc2.rewinds+mc2.rewinds, cc.read+mc.read, cc.rewinds+mc.rewinds, len(st.levels))
	reads, unlocated := 0, 0
	at = time.Now()
	for i, k := range rr.tbl.keys {
		if _, ok := s.packLookup(k); !ok {
			unlocated++
		}
		if i%16 == 0 {
			got, n, e := x324point(cc.f, rr.tbl.len(), k)
			if e != nil || !got {
				t.Fatal("actual live point", e)
			}
			reads += n
		}
	}
	for i := 0; i < 256; i++ {
		k := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("ordinary nonmember"), uint64(i)))
		got, n, e := x324point(cc.f, rr.tbl.len(), k)
		if e != nil || got != rr.tbl.has(k) {
			t.Fatal("point control", e)
		}
		reads += n
	}
	point := time.Since(at)
	t.Logf("base=%s current=%d history=%d snapshots=%d chunks=%d manifests=%d unlocated_chunks=%d packs=%d digest_arrays=%d results_disk_alloc=%d logical_temp_written=%d bounded_workspace_approx=%d build=%s stock_sweep=%s spilled_sweep=%s cursor_reads=%d rewinds=%d point_reads=%d point=%s", label, rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, rr.tbl.len(), rr.manTbl.len(), unlocated, len(st.packs), 40*(cap(rr.tbl.keys)+cap(rr.manTbl.keys))+4*(cap(rr.tbl.slots)+cap(rr.manTbl.slots)), alloc, cb+mb, 1024*40+8*4096+32768, build, stock, sweep, cc.read+mc.read, cc.rewinds+mc.rewinds, reads, point)
}
func TestBacklogSpill324(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil || len(b) < 30<<20 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(k string, o int, loose bool) {
		o %= len(b) - 2048
		n := 768 + int(b[o])
		body := b[o : o+n]
		done := s.beginOp()
		opt := ingestOptions{size: int64(n), overlapFlush: true}
		if loose {
			opt.sink = looseSink{s.newCASBatch()}
		}
		ing, e := s.ingestStream(bytes.NewReader(body), true, opt)
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/json", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	key := func(i int) string {
		p := "free"
		if i%3 == 0 {
			p = "snap"
		}
		return fmt.Sprintf("%s/%06d", p, i)
	}
	for i := 0; i < 12000; i++ {
		put(key(i), i*1024, false)
	}
	s.sealSegments()
	es, e := s.captureSnapshotEntries("b", "snap")
	if e != nil || len(es) != 4000 {
		t.Fatal("snapshot", len(es), e)
	}
	if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "snap", Entries: es}); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 12000; i++ {
		if i%4 == 0 {
			put(key(i), 20<<20+i*1024, false)
		}
		if i%9 == 0 {
			if e = s.DeleteObject("b", key(i)); e != nil {
				t.Fatal(e)
			}
		}
	}
	zero := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "free/", KeepLast: &zero})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHistoryPrune(&p); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2048; i++ {
		put(fmt.Sprintf("loose/%06d", i), 35<<20+i*2048, true)
	}
	s.sealSegments()
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct{ base, label string }{{os.TempDir(), "tmpfs"}, {root, "workspace-ext4"}} {
		x324mark(t, s, x.base, x.label)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native reopened deep", e, v.Issues)
	}
}
