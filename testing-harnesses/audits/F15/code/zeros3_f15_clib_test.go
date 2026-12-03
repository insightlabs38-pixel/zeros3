//go:build f15bench

package main

// F15 radical lane: a collection phrase library (CLIB). A research codec, not engine code.
//
// A library is up to B bytes of segments selected by COVER from a training set of objects. It is stored
// once, as the LZRC stream that decodes to it from a reset model; the model that decode leaves and the
// library bytes are the context every coded block starts from (the codec-7 semantics of the engine's pack
// dictionary, without its 32 KiB limit and with collection scope instead of pack scope). Objects are cut
// into the engine's CDC chunks; each distinct chunk is a record in the engine's blocked layout (36-byte
// header naming the library, 36 bytes per 64 KiB block: stored length and block SHA-256), each block an
// independent LZRC stream (raw when coding does not save a byte), the record raw when it does not save 1/16.
//
// Serialized output (F15_DIR):
//   lib.zcl     "ZCL1" | u32 library length | sha256(library) | u8 coded | stream (or raw library)
//   recs.zcr    per record: sha256(chunk) | u32 logical | u32 stored | u8 kind (0 raw, 1 blocked) | bytes
//   index.zci   per object: u16 name length | name | u64 length | sha256(object) | u32 chunks | sha256 each
//               then sha256 of every record's block table (authenticates partial reads)
// TestF15ClibEncode writes them; TestF15ClibDecode (run as a separate process) rebuilds every object from
// only these files, checks each object's SHA-256, reads random single blocks verified by block SHA-256
// (the table authenticated by its digest in the index) and refuses damaged copies.
//
// F15_CORPUS=panel F15_FAMILY=npmA F15_LIB=1048576 F15_TRAIN=all|even|odd|q1 F15_CODE=all|even|odd|q2|q3|q4
// F15_DIR=out F15_OUT=rows.jsonl go test -tags f15bench -run 'TestF15ClibEncode' .  (then ...Decode)

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	mrand "math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const clibBlockLog = 16

// clibSplit picks objects by the selector: all, even/odd manifest positions, or quarter qN of the manifest
// order (the arrival order of a growing collection).
func clibSplit(objs []f15Obj, sel string) []f15Obj {
	var out []f15Obj
	for i, o := range objs {
		ok := false
		switch {
		case sel == "all":
			ok = true
		case sel == "even":
			ok = i%2 == 0
		case sel == "odd":
			ok = i%2 == 1
		case strings.HasPrefix(sel, "q"):
			q, _ := strconv.Atoi(sel[1:])
			ok = i*4/len(objs) == q-1
		case strings.HasPrefix(sel, "upto"): // uptoN: quarters 1..N
			q, _ := strconv.Atoi(sel[4:])
			ok = i*4/len(objs) < q
		}
		if ok {
			out = append(out, o)
		}
	}
	return out
}

type clibLib struct {
	data  []byte
	sha   [32]byte
	model *lzrcModel
	file  []byte
}

func clibBuildLib(train [][]byte, budget int) *clibLib {
	data := coverDict(train, budget, 1024, 8)
	l := &clibLib{data: data, sha: sha256.Sum256(data)}
	hdr := make([]byte, 41)
	copy(hdr, "ZCL1")
	binary.LittleEndian.PutUint32(hdr[4:], uint32(len(data)))
	copy(hdr[8:40], l.sha[:])
	if stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1); ok && len(data) > 0 {
		hdr[40] = 1
		l.file = append(hdr, stream...)
	} else {
		l.file = append(hdr, data...)
	}
	return l
}

// clibOpenLib parses and decodes a library file; the model is what decoding the stream from a reset model
// leaves (a raw library primes the window only).
func clibOpenLib(b []byte) (*clibLib, error) {
	if len(b) < 41 || string(b[:4]) != "ZCL1" {
		return nil, errors.New("clib: bad library header")
	}
	n := binary.LittleEndian.Uint32(b[4:])
	if n > 64<<20 {
		return nil, errors.New("clib: library too long")
	}
	var sha [32]byte
	copy(sha[:], b[8:40])
	l := &clibLib{sha: sha, file: b}
	if b[40] == 1 {
		m := new(lzrcModel)
		m.reset()
		l.data = make([]byte, n)
		if err := lzrcDecode(l.data, 0, b[41:], m); err != nil {
			return nil, err
		}
		l.model = m
	} else if b[40] == 0 && len(b)-41 == int(n) {
		l.data = b[41:]
	} else {
		return nil, errors.New("clib: bad library body")
	}
	if sha256.Sum256(l.data) != sha {
		return nil, errors.New("clib: library digest mismatch")
	}
	return l, nil
}

