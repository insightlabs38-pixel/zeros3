//go:build linux

package main

// DF18 research prototype: a fingerprint-run locator. It is not part of the
// engine. Each run is an immutable file of locator rows in cmpLocRec order
// (each row: a 52-byte locRec plus its CRC32C) followed by one 32-bit
// fingerprint per row. Only the fingerprints and a bucket table stay
// resident (about 4.5 bytes per row); a lookup that matches a fingerprint
// reads the one row it names and compares all 32 digest bytes, so a
// fingerprint can only cost a read, never decide an answer. A digest whose
// fingerprint matches no row is certainly absent from the run: a present
// digest always matches its own row.
//
// Runs are built per pack from the native, validated pack indexes and
// combined by streaming k-way merges, so construction memory is bounded by
// one pack plus the output's fingerprints. A manifest names the published
// runs; packs it does not cover are indexed in memory from their own pack
// indexes, as the engine does today, so a run that is lost, stale or damaged
// only costs that fallback.

import (
	"bufio"
	"container/heap"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
)

const (
	df18RowSize   = 56
	df18RunMagic  = "DF18RUN1"
	df18RunHeader = 64
	df18PackRef   = 1 + 80 // tier byte + NUL-padded pack file name
)

// df18Run is one opened run. rows on disk; fps, tbl and the pack binding are
// resident. bind maps the run's pack numbers to the caller's pack numbers.
type df18Run struct {
	path     string
	f        *os.File
	count    int
	nb       uint
	tbl      []uint32
	fps      []uint32
	packs    []df18PackName
	bind     []uint32
	rowsRead atomic.Int64
}

type df18PackName struct {
	t    tier
	name string
}

// df18Split divides a digest's leading 64 bits into the bucket number (top
// nb bits) and the 32-bit fingerprint that follows it.
func df18Split(x uint64, nb uint) (uint32, uint32) {
	if nb == 0 {
		return 0, uint32(x >> 32)
	}
	return uint32(x >> (64 - nb)), uint32(x << nb >> 32)
}

func df18Bucket(sum *[32]byte, nb uint) (uint32, uint32) {
	return df18Split(binary.BigEndian.Uint64(sum[:8]), nb)
}

func df18BucketBits(count int) uint { return uint(min(bits.Len(uint(count/8)), 30)) }

func df18PutRow(dst []byte, r *locRec) {
	copy(dst[:32], r.sum[:])
	binary.LittleEndian.PutUint32(dst[32:], r.pack)
	binary.LittleEndian.PutUint32(dst[36:], r.stored)
	binary.LittleEndian.PutUint32(dst[40:], r.lc)
	binary.LittleEndian.PutUint32(dst[44:], r.offLo)
	binary.LittleEndian.PutUint32(dst[48:], r.offHi)
	binary.LittleEndian.PutUint32(dst[52:], crc32.Checksum(dst[:52], castagnoliTable))
}

func df18GetRow(src []byte) (locRec, error) {
	if crc32.Checksum(src[:52], castagnoliTable) != binary.LittleEndian.Uint32(src[52:]) {
		return locRec{}, errors.New("df18 run: row checksum mismatch")
	}
	var r locRec
	copy(r.sum[:], src[:32])
	r.pack = binary.LittleEndian.Uint32(src[32:])
	r.stored = binary.LittleEndian.Uint32(src[36:])
	r.lc = binary.LittleEndian.Uint32(src[40:])
	r.offLo = binary.LittleEndian.Uint32(src[44:])
	r.offHi = binary.LittleEndian.Uint32(src[48:])
	return r, nil
}

// df18RunWriter streams rows (already in cmpLocRec order, pack field holding
// the run-local pack number) into a staging file and publishes it by rename.
type df18RunWriter struct {
	f     *os.File
	w     *bufio.Writer
	path  string
	count int
	fps   []uint64 // full 64-bit prefixes: the bucket width is known only at the end
	last  locRec
	row   [df18RowSize]byte
	bytes int64
}

