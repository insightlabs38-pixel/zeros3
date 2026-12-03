//go:build f16ot

package main

// F16 OT-1: an experimental object-table storage engine (research prototype, not engine code).
//
// Architecture (see ../ARCHITECTURES.md for the full specification):
//
//   - One sorted keyspace holds every durable fact: namespace versions ("n" bucket 0 key) and the
//     content index of separated large-object chunks ("c" sha256). There is no manifest file, no
//     separate visibility journal record per object and no separate locator: an object version is
//     one row.
//   - Mutations are appended to a write-ahead log (checked records, one fsync per commit group),
//     applied to an in-memory table, and flushed into immutable run files. A run holds the rows in
//     key order (meta section: small blocks, front-coded keys) and the small object bodies in the
//     same key order (value section: blocks of up to 64 KiB coded together, exact duplicates
//     stored once per run). Large objects (> inline threshold) are CDC-chunked into content-
//     addressed blob files written once and indexed by "c" rows (WiscKey-style separation).
//   - CURRENT names one MANIFEST (SHA-256 checked) that lists the live runs (with the SHA-256 of
//     each run's index tail), the blob files and the log sequence number the runs cover. Publishing
//     a MANIFEST is the only commit point for flush, compaction and blob reclamation; files not
//     named by the published manifest are deleted at open.
//   - Trust chain on read: CURRENT -> MANIFEST sha256 -> run tail sha256 -> per-block stored
//     sha256 -> row -> object sha256 (inline) or chunk sha256 (separated) -> object sha256.
//   - Compaction merges all runs, keeps every version the retention policy keeps, recomputes the
//     live chunk set from the kept rows, drops unreferenced chunk rows and rewrites blob files
//     whose live fraction is below a threshold.
//
// Codecs: value and meta blocks use raw, DEFLATE-6 (compress/flate) or the engine's LZRC coder
// (section 4b2) so codec effects can be held equal against the engine's own packs.

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	otRunMagic    = "F16R"
	otRunFooter   = "F16F"
	otBlobMagic   = "F16B"
	otWalMagic    = "F16W"
	otVersion     = uint16(1)
	otHeaderSize  = 16
	otFooterSize  = 96
	otBlobRecHdr  = 44 // sha256 32 | logical u32 | stored u32 | codec u8 | reserved 3
	otWalRecHdr   = 8  // len u32 | crc32c u32
	otMaxWalRec   = 64 << 20
	otCodecRaw    = byte(0)
	otCodecFlate  = byte(1)
	otCodecLZRC   = byte(6)
	otCodecFlateD = byte(2) // DEFLATE primed with the run dictionary
	otCodecLZRCD  = byte(7) // LZRC primed with the run dictionary and its model
	otKindNS      = byte('n')
	otKindChunk   = byte('c')
	otFlagTomb    = 1
	otFlagInline  = 2
	otFlagChunked = 4
	otFlagDirect  = 8 // run row: inline body is its own coded record (off, stored, codec in the row)
)

var otCastagnoli = crc32.MakeTable(crc32.Castagnoli)

var errOTCorrupt = errors.New("ot: corrupt")
var errOTNotFound = errors.New("ot: not found")

// otOptions are the prototype's knobs (all persisted choices are recorded in each file's header
// or row, so a store can be reopened with other options).
type otOptions struct {
	InlineMax   int   // objects up to this size are stored inline in run value sections
	ValueBlock  int   // logical bytes per value block; 0 = direct records (OT-1b, see otFlagDirect)
	MetaBlock   int   // logical bytes per meta block
	Codec       byte  // value and meta block codec (and blob chunk codec)
	Dict        bool  // value blocks of a run share a sampled 32 KiB dictionary (as the engine's packs)
	MemFlush    int64 // flush the in-memory table at this many bytes of rows+values
	BlobTarget  int64 // roll blob files at this size
	BloomBits   int   // bits per key
	GCLiveRatio float64
	KeepLog     bool // keep flushed WAL files (as an audit log) instead of deleting them
	NoSync      bool // tests only: skip fsync (never used for measurements)
}

func otDefaults() otOptions {
	return otOptions{InlineMax: 64 << 10, ValueBlock: 64 << 10, MetaBlock: 8 << 10, Codec: otCodecFlate,
		MemFlush: 32 << 20, BlobTarget: 64 << 20, BloomBits: 10, GCLiveRatio: 0.5}
}

// otRow is one row of the keyspace. For namespace rows it is one object version; for chunk rows
// it locates one separated chunk.
type otRow struct {
	key   []byte // kind + body
	seq   uint64
	flags byte
	// namespace
	size   int64
	mtime  int64 // unix ms
	sha    [32]byte
	md5    [16]byte
	ctype  string
	meta   []metadataKV
	chunks []otChunkRef // separated large object
	value  []byte       // inline body (memtable and WAL), nil when not loaded
	vblk   int          // run: value block index of the inline body
	voff   int          // run: offset in the decoded value block
	// chunk rows
	blob    uint64
	boff    int64
	stored  uint32
	logical uint32
	codec   byte
}

type otChunkRef struct {
	sha [32]byte
	n   uint32
}

func otNSKey(bucket, key string) []byte {
	b := make([]byte, 0, 2+len(bucket)+len(key))
	b = append(b, otKindNS)
	b = append(b, bucket...)
	b = append(b, 0)
	return append(b, key...)
}

func otChunkKey(sum [32]byte) []byte { return append([]byte{otKindChunk}, sum[:]...) }