// clibEncodeRecord codes one chunk as a blocked record (or raw) with e primed by the library.
func clibEncodeRecord(e *lzrcEncoder, lib *clibLib, r []byte) (kind byte, out []byte) {
	bs := 1 << clibBlockLog
	n := (len(r) + bs - 1) / bs
	out = make([]byte, packBlockHeader+n*packBlockEntry)
	out[0] = clibBlockLog
	binary.LittleEndian.PutUint16(out[2:], uint16(n))
	copy(out[4:36], lib.sha[:])
	for b := range n {
		blk := r[b*bs : min(len(r), (b+1)*bs)]
		ent := out[packBlockHeader+b*packBlockEntry:]
		sum := sha256.Sum256(blk)
		copy(ent[4:36], sum[:])
		var enc []byte
		ok := false
		if lzrcWorthTrying(blk) {
			enc, ok = e.encodeBlock(nil, blk, len(blk)-1)
		}
		if !ok {
			binary.LittleEndian.PutUint32(ent, uint32(len(blk))|packBlockRaw)
			out = append(out, blk...)
			continue
		}
		binary.LittleEndian.PutUint32(ent, uint32(len(enc)))
		out = append(out, enc...)
	}
	if len(out) > len(r)-max(1, len(r)/16) {
		return 0, r
	}
	return 1, out
}

// clibDecoder decodes blocks of one library; win holds the library followed by one block.
type clibDecoder struct {
	lib *clibLib
	win []byte
}

func newClibDecoder(lib *clibLib) *clibDecoder {
	w := make([]byte, len(lib.data)+1<<clibBlockLog)
	copy(w, lib.data)
	return &clibDecoder{lib, w}
}

// table parses and bounds-checks a blocked record's table for a chunk of logical bytes.
func clibTable(rec []byte, logical int) (n int, offs []int, err error) {
	if len(rec) < packBlockHeader || rec[0] != clibBlockLog {
		return 0, nil, errors.New("clib: bad record header")
	}
	n = int(binary.LittleEndian.Uint16(rec[2:]))
	bs := 1 << clibBlockLog
	if n != (logical+bs-1)/bs || len(rec) < packBlockHeader+n*packBlockEntry {
		return 0, nil, errors.New("clib: bad block count")
	}
	off := packBlockHeader + n*packBlockEntry
	offs = make([]int, n+1)
	for b := range n {
		offs[b] = off
		l := int(binary.LittleEndian.Uint32(rec[packBlockHeader+b*packBlockEntry:]) &^ packBlockRaw)
		if l > len(rec)-off {
			return 0, nil, errors.New("clib: block past record end")
		}
		off += l
	}
	if off != len(rec) {
		return 0, nil, errors.New("clib: record length mismatch")
	}
	offs[n] = off
	return n, offs, nil
}

// block decodes block b of a blocked record into dst, checking its SHA-256 against the table.
func (d *clibDecoder) block(rec []byte, logical, b int, dst []byte) ([]byte, error) {
	n, offs, err := clibTable(rec, logical)
	if err != nil {
		return nil, err
	}
	if b >= n {
		return nil, errors.New("clib: block out of range")
	}
	bs := 1 << clibBlockLog
	want := min(bs, logical-b*bs)
	ent := rec[packBlockHeader+b*packBlockEntry:]
	stored := rec[offs[b]:offs[b+1]]
	var out []byte
	if binary.LittleEndian.Uint32(ent)&packBlockRaw != 0 {
		if len(stored) != want {
			return nil, errors.New("clib: raw block length")
		}
		out = append(dst, stored...)
	} else {
		m := new(lzrcModel)
		if d.lib.model != nil {
			*m = *d.lib.model
		} else {
			m.reset()
		}
		w := d.win[:len(d.lib.data)+want]
		if err := lzrcDecode(w, len(d.lib.data), stored, m); err != nil {
			return nil, err
		}
		out = append(dst, w[len(d.lib.data):]...)
	}
	if sha256.Sum256(out[len(out)-want:]) != [32]byte(ent[4:36]) {
		return nil, errors.New("clib: block digest mismatch")
	}
	return out, nil
}

