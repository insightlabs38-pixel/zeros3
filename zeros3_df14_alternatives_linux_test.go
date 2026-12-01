//go:build linux

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"sort"
	"testing"
	"time"
)

const df14OrderedBlock = 64

type df14OrderedPage struct {
	first [32]byte
	off   int64
	bytes int
}

type df14Ordered struct {
	f     *os.File
	pages []df14OrderedPage
}

func df14OrderedPut(t *testing.T, path string, st *packState) *df14Ordered {
	t.Helper()
	f, err := os.Create(path)
	mustOK(t, err)
	t.Cleanup(func() { f.Close() })
	d := &df14Ordered{f: f}
	var page []byte
	var prev, first [32]byte
	var offset int64
	rows := 0
	flush := func() {
		if rows == 0 {
			return
		}
		d.pages = append(d.pages, df14OrderedPage{first, offset, len(page)})
		mustOK(t, writeLocatorPage(f, page))
		offset += int64(len(page) + 4)
		page, rows = page[:0], 0
	}
	for digest, loc := range st.primaries() {
		common := 0
		if rows == 0 {
			first = *digest
		} else {
			for common < 32 && prev[common] == (*digest)[common] {
				common++
			}
		}
		page = append(page, byte(common))
		page = append(page, digest[common:]...)
		page = binary.AppendUvarint(page, uint64(loc.pack))
		page = binary.AppendUvarint(page, loc.off)
		page = binary.AppendUvarint(page, uint64(loc.stored))
		page = binary.AppendUvarint(page, uint64(loc.logical))
		page = append(page, loc.codec, byte(loc.tier))
		prev = *digest
		rows++
		if rows == df14OrderedBlock {
			flush()
		}
	}
	flush()
	// Persist the exact sparse directory; the fixture immediately reopens
	// it through the checksummed representation rather than retaining input.
	var tail []byte
	for _, page := range d.pages {
		tail = append(tail, page.first[:]...)
		tail = binary.LittleEndian.AppendUint64(tail, uint64(page.off))
		tail = binary.LittleEndian.AppendUint32(tail, uint32(page.bytes))
	}
	if len(tail) > 0 {
		mustOK(t, writeLocatorPage(f, tail))
	}
	var hdr [12]byte
	binary.LittleEndian.PutUint64(hdr[:], uint64(offset))
	binary.LittleEndian.PutUint32(hdr[8:], uint32(len(d.pages)))
	_, err = f.Write(hdr[:])
	mustOK(t, err)
	mustOK(t, f.Sync())
	d.pages = nil
	info, err := f.Stat()
	mustOK(t, err)
	_, err = f.ReadAt(hdr[:], info.Size()-int64(len(hdr)))
	mustOK(t, err)
	offset = int64(binary.LittleEndian.Uint64(hdr[:]))
	n := int(binary.LittleEndian.Uint32(hdr[8:]))
	input := make([]byte, n*44)
	if n > 0 {
		mustOK(t, readLocatorPage(io.NewSectionReader(f, offset, int64(len(input)+4)), input))
		for i := range n {
			buf := input[i*44 : (i+1)*44]
			d.pages = append(d.pages, df14OrderedPage{[32]byte(buf[:32]), int64(binary.LittleEndian.Uint64(buf[32:])), int(binary.LittleEndian.Uint32(buf[40:]))})
		}
	}
	return d
}

func (d *df14Ordered) find(digest [32]byte) (packLoc, bool, error) {
	i := sort.Search(len(d.pages), func(i int) bool { return bytes.Compare(d.pages[i].first[:], digest[:]) > 0 }) - 1
	if i < 0 {
		return packLoc{}, false, nil
	}
	page := d.pages[i]
	buf := make([]byte, page.bytes)
	if err := readLocatorPage(io.NewSectionReader(d.f, page.off, int64(page.bytes+4)), buf); err != nil {
		return packLoc{}, false, err
	}
	var key [32]byte
	read := func() uint64 {
		v, n := binary.Uvarint(buf)
		if n <= 0 {
			buf = nil
			return 0
		}
		buf = buf[n:]
		return v
	}
	for len(buf) > 0 {
		prefix := int(buf[0])
		buf = buf[1:]
		if prefix >= 32 || len(buf) < 32-prefix {
			return packLoc{}, false, errors.New("invalid front-coded digest")
		}
		copy(key[prefix:], buf[:32-prefix])
		buf = buf[32-prefix:]
		p, off, stored, logical := read(), read(), read(), read()
		if len(buf) < 2 || p > packIdxMask || stored > maxPackedChunkBytes || logical > maxPackedChunkBytes {
			return packLoc{}, false, errors.New("invalid front-coded location")
		}
		loc := packLoc{pack: int32(p), tier: tier(buf[1]), off: off, stored: uint32(stored), logical: uint32(logical), codec: buf[0]}
		buf = buf[2:]
		cmp := bytes.Compare(key[:], digest[:])
		if cmp == 0 {
			return loc, true, nil
		}
		if cmp > 0 {
			return packLoc{}, false, nil
		}
	}
	return packLoc{}, false, nil
}