// otRowLess orders rows by key, then newest version first.
func otRowLess(a, b *otRow) int {
	if c := bytes.Compare(a.key, b.key); c != 0 {
		return c
	}
	switch {
	case a.seq > b.seq:
		return -1
	case a.seq < b.seq:
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- row encoding

// otEncodeRow appends a row: key (front-coded against prev), seq, flags and the kind's fields.
// inlineLoc selects the run form (value block + offset) or the WAL form (the body itself).
func otEncodeRow(dst []byte, prev []byte, r *otRow, inlineBody bool) []byte {
	shared := 0
	for shared < len(prev) && shared < len(r.key) && prev[shared] == r.key[shared] {
		shared++
	}
	dst = binary.AppendUvarint(dst, uint64(shared))
	dst = binary.AppendUvarint(dst, uint64(len(r.key)-shared))
	dst = append(dst, r.key[shared:]...)
	dst = binary.AppendUvarint(dst, r.seq)
	dst = append(dst, r.flags)
	if r.key[0] == otKindChunk {
		dst = binary.AppendUvarint(dst, r.blob)
		dst = binary.AppendUvarint(dst, uint64(r.boff))
		dst = binary.AppendUvarint(dst, uint64(r.stored))
		dst = binary.AppendUvarint(dst, uint64(r.logical))
		return append(dst, r.codec)
	}
	dst = binary.AppendVarint(dst, r.mtime)
	if r.flags&otFlagTomb != 0 {
		return dst
	}
	dst = binary.AppendUvarint(dst, uint64(r.size))
	dst = append(dst, r.sha[:]...)
	dst = append(dst, r.md5[:]...)
	dst = binary.AppendUvarint(dst, uint64(len(r.ctype)))
	dst = append(dst, r.ctype...)
	dst = binary.AppendUvarint(dst, uint64(len(r.meta)))
	for _, kv := range r.meta {
		dst = binary.AppendUvarint(dst, uint64(len(kv.Key)))
		dst = append(dst, kv.Key...)
		dst = binary.AppendUvarint(dst, uint64(len(kv.Value)))
		dst = append(dst, kv.Value...)
	}
	switch {
	case r.flags&otFlagInline != 0 && inlineBody:
		dst = append(dst, r.value...) // length is size
	case r.flags&otFlagInline != 0 && r.flags&otFlagDirect != 0:
		dst = binary.AppendUvarint(dst, uint64(r.boff))
		dst = binary.AppendUvarint(dst, uint64(r.stored))
		dst = append(dst, r.codec)
	case r.flags&otFlagInline != 0:
		dst = binary.AppendUvarint(dst, uint64(r.vblk))
		dst = binary.AppendUvarint(dst, uint64(r.voff))
	case r.flags&otFlagChunked != 0:
		dst = binary.AppendUvarint(dst, uint64(len(r.chunks)))
		for _, c := range r.chunks {
			dst = append(dst, c.sha[:]...)
			dst = binary.AppendUvarint(dst, uint64(c.n))
		}
	}
	return dst
}

type otReader struct {
	b   []byte
	err bool
}

func (d *otReader) uv() uint64 {
	v, n := binary.Uvarint(d.b)
	if n <= 0 {
		d.err = true
		d.b = nil
		return 0
	}
	d.b = d.b[n:]
	return v
}

func (d *otReader) sv() int64 {
	v, n := binary.Varint(d.b)
	if n <= 0 {
		d.err = true
		d.b = nil
		return 0
	}
	d.b = d.b[n:]
	return v
}

func (d *otReader) take(n uint64) []byte {
	if n > uint64(len(d.b)) {
		d.err = true
		d.b = nil
		return nil
	}
	v := d.b[:n]
	d.b = d.b[n:]
	return v
}

func (d *otReader) byte1() byte {
	v := d.take(1)
	if v == nil {
		return 0
	}
	return v[0]
}

func otDecodeRow(d *otReader, prev []byte, inlineBody bool) (*otRow, error) {
	shared := d.uv()
	suffix := d.uv()
	if d.err || shared > uint64(len(prev)) || suffix > 1<<20 {
		return nil, errOTCorrupt
	}
	r := &otRow{}
	r.key = make([]byte, 0, shared+suffix)
	r.key = append(r.key, prev[:shared]...)
	r.key = append(r.key, d.take(suffix)...)
	r.seq = d.uv()
	r.flags = d.byte1()
	if d.err || len(r.key) == 0 {
		return nil, errOTCorrupt
	}
	switch r.key[0] {
	case otKindChunk:
		if len(r.key) != 33 {
			return nil, errOTCorrupt
		}
		r.blob, r.boff = d.uv(), int64(d.uv())
		r.stored, r.logical = uint32(d.uv()), uint32(d.uv())
		r.codec = d.byte1()
	case otKindNS:
		r.mtime = d.sv()
		if r.flags&otFlagTomb != 0 {
			break
		}
		r.size = int64(d.uv())
		copy(r.sha[:], d.take(32))
		copy(r.md5[:], d.take(16))
		r.ctype = string(d.take(d.uv()))
		nm := d.uv()
		if nm > 1<<16 {
			return nil, errOTCorrupt
		}
		for range nm {
			k := string(d.take(d.uv()))
			v := string(d.take(d.uv()))
			r.meta = append(r.meta, metadataKV{Key: k, Value: v})
		}
		switch {
		case r.flags&otFlagInline != 0 && inlineBody:
			if r.size < 0 || r.size > otMaxWalRec {
				return nil, errOTCorrupt
			}
			r.value = slices.Clone(d.take(uint64(r.size)))
		case r.flags&otFlagInline != 0 && r.flags&otFlagDirect != 0:
			r.boff, r.stored = int64(d.uv()), uint32(d.uv())
			if x := d.take(1); x != nil {
				r.codec = x[0]
			}
		case r.flags&otFlagInline != 0:
			r.vblk, r.voff = int(d.uv()), int(d.uv())
		case r.flags&otFlagChunked != 0:
			nc := d.uv()
			if nc > 1<<24 {
				return nil, errOTCorrupt
			}
			r.chunks = make([]otChunkRef, nc)
			for i := range r.chunks {
				copy(r.chunks[i].sha[:], d.take(32))
				r.chunks[i].n = uint32(d.uv())
			}
		default:
			return nil, errOTCorrupt
		}
	default:
		return nil, errOTCorrupt
	}
	if d.err {
		return nil, errOTCorrupt
	}
	return r, nil
}

// ---------------------------------------------------------------- codecs

var otFlatePool = sync.Pool{New: func() any { w, _ := flate.NewWriter(io.Discard, 6); return w }}
var otLZRCPool = sync.Pool{New: func() any { return newLZRCEncoder() }}

func otEncode(codec byte, src []byte) (byte, []byte) {
	switch codec {
	case otCodecFlate:
		var buf bytes.Buffer
		w := otFlatePool.Get().(*flate.Writer)
		w.Reset(&buf)
		w.Write(src)
		w.Close()
		otFlatePool.Put(w)
		if buf.Len() < len(src) {
			return otCodecFlate, buf.Bytes()
		}
	case otCodecLZRC:
		if len(src) > 0 {
			e := otLZRCPool.Get().(*lzrcEncoder)
			e.setDict(nil, nil)
			out, ok := e.encodeBlock(nil, src, len(src)-1)
			otLZRCPool.Put(e)
			if ok {
				return otCodecLZRC, slices.Clone(out)
			}
		}
	}
	return otCodecRaw, slices.Clone(src)
}

// otDict is a run's value dictionary: its bytes and, for LZRC, the model left by decoding its
// stored stream from a reset model (the engine's native pack dictionary rule).
type otDict struct {
	data   []byte
	model  *lzrcModel
	stream []byte
}

// otMakeDict samples a dictionary from distinct inline values with the engine's trainer.
func otMakeDict(rows []*otRow) *otDict {
	var recs [][]byte
	seen := map[[32]byte]bool{}
	for _, r := range rows {
		if r.flags&otFlagInline != 0 && r.flags&otFlagTomb == 0 && !seen[r.sha] && len(r.value) > 0 {
			seen[r.sha] = true
			recs = append(recs, r.value)
		}
	}
	if len(recs) > packDictRecords {
		thin := make([][]byte, packDictRecords)
		for i := range thin {
			thin[i] = recs[i*len(recs)/packDictRecords]
		}
		recs = thin
	}
	data := trainPackDict(recs)
	if data == nil {
		return nil
	}
	stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1)
	if !ok {
		return nil
	}
	return otLoadDict(slices.Clone(stream), len(data))
}

func otLoadDict(stream []byte, logical int) *otDict {
	m := new(lzrcModel)
	m.reset()
	win := make([]byte, logical)
	if lzrcDecode(win, 0, stream, m) != nil {
		return nil
	}
	return &otDict{data: win, model: m, stream: stream}
}

// otDictCoder encodes blocks against one dictionary (one per run writer).
type otDictCoder struct {
	d  *otDict
	lz *lzrcEncoder
	fw *flate.Writer
}

func (c *otDictCoder) encode(codec byte, src []byte) (byte, []byte) {
	switch {
	case c == nil || c.d == nil || len(src) == 0:
	case codec == otCodecLZRC:
		if c.lz == nil {
			c.lz = newLZRCEncoder()
			c.lz.setDict(c.d.data, c.d.model)
		}
		out, ok := c.lz.encodeBlock(nil, src, len(src)-1)
		if ok {
			return otCodecLZRCD, slices.Clone(out)
		}
		return otCodecRaw, slices.Clone(src)
	case codec == otCodecFlate:
		var buf bytes.Buffer
		if c.fw == nil {
			c.fw, _ = flate.NewWriterDict(&buf, 6, c.d.data)
		} else {
			c.fw.Reset(&buf)
		}
		c.fw.Write(src)
		c.fw.Close()
		if buf.Len() < len(src) {
			return otCodecFlateD, buf.Bytes()
		}
		return otCodecRaw, slices.Clone(src)
	}
	return otEncode(codec, src)
}

func otDecodeDict(codec byte, src []byte, logical int, d *otDict) ([]byte, error) {
	switch codec {
	case otCodecLZRCD, otCodecFlateD:
		if d == nil {
			return nil, fmt.Errorf("%w: dictionary block without a run dictionary", errOTCorrupt)
		}
	default:
		return otDecode(codec, src, logical)
	}
	if codec == otCodecFlateD {
		r := flate.NewReaderDict(bytes.NewReader(src), d.data)
		out := make([]byte, logical)
		if _, err := io.ReadFull(r, out); err != nil {
			return nil, errOTCorrupt
		}
		var one [1]byte
		if n, _ := r.Read(one[:]); n != 0 {
			return nil, errOTCorrupt
		}
		return out, nil
	}
	win := make([]byte, len(d.data)+logical)
	copy(win, d.data)
	m := *d.model
	if err := lzrcDecode(win, len(d.data), src, &m); err != nil {
		return nil, errOTCorrupt
	}
	return win[len(d.data):], nil
}

func otDecode(codec byte, src []byte, logical int) ([]byte, error) {
	switch codec {
	case otCodecRaw:
		if len(src) != logical {
			return nil, errOTCorrupt
		}
		return src, nil
	case otCodecFlate:
		r := flate.NewReader(bytes.NewReader(src))
		out := make([]byte, logical)
		if _, err := io.ReadFull(r, out); err != nil {
			return nil, errOTCorrupt
		}
		var one [1]byte
		if n, _ := r.Read(one[:]); n != 0 {
			return nil, errOTCorrupt
		}
		return out, nil
	case otCodecLZRC:
		out := make([]byte, logical)
		var m lzrcModel
		m.reset()
		if err := lzrcDecode(out, 0, src, &m); err != nil {
			return nil, errOTCorrupt
		}
		return out, nil
	}
	return nil, errOTCorrupt
}

// ---------------------------------------------------------------- bloom filter

func otBloomHashes(key []byte) (uint64, uint64) {
	s := sha256.Sum256(key)
	return binary.LittleEndian.Uint64(s[:8]), binary.LittleEndian.Uint64(s[8:16]) | 1
}

func otBloomBuild(keys [][]byte, bitsPerKey int) []byte {
	nbits := len(keys) * bitsPerKey
	if nbits < 64 {
		nbits = 64
	}
	k := max(1, int(float64(bitsPerKey)*0.69))
	out := make([]byte, 1+(nbits+7)/8)
	out[0] = byte(k)
	bits := out[1:]
	m := uint64(len(bits) * 8)
	for _, key := range keys {
		h1, h2 := otBloomHashes(key)
		for i := range k {
			p := (h1 + uint64(i)*h2) % m
			bits[p/8] |= 1 << (p % 8)
		}
	}
	return out
}

func otBloomMay(bloom []byte, key []byte) bool {
	if len(bloom) < 2 {
		return true
	}
	k := int(bloom[0])
	bits := bloom[1:]
	m := uint64(len(bits) * 8)
	h1, h2 := otBloomHashes(key)
	for i := range k {
		p := (h1 + uint64(i)*h2) % m
		if bits[p/8]&(1<<(p%8)) == 0 {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- run files

type otBlockRef struct {
	off     int64
	stored  uint32
	logical uint32
	codec   byte
	sha     [32]byte
	first   []byte // meta blocks: first and last key
	last    []byte
	rows    uint32
}

// otRun is an open immutable run: its index and bloom filter are resident; blocks are read on
// demand and authenticated by their stored SHA-256.
type otRun struct {
	no     uint64
	path   string
	f      *os.File
	size   int64
	vals   []otBlockRef
	metas  []otBlockRef
	bloom  []byte
	minSeq uint64
	maxSeq uint64
	tail   [32]byte // sha256 of index || bloom || footer[:64]
	rows   int
	vbytes int64 // stored value-section bytes
	vstart int64 // value section [vstart, vend)
	vend   int64
	mbytes int64 // stored meta-section bytes
	dict   *otDict
	dref   []otBlockRef
}

func otRunName(no uint64) string  { return fmt.Sprintf("run-%08d.ot", no) }
func otBlobName(no uint64) string { return fmt.Sprintf("blob-%08d.ob", no) }
func otWalName(no uint64) string  { return fmt.Sprintf("wal-%08d.log", no) }

func otWriteHeader(magic string) []byte {
	h := make([]byte, otHeaderSize)
	copy(h, magic)
	binary.LittleEndian.PutUint16(h[4:], otVersion)
	return h
}

func otAppendBlockRef(dst []byte, b *otBlockRef, meta bool) []byte {
	dst = binary.LittleEndian.AppendUint64(dst, uint64(b.off))
	dst = binary.LittleEndian.AppendUint32(dst, b.stored)
	dst = binary.LittleEndian.AppendUint32(dst, b.logical)
	dst = append(dst, b.codec)
	dst = append(dst, b.sha[:]...)
	if meta {
		dst = binary.AppendUvarint(dst, uint64(len(b.first)))
		dst = append(dst, b.first...)
		dst = binary.AppendUvarint(dst, uint64(len(b.last)))
		dst = append(dst, b.last...)
		dst = binary.LittleEndian.AppendUint32(dst, b.rows)
	}
	return dst
}

// otRunWriter builds a run from rows in key order. Inline values must be loaded (row.value).
type otRunWriter struct {
	opt      otOptions
	f        *os.File
	path     string
	off      int64
	vals     []otBlockRef
	metas    []otBlockRef
	vbuf     []byte
	vdedup   map[[32]byte][2]int // sha -> (block, offset) of an identical body in this run
	ddedup   map[[32]byte]otRow  // direct mode: sha -> row holding the record location
	rows     []*otRow
	keys     [][]byte
	minSeq   uint64
	maxSeq   uint64
	stats    otRunStats
	lastBody []byte
	dc       *otDictCoder
	dref     []otBlockRef
}

type otRunStats struct {
	Rows, NSRows, ChunkRows, Inline, InlineDup int
	ValueLogical, ValueStored, MetaLogical     int64
	MetaStored, IndexBytes, BloomBytes         int64
	DictBytes                                  int64
}

func otNewRunWriter(path string, opt otOptions, d *otDict) (*otRunWriter, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	w := &otRunWriter{opt: opt, f: f, path: path, vdedup: map[[32]byte][2]int{}, ddedup: map[[32]byte]otRow{}, minSeq: ^uint64(0)}
	if _, err := f.Write(otWriteHeader(otRunMagic)); err != nil {
		f.Close()
		return nil, err
	}
	w.off = otHeaderSize
	if d != nil {
		// the dictionary is stored once, as its LZRC stream, ahead of the value section
		if _, err := f.Write(d.stream); err != nil {
			f.Close()
			return nil, err
		}
		w.dref = []otBlockRef{{off: w.off, stored: uint32(len(d.stream)), logical: uint32(len(d.data)), codec: otCodecLZRC, sha: sha256.Sum256(d.stream)}}
		w.off += int64(len(d.stream))
		w.stats.DictBytes = int64(len(d.stream))
		w.dc = &otDictCoder{d: d}
	}
	return w, nil
}

func (w *otRunWriter) writeBlock(logical []byte, refs *[]otBlockRef) error {
	codec, stored := otEncode(w.opt.Codec, logical)
	if w.dc != nil && refs == &w.vals {
		codec, stored = w.dc.encode(w.opt.Codec, logical)
	}
	b := otBlockRef{off: w.off, stored: uint32(len(stored)), logical: uint32(len(logical)), codec: codec, sha: sha256.Sum256(stored)}
	if _, err := w.f.Write(stored); err != nil {
		return err
	}
	w.off += int64(len(stored))
	*refs = append(*refs, b)
	return nil
}

func (w *otRunWriter) flushValues() error {
	if len(w.vbuf) == 0 {
		return nil
	}
	w.stats.ValueLogical += int64(len(w.vbuf))
	err := w.writeBlock(w.vbuf, &w.vals)
	w.vbuf = w.vbuf[:0]
	return err
}

// add appends one row (rows must arrive in otRowLess order).
func (w *otRunWriter) add(r *otRow) error {
	c := *r
	c.flags &^= otFlagDirect
	if c.flags&otFlagInline != 0 && c.flags&otFlagTomb == 0 && w.opt.ValueBlock == 0 {
		// direct record: no value index entry; the row carries the location and the object
		// SHA-256 in the row (authenticated by its meta block) verifies the decoded body
		c.flags |= otFlagDirect
		if loc, ok := w.ddedup[c.sha]; ok {
			c.boff, c.stored, c.codec = loc.boff, loc.stored, loc.codec
			w.stats.InlineDup++
		} else {
			codec, stored := otEncode(w.opt.Codec, c.value)
			if w.dc != nil {
				codec, stored = w.dc.encode(w.opt.Codec, c.value)
			}
			if _, err := w.f.Write(stored); err != nil {
				return err
			}
			c.boff, c.stored, c.codec = w.off, uint32(len(stored)), codec
			w.off += int64(len(stored))
			w.ddedup[c.sha] = otRow{boff: c.boff, stored: c.stored, codec: c.codec}
			w.stats.Inline++
			w.stats.ValueLogical += int64(len(c.value))
		}
		c.value = nil
	} else if c.flags&otFlagInline != 0 && c.flags&otFlagTomb == 0 {
		if loc, ok := w.vdedup[c.sha]; ok {
			c.vblk, c.voff = loc[0], loc[1]
			w.stats.InlineDup++
		} else {
			if len(w.vbuf) > 0 && len(w.vbuf)+len(c.value) > w.opt.ValueBlock {
				if err := w.flushValues(); err != nil {
					return err
				}
			}
			c.vblk, c.voff = len(w.vals), len(w.vbuf)
			w.vbuf = append(w.vbuf, c.value...)
			w.vdedup[c.sha] = [2]int{c.vblk, c.voff}
			w.stats.Inline++
		}
		c.value = nil
	}
	w.rows = append(w.rows, &c)
	w.minSeq = min(w.minSeq, c.seq)
	w.maxSeq = max(w.maxSeq, c.seq)
	w.stats.Rows++
	if c.key[0] == otKindNS {
		w.stats.NSRows++
	} else {
		w.stats.ChunkRows++
	}
	return nil
}

// finish writes the meta section, index, bloom filter and footer, syncs and closes the file.
func (w *otRunWriter) finish() (*otRun, error) {
	if err := w.flushValues(); err != nil {
		return nil, err
	}
	w.stats.ValueStored = w.off - otHeaderSize - w.stats.DictBytes
	var mbuf, prev []byte
	var first []byte
	var nrows uint32
	var lastKey []byte
	flushMeta := func() error {
		if nrows == 0 {
			return nil
		}
		w.stats.MetaLogical += int64(len(mbuf))
		if err := w.writeBlock(mbuf, &w.metas); err != nil {
			return err
		}
		m := &w.metas[len(w.metas)-1]
		m.first, m.last, m.rows = first, lastKey, nrows
		mbuf, prev, first, nrows = mbuf[:0], nil, nil, 0
		return nil
	}
	keys := w.keys[:0]
	for _, r := range w.rows {
		// a key's versions never span meta blocks: lookups read one block per run
		sameKey := lastKey != nil && bytes.Equal(lastKey, r.key)
		if !sameKey && len(mbuf) >= w.opt.MetaBlock {
			if err := flushMeta(); err != nil {
				return nil, err
			}
		}
		if nrows == 0 {
			first = r.key
		}
		mbuf = otEncodeRow(mbuf, prev, r, false)
		prev, lastKey = r.key, r.key
		nrows++
		if !sameKey {
			keys = append(keys, r.key)
		}
	}
	if err := flushMeta(); err != nil {
		return nil, err
	}
	w.stats.MetaStored = w.off - otHeaderSize - w.stats.ValueStored - w.stats.DictBytes
	idxOff := w.off
	var idx []byte
	idx = binary.AppendUvarint(idx, uint64(len(w.vals)))
	for i := range w.vals {
		idx = otAppendBlockRef(idx, &w.vals[i], false)
	}
	idx = binary.AppendUvarint(idx, uint64(len(w.metas)))
	for i := range w.metas {
		idx = otAppendBlockRef(idx, &w.metas[i], true)
	}
	idx = binary.AppendUvarint(idx, uint64(len(w.dref)))
	for i := range w.dref {
		idx = otAppendBlockRef(idx, &w.dref[i], false)
	}
	bloom := otBloomBuild(keys, w.opt.BloomBits)
	ft := make([]byte, otFooterSize)
	copy(ft, otRunFooter)
	binary.LittleEndian.PutUint16(ft[4:], otVersion)
	binary.LittleEndian.PutUint64(ft[8:], uint64(idxOff))
	binary.LittleEndian.PutUint32(ft[16:], uint32(len(idx)))
	binary.LittleEndian.PutUint32(ft[20:], uint32(len(bloom)))
	binary.LittleEndian.PutUint64(ft[24:], w.minSeq)
	binary.LittleEndian.PutUint64(ft[32:], w.maxSeq)
	binary.LittleEndian.PutUint64(ft[40:], uint64(len(w.rows)))
	h := sha256.New()
	h.Write(idx)
	h.Write(bloom)
	h.Write(ft[:64])
	copy(ft[64:], h.Sum(nil))
	w.stats.IndexBytes, w.stats.BloomBytes = int64(len(idx)), int64(len(bloom))
	for _, b := range [][]byte{idx, bloom, ft} {
		if _, err := w.f.Write(b); err != nil {
			return nil, err
		}
	}
	if !w.opt.NoSync {
		if err := w.f.Sync(); err != nil {
			return nil, err
		}
	}
	if err := w.f.Close(); err != nil {
		return nil, err
	}
	return nil, nil
}

func (w *otRunWriter) abort() { w.f.Close(); os.Remove(w.path) }

// otOpenRun reads and authenticates a run's index tail against the sha256 the manifest holds.
func otOpenRun(path string, no uint64, want [32]byte) (*otRun, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	hdr := make([]byte, otHeaderSize)
	if err != nil || st.Size() < otHeaderSize+otFooterSize {
		f.Close()
		return nil, fmt.Errorf("%w: run %d too short", errOTCorrupt, no)
	}
	if _, err := f.ReadAt(hdr, 0); err != nil || string(hdr[:4]) != otRunMagic || binary.LittleEndian.Uint16(hdr[4:]) != otVersion {
		f.Close()
		return nil, fmt.Errorf("%w: run %d header", errOTCorrupt, no)
	}
	ft := make([]byte, otFooterSize)
	if _, err := f.ReadAt(ft, st.Size()-otFooterSize); err != nil || string(ft[:4]) != otRunFooter {
		f.Close()
		return nil, fmt.Errorf("%w: run %d footer", errOTCorrupt, no)
	}
	idxOff := int64(binary.LittleEndian.Uint64(ft[8:]))
	idxLen := int64(binary.LittleEndian.Uint32(ft[16:]))
	bloomLen := int64(binary.LittleEndian.Uint32(ft[20:]))
	if idxOff < otHeaderSize || idxOff+idxLen+bloomLen+otFooterSize != st.Size() {
		f.Close()
		return nil, fmt.Errorf("%w: run %d layout", errOTCorrupt, no)
	}
	tail := make([]byte, idxLen+bloomLen)
	if _, err := f.ReadAt(tail, idxOff); err != nil {
		f.Close()
		return nil, err
	}
	h := sha256.New()
	h.Write(tail)
	h.Write(ft[:64])
	var got [32]byte
	copy(got[:], h.Sum(nil))
	if got != want || !bytes.Equal(got[:], ft[64:]) {
		f.Close()
		return nil, fmt.Errorf("%w: run %d tail digest", errOTCorrupt, no)
	}
	r := &otRun{no: no, path: path, f: f, size: st.Size(), tail: got,
		minSeq: binary.LittleEndian.Uint64(ft[24:]), maxSeq: binary.LittleEndian.Uint64(ft[32:]),
		rows: int(binary.LittleEndian.Uint64(ft[40:]))}
	d := &otReader{b: tail[:idxLen]}
	readRefs := func(meta bool) []otBlockRef {
		n := d.uv()
		if n > 1<<24 {
			d.err = true
			return nil
		}
		out := make([]otBlockRef, n)
		for i := range out {
			b := &out[i]
			x := d.take(8 + 4 + 4 + 1 + 32)
			if x == nil {
				return nil
			}
			b.off = int64(binary.LittleEndian.Uint64(x))
			b.stored = binary.LittleEndian.Uint32(x[8:])
			b.logical = binary.LittleEndian.Uint32(x[12:])
			b.codec = x[16]
			copy(b.sha[:], x[17:49])
			if meta {
				b.first = slices.Clone(d.take(d.uv()))
				b.last = slices.Clone(d.take(d.uv()))
				x := d.take(4)
				if x != nil {
					b.rows = binary.LittleEndian.Uint32(x)
				}
			}
			if b.off < otHeaderSize || b.off+int64(b.stored) > idxOff {
				d.err = true
			}
		}
		return out
	}
	r.vals = readRefs(false)
	r.metas = readRefs(true)
	r.dref = readRefs(false)
	if d.err || len(d.b) != 0 || len(r.dref) > 1 {
		f.Close()
		return nil, fmt.Errorf("%w: run %d index", errOTCorrupt, no)
	}
	r.bloom = tail[idxLen:]
	if len(r.dref) == 1 {
		b := r.dref[0]
		buf := make([]byte, b.stored)
		if _, err := f.ReadAt(buf, b.off); err != nil || sha256.Sum256(buf) != b.sha {
			f.Close()
			return nil, fmt.Errorf("%w: run %d dictionary", errOTCorrupt, no)
		}
		if r.dict = otLoadDict(buf, int(b.logical)); r.dict == nil {
			f.Close()
			return nil, fmt.Errorf("%w: run %d dictionary stream", errOTCorrupt, no)
		}
	}
	r.vstart = otHeaderSize
	for _, b := range r.dref {
		r.vstart += int64(b.stored)
	}
	r.vend = idxOff
	if len(r.metas) > 0 {
		r.vend = r.metas[0].off
	}
	for _, b := range r.vals {
		r.vbytes += int64(b.stored)
	}
	if len(r.vals) == 0 {
		r.vbytes = r.vend - r.vstart
	}
	for _, b := range r.metas {
		r.mbytes += int64(b.stored)
	}
	return r, nil
}

// readDirect reads and decodes a direct inline record; the caller checks the object SHA-256.
func (r *otRun) readDirect(row *otRow) ([]byte, error) {
	if row.boff < r.vstart || row.boff+int64(row.stored) > r.vend || row.size > otMaxWalRec {
		return nil, fmt.Errorf("%w: run %d direct record bounds", errOTCorrupt, r.no)
	}
	buf := make([]byte, row.stored)
	if _, err := r.f.ReadAt(buf, row.boff); err != nil {
		return nil, err
	}
	v, err := otDecodeDict(row.codec, buf, int(row.size), r.dict)
	if err != nil || len(v) != int(row.size) {
		return nil, fmt.Errorf("%w: run %d direct record at %d", errOTCorrupt, r.no, row.boff)
	}
	return v, nil
}

func (r *otRun) readBlock(b *otBlockRef) ([]byte, error) {
	buf := make([]byte, b.stored)
	if _, err := r.f.ReadAt(buf, b.off); err != nil {
		return nil, err
	}
	if sha256.Sum256(buf) != b.sha {
		return nil, fmt.Errorf("%w: run %d block at %d", errOTCorrupt, r.no, b.off)
	}
	return otDecodeDict(b.codec, buf, int(b.logical), r.dict)
}

// metaFor returns the index of the meta block that may hold key (or -1).
func (r *otRun) metaFor(key []byte) int {
	i := sort.Search(len(r.metas), func(i int) bool { return bytes.Compare(r.metas[i].last, key) >= 0 })
	if i == len(r.metas) || bytes.Compare(r.metas[i].first, key) > 0 {
		return -1
	}
	return i
}

func otDecodeMeta(block []byte) ([]*otRow, error) {
	d := &otReader{b: block}
	var rows []*otRow
	var prev []byte
	for len(d.b) > 0 {
		r, err := otDecodeRow(d, prev, false)
		if err != nil {
			return nil, err
		}
		rows = append(rows, r)
		prev = r.key
	}
	return rows, nil
}

// ---------------------------------------------------------------- manifest

type otManifestRun struct {
	No    uint64 `json:"no"`
	Tail  string `json:"tail_sha256"`
	Size  int64  `json:"size"`
	Rows  int    `json:"rows"`
	MaxSq uint64 `json:"max_seq"`
}

type otManifestBlob struct {
	No   uint64 `json:"no"`
	Size int64  `json:"size"` // bytes covered by durable records when the manifest was written
}

type otManifest struct {
	Version  int              `json:"version"`
	StoreID  string           `json:"store_id"`
	Gen      uint64           `json:"generation"`
	NextFile uint64           `json:"next_file"`
	LastSeq  uint64           `json:"last_seq"` // every mutation with seq <= LastSeq is in the runs
	Runs     []otManifestRun  `json:"runs"`     // newest first
	Blobs    []otManifestBlob `json:"blobs"`
	Buckets  []string         `json:"buckets"`
	Wals     []uint64         `json:"wals"` // WAL files that may hold seq > LastSeq (replay order)
	Archived []uint64         `json:"archived_wals,omitempty"`
}

// ---------------------------------------------------------------- the store

type otStore struct {
	dir string
	opt otOptions

	mu       sync.Mutex
	man      otManifest
	runs     []*otRun // newest first
	mem      map[string][]*otRow
	memBytes int64
	memCh    map[[32]byte]*otRow // chunk rows not yet flushed
	buckets  map[string]bool
	seq      uint64

	wal      *os.File
	walNo    uint64
	walSize  int64
	blob     *os.File
	blobNo   uint64
	blobSize int64
	blobFDs  map[uint64]*os.File

	// group commit
	gmu     sync.Mutex
	gcond   *sync.Cond
	pending []*otCommit
	leading bool

	cmu sync.RWMutex // Put holds it shared from blob append to commit; Compact holds it exclusively

	metaCache *otCache
	valCache  *otCache
	closed    bool

	// counters
	Fsyncs, WalBytes, RunBytes, BlobBytes, ManifestBytes int64
	Flushes, Compactions                                 int
	hook                                                 func(string) error // crash-injection seam
	lastRunStats                                         otRunStats
}

type otCommit struct {
	rows []*otRow
	done chan error
}

// otCache is a small byte-bounded LRU of decoded blocks (disposable).
type otCache struct {
	mu    sync.Mutex
	limit int64
	used  int64
	m     map[string]*otCacheEnt
	clock uint64
}

type otCacheEnt struct {
	v    any
	n    int64
	tick uint64
}

func newOTCache(limit int64) *otCache { return &otCache{limit: limit, m: map[string]*otCacheEnt{}} }

func (c *otCache) get(k string) (any, bool) {
	if c == nil || c.limit <= 0 {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if ok {
		c.clock++
		e.tick = c.clock
		return e.v, true
	}
	return nil, false
}

func (c *otCache) put(k string, v any, n int64) {
	if c == nil || c.limit <= 0 || n > c.limit/4 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.m[k]; ok {
		return
	}
	for c.used+n > c.limit {
		var vk string
		var vt uint64 = ^uint64(0)
		for k2, e := range c.m {
			if e.tick < vt {
				vk, vt = k2, e.tick
			}
		}
		c.used -= c.m[vk].n
		delete(c.m, vk)
	}
	c.clock++
	c.m[k] = &otCacheEnt{v: v, n: n, tick: c.clock}
	c.used += n
}

func (s *otStore) fire(point string) error {
	if s.hook != nil {
		return s.hook(point)
	}
	return nil
}

func (s *otStore) sync(f *os.File) error {
	if s.opt.NoSync {
		return nil
	}
	s.Fsyncs++
	return f.Sync()
}

func (s *otStore) syncDir() error {
	if s.opt.NoSync {
		return nil
	}
	d, err := os.Open(s.dir)
	if err != nil {
		return err
	}
	defer d.Close()
	s.Fsyncs++
	return d.Sync()
}

func otOpen(dir string, opt otOptions) (*otStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &otStore{dir: dir, opt: opt, mem: map[string][]*otRow{}, memCh: map[[32]byte]*otRow{}, buckets: map[string]bool{},
		blobFDs: map[uint64]*os.File{}, metaCache: newOTCache(4 << 20), valCache: newOTCache(0)}
	s.gcond = sync.NewCond(&s.gmu)
	cur, err := os.ReadFile(filepath.Join(dir, "CURRENT"))
	switch {
	case errors.Is(err, os.ErrNotExist):
		if ents, _ := os.ReadDir(dir); slices.ContainsFunc(ents, func(e os.DirEntry) bool { return otOwnedName(e.Name()) }) {
			return nil, fmt.Errorf("%w: store files without CURRENT", errOTCorrupt)
		}
		s.man = otManifest{Version: 1, StoreID: hex.EncodeToString(func() []byte { b := sha256.Sum256([]byte(time.Now().String())); return b[:8] }()), NextFile: 1}
		if err := s.publish(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if err := s.loadManifest(cur); err != nil {
			return nil, err
		}
	}
	for _, b := range s.man.Buckets {
		s.buckets[b] = true
	}
	for _, mr := range s.man.Runs {
		var want [32]byte
		if _, err := hex.Decode(want[:], []byte(mr.Tail)); err != nil {
			return nil, fmt.Errorf("%w: manifest run digest", errOTCorrupt)
		}
		r, err := otOpenRun(filepath.Join(dir, otRunName(mr.No)), mr.No, want)
		if err != nil {
			s.closeFiles()
			return nil, err
		}
		s.runs = append(s.runs, r)
	}
	s.seq = s.man.LastSeq
	// blobs: the newest may have an unreferenced tail past the manifest's size; records past it are
	// either referenced by WAL rows (durable before the WAL record) or orphans.
	for _, b := range s.man.Blobs {
		if _, err := os.Stat(filepath.Join(dir, otBlobName(b.No))); err != nil {
			s.closeFiles()
			return nil, fmt.Errorf("%w: blob %d missing", errOTCorrupt, b.No)
		}
	}
	// replay WAL files in order
	for _, no := range s.man.Wals {
		if err := s.replayWAL(no, no == s.man.Wals[len(s.man.Wals)-1]); err != nil {
			s.closeFiles()
			return nil, err
		}
	}
	if err := s.removeOrphans(); err != nil {
		s.closeFiles()
		return nil, err
	}
	return s, nil
}

func (s *otStore) loadManifest(cur []byte) error {
	name, sum, ok := strings.Cut(strings.TrimSpace(string(cur)), " ")
	if !ok || !strings.HasPrefix(name, "MANIFEST-") {
		return fmt.Errorf("%w: CURRENT", errOTCorrupt)
	}
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		return err
	}
	got := sha256.Sum256(data)
	if hex.EncodeToString(got[:]) != sum {
		return fmt.Errorf("%w: manifest digest", errOTCorrupt)
	}
	return json.Unmarshal(data, &s.man)
}

// publish writes a new manifest generation and makes it current (the commit point).
func (s *otStore) publish() error {
	s.man.Gen++
	data, err := json.Marshal(&s.man)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("MANIFEST-%08d", s.man.Gen)
	if err := s.writeDurable(name, data); err != nil {
		return err
	}
	if err := s.fire("manifest-written"); err != nil {
		return err
	}
	// every file the manifest names (and the manifest itself) is durable before CURRENT moves
	if err := s.syncDir(); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if err := s.writeDurable("CURRENT.tmp", []byte(name+" "+hex.EncodeToString(sum[:])+"\n")); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(s.dir, "CURRENT.tmp"), filepath.Join(s.dir, "CURRENT")); err != nil {
		return err
	}
	if err := s.syncDir(); err != nil {
		return err
	}
	s.ManifestBytes += int64(len(data))
	if err := s.fire("manifest-published"); err != nil {
		return err
	}
	// older manifests are no longer needed
	old, _ := filepath.Glob(filepath.Join(s.dir, "MANIFEST-*"))
	for _, p := range old {
		if filepath.Base(p) != name {
			os.Remove(p)
		}
	}
	return nil
}

func (s *otStore) writeDurable(name string, data []byte) error {
	p := filepath.Join(s.dir, name)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := s.sync(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// removeOrphans deletes files the current manifest does not name (unpublished runs and blobs,
// retired WALs and older manifests). It runs only at open, before any new file is created.
func (s *otStore) removeOrphans() error {
	keep := map[string]bool{"CURRENT": true}
	cur, _ := os.ReadFile(filepath.Join(s.dir, "CURRENT"))
	name, _, _ := strings.Cut(strings.TrimSpace(string(cur)), " ")
	keep[name] = true
	for _, r := range s.man.Runs {
		keep[otRunName(r.No)] = true
	}
	for _, b := range s.man.Blobs {
		keep[otBlobName(b.No)] = true
	}
	for _, w := range s.man.Wals {
		keep[otWalName(w)] = true
	}
	for _, w := range s.man.Archived {
		keep[otWalName(w)+".z"] = true
	}
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if !keep[e.Name()] && !e.IsDir() && otOwnedName(e.Name()) {
			if err := os.Remove(filepath.Join(s.dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// otOwnedName reports whether a directory entry is a file this engine creates (only such files
// are ever deleted as orphans).
func otOwnedName(n string) bool {
	for _, p := range []string{"run-", "blob-", "wal-", "MANIFEST-"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return n == "CURRENT.tmp"
}

func (s *otStore) closeFiles() {
	for _, r := range s.runs {
		r.f.Close()
	}
	for _, f := range s.blobFDs {
		f.Close()
	}
	if s.wal != nil {
		s.wal.Close()
	}
	if s.blob != nil {
		s.blob.Close()
	}
}

// ---------------------------------------------------------------- WAL

func otWalRecord(seq uint64, buckets []string, rows []*otRow) []byte {
	var p []byte
	p = binary.LittleEndian.AppendUint64(p, seq)
	p = binary.AppendUvarint(p, uint64(len(buckets)))
	for _, b := range buckets {
		p = binary.AppendUvarint(p, uint64(len(b)))
		p = append(p, b...)
	}
	p = binary.AppendUvarint(p, uint64(len(rows)))
	for _, r := range rows {
		p = otEncodeRow(p, nil, r, true)
	}
	rec := make([]byte, otWalRecHdr, otWalRecHdr+len(p))
	binary.LittleEndian.PutUint32(rec, uint32(len(p)))
	binary.LittleEndian.PutUint32(rec[4:], crc32.Checksum(p, otCastagnoli))
	return append(rec, p...)
}

// replayWAL applies every complete record; a torn or damaged tail of the newest WAL is cut back
// (it was never acknowledged); damage followed by a valid record refuses the open.
func (s *otStore) replayWAL(no uint64, newest bool) error {
	p := filepath.Join(s.dir, otWalName(no))
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if len(data) < otHeaderSize || string(data[:4]) != otWalMagic {
		return fmt.Errorf("%w: wal %d header", errOTCorrupt, no)
	}
	off := otHeaderSize
	for off < len(data) {
		bad := off+otWalRecHdr > len(data)
		var n int
		if !bad {
			n = int(binary.LittleEndian.Uint32(data[off:]))
			bad = n > otMaxWalRec || off+otWalRecHdr+n > len(data) ||
				crc32.Checksum(data[off+otWalRecHdr:off+otWalRecHdr+n], otCastagnoli) != binary.LittleEndian.Uint32(data[off+4:])
		}
		if bad {
			if !newest || otWalHasValidAfter(data, off+1) {
				return fmt.Errorf("%w: wal %d damaged at %d with later records", errOTCorrupt, no, off)
			}
			// unacknowledged torn tail
			if err := os.Truncate(p, int64(off)); err != nil {
				return err
			}
			break
		}
		if err := s.applyWAL(data[off+otWalRecHdr : off+otWalRecHdr+n]); err != nil {
			return err
		}
		off += otWalRecHdr + n
	}
	if newest {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		st, _ := f.Stat()
		s.wal, s.walNo, s.walSize = f, no, st.Size()
	}
	return nil
}

// otWalHasValidAfter reports whether a complete, checksummed record starts anywhere after off.
func otWalHasValidAfter(data []byte, off int) bool {
	for i := off; i+otWalRecHdr <= len(data); i++ {
		n := int(binary.LittleEndian.Uint32(data[i:]))
		if n == 0 || n > otMaxWalRec || i+otWalRecHdr+n > len(data) {
			continue
		}
		if crc32.Checksum(data[i+otWalRecHdr:i+otWalRecHdr+n], otCastagnoli) == binary.LittleEndian.Uint32(data[i+4:]) {
			return true
		}
	}
	return false
}

func (s *otStore) applyWAL(p []byte) error {
	d := &otReader{b: p}
	x := d.take(8)
	if x == nil {
		return errOTCorrupt
	}
	seq := binary.LittleEndian.Uint64(x)
	nb := d.uv()
	for range nb {
		s.buckets[string(d.take(d.uv()))] = true
	}
	n := d.uv()
	if d.err || n > 1<<20 {
		return errOTCorrupt
	}
	for range n {
		r, err := otDecodeRow(d, nil, true)
		if err != nil {
			return err
		}
		if r.seq <= s.man.LastSeq {
			continue // already in a run
		}
		s.memAdd(r)
		s.seq = max(s.seq, r.seq)
	}
	if d.err || len(d.b) != 0 {
		return errOTCorrupt
	}
	s.seq = max(s.seq, seq)
	return nil
}

func (s *otStore) memAdd(r *otRow) {
	if r.key[0] == otKindChunk {
		var sum [32]byte
		copy(sum[:], r.key[1:])
		s.memCh[sum] = r
		s.memBytes += 64
		return
	}
	k := string(r.key)
	s.mem[k] = append([]*otRow{r}, s.mem[k]...)
	s.memBytes += int64(len(r.key)) + 128 + int64(len(r.value)) + int64(len(r.chunks))*36
}

func (s *otStore) ensureWAL() error {
	if s.wal != nil {
		return nil
	}
	no := s.man.NextFile
	s.man.NextFile++
	f, err := os.OpenFile(filepath.Join(s.dir, otWalName(no)), os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(otWriteHeader(otWalMagic)); err != nil {
		f.Close()
		return err
	}
	if err := s.sync(f); err != nil {
		f.Close()
		return err
	}
	s.wal, s.walNo, s.walSize = f, no, otHeaderSize
	// the manifest must name the WAL before anything acknowledged is written to it
	s.man.Wals = append(s.man.Wals, no)
	return s.publish()
}

// commit makes rows durable (group commit: one write + one fsync per group) and visible.
func (s *otStore) commit(rows []*otRow, newBucket string) error {
	c := &otCommit{rows: rows, done: make(chan error, 1)}
	s.gmu.Lock()
	s.pending = append(s.pending, c)
	for s.leading {
		s.gcond.Wait()
		if len(s.pending) == 0 || !slices.Contains(s.pending, c) {
			s.gmu.Unlock()
			return <-c.done
		}
	}
	s.leading = true
	batch := s.pending
	s.pending = nil
	s.gmu.Unlock()

	s.mu.Lock()
	err := s.ensureWAL()
	var rec []byte
	if err == nil {
		var all []*otRow
		for _, b := range batch {
			for _, r := range b.rows {
				s.seq++
				r.seq = s.seq
				all = append(all, r)
			}
		}
		var bks []string
		if newBucket != "" {
			bks = []string{newBucket}
		}
		rec = otWalRecord(s.seq, bks, all)
		if _, err = s.wal.Write(rec); err == nil {
			err = s.fire("wal-written")
		}
		if err == nil {
			err = s.sync(s.wal)
		}
		if err == nil {
			s.walSize += int64(len(rec))
			s.WalBytes += int64(len(rec))
			for _, r := range all {
				s.memAdd(r)
			}
			if newBucket != "" {
				s.buckets[newBucket] = true
			}
			err = s.fire("wal-synced")
		}
	}
	var ferr error
	if err == nil && s.memBytes >= s.opt.MemFlush {
		ferr = s.flushLocked()
	}
	s.mu.Unlock()
	for _, b := range batch {
		b.done <- err
	}
	s.gmu.Lock()
	s.leading = false
	s.gcond.Broadcast()
	s.gmu.Unlock()
	if err == nil {
		err = ferr
	}
	return err
}

// ---------------------------------------------------------------- blobs (separated chunks)

func (s *otStore) blobAppend(chunks [][]byte, sums [][32]byte) ([]*otRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*otRow
	var buf []byte
	if s.blob == nil || s.blobSize >= s.opt.BlobTarget {
		if s.blob != nil {
			s.blob.Close()
		}
		no := s.man.NextFile
		s.man.NextFile++
		f, err := os.OpenFile(filepath.Join(s.dir, otBlobName(no)), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o644)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(otWriteHeader(otBlobMagic)); err != nil {
			f.Close()
			return nil, err
		}
		s.blob, s.blobNo, s.blobSize = f, no, otHeaderSize
		s.man.Blobs = append(s.man.Blobs, otManifestBlob{No: no})
		if err := s.publish(); err != nil {
			return nil, err
		}
	}
	off := s.blobSize
	seen := map[[32]byte]bool{}
	for i, c := range chunks {
		if seen[sums[i]] {
			continue
		}
		if loc, err := s.chunkLocLocked(sums[i]); err != nil {
			return nil, err
		} else if loc != nil {
			continue // dedup: the chunk is already stored and indexed
		}
		seen[sums[i]] = true
		codec, stored := otEncode(s.opt.Codec, c)
		hdr := make([]byte, otBlobRecHdr)
		copy(hdr, sums[i][:])
		binary.LittleEndian.PutUint32(hdr[32:], uint32(len(c)))
		binary.LittleEndian.PutUint32(hdr[36:], uint32(len(stored)))
		hdr[40] = codec
		buf = append(buf, hdr...)
		recOff := off + int64(len(buf))
		buf = append(buf, stored...)
		out = append(out, &otRow{key: otChunkKey(sums[i]), blob: s.blobNo, boff: recOff, stored: uint32(len(stored)), logical: uint32(len(c)), codec: codec})
	}
	if len(buf) == 0 {
		return nil, nil
	}
	if _, err := s.blob.WriteAt(buf, off); err != nil {
		return nil, err
	}
	if err := s.sync(s.blob); err != nil {
		return nil, err
	}
	s.blobSize += int64(len(buf))
	s.BlobBytes += int64(len(buf))
	return out, nil
}

func (s *otStore) blobFD(no uint64) (*os.File, error) {
	if f, ok := s.blobFDs[no]; ok {
		return f, nil
	}
	f, err := os.Open(filepath.Join(s.dir, otBlobName(no)))
	if err != nil {
		return nil, err
	}
	s.blobFDs[no] = f
	return f, nil
}

func (s *otStore) readChunk(r *otRow, sum [32]byte) ([]byte, error) {
	s.mu.Lock()
	f, err := s.blobFD(r.blob)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, otBlobRecHdr+int(r.stored))
	if _, err := f.ReadAt(buf, r.boff-otBlobRecHdr); err != nil {
		return nil, err
	}
	if !bytes.Equal(buf[:32], sum[:]) || binary.LittleEndian.Uint32(buf[32:]) != r.logical || binary.LittleEndian.Uint32(buf[36:]) != r.stored {
		return nil, fmt.Errorf("%w: blob %d record header", errOTCorrupt, r.blob)
	}
	out, err := otDecode(buf[40], buf[otBlobRecHdr:], int(r.logical))
	if err != nil {
		return nil, err
	}
	if sha256.Sum256(out) != sum {
		return nil, fmt.Errorf("%w: chunk digest", errOTCorrupt)
	}
	return out, nil
}

// chunkLocLocked finds a chunk row in the memtable or the runs (s.mu held).
func (s *otStore) chunkLocLocked(sum [32]byte) (*otRow, error) {
	if r := s.memCh[sum]; r != nil {
		return r, nil
	}
	rows, _, err := s.lookupRunsLocked(otChunkKey(sum))
	if len(rows) > 0 {
		return rows[0], nil
	}
	return nil, err
}

// ---------------------------------------------------------------- object API

func (s *otStore) CreateBucket(name string) error {
	s.mu.Lock()
	ok := s.buckets[name]
	s.mu.Unlock()
	if ok {
		return nil
	}
	return s.commit(nil, name)
}

type otObject struct {
	Size    int64
	SHA256  [32]byte
	ETag    string
	CType   string
	Seq     uint64
	MTime   time.Time
	Deleted bool
}

func (s *otStore) Put(bucket, key string, body []byte, ctype string, meta map[string]string) (*otObject, error) {
	s.mu.Lock()
	okb := s.buckets[bucket]
	s.mu.Unlock()
	if !okb {
		return nil, errors.New("ot: no such bucket")
	}
	s.cmu.RLock()
	defer s.cmu.RUnlock()
	r := &otRow{key: otNSKey(bucket, key), size: int64(len(body)), sha: sha256.Sum256(body), md5: md5.Sum(body),
		ctype: ctype, meta: sortedMetadataKV(meta), mtime: time.Now().UnixMilli()}
	rows := []*otRow{r}
	if len(body) <= s.opt.InlineMax {
		r.flags = otFlagInline
		r.value = body
	} else {
		r.flags = otFlagChunked
		c := newCDCChunker(bytes.NewReader(body))
		var chunks [][]byte
		var sums [][32]byte
		for {
			ch, err := c.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			sum := sha256.Sum256(ch)
			chunks, sums = append(chunks, ch), append(sums, sum)
			r.chunks = append(r.chunks, otChunkRef{sha: sum, n: uint32(len(ch))})
		}
		crow, err := s.blobAppend(chunks, sums)
		if err != nil {
			return nil, err
		}
		rows = append(crow, rows...) // chunk rows first: a reader never sees a ref without its row
	}
	if err := s.commit(rows, ""); err != nil {
		return nil, err
	}
	return &otObject{Size: r.size, SHA256: r.sha, ETag: hex.EncodeToString(r.md5[:]), CType: ctype, Seq: r.seq}, nil
}

func (s *otStore) Delete(bucket, key string) error {
	if _, _, err := s.Head(bucket, key); err != nil {
		return err
	}
	return s.commit([]*otRow{{key: otNSKey(bucket, key), flags: otFlagTomb, mtime: time.Now().UnixMilli()}}, "")
}

// lookupRunsLocked returns the rows for key from the newest run that has them (all versions in
// that run), plus the run they came from. Versions of a key live in one meta block per run.
func (s *otStore) lookupRunsLocked(key []byte) ([]*otRow, *otRun, error) {
	for _, r := range s.runs {
		if !otBloomMay(r.bloom, key) {
			continue
		}
		i := r.metaFor(key)
		if i < 0 {
			continue
		}
		rows, err := s.metaRows(r, i)
		if err != nil {
			// a damaged block must not hide a newer version and expose an older one
			return nil, nil, err
		}
		j := sort.Search(len(rows), func(j int) bool { return bytes.Compare(rows[j].key, key) >= 0 })
		var out []*otRow
		for ; j < len(rows) && bytes.Equal(rows[j].key, key); j++ {
			out = append(out, rows[j])
		}
		if len(out) > 0 {
			return out, r, nil
		}
	}
	return nil, nil, nil
}

func (s *otStore) metaRows(r *otRun, i int) ([]*otRow, error) {
	ck := strconv.FormatUint(r.no, 10) + "/" + strconv.Itoa(i)
	if v, ok := s.metaCache.get(ck); ok {
		return v.([]*otRow), nil
	}
	blk, err := r.readBlock(&r.metas[i])
	if err != nil {
		return nil, err
	}
	rows, err := otDecodeMeta(blk)
	if err != nil {
		return nil, err
	}
	s.metaCache.put(ck, rows, int64(len(blk))+int64(len(rows))*96)
	return rows, nil
}

// newestLocked returns the newest version row of key and the run holding it (nil run: memtable).
func (s *otStore) newestLocked(key []byte) (*otRow, *otRun, error) {
	if v := s.mem[string(key)]; len(v) > 0 {
		return v[0], nil, nil
	}
	rows, r, err := s.lookupRunsLocked(key)
	if len(rows) == 0 {
		return nil, nil, err
	}
	return rows[0], r, nil
}

func (s *otStore) Head(bucket, key string) (*otObject, *otRow, error) {
	s.mu.Lock()
	row, _, err := s.newestLocked(otNSKey(bucket, key))
	s.mu.Unlock()
	if err != nil {
		return nil, nil, err
	}
	if row == nil || row.flags&otFlagTomb != 0 {
		return nil, nil, errOTNotFound
	}
	return otObj(row), row, nil
}

func otObj(r *otRow) *otObject {
	return &otObject{Size: r.size, SHA256: r.sha, ETag: hex.EncodeToString(r.md5[:]), CType: r.ctype, Seq: r.seq,
		MTime: time.UnixMilli(r.mtime), Deleted: r.flags&otFlagTomb != 0}
}

func (s *otStore) Get(bucket, key string) (*otObject, []byte, error) {
	s.mu.Lock()
	row, run, err := s.newestLocked(otNSKey(bucket, key))
	s.mu.Unlock()
	if err != nil {
		return nil, nil, err
	}
	if row == nil || row.flags&otFlagTomb != 0 {
		return nil, nil, errOTNotFound
	}
	data, err := s.body(row, run, 0, row.size)
	if err != nil {
		return nil, nil, err
	}
	return otObj(row), data, nil
}

// GetRange returns bytes [off, off+n) of the newest version, verified chunk by chunk (separated)
// or by the inline object's SHA-256 (inline objects are small: the whole body is checked).
func (s *otStore) GetRange(bucket, key string, off, n int64) ([]byte, error) {
	s.mu.Lock()
	row, run, err := s.newestLocked(otNSKey(bucket, key))
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if row == nil || row.flags&otFlagTomb != 0 {
		return nil, errOTNotFound
	}
	if off < 0 || off+n > row.size {
		return nil, errors.New("ot: range")
	}
	return s.body(row, run, off, n)
}

func (s *otStore) body(row *otRow, run *otRun, off, n int64) ([]byte, error) {
	if row.flags&otFlagInline != 0 {
		var v []byte
		if run == nil {
			v = row.value
		} else if row.flags&otFlagDirect != 0 {
			var err error
			if v, err = run.readDirect(row); err != nil {
				return nil, err
			}
		} else {
			ck := strconv.FormatUint(run.no, 10) + "/v" + strconv.Itoa(row.vblk)
			var blk []byte
			if c, ok := s.valCache.get(ck); ok {
				blk = c.([]byte)
			} else {
				if row.vblk >= len(run.vals) {
					return nil, errOTCorrupt
				}
				var err error
				if blk, err = run.readBlock(&run.vals[row.vblk]); err != nil {
					return nil, err
				}
				s.valCache.put(ck, blk, int64(len(blk)))
			}
			if row.voff+int(row.size) > len(blk) {
				return nil, errOTCorrupt
			}
			v = blk[row.voff : row.voff+int(row.size)]
		}
		if sha256.Sum256(v) != row.sha {
			return nil, fmt.Errorf("%w: object digest", errOTCorrupt)
		}
		return slices.Clone(v[off : off+n]), nil
	}
	out := make([]byte, 0, n)
	var pos int64
	whole := off == 0 && n == row.size
	h := sha256.New()
	for _, c := range row.chunks {
		end := pos + int64(c.n)
		if end > off && pos < off+n {
			s.mu.Lock()
			loc, err := s.chunkLocLocked(c.sha)
			s.mu.Unlock()
			if err != nil {
				return nil, err
			}
			if loc == nil {
				return nil, fmt.Errorf("%w: chunk row missing", errOTCorrupt)
			}
			data, err := s.readChunk(loc, c.sha)
			if err != nil {
				return nil, err
			}
			if whole {
				h.Write(data)
			}
			lo, hi := max(off, pos)-pos, min(off+n, end)-pos
			out = append(out, data[lo:hi]...)
		}
		pos = end
	}
	if whole {
		var got [32]byte
		copy(got[:], h.Sum(nil))
		if got != row.sha {
			return nil, fmt.Errorf("%w: object digest", errOTCorrupt)
		}
	}
	return out, nil
}

// otIter walks one source's namespace rows in key order (newest version first per key).
type otIter struct {
	s    *otStore
	run  *otRun // nil: memtable
	mem  []*otRow
	blk  int
	rows []*otRow
	pos  int
	err  error
}

func (it *otIter) head() *otRow {
	for {
		if it.pos < len(it.rows) {
			return it.rows[it.pos]
		}
		if it.run == nil || it.blk >= len(it.run.metas) || it.err != nil {
			return nil
		}
		it.rows, it.err = it.s.metaRows(it.run, it.blk)
		it.blk++
		it.pos = 0
		if it.err != nil {
			return nil
		}
	}
}

// skipTo positions the iterator at the first row with key >= k.
func (it *otIter) skipKey(k []byte) {
	for r := it.head(); r != nil && bytes.Equal(r.key, k); r = it.head() {
		it.pos++
	}
}

// List returns the current (newest, not deleted) keys of bucket with prefix after startAfter, up
// to maxKeys, by a merge of the memtable and every run (newest source wins for a key).
func (s *otStore) List(bucket, prefix, startAfter string, maxKeys int) ([]string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pfx := otNSKey(bucket, prefix)
	from := pfx
	if sa := otNSKey(bucket, startAfter); startAfter != "" && bytes.Compare(sa, pfx) >= 0 {
		from = append(slices.Clone(sa), 0)
	}
	its := []*otIter{{s: s}}
	for k, v := range s.mem {
		if len(v) > 0 && strings.HasPrefix(k, string(pfx)) && k >= string(from) {
			its[0].mem = append(its[0].mem, v[0])
		}
	}
	slices.SortFunc(its[0].mem, otRowLess)
	its[0].rows = its[0].mem
	for _, r := range s.runs {
		i := sort.Search(len(r.metas), func(i int) bool { return bytes.Compare(r.metas[i].last, from) >= 0 })
		it := &otIter{s: s, run: r, blk: i}
		for h := it.head(); h != nil && bytes.Compare(h.key, from) < 0; h = it.head() {
			it.pos++
		}
		its = append(its, it)
	}
	var out []string
	for {
		var minKey []byte
		win := -1
		for i, it := range its {
			h := it.head()
			if it.err != nil {
				return nil, false, it.err
			}
			if h == nil || !bytes.HasPrefix(h.key, pfx) {
				continue
			}
			if win < 0 || bytes.Compare(h.key, minKey) < 0 {
				minKey, win = h.key, i
			}
		}
		if win < 0 {
			return out, false, nil
		}
		row := its[win].head()
		minKey = slices.Clone(minKey)
		for _, it := range its {
			it.skipKey(minKey)
		}
		if row.key[0] != otKindNS || row.flags&otFlagTomb != 0 {
			continue
		}
		if len(out) == maxKeys {
			return out, true, nil
		}
		_, k, _ := strings.Cut(string(row.key[1:]), "\x00")
		out = append(out, k)
	}
}

// Versions returns every retained version of key, newest first (deletes included).
func (s *otStore) Versions(bucket, key string) ([]*otObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := otNSKey(bucket, key)
	var out []*otObject
	for _, r := range s.mem[string(k)] {
		out = append(out, otObj(r))
	}
	for _, run := range s.runs {
		if !otBloomMay(run.bloom, k) {
			continue
		}
		if i := run.metaFor(k); i >= 0 {
			rows, err := s.metaRows(run, i)
			if err != nil {
				return nil, err
			}
			for _, r := range rows {
				if bytes.Equal(r.key, k) {
					out = append(out, otObj(r))
				}
			}
		}
	}
	return out, nil
}

// ---------------------------------------------------------------- flush and compaction

// flushLocked writes the memtable as a new run and publishes it.
func (s *otStore) flushLocked() error {
	if len(s.mem) == 0 && len(s.memCh) == 0 {
		return nil
	}
	rows := make([]*otRow, 0, len(s.mem)+len(s.memCh))
	for _, v := range s.mem {
		rows = append(rows, v...)
	}
	for _, r := range s.memCh {
		rows = append(rows, r)
	}
	slices.SortFunc(rows, otRowLess)
	no := s.man.NextFile
	s.man.NextFile++
	run, err := s.writeRun(no, rows)
	if err != nil {
		return err
	}
	if err := s.fire("run-written"); err != nil {
		return err
	}
	oldWals := s.man.Wals
	s.man.Runs = append([]otManifestRun{{No: no, Tail: hex.EncodeToString(run.tail[:]), Size: run.size, Rows: run.rows, MaxSq: run.maxSeq}}, s.man.Runs...)
	s.man.LastSeq = s.seq
	s.man.Wals = nil
	s.man.Buckets = slices.Sorted(func(yield func(string) bool) {
		for b := range s.buckets {
			if !yield(b) {
				return
			}
		}
	})
	if s.wal != nil {
		s.wal.Close()
		s.wal = nil
	}
	if s.opt.KeepLog {
		for _, w := range oldWals {
			if err := s.archiveWAL(w); err != nil {
				return err
			}
			s.man.Archived = append(s.man.Archived, w)
		}
	}
	if s.blob != nil {
		for i := range s.man.Blobs {
			if s.man.Blobs[i].No == s.blobNo {
				s.man.Blobs[i].Size = s.blobSize
			}
		}
	}
	if err := s.publish(); err != nil {
		return err
	}
	for _, w := range oldWals {
		os.Remove(filepath.Join(s.dir, otWalName(w)))
	}
	s.runs = append([]*otRun{run}, s.runs...)
	s.mem, s.memCh, s.memBytes = map[string][]*otRow{}, map[[32]byte]*otRow{}, 0
	s.Flushes++
	return nil
}

// archiveWAL keeps a flushed WAL as a DEFLATE-compressed mutation history (KeepLog): every record
// with its rows re-encoded without inline bodies (bodies live in runs; the history names them by
// size and SHA-256), so the archive costs metadata only.
func (s *otStore) archiveWAL(no uint64) error {
	data, err := os.ReadFile(filepath.Join(s.dir, otWalName(no)))
	if err != nil {
		return err
	}
	var hist []byte
	for off := otHeaderSize; off+otWalRecHdr <= len(data); {
		n := int(binary.LittleEndian.Uint32(data[off:]))
		if off+otWalRecHdr+n > len(data) {
			break
		}
		d := &otReader{b: data[off+otWalRecHdr : off+otWalRecHdr+n]}
		seq := d.take(8)
		hist = append(hist, seq...)
		nb := d.uv()
		hist = binary.AppendUvarint(hist, nb)
		for range nb {
			b := d.take(d.uv())
			hist = binary.AppendUvarint(hist, uint64(len(b)))
			hist = append(hist, b...)
		}
		nr := d.uv()
		hist = binary.AppendUvarint(hist, nr)
		for range nr {
			r, err := otDecodeRow(d, nil, true)
			if err != nil {
				return err
			}
			r.vblk, r.voff = 0, 0
			hist = otEncodeRow(hist, nil, r, false)
		}
		off += otWalRecHdr + n
	}
	var buf bytes.Buffer
	w, _ := flate.NewWriter(&buf, 9)
	w.Write(hist)
	w.Close()
	return s.writeDurable(otWalName(no)+".z", buf.Bytes())
}

func (s *otStore) writeRun(no uint64, rows []*otRow) (*otRun, error) {
	p := filepath.Join(s.dir, otRunName(no))
	var d *otDict
	if s.opt.Dict {
		d = otMakeDict(rows)
	}
	w, err := otNewRunWriter(p, s.opt, d)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if err := w.add(r); err != nil {
			w.abort()
			return nil, err
		}
	}
	if _, err := w.finish(); err != nil {
		w.abort()
		return nil, err
	}
	if err := s.syncDir(); err != nil {
		return nil, err
	}
	// reopen through the reader (authenticates what was written)
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	st, _ := f.Stat()
	ft := make([]byte, otFooterSize)
	f.ReadAt(ft, st.Size()-otFooterSize)
	f.Close()
	var tail [32]byte
	copy(tail[:], ft[64:])
	run, err := otOpenRun(p, no, tail)
	if err != nil {
		return nil, err
	}
	s.RunBytes += run.size
	s.lastRunStats = w.stats
	return run, nil
}

// Retention for compaction: keep the newest version of every key, and up to KeepVersions-1 older
// versions (0: keep all). A key whose newest version is a delete marker keeps its history the same
// way; DropDeleted removes keys whose newest version is a delete marker entirely.
type otRetention struct {
	KeepVersions int
	DropDeleted  bool
}

type otCompactReport struct {
	RunsIn, RunsOut            int
	RowsIn, RowsOut            int
	VersionsDropped            int
	ChunkRowsDropped           int
	BlobsRewritten, BlobsFreed int
	BlobBytesCopied            int64
	BytesWritten               int64
	BytesBefore, BytesAfter    int64
	Seconds                    float64
}

// Compact flushes the memtable, merges every run into one, applies retention, drops chunk rows
// no kept version references, and rewrites blob files whose live fraction is below GCLiveRatio.
func (s *otStore) Compact(ret otRetention) (otCompactReport, error) {
	t0 := time.Now()
	s.cmu.Lock()
	defer s.cmu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	var rep otCompactReport
	if err := s.flushLocked(); err != nil {
		return rep, err
	}
	rep.BytesBefore = s.diskBytes()
	rep.RunsIn = len(s.runs)
	// 1. gather every row (values loaded for inline rows that are kept)
	type src struct {
		run *otRun
		row *otRow
	}
	var srcs []src
	for _, r := range s.runs {
		for i := range r.metas {
			rows, err := s.metaRowsNoCache(r, i)
			if err != nil {
				return rep, err
			}
			for _, row := range rows {
				srcs = append(srcs, src{r, row})
			}
		}
	}
	rep.RowsIn = len(srcs)
	// newest source first for equal keys/seqs: runs are newest first already, and a (key, seq)
	// appears in at most one run, so a stable sort by (key, -seq) is exact.
	slices.SortStableFunc(srcs, func(a, b src) int { return otRowLess(a.row, b.row) })
	// 2. retention over namespace rows; collect live chunks
	live := map[[32]byte]bool{}
	keep := make([]bool, len(srcs))
	for i := 0; i < len(srcs); {
		j := i
		for j < len(srcs) && bytes.Equal(srcs[j].row.key, srcs[i].row.key) {
			j++
		}
		if srcs[i].row.key[0] == otKindNS {
			newestTomb := srcs[i].row.flags&otFlagTomb != 0
			for k := i; k < j; k++ {
				kept := !(ret.DropDeleted && newestTomb) && (ret.KeepVersions == 0 || k-i < ret.KeepVersions)
				// a delete marker with nothing older kept is only history noise once alone
				if kept && srcs[k].row.flags&otFlagTomb != 0 && k == j-1 && k > i {
					kept = true
				}
				keep[k] = kept
				if !kept {
					rep.VersionsDropped++
					continue
				}
				for _, c := range srcs[k].row.chunks {
					live[c.sha] = true
				}
			}
		}
		i = j
	}
	// 3. chunk rows: keep live ones (newest location only); plan blob rewrites
	blobLive := map[uint64]int64{}
	blobTotal := map[uint64]int64{}
	chunkRow := map[[32]byte]*otRow{}
	for i, sr := range srcs {
		if sr.row.key[0] != otKindChunk {
			continue
		}
		var sum [32]byte
		copy(sum[:], sr.row.key[1:])
		blobTotal[sr.row.blob] += int64(sr.row.stored) + otBlobRecHdr
		if !live[sum] || chunkRow[sum] != nil {
			rep.ChunkRowsDropped++
			continue
		}
		keep[i] = true
		chunkRow[sum] = sr.row
		blobLive[sr.row.blob] += int64(sr.row.stored) + otBlobRecHdr
	}
	var rewrite []uint64
	var freed []uint64
	for _, b := range s.man.Blobs {
		if b.No == s.blobNo && s.blob != nil {
			continue // active blob: not rewritten while appended to
		}
		st, err := os.Stat(filepath.Join(s.dir, otBlobName(b.No)))
		if err != nil {
			return rep, err
		}
		liveB := blobLive[b.No]
		switch {
		case liveB == 0:
			freed = append(freed, b.No)
		case float64(liveB) < s.opt.GCLiveRatio*float64(st.Size()-otHeaderSize):
			rewrite = append(rewrite, b.No)
		}
	}
	// 4. copy live chunks of rewritten blobs into a fresh blob file
	var newBlob *otManifestBlob
	if len(rewrite) > 0 {
		no := s.man.NextFile
		s.man.NextFile++
		p := filepath.Join(s.dir, otBlobName(no))
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return rep, err
		}
		buf := otWriteHeader(otBlobMagic)
		rw := map[uint64]bool{}
		for _, b := range rewrite {
			rw[b] = true
		}
		sums := make([][32]byte, 0, len(chunkRow))
		for sum, r := range chunkRow {
			if rw[r.blob] {
				sums = append(sums, sum)
			}
		}
		slices.SortFunc(sums, func(a, b [32]byte) int {
			ra, rb := chunkRow[a], chunkRow[b]
			if ra.blob != rb.blob {
				return otCmpU64(ra.blob, rb.blob)
			}
			return otCmpU64(uint64(ra.boff), uint64(rb.boff))
		})
		for _, sum := range sums {
			r := chunkRow[sum]
			fd, err := s.blobFD(r.blob)
			if err != nil {
				f.Close()
				return rep, err
			}
			rec := make([]byte, otBlobRecHdr+int(r.stored))
			if _, err := fd.ReadAt(rec, r.boff-otBlobRecHdr); err != nil {
				f.Close()
				return rep, err
			}
			// verify before carrying: a damaged record is never copied as good
			dec, err := otDecode(rec[40], rec[otBlobRecHdr:], int(r.logical))
			if err != nil || sha256.Sum256(dec) != sum || !bytes.Equal(rec[:32], sum[:]) {
				f.Close()
				return rep, fmt.Errorf("%w: blob %d chunk during rewrite", errOTCorrupt, r.blob)
			}
			nr := *r
			nr.blob, nr.boff = no, int64(len(buf))+otBlobRecHdr
			buf = append(buf, rec...)
			chunkRow[sum] = &nr
			rep.BlobBytesCopied += int64(len(rec))
		}
		if _, err := f.Write(buf); err != nil {
			f.Close()
			return rep, err
		}
		if err := s.sync(f); err != nil {
			f.Close()
			return rep, err
		}
		f.Close()
		rep.BytesWritten += int64(len(buf))
		newBlob = &otManifestBlob{No: no, Size: int64(len(buf))}
		rep.BlobsRewritten = len(rewrite)
	}
	// 5. write the merged run (inline values loaded from their source runs)
	var out []*otRow
	vcache := map[string][]byte{}
	for i, sr := range srcs {
		if !keep[i] {
			continue
		}
		r := *sr.row
		if r.key[0] == otKindChunk {
			var sum [32]byte
			copy(sum[:], r.key[1:])
			r = *chunkRow[sum]
		} else if r.flags&otFlagInline != 0 && r.flags&otFlagTomb == 0 && r.flags&otFlagDirect != 0 {
			v, err := sr.run.readDirect(&r)
			if err != nil {
				return rep, err
			}
			if sha256.Sum256(v) != r.sha {
				return rep, fmt.Errorf("%w: inline body during compaction", errOTCorrupt)
			}
			r.value = v
		} else if r.flags&otFlagInline != 0 && r.flags&otFlagTomb == 0 {
			ck := fmt.Sprint(sr.run.no, "/", r.vblk)
			blk, ok := vcache[ck]
			if !ok {
				var err error
				if r.vblk >= len(sr.run.vals) {
					return rep, errOTCorrupt
				}
				if blk, err = sr.run.readBlock(&sr.run.vals[r.vblk]); err != nil {
					return rep, err
				}
				vcache = map[string][]byte{ck: blk} // rows arrive in key order: blocks are mostly sequential per run
			}
			if r.voff+int(r.size) > len(blk) {
				return rep, errOTCorrupt
			}
			r.value = blk[r.voff : r.voff+int(r.size)]
			if sha256.Sum256(r.value) != r.sha {
				return rep, fmt.Errorf("%w: inline body during compaction", errOTCorrupt)
			}
		}
		out = append(out, &r)
	}
	rep.RowsOut = len(out)
	no := s.man.NextFile
	s.man.NextFile++
	var run *otRun
	if len(out) > 0 {
		var err error
		if run, err = s.writeRun(no, out); err != nil {
			return rep, err
		}
		rep.BytesWritten += run.size
	}
	if err := s.fire("compact-written"); err != nil {
		return rep, err
	}
	oldRuns := s.runs
	s.man.Runs = nil
	if run != nil {
		s.man.Runs = []otManifestRun{{No: no, Tail: hex.EncodeToString(run.tail[:]), Size: run.size, Rows: run.rows, MaxSq: run.maxSeq}}
	}
	drop := map[uint64]bool{}
	for _, b := range append(rewrite, freed...) {
		drop[b] = true
	}
	var blobs []otManifestBlob
	for _, b := range s.man.Blobs {
		if !drop[b.No] {
			blobs = append(blobs, b)
		}
	}
	if newBlob != nil {
		blobs = append(blobs, *newBlob)
	}
	s.man.Blobs = blobs
	rep.BlobsFreed = len(freed)
	if err := s.publish(); err != nil {
		return rep, err
	}
	// the published manifest no longer names these files
	for _, r := range oldRuns {
		r.f.Close()
		os.Remove(r.path)
	}
	for b := range drop {
		if f, ok := s.blobFDs[b]; ok {
			f.Close()
			delete(s.blobFDs, b)
		}
		os.Remove(filepath.Join(s.dir, otBlobName(b)))
	}
	s.runs = nil
	if run != nil {
		s.runs = []*otRun{run}
	}
	s.metaCache = newOTCache(s.metaCache.limit)
	s.valCache = newOTCache(s.valCache.limit)
	s.Compactions++
	rep.RunsOut = len(s.runs)
	rep.BytesAfter = s.diskBytes()
	rep.Seconds = time.Since(t0).Seconds()
	return rep, nil
}

func otCmpU64(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func (s *otStore) metaRowsNoCache(r *otRun, i int) ([]*otRow, error) {
	blk, err := r.readBlock(&r.metas[i])
	if err != nil {
		return nil, err
	}
	return otDecodeMeta(blk)
}

func (s *otStore) diskBytes() int64 {
	var n int64
	ents, _ := os.ReadDir(s.dir)
	for _, e := range ents {
		if st, err := e.Info(); err == nil {
			n += st.Size()
		}
	}
	return n
}

// Flush writes the memtable as a run (used before measurements and at close).
func (s *otStore) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flushLocked()
}

// Close flushes and closes. A store closed without Flush (crash) recovers from its WAL.
func (s *otStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	err := s.flushLocked()
	s.closeFiles()
	return err
}

// Abandon closes file handles without flushing (a process cut after the last fsync).
func (s *otStore) Abandon() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.closeFiles()
}

// Verify reads every block of every run and every blob record, checks every digest and that every
// chunk a kept row references resolves. It returns counts and the first error.
func (s *otStore) Verify() (rows, objects int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.runs {
		for i := range r.vals {
			if _, err := r.readBlock(&r.vals[i]); err != nil {
				return rows, objects, err
			}
		}
		for i := range r.metas {
			rs, err := s.metaRowsNoCache(r, i)
			if err != nil {
				return rows, objects, err
			}
			rows += len(rs)
			for _, row := range rs {
				if row.key[0] != otKindNS || row.flags&otFlagTomb != 0 {
					continue
				}
				objects++
				s.mu.Unlock()
				_, berr := s.body(row, r, 0, row.size)
				s.mu.Lock()
				if berr != nil {
					return rows, objects, berr
				}
			}
		}
	}
	return rows, objects, nil
}

// ---------------------------------------------------------------- measurement helpers

func (s *otStore) Breakdown() map[string]int64 {
	out := map[string]int64{}
	ents, _ := os.ReadDir(s.dir)
	for _, e := range ents {
		st, err := e.Info()
		if err != nil {
			continue
		}
		cls := strings.SplitN(e.Name(), "-", 2)[0]
		out[cls] += st.Size()
	}
	for _, r := range s.runs {
		out["run.value"] += r.vbytes
		out["run.meta"] += r.mbytes
		var db int64
		for _, b := range r.dref {
			db += int64(b.stored)
		}
		out["run.dict"] += db
		out["run.index+bloom+footer+header"] += r.size - r.vbytes - r.mbytes - db
		out["run.rows"] += int64(r.rows)
		out["run.valueblocks"] += int64(len(r.vals))
		out["run.metablocks"] += int64(len(r.metas))
		out["resident.index"] += int64(len(r.vals))*49 + int64(len(r.metas))*60 + func() (n int64) {
			for _, m := range r.metas {
				n += int64(len(m.first) + len(m.last))
			}
			return
		}()
		out["resident.bloom"] += int64(len(r.bloom))
	}
	return out
}

var _ = bufio.NewReader