func df18NewRunWriter(path string, hint int) (*df18RunWriter, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".df18run-*")
	if err != nil {
		return nil, err
	}
	w := &df18RunWriter{f: f, w: bufio.NewWriterSize(f, 1<<20), path: path, fps: make([]uint64, 0, hint)}
	var hdr [df18RunHeader]byte
	w.w.Write(hdr[:])
	return w, nil
}

func (w *df18RunWriter) add(r *locRec) error {
	if w.count > 0 && cmpLocRec(&w.last, r) >= 0 {
		return errors.New("df18 run: rows out of order")
	}
	w.last = *r
	df18PutRow(w.row[:], r)
	w.w.Write(w.row[:])
	w.fps = append(w.fps, binary.BigEndian.Uint64(r.sum[:8]))
	w.count++
	return nil
}

// finish writes the fingerprints, bucket table and pack table, the header with their
// checksums, fsyncs and renames into place. Without publish it abandons the
// staging file (a crash before rename).
func (w *df18RunWriter) finish(packs []df18PackName, publish bool) error {
	defer func() {
		if w.f != nil {
			w.f.Close()
			os.Remove(w.f.Name())
		}
	}()
	nb := df18BucketBits(w.count)
	fpCRC := crc32.New(castagnoliTable)
	var b [4]byte
	tbl := make([]uint32, 1<<nb+1)
	for _, x := range w.fps {
		bucket, fp := df18Split(x, nb)
		tbl[bucket+1]++
		binary.LittleEndian.PutUint32(b[:], fp)
		w.w.Write(b[:])
		fpCRC.Write(b[:])
	}
	for i := 1; i < len(tbl); i++ {
		tbl[i] += tbl[i-1]
		binary.LittleEndian.PutUint32(b[:], tbl[i])
		w.w.Write(b[:])
		fpCRC.Write(b[:])
	}
	packCRC := crc32.New(castagnoliTable)
	for _, p := range packs {
		var ref [df18PackRef]byte
		ref[0] = byte(p.t)
		copy(ref[1:], p.name)
		w.w.Write(ref[:])
		packCRC.Write(ref[:])
	}
	if err := w.w.Flush(); err != nil {
		return err
	}
	var hdr [df18RunHeader]byte
	copy(hdr[:8], df18RunMagic)
	binary.LittleEndian.PutUint64(hdr[8:], uint64(w.count))
	binary.LittleEndian.PutUint64(hdr[16:], uint64(len(packs)))
	binary.LittleEndian.PutUint32(hdr[24:], uint32(nb))
	binary.LittleEndian.PutUint32(hdr[28:], fpCRC.Sum32())
	binary.LittleEndian.PutUint32(hdr[32:], packCRC.Sum32())
	binary.LittleEndian.PutUint32(hdr[60:], crc32.Checksum(hdr[:60], castagnoliTable))
	if _, err := w.f.WriteAt(hdr[:], 0); err != nil {
		return err
	}
	if !publish {
		return nil
	}
	if err := w.f.Sync(); err != nil {
		return err
	}
	info, err := w.f.Stat()
	if err != nil {
		return err
	}
	w.bytes = info.Size()
	if err := os.Rename(w.f.Name(), w.path); err != nil {
		return err
	}
	w.f.Close()
	w.f = nil
	return syncDir(filepath.Dir(w.path))
}