func (d *clibDecoder) record(rec []byte, kind byte, logical int) ([]byte, error) {
	if kind == 0 {
		if len(rec) != logical {
			return nil, errors.New("clib: raw record length")
		}
		return rec, nil
	}
	n, _, err := clibTable(rec, logical)
	if err != nil {
		return nil, err
	}
	if [32]byte(rec[4:36]) != d.lib.sha {
		return nil, errors.New("clib: record names another library")
	}
	out := make([]byte, 0, logical)
	for b := range n {
		if out, err = d.block(rec, logical, b, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func TestF15ClibEncode(t *testing.T) {
	corpus, fam, dir := os.Getenv("F15_CORPUS"), os.Getenv("F15_FAMILY"), os.Getenv("F15_DIR")
	if corpus == "" || fam == "" || dir == "" {
		t.Skip("set F15_CORPUS, F15_FAMILY, F15_DIR")
	}
	budget, _ := strconv.Atoi(os.Getenv("F15_LIB"))
	trainSel, codeSel := os.Getenv("F15_TRAIN"), os.Getenv("F15_CODE")
	objs, kind := f15Load(t, corpus, fam)
	train, code := clibSplit(objs, trainSel), clibSplit(objs, codeSel)
	t0 := time.Now()
	built := clibBuildLib(f15Records(train), budget)
	lib, err := clibOpenLib(built.file) // the encoder starts from exactly the decoder's model
	if err != nil {
		t.Fatal(err)
	}
	libS := time.Since(t0).Seconds()
	recs := f15Records(code)
	type enc struct {
		kind byte
		out  []byte
	}
	encs := make([]enc, len(recs))
	var wg sync.WaitGroup
	t1 := time.Now()
	workers := runtime.GOMAXPROCS(0)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := newLZRCEncoder()
			e.setDict(lib.data, lib.model)
			for i := w; i < len(recs); i += workers {
				k, o := clibEncodeRecord(e, lib, recs[i])
				encs[i] = enc{k, o}
			}
		}()
	}
	wg.Wait()
	encS := time.Since(t1).Seconds()
	var rf, ix bytes.Buffer
	var stored, tables int64
	digests := map[[32]byte][32]byte{} // chunk -> sha256 of its block table
	for i, r := range recs {
		h := sha256.Sum256(r)
		var hdr [41]byte
		copy(hdr[:32], h[:])
		binary.LittleEndian.PutUint32(hdr[32:], uint32(len(r)))
		binary.LittleEndian.PutUint32(hdr[36:], uint32(len(encs[i].out)))
		hdr[40] = encs[i].kind
		rf.Write(hdr[:])
		rf.Write(encs[i].out)
		stored += int64(len(encs[i].out))
		if encs[i].kind == 1 {
			n := int(binary.LittleEndian.Uint16(encs[i].out[2:]))
			tables += int64(packBlockHeader + n*packBlockEntry)
			digests[h] = sha256.Sum256(encs[i].out[:packBlockHeader+n*packBlockEntry])
		}
	}
	var logical int64
	for _, o := range code {
		logical += int64(len(o.data))
		var b [8]byte
		binary.LittleEndian.PutUint16(b[:2], uint16(len(o.name)))
		ix.Write(b[:2])
		ix.WriteString(o.name)
		binary.LittleEndian.PutUint64(b[:], uint64(len(o.data)))
		ix.Write(b[:])
		h := sha256.Sum256(o.data)
		ix.Write(h[:])
		var cs [][32]byte
		for d := o.data; len(d) > 0; {
			n := findCDCBoundary(d, true)
			cs = append(cs, sha256.Sum256(d[:n]))
			d = d[n:]
		}
		binary.LittleEndian.PutUint32(b[:4], uint32(len(cs)))
		ix.Write(b[:4])
		for _, c := range cs {
			ix.Write(c[:])
			td := digests[c]
			ix.Write(td[:])
		}
	}
	os.MkdirAll(dir, 0o755)
	for name, b := range map[string][]byte{"lib.zcl": lib.file, "recs.zcr": rf.Bytes(), "index.zci": ix.Bytes()} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f15Emit(t, map[string]any{"lane": "clib", "family": fam, "kind": kind, "train": trainSel, "code": codeSel,
		"train_objects": len(train), "code_objects": len(code), "records": len(recs), "logical": logical,
		"lib_bytes": len(lib.data), "lib_stored": len(lib.file), "rec_stored": stored, "tables": tables,
		"rec_headers": int64(len(recs)) * 41, "index_bytes": ix.Len(),
		"total_records_lib": stored + int64(len(lib.file)), "lib_build_s": libS, "enc_wall_s": encS, "workers": workers})
}

func clibRSS() int64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmHWM:") {
			v, _ := strconv.ParseInt(strings.Fields(l)[1], 10, 64)
			return v << 10
		}
	}
	return -1
}

