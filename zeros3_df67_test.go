package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// df67SealStore returns a store whose active segment (format 2, or format 1
// when v1) holds n small objects, its directory and the acknowledged bodies.
func df67SealStore(t *testing.T, v1 bool, n, size int) (*Store, string, map[string][]byte) {
	t.Helper()
	useProductionLayout(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	if v1 {
		mustOK(t, s.Close())
		df61DropFeature(t, dir, segHeaderV2Feature)
		s, err = OpenStore(dir)
		mustOK(t, err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir, p1cPutN(t, s, "a", n, size)
}

// df67SealedPacks proves every pack of dir is named by the SHA-256 of its body
// (the full streaming verification) and returns how many there are.
func df67SealedPacks(t *testing.T, dir string) int {
	t.Helper()
	packs := packFiles(t, dir)
	for _, p := range packs {
		info, _, err := verifyPackFile(p)
		mustOK(t, err)
		if filepath.Base(p) != info.id+packFileSuffix {
			t.Fatalf("pack %s is named by a digest that is not its body's (%s)", filepath.Base(p), info.id)
		}
	}
	return len(packs)
}

// TestDF67SealProvesDurableBody: a seal takes the pack's body digest from the
// durable segment bytes and proves them first, so a damaged payload, record
// header, header or tiling is refused before any index or footer is written,
// the segment stays (readable, sealed later), and the eventual pack is named by
// the digest of its own bytes. Formats 1 and 2.
func TestDF67SealProvesDurableBody(t *testing.T) {
	for _, v1 := range []bool{false, true} {
		name := "format2"
		if v1 {
			name = "format1"
		}
		t.Run(name, func(t *testing.T) {
			for _, dmg := range []string{"payload", "record-header", "segment-header", "last-payload"} {
				t.Run(dmg, func(t *testing.T) {
					s, dir, acked := df67SealStore(t, v1, 40, 3000)
					segs := segFiles(t, dir)
					if len(segs) != 1 {
						t.Fatalf("segments = %v", segs)
					}
					s.segs.mu.Lock()
					seg := s.segs.active
					s.segs.mu.Unlock()
					if seg == nil || seg.v2 == v1 || len(seg.entries) < 80 {
						t.Fatalf("active segment %+v", seg)
					}
					e := seg.entries[len(seg.entries)/2]
					var off int64
					switch dmg {
					case "payload":
						off = int64(e.off) + int64(e.stored)/2
					case "record-header":
						off = int64(e.off) - e.recHdr() + 9 // inside the digest (v1) or the anchor (v2)
					case "segment-header":
						off = 3
					case "last-payload":
						last := seg.entries[len(seg.entries)-1]
						off = int64(last.off) + int64(last.stored) - 1
					}
					f, err := os.OpenFile(segs[0], os.O_RDWR, 0)
					mustOK(t, err)
					defer f.Close()
					var b [1]byte
					_, err = f.ReadAt(b[:], off)
					mustOK(t, err)
					_, err = f.WriteAt([]byte{b[0] ^ 0x40}, off)
					mustOK(t, err)
					size0, err := os.Stat(segs[0])
					mustOK(t, err)

					fails := s.segs.nSealFails.Load()
					s.sealSegments()
					if s.segs.nSealFails.Load() != fails+1 {
						t.Fatalf("a seal over damaged %s bytes did not fail", dmg)
					}
					if n := len(packFiles(t, dir)); n != 0 {
						t.Fatalf("%d packs after a refused seal", n)
					}
					if st, err := os.Stat(segs[0]); err != nil || st.Size() != size0.Size() {
						t.Fatalf("refused seal changed the segment: %v (size %d -> %d)", err, size0.Size(), st.Size())
					}

					// Repair the byte: the retired segment seals at the next pause into
					// a pack named by its own body, and every object reads exactly.
					_, err = f.WriteAt(b[:], off)
					mustOK(t, err)
					s.sealSegments()
					if n := df67SealedPacks(t, dir); n != 1 || len(segFiles(t, dir)) != 0 {
						t.Fatalf("after repair: packs=%d segments=%v", n, segFiles(t, dir))
					}
					p1cCheck(t, s, acked)
					p1cVerify(t, s)
				})
			}
		})
	}
}

// TestDF67AdoptedSegmentSeals: a segment re-adopted at open (no digest state
// carried over) keeps taking records and seals into a pack named by the digest
// of its own bytes, after a clean close, a cut torn tail and a refused
// truncated tail. The same holds for a segment sealed during recovery.
func TestDF67AdoptedSegmentSeals(t *testing.T) {
	for _, v1 := range []bool{false, true} {
		// 30 KB bodies: the segment spans several proof runs
		s, dir, acked := df67SealStore(t, v1, 30, 30000)
		mustOK(t, s.Close())
		segs := segFiles(t, dir)
		if len(segs) != 1 {
			t.Fatalf("segments = %v", segs)
		}
		// a torn tail: half of a record header after the last record
		f, err := os.OpenFile(segs[0], os.O_RDWR|os.O_APPEND, 0)
		mustOK(t, err)
		_, err = f.Write(make([]byte, 7))
		mustOK(t, err)
		mustOK(t, f.Close())
		s = p1cReopen(t, dir)
		if s.segs.active == nil || s.segs.active.path != segs[0] {
			t.Fatalf("segment not re-adopted: %+v", s.segs.active)
		}
		for k, v := range p1cPutN(t, s, "b", 30, 20000) {
			acked[k] = v
		}
		s.sealSegments()
		if n := df67SealedPacks(t, dir); n != 1 || len(segFiles(t, dir)) != 0 {
			t.Fatalf("v1=%v: packs=%d segments=%v", v1, n, segFiles(t, dir))
		}
		p1cCheck(t, s, acked)
		p1cVerify(t, s)
		mustOK(t, s.Close())

		// recovery seals every segment but the newest small one
		s = p1cReopen(t, dir)
		for k, v := range p1cPutN(t, s, "c", 10, 2500) {
			acked[k] = v
		}
		mustOK(t, s.Close())
		old := filepath.Join(dir, segDirName, "0000000000000001"+filepath.Ext(segFiles(t, dir)[0]))
		cur := segFiles(t, dir)[0]
		if old == cur {
			old = filepath.Join(filepath.Dir(cur), "00000000000000ff"+filepath.Ext(cur))
		}
		data, err := os.ReadFile(cur)
		mustOK(t, err)
		mustOK(t, os.WriteFile(old, data, 0o644)) // an older copy recovery must seal (same records)
		s = p1cReopen(t, dir)
		if n := df67SealedPacks(t, dir); n < 2 {
			t.Fatalf("v1=%v: recovery sealed %d packs", v1, n)
		}
		p1cCheck(t, s, acked)
		p1cVerify(t, s)
	}
}

// df67RefScan is the incumbent (DF66) segment scan loop over a valid header:
// buffered section reads, a map of seen digests, the first invalid record
// ending the prefix. TestDF67ScanDifferential holds scanSegmentFile to it.
func df67RefScan(t *testing.T, path string, v2 bool) (int64, []packEntry) {
	f, err := os.Open(path)
	mustOK(t, err)
	defer f.Close()
	st, err := f.Stat()
	mustOK(t, err)
	size := st.Size()
	valid := int64(packHeaderSize)
	var entries []packEntry
	r := newSectionReader(f, packHeaderSize, size-packHeaderSize, 1<<20)
	payload := make([]byte, min(maxPackedChunkBytes, size))
	seen := map[[32]byte]struct{}{}
	rh := packRecHdr(v2)
	var hb [packRecordHeaderSize]byte
	for {
		if _, err := io.ReadFull(r, hb[:rh]); err != nil {
			break
		}
		e := packEntry{v2: v2}
		if v2 {
			e.logical, e.stored, e.codec = getU24(hb[8:11]), getU24(hb[11:14]), hb[14]
		} else {
			copy(e.sha[:], hb[0:32])
			e.logical = binary.LittleEndian.Uint32(hb[32:36])
			e.stored = binary.LittleEndian.Uint32(hb[36:40])
			e.codec = hb[40]
		}
		if e.codec != packCodecRaw || e.logical != e.stored || e.logical > maxPackedChunkBytes {
			break
		}
		if int64(e.stored) > size-valid-rh {
			break
		}
		buf := payload[:e.stored]
		if _, err := io.ReadFull(r, buf); err != nil {
			break
		}
		sum := sha256.Sum256(buf)
		if v2 {
			e.sha = sum
		}
		if sum != e.sha {
			break
		}
		var want [packRecordHeaderSize]byte
		putPackRecordHeader(want[:], e)
		if hb != want {
			break
		}
		if _, dup := seen[e.sha]; dup {
			break
		}
		seen[e.sha] = struct{}{}
		e.off = uint64(valid) + uint64(rh)
		entries = append(entries, e)
		valid += rh + int64(e.stored)
	}
	return valid, entries
}

// df67Segment writes a segment of the given format holding records of the
// given payload sizes (a negative size repeats the record |size| records back).
func df67Segment(t *testing.T, dir string, v2 bool, sizes []int, rng *rand.Rand) string {
	suffix := segFileSuffix
	if v2 {
		suffix = segFileSuffixV2
	}
	path := filepath.Join(dir, fmt.Sprintf("%016x%s", rng.Uint64()>>8, suffix))
	b := make([]byte, packHeaderSize)
	putPackHeaderV(b, v2)
	var recs [][]byte
	for _, n := range sizes {
		var data []byte
		if n < 0 && -n <= len(recs) {
			data = recs[len(recs)+n]
		} else {
			data = make([]byte, max(n, 1))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
		}
		recs = append(recs, data)
		e := packEntry{sha: sha256.Sum256(data), stored: uint32(len(data)), logical: uint32(len(data)), codec: packCodecRaw, v2: v2}
		var hdr [packRecordHeaderSize]byte
		putPackRecordHeader(hdr[:], e)
		b = append(append(b, hdr[:e.recHdr()]...), data...)
	}
	mustOK(t, os.WriteFile(path, b, 0o644))
	return path
}

// TestDF67ScanDifferential: the block-read scan (in-place parsing, bitset
// duplicate check) finds exactly the incumbent's valid prefix and entries on
// segments of both formats with torn tails, flipped bytes, repeated digests,
// oversized lengths and records straddling read windows.
func TestDF67ScanDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(67, 67))
	dir := t.TempDir()
	trials := 400
	if testing.Short() {
		trials = 80
	}
	for trial := range trials {
		v2 := trial%2 == 0
		var sizes []int
		for range 1 + rng.IntN(40) {
			switch rng.IntN(10) {
			case 0:
				sizes = append(sizes, maxPackedChunkBytes-rng.IntN(64)) // straddles the 512 KiB window
			case 1:
				sizes = append(sizes, -1-rng.IntN(4)) // a repeated digest
			case 2:
				sizes = append(sizes, 20000+rng.IntN(100000))
			default:
				sizes = append(sizes, 1+rng.IntN(3000))
			}
		}
		path := df67Segment(t, dir, v2, sizes, rng)
		data, err := os.ReadFile(path)
		mustOK(t, err)
		switch rng.IntN(5) {
		case 0: // torn tail
			data = data[:packHeaderSize+rng.IntN(len(data)-packHeaderSize+1)]
		case 1: // flipped byte past the header
			i := packHeaderSize + rng.IntN(len(data)-packHeaderSize)
			data[i] ^= byte(1 + rng.IntN(255))
		case 2: // garbage appended
			junk := make([]byte, rng.IntN(300))
			for i := range junk {
				junk[i] = byte(rng.Uint32())
			}
			data = append(data, junk...)
		case 3: // a length field set huge or zeroed by a flipped high byte (format 2: stored at [11:14])
			if v2 && len(data) > packHeaderSize+16 {
				data[packHeaderSize+13] ^= 0x80
			}
		}
		mustOK(t, os.WriteFile(path, data, 0o644))
		sc, err := scanSegmentFile(path)
		mustOK(t, err)
		if sc.sealed || sc.badHdr {
			t.Fatalf("trial %d: sealed=%v badHdr=%v", trial, sc.sealed, sc.badHdr)
		}
		valid, entries := df67RefScan(t, path, v2)
		if sc.valid != valid || !slices.Equal(sc.entries, entries) || sc.size != int64(len(data)) {
			t.Fatalf("trial %d (v2=%v, %d records, size %d): scan valid=%d entries=%d, incumbent valid=%d entries=%d",
				trial, v2, len(sizes), len(data), sc.valid, len(sc.entries), valid, len(entries))
		}
		os.Remove(path)
	}
}