// df18OpenRun reads a run's resident sections (header, fingerprints, packs)
// with their checksums; rows stay on disk.
func df18OpenRun(path string) (*df18Run, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*df18Run, error) {
		f.Close()
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	var hdr [df18RunHeader]byte
	if _, err := f.ReadAt(hdr[:], 0); err != nil {
		return fail(err)
	}
	if string(hdr[:8]) != df18RunMagic || crc32.Checksum(hdr[:60], castagnoliTable) != binary.LittleEndian.Uint32(hdr[60:]) {
		return fail(errors.New("df18 run: bad header"))
	}
	r := &df18Run{path: path, f: f, count: int(binary.LittleEndian.Uint64(hdr[8:])), nb: uint(binary.LittleEndian.Uint32(hdr[24:]))}
	np := int(binary.LittleEndian.Uint64(hdr[16:]))
	if r.count < 0 || r.count > 1<<34 || np > packIdxMask || r.nb != df18BucketBits(r.count) {
		return fail(errors.New("df18 run: bad geometry"))
	}
	nbk := 1 << r.nb
	br := bufio.NewReaderSize(io.NewSectionReader(f, df18RunHeader+int64(r.count)*df18RowSize, int64(r.count+nbk)*4+int64(np)*df18PackRef), 1<<20)
	raw := make([]byte, (r.count+nbk)*4)
	if _, err := io.ReadFull(br, raw); err != nil {
		return fail(err)
	}
	if crc32.Checksum(raw, castagnoliTable) != binary.LittleEndian.Uint32(hdr[28:]) {
		return fail(errors.New("df18 run: fingerprint checksum mismatch"))
	}
	r.fps = make([]uint32, r.count)
	for i := range r.fps {
		r.fps[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	// The stored table holds the end of every bucket; it must be monotone and
	// end at count, or a lookup could index past the fingerprints.
	r.tbl = make([]uint32, nbk+1)
	for i := 1; i <= nbk; i++ {
		r.tbl[i] = binary.LittleEndian.Uint32(raw[(r.count+i-1)*4:])
		if r.tbl[i] < r.tbl[i-1] {
			return fail(errors.New("df18 run: bucket table is not monotone"))
		}
	}
	if r.tbl[nbk] != uint32(r.count) {
		return fail(errors.New("df18 run: bucket table does not cover the rows"))
	}
	raw = make([]byte, np*df18PackRef)
	if _, err := io.ReadFull(br, raw); err != nil {
		return fail(err)
	}
	if crc32.Checksum(raw, castagnoliTable) != binary.LittleEndian.Uint32(hdr[32:]) {
		return fail(errors.New("df18 run: pack table checksum mismatch"))
	}
	for i := range np {
		ref := raw[i*df18PackRef : (i+1)*df18PackRef]
		r.packs = append(r.packs, df18PackName{tier(ref[0]), strings.TrimRight(string(ref[1:]), "\x00")})
	}
	return r, nil
}

// residentBytes is what an open run keeps in memory besides its descriptor.
func (r *df18Run) residentBytes() int64 {
	return int64(len(r.fps))*4 + int64(len(r.tbl))*4 + int64(len(r.bind))*4 + int64(len(r.packs))*int64(df18PackRef)
}

// find returns the run's rows for sum that are live according to live, in
// row (preference) order. It reads a row only on a fingerprint match.
func (r *df18Run) find(sum *[32]byte, dst []locRec) ([]locRec, error) {
	b, fp := df18Bucket(sum, r.nb)
	lo, hi := r.tbl[b], r.tbl[b+1]
	// Within a bucket rows are digest-sorted, so fingerprints ascend: a
	// binary search bounds a hostile, crowded bucket at log time.
	for lo < hi {
		m := (lo + hi) / 2
		if r.fps[m] < fp {
			lo = m + 1
		} else {
			hi = m
		}
	}
	var row [df18RowSize]byte
	for i := lo; i < r.tbl[b+1] && r.fps[i] == fp; i++ {
		if _, err := r.f.ReadAt(row[:], df18RunHeader+int64(i)*df18RowSize); err != nil {
			return dst, err
		}
		r.rowsRead.Add(1)
		rec, err := df18GetRow(row[:])
		if err != nil {
			return dst, err
		}
		if rec.sum != *sum {
			continue // a fingerprint collision: the full comparison rejects it
		}
		if int(rec.packIdx()) >= len(r.bind) {
			return dst, errors.New("df18 run: row names an unknown pack")
		}
		rec.pack = uint32(rec.tier())<<packIdxBits | r.bind[rec.packIdx()]
		dst = append(dst, rec)
	}
	return dst, nil
}

// df18RowReader streams one run's rows in order for a merge.
type df18RowReader struct {
	br   *bufio.Reader
	left int
	cur  locRec
	base uint32 // added to the run-local pack number: the merged table offset
}

func (rr *df18RowReader) next() (bool, error) {
	if rr.left == 0 {
		return false, nil
	}
	var row [df18RowSize]byte
	if _, err := io.ReadFull(rr.br, row[:]); err != nil {
		return false, err
	}
	rec, err := df18GetRow(row[:])
	if err != nil {
		return false, err
	}
	rec.pack = uint32(rec.tier())<<packIdxBits | (rec.packIdx() + rr.base)
	rr.cur, rr.left = rec, rr.left-1
	return true, nil
}

type df18RowHeap []*df18RowReader

func (h df18RowHeap) Len() int           { return len(h) }
func (h df18RowHeap) Less(i, j int) bool { return cmpLocRec(&h[i].cur, &h[j].cur) < 0 }
func (h df18RowHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *df18RowHeap) Push(x any)        { *h = append(*h, x.(*df18RowReader)) }
func (h *df18RowHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// df18Merge streams runs (oldest first) into one run at path, dropping rows
// whose pack keep rejects. The output's pack table is the inputs' tables
// concatenated in input order, less the rejected packs: a run claims to
// cover exactly the packs whose rows it holds, so an open loads a rejected
// pack that still exists from its own index instead of losing it.
func df18Merge(path string, runs []*df18Run, keep func(df18PackName) bool, publish bool) (*df18RunWriter, error) {
	total := 0
	var all, packs []df18PackName
	var renum []uint32 // concatenated pack number -> output pack number
	h := make(df18RowHeap, 0, len(runs))
	for _, r := range runs {
		total += r.count
		rr := &df18RowReader{br: bufio.NewReaderSize(io.NewSectionReader(r.f, df18RunHeader, int64(r.count)*df18RowSize), 256<<10), left: r.count, base: uint32(len(all))}
		for _, p := range r.packs {
			all = append(all, p)
			if keep == nil || keep(p) {
				renum = append(renum, uint32(len(packs)))
				packs = append(packs, p)
			} else {
				renum = append(renum, math.MaxUint32)
			}
		}
		ok, err := rr.next()
		if err != nil {
			return nil, err
		}
		if ok {
			h = append(h, rr)
		}
	}
	heap.Init(&h)
	w, err := df18NewRunWriter(path, total)
	if err != nil {
		return nil, err
	}
	for h.Len() > 0 {
		rr := h[0]
		if to := renum[rr.cur.packIdx()]; to != math.MaxUint32 {
			row := rr.cur
			row.pack = uint32(row.tier())<<packIdxBits | to
			if err := w.add(&row); err != nil {
				w.finish(nil, false)
				return nil, err
			}
		}
		ok, err := rr.next()
		if err != nil {
			w.finish(nil, false)
			return nil, err
		}
		if ok {
			heap.Fix(&h, 0)
		} else {
			heap.Pop(&h)
		}
	}
	return w, w.finish(packs, publish)
}

// df18PackRun writes one pack's validated index as a run.
func df18PackRun(path string, worker *packIndexWorker, f packInventoryFile) (*df18RunWriter, error) {
	recs := make([]locRec, packRecordHint(f.path))
	_, lo, hi, err := worker.load(f.path, recs, 0, f.t)
	if err != nil {
		return nil, err
	}
	recs = recs[lo:hi]
	slices.SortFunc(recs, func(a, b locRec) int { return cmpLocRec(&a, &b) })
	w, err := df18NewRunWriter(path, len(recs))
	if err != nil {
		return nil, err
	}
	for i := range recs {
		if err := w.add(&recs[i]); err != nil {
			w.finish(nil, false)
			return nil, err
		}
	}
	return w, w.finish([]df18PackName{{f.t, f.name}}, true)
}

// df18Manifest lists the published runs, oldest first. It is replaced by
// rename; a run file not named here is an orphan of an interrupted merge.
type df18Manifest struct {
	Generation int      `json:"generation"`
	Runs       []string `json:"runs"`
}

func df18WriteManifest(dir string, m df18Manifest) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".manifest.tmp")
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	f, err := os.Open(tmp)
	if err != nil {
		return err
	}
	err = f.Sync()
	f.Close()
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, "manifest.json")); err != nil {
		return err
	}
	return syncDir(dir)
}