type clibRec struct {
	kind    byte
	logical int
	body    []byte
}

func clibParseRecs(b []byte) (map[[32]byte]clibRec, error) {
	recs := map[[32]byte]clibRec{}
	for len(b) > 0 {
		if len(b) < 41 {
			return nil, errors.New("clib: truncated record header")
		}
		var h [32]byte
		copy(h[:], b[:32])
		l, s := int(binary.LittleEndian.Uint32(b[32:])), int(binary.LittleEndian.Uint32(b[36:]))
		if s > len(b)-41 {
			return nil, errors.New("clib: truncated record")
		}
		recs[h] = clibRec{b[40], l, b[41 : 41+s]}
		b = b[41+s:]
	}
	return recs, nil
}

type clibIdxObj struct {
	name   string
	length int
	sha    [32]byte
	chunks [][32]byte
	tdig   [][32]byte
}

func clibParseIndex(b []byte) ([]clibIdxObj, error) {
	var out []clibIdxObj
	for len(b) > 0 {
		if len(b) < 2 {
			return nil, errors.New("clib: truncated index")
		}
		nl := int(binary.LittleEndian.Uint16(b))
		if len(b) < 2+nl+8+32+4 {
			return nil, errors.New("clib: truncated index entry")
		}
		o := clibIdxObj{name: string(b[2 : 2+nl])}
		b = b[2+nl:]
		o.length = int(binary.LittleEndian.Uint64(b))
		copy(o.sha[:], b[8:40])
		n := int(binary.LittleEndian.Uint32(b[40:]))
		b = b[44:]
		if n > len(b)/64 {
			return nil, errors.New("clib: truncated chunk list")
		}
		for range n {
			o.chunks = append(o.chunks, [32]byte(b[:32]))
			o.tdig = append(o.tdig, [32]byte(b[32:64]))
			b = b[64:]
		}
		out = append(out, o)
	}
	return out, nil
}

// clibRebuild reconstructs every indexed object from the three files alone.
func clibRebuild(libB, recB, idxB []byte) (objs int, logical int64, err error) {
	lib, err := clibOpenLib(libB)
	if err != nil {
		return 0, 0, err
	}
	recs, err := clibParseRecs(recB)
	if err != nil {
		return 0, 0, err
	}
	idx, err := clibParseIndex(idxB)
	if err != nil {
		return 0, 0, err
	}
	dec := newClibDecoder(lib)
	for _, o := range idx {
		var whole []byte
		for _, c := range o.chunks {
			r, ok := recs[c]
			if !ok {
				return 0, 0, fmt.Errorf("clib: %s: missing chunk", o.name)
			}
			d, err := dec.record(r.body, r.kind, r.logical)
			if err != nil {
				return 0, 0, fmt.Errorf("clib: %s: %w", o.name, err)
			}
			if sha256.Sum256(d) != c {
				return 0, 0, fmt.Errorf("clib: %s: chunk digest", o.name)
			}
			whole = append(whole, d...)
		}
		if len(whole) != o.length || sha256.Sum256(whole) != o.sha {
			return 0, 0, fmt.Errorf("clib: %s: object digest", o.name)
		}
		objs++
		logical += int64(len(whole))
	}
	return objs, logical, nil
}

