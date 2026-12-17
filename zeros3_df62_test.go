package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// df62RefLayout is an independent row-by-row reference for the pack index
// rules (DF62 changed the scanner to slab decoding and the repeat check to a
// prefix table): it returns the entries, or an error for an invalid pack.
func df62RefLayout(b []byte) ([]packEntry, error) {
	id, err := readPackIndexIdentity(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	index := b[id.offset : id.offset+id.length]
	ft := b[len(b)-packFooterSize:]
	if crc32.Checksum(index, packCRC) != binary.LittleEndian.Uint32(ft[56:60]) {
		return nil, errors.New("crc")
	}
	seen := map[[32]byte]bool{}
	var out []packEntry
	next, members, copies := uint64(packHeaderSize), 0, 0
	for i := uint64(0); i < id.count; i++ {
		r := index[i*packIndexEntrySize:]
		e := packEntry{v2: id.v2, off: binary.LittleEndian.Uint64(r[32:]), stored: binary.LittleEndian.Uint32(r[40:]),
			logical: binary.LittleEndian.Uint32(r[44:]), codec: r[48]}
		copy(e.sha[:], r)
		if r[49]|r[50]|r[51] != 0 || checkPackLengths(e.codec, e.stored, e.logical) != nil ||
			e.off != next+uint64(e.recHdr()) || e.off+uint64(e.stored) > id.offset || seen[e.sha] {
			return nil, errors.New("row")
		}
		seen[e.sha] = true
		next = e.off + uint64(e.stored)
		members += btoi(e.codec == packCodecPreset)
		copies += btoi(e.codec == packCodecPresetDict)
		out = append(out, e)
	}
	if next != id.offset {
		return nil, errors.New("end")
	}
	if members+copies > 0 {
		f, l := out[0], out[len(out)-1]
		if members == 0 || copies != 2 || len(out) < 3 || f.codec != packCodecPresetDict || l.codec != packCodecPresetDict ||
			f.logical > packDictMaxBytes || l.logical != f.logical+uint32(len(packDictCopyMagic)) {
			return nil, errors.New("preset")
		}
	}
	return out, nil
}

// df62Check asserts that the index parsers agree with the reference on pack
// b: readPackLayout, and the open-time worker with its default buffer and
// with small buffers that end slabs mid-index. It reports whether b is valid.
func df62Check(t *testing.T, b []byte) bool {
	want, werr := df62RefLayout(b)
	name := "f.pack"
	if id, err := readPackIndexIdentity(bytes.NewReader(b), int64(len(b))); err == nil {
		name = hex.EncodeToString(id.bodySHA[:]) + packFileSuffix
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, _, err := readPackLayout(f, int64(len(b)))
	if (err == nil) != (werr == nil) || err == nil && !slices.Equal(got, want) {
		t.Fatalf("readPackLayout: %v, reference %v", err, werr)
	}
	for _, size := range []int{0, 2 * packIndexEntrySize, 3*packIndexEntrySize + 7} {
		var w packIndexWorker
		if size > 0 {
			w.br = bufio.NewReaderSize(nil, size)
		}
		dst := make([]locRec, len(want))
		info, lo, hi, err := w.load(p, dst, 3, tierHot)
		if (err == nil) != (werr == nil) {
			t.Fatalf("worker (%d B buffer): %v, reference %v", size, err, werr)
		}
		if err != nil {
			continue
		}
		for i := range want {
			if dst[i] != mkLocRec(&want[i], 3, tierHot) {
				t.Fatalf("worker (%d B buffer): record %d differs", size, i)
			}
		}
		if info.records != len(want) || lo != btoi(info.presetDict) || hi != len(want)-lo {
			t.Fatalf("worker (%d B buffer): records %d [%d,%d)", size, info.records, lo, hi)
		}
	}
	return werr == nil
}

// df62Pack2 builds a format 2 pack of the given digests (raw 1-byte payloads).
func df62Pack2(sums [][32]byte) []byte {
	b := make([]byte, packHeaderSize)
	putPackHeaderV(b, true)
	var entries []packEntry
	for i, sum := range sums {
		e := packEntry{sha: sum, off: uint64(len(b)) + packRecordHeaderSizeV2, stored: 1, logical: 1, codec: packCodecRaw, v2: true}
		var hdr [packRecordHeaderSize]byte
		putPackRecordHeader(hdr[:], e)
		b = append(append(b, hdr[:packRecordHeaderSizeV2]...), byte(i))
		entries = append(entries, e)
	}
	indexOff := len(b)
	for _, e := range entries {
		var row [packIndexEntrySize]byte
		putPackIndexEntry(row[:], e)
		b = append(b, row[:]...)
	}
	ft := make([]byte, packFooterSize)
	putPackFooterV(ft, uint64(len(entries)), uint64(indexOff), sha256.Sum256(b), crc32.Checksum(b[indexOff:], packCRC), true)
	return append(b, ft...)
}

// TestDF62IndexParsers: the slab scanner and the prefix repeat check accept
// and reject exactly what the reference does, at slab boundaries, with equal
// digest prefixes, and for repeats before and after a slab boundary.
func TestDF62IndexParsers(t *testing.T) {
	sum := func(i int, pre uint64) (s [32]byte) {
		s = sha256.Sum256([]byte{byte(i), byte(i >> 8)})
		binary.BigEndian.PutUint64(s[:8], pre)
		return s
	}
	var sums [][32]byte
	for i := 0; i < 11; i++ {
		sums = append(sums, sum(i, uint64(i)<<40))
	}
	if !df62Check(t, df62Pack2(sums)) || !df62Check(t, df62Pack2(nil)) {
		t.Fatal("valid pack rejected")
	}
	// Equal 64-bit prefixes (or equal set tags) with different digests are
	// distinct chunks.
	same, tags := slices.Clone(sums), slices.Clone(sums)
	for i := range same {
		same[i], tags[i] = sum(i, 7), sum(i, 7<<32|uint64(i))
	}
	if !df62Check(t, df62Pack2(same)) || !df62Check(t, df62Pack2(tags)) {
		t.Fatal("pack with equal digest prefixes rejected")
	}
	for _, at := range [][2]int{{0, 1}, {0, 10}, {2, 7}, {9, 10}} {
		dup := slices.Clone(same)
		dup[at[1]] = dup[at[0]]
		if df62Check(t, df62Pack2(dup)) {
			t.Fatalf("repeat %v accepted", at)
		}
	}
	valid := df62Pack2(sums)
	n := len(valid) - packFooterSize
	for _, cut := range []int{1, packIndexEntrySize - 1, packIndexEntrySize, 2*packIndexEntrySize + 5} {
		df62Check(t, append(valid[:n-cut:n-cut], valid[n:]...))
	}
}

// FuzzDF62IndexParsers: arbitrary single-byte damage to a resealed pack index
// never makes the parsers disagree with the reference.
func FuzzDF62IndexParsers(f *testing.F) {
	var sums [][32]byte
	for i := 0; i < 9; i++ {
		sums = append(sums, sha256.Sum256([]byte{byte(i)}))
	}
	seed := df62Pack2(sums)
	f.Add(uint16(len(seed)-packFooterSize-30), byte(1))
	f.Add(uint16(len(seed)-packFooterSize-52*3), byte(0x40))
	f.Fuzz(func(t *testing.T, at uint16, x byte) {
		b := slices.Clone(seed)
		b[int(at)%len(b)] ^= x
		refreshPackChecksums(b)
		df62Check(t, b)
	})
}