func df18ReadManifest(dir string) (df18Manifest, error) {
	var m df18Manifest
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(raw, &m)
}

// df18RunIndex is an opened fingerprint-run locator: the manifest's runs plus
// an in-memory delta level for the packs no run covers. st carries the pack
// descriptors that readPacked needs and nothing else.
type df18RunIndex struct {
	runs  []*df18Run
	delta *locIndex
	st    *packState
	gone  map[uint32]bool
}

// df18OpenIndex binds the manifest's runs to the store's current pack
// inventory. A run naming a pack that no longer exists is dropped as stale
// (its packs then load into the delta from their own indexes).
func df18OpenIndex(root, dir string, format int) (*df18RunIndex, error) {
	files, err := listPackInventory(root, format)
	if err != nil {
		return nil, err
	}
	m, err := df18ReadManifest(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	ix := &df18RunIndex{st: &packState{}}
	where := map[df18PackName]uint32{}
	for i, f := range files {
		where[df18PackName{f.t, f.name}] = uint32(i)
		ix.st.packs = append(ix.st.packs, packInfo{id: strings.TrimSuffix(f.name, packFileSuffix), tier: f.t, path: f.path, v2: df52PackV2(f.path)})
	}
	covered := make([]bool, len(files))
	for _, name := range m.Runs {
		r, err := df18OpenRun(filepath.Join(dir, name))
		if err != nil {
			continue // damaged: its packs fall back to the delta
		}
		stale := false
		r.bind = make([]uint32, len(r.packs))
		for k, p := range r.packs {
			i, ok := where[p]
			if !ok {
				stale = true
				break
			}
			r.bind[k] = i
		}
		if stale {
			r.f.Close()
			continue
		}
		for _, i := range r.bind {
			covered[i] = true
		}
		ix.runs = append(ix.runs, r)
	}
	var delta []locRec
	w := &packIndexWorker{}
	for i, f := range files {
		if covered[i] {
			continue
		}
		recs := make([]locRec, packRecordHint(f.path))
		_, lo, hi, err := w.load(f.path, recs, uint32(i), f.t)
		if err != nil {
			continue
		}
		delta = append(delta, recs[lo:hi]...)
	}
	ix.delta = buildLocIndexF(delta, func(*locRec, *locRec) {}, true)
	return ix, nil
}

func (ix *df18RunIndex) close() {
	for _, r := range ix.runs {
		r.f.Close()
	}
}

func (ix *df18RunIndex) residentBytes() int64 {
	n := int64(cap(ix.delta.recs)+cap(ix.delta.dups))*52 + int64(cap(ix.delta.tbl))*4 + int64(ix.delta.filter.bytes())
	for _, r := range ix.runs {
		n += r.residentBytes()
	}
	return n
}

// lookup returns the primary live location: the first live row of the
// oldest run that holds the digest, else the delta's. (The fixture uses one
// tier; the engine's cross-level rule prefers the hottest tier first.)
func (ix *df18RunIndex) lookup(sum [32]byte) (packLoc, bool, error) {
	var buf [4]locRec
	for _, r := range ix.runs {
		rows, err := r.find(&sum, buf[:0])
		if err != nil {
			return packLoc{}, false, err
		}
		for k := range rows {
			if !ix.gone[rows[k].packIdx()] {
				return rows[k].loc(), true, nil
			}
		}
	}
	if rec := ix.delta.find(&sum); rec != nil {
		if !ix.gone[rec.packIdx()] {
			return rec.loc(), true, nil
		}
		for _, d := range ix.delta.dupsOf(&sum) {
			if !ix.gone[d.packIdx()] {
				return d.loc(), true, nil
			}
		}
	}
	return packLoc{}, false, nil
}

func (ix *df18RunIndex) rowsRead() int64 {
	var n int64
	for _, r := range ix.runs {
		n += r.rowsRead.Load()
	}
	return n
}