func TestF15ClibDecode(t *testing.T) {
	dir := os.Getenv("F15_DIR")
	if dir == "" {
		t.Skip("set F15_DIR")
	}
	read := func(n string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	libB, recB, idxB := read("lib.zcl"), read("recs.zcr"), read("index.zci")
	t0 := time.Now()
	lib, err := clibOpenLib(libB)
	if err != nil {
		t.Fatal(err)
	}
	primeS := time.Since(t0).Seconds()
	t1 := time.Now()
	objs, logical, err := clibRebuild(libB, recB, idxB)
	if err != nil {
		t.Fatal(err)
	}
	fullS := time.Since(t1).Seconds()
	// Partial reads: 200 random single blocks, each checked against its table entry, the table against
	// its digest in the index (the trusted metadata a range read needs).
	recs, _ := clibParseRecs(recB)
	idx, _ := clibParseIndex(idxB)
	tdig := map[[32]byte][32]byte{}
	var blocked [][32]byte
	for _, o := range idx {
		for i, c := range o.chunks {
			if recs[c].kind == 1 {
				if _, ok := tdig[c]; !ok {
					blocked = append(blocked, c)
				}
				tdig[c] = o.tdig[i]
			}
		}
	}
	dec := newClibDecoder(lib)
	rng := mrand.New(mrand.NewSource(15))
	var partial int
	var blockNS []int64
	for range min(200, len(blocked)*4) {
		c := blocked[rng.Intn(len(blocked))]
		r := recs[c]
		n := int(binary.LittleEndian.Uint16(r.body[2:]))
		if sha256.Sum256(r.body[:packBlockHeader+n*packBlockEntry]) != tdig[c] {
			t.Fatal("block table does not match its indexed digest")
		}
		b := rng.Intn(n)
		t2 := time.Now()
		if _, err := dec.block(r.body, r.logical, b, nil); err != nil {
			t.Fatal(err)
		}
		blockNS = append(blockNS, int64(time.Since(t2)))
		partial++
	}
	var p50, p99 float64
	if len(blockNS) > 0 {
		s := append([]int64(nil), blockNS...)
		for i := range s { // insertion sort: at most 200 values
			for j := i; j > 0 && s[j] < s[j-1]; j-- {
				s[j], s[j-1] = s[j-1], s[j]
			}
		}
		p50, p99 = float64(s[len(s)/2])/1e6, float64(s[len(s)*99/100])/1e6
	}
	// Damage: flipped bytes in the library and in records, and truncations, must be refused, never
	// decoded to wrong bytes and never panic.
	refused, accepted := 0, 0
	try := func(l, r, x []byte) {
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("decoder panicked on damaged input: %v", p)
			}
		}()
		if _, _, err := clibRebuild(l, r, x); err != nil {
			refused++
		} else {
			accepted++
		}
	}
	for i := range 24 {
		if len(libB) > 41 {
			l := append([]byte(nil), libB...)
			l[41+rng.Intn(len(l)-41)] ^= byte(1 << (i % 8))
			try(l, recB, idxB)
		}
		r := append([]byte(nil), recB...)
		r[rng.Intn(len(r))] ^= byte(1 << (i % 8))
		try(libB, r, idxB)
		try(libB[:rng.Intn(len(libB))], recB, idxB)
		try(libB, recB[:rng.Intn(len(recB))], idxB)
	}
	// A flipped record byte may land in a raw record's bytes or a chunk unused by the index; either way
	// the result must be the exact objects (accepted means every digest matched) or a refusal.
	f15Emit(t, map[string]any{"lane": "clib-decode", "dir": filepath.Base(dir), "objects": objs, "logical": logical,
		"lib_bytes": len(lib.data), "prime_s": primeS, "full_decode_s": fullS,
		"full_mb_s": float64(logical) / 1e6 / fullS, "partial_blocks": partial, "block_p50_ms": p50, "block_p99_ms": p99,
		"damage_refused": refused, "damage_exact": accepted, "peak_rss": clibRSS()})
}

// TestF15ClibDumpLib writes the decoded library of F15_DIR to F15_DIR/lib.raw (for the external PPMd prime
// estimate in controls_ppmd.py; the raw bytes stay in the scratch directory).
func TestF15ClibDumpLib(t *testing.T) {
	dir := os.Getenv("F15_DIR")
	if dir == "" {
		t.Skip("set F15_DIR")
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib.zcl"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := clibOpenLib(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib.raw"), l.data, 0o644); err != nil {
		t.Fatal(err)
	}
}