// Original physical order is kept. The experimental body drops the digest from
// its 44 B header and keeps a CRC over the original shape plus payload. The index
// owns the exact digest and derives each following offset from stored lengths.
func df14PackPrototype(t *testing.T, path string, p packInfo) {
	t.Helper()
	src, err := os.Open(p.path)
	mustOK(t, err)
	defer src.Close()
	entries, _, err := readPackLayout(src, p.size)
	mustOK(t, err)
	out, err := os.Create(path)
	mustOK(t, err)
	defer out.Close()
	_, err = out.Write([]byte("D14P\x00\x00\x00\x01"))
	mustOK(t, err)
	var addressPlane []byte
	var copied, raw, unsupported int64
	start, cpu := time.Now(), fb13CPU()
	decode := fileDictFunc(src, entries)
	for _, e := range entries {
		data := make([]byte, e.stored)
		_, err = src.ReadAt(data, int64(e.off))
		mustOK(t, err)
		switch e.codec {
		case packCodecRaw, packCodecDeflate, packCodecBlocked, packCodecPreset:
			_, err := decodePackPayloadD(e.codec, data, e.logical, e.sha, nil, decode, false)
			mustOK(t, err)
			raw += int64(e.logical)
		default:
			unsupported++
		}
		var head [16]byte
		binary.LittleEndian.PutUint32(head[:], e.stored)
		binary.LittleEndian.PutUint32(head[4:], e.logical)
		head[8] = e.codec
		binary.LittleEndian.PutUint32(head[12:], locatorOrdinalGuard(uint32(e.codec), data))
		_, err = out.Write(head[:])
		mustOK(t, err)
		_, err = out.Write(data)
		mustOK(t, err)
		copied += int64(e.stored)
		addressPlane = append(addressPlane, e.sha[:]...)
		addressPlane = binary.AppendUvarint(addressPlane, uint64(e.stored))
		addressPlane = binary.AppendUvarint(addressPlane, uint64(e.logical))
		addressPlane = append(addressPlane, e.codec)
	}
	mustOK(t, writeLocatorPage(out, addressPlane))
	var footer [16]byte
	binary.LittleEndian.PutUint64(footer[:], uint64(len(entries)))
	binary.LittleEndian.PutUint64(footer[8:], uint64(len(addressPlane)))
	_, err = out.Write(footer[:])
	mustOK(t, err)
	mustOK(t, out.Sync())
	wire, alloc := df14FileAllocation(t, path)
	_, originalAlloc := df14FileAllocation(t, p.path)
	copiedWall, copiedCPU := time.Since(start), fb13CPU()-cpu
	// Independently parse the compact table and verify every reconstructed
	// body record through the new physical offsets and dictionary context.
	var tail [16]byte
	_, err = out.ReadAt(tail[:], wire-int64(len(tail)))
	mustOK(t, err)
	if binary.LittleEndian.Uint64(tail[:]) != uint64(len(entries)) || binary.LittleEndian.Uint64(tail[8:]) != uint64(len(addressPlane)) {
		t.Fatal("compact pack footer changed record count or table extent")
	}
	at := wire - 16 - 4 - int64(len(addressPlane))
	buf := make([]byte, len(addressPlane))
	mustOK(t, readLocatorPage(io.NewSectionReader(out, at, int64(len(buf)+4)), buf))
	compact := make([]packEntry, 0, len(entries))
	pos := int64(8)
	for _, expected := range entries {
		var row packEntry
		copy(row.sha[:], buf[:32])
		buf = buf[32:]
		size, n := binary.Uvarint(buf)
		if n <= 0 {
			t.Fatal("compact pack stored size")
		}
		buf = buf[n:]
		length, n := binary.Uvarint(buf)
		if n <= 0 || len(buf) == n {
			t.Fatal("compact pack logical size")
		}
		row.stored, row.logical, row.codec, row.off = uint32(size), uint32(length), buf[n], uint64(pos+16)
		buf = buf[n+1:]
		if row.sha != expected.sha || row.stored != expected.stored || row.logical != expected.logical || row.codec != expected.codec {
			t.Fatal("compact pack identity or shape changed")
		}
		compact = append(compact, row)
		pos += 16 + int64(row.stored)
	}
	if pos != at || len(buf) != 0 {
		t.Fatal("compact pack body and table disagree")
	}
	decode = fileDictFunc(out, compact)
	for _, row := range compact {
		data := make([]byte, 16+int(row.stored))
		_, err := out.ReadAt(data, int64(row.off)-16)
		mustOK(t, err)
		if binary.LittleEndian.Uint32(data[:]) != row.stored || binary.LittleEndian.Uint32(data[4:]) != row.logical ||
			data[8] != row.codec || binary.LittleEndian.Uint32(data[12:]) != locatorOrdinalGuard(uint32(row.codec), data[16:]) {
			t.Fatal("compact pack record framing or checksum mismatch")
		}
		_, err = decodePackPayloadD(row.codec, data[16:], row.logical, row.sha, nil, decode, false)
		mustOK(t, err)
	}
	// A digestless auxiliary table could instead reconstruct keys from
	// unmodified v1 body headers. Measure its header traversal natively.
	hdrStart, hdrCPU := time.Now(), fb13CPU()
	var hdr [packRecordHeaderSize]byte
	for _, e := range entries {
		_, err = src.ReadAt(hdr[:], int64(e.off)-packRecordHeaderSize)
		mustOK(t, err)
		if [32]byte(hdr[:32]) != e.sha {
			t.Fatal("physical header could not recover the exact key")
		}
	}
	df0Log(t, "DF14_PACK_ALTERNATIVE", map[string]any{"pack": p.id, "records": len(entries), "original_wire": p.size,
		"original_allocated": originalAlloc, "candidate_wire": wire, "candidate_allocated": alloc, "unchanged_payload": copied,
		"verified_logical": raw, "special_records": unsupported, "index_plane": len(addressPlane),
		"copied_verified_wall_ns": copiedWall.Nanoseconds(), "copied_verified_cpu_ns": copiedCPU.Nanoseconds(),
		"header_scan_wall_ns": time.Since(hdrStart).Nanoseconds(), "header_scan_cpu_ns": (fb13CPU() - hdrCPU).Nanoseconds(),
		"header_checkpoint_model": (len(entries) + 127) / 128 * 8})
}
