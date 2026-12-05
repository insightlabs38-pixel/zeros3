package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

// df40SeedDesc returns a real descriptor and one real segment (header+index
// bytes, its meta and store) from a small sealed store.
func df40SeedSealed(f *testing.F) (desc []byte, store [16]byte, m sealSegMeta, hdrIdx []byte) {
	f.Helper()
	dir := f.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		f.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		f.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		if _, err := s.PutObject("b", string(rune('a'+i%26)), []byte{byte(i)}, "text/plain", nil); err != nil {
			f.Fatal(err)
		}
	}
	if _, err := s.maintainJournalSeal(1); err != nil {
		f.Fatal(err)
	}
	s.Close()
	desc, err = os.ReadFile(filepath.Join(dir, "journal", journalSealDesc))
	if err != nil {
		f.Fatal(err)
	}
	d, err := decodeSealDesc(desc)
	if err != nil {
		f.Fatal(err)
	}
	m = d.Segs[0]
	seg, err := os.ReadFile(filepath.Join(dir, "journal", journalHistoryDir, m.name()))
	if err != nil {
		f.Fatal(err)
	}
	n := int(binary.BigEndian.Uint32(seg[56:60]))
	ix := len(seg) - 32 - n*sealIndexEntrySize
	return desc, d.Store, m, append(append([]byte(nil), seg[:sealSegHeaderSize]...), seg[ix:len(seg)-32]...)
}

// FuzzDF40SealDesc: any body that decodes (with its own digest appended) is
// canonical, tiles [0, End) with a consecutive sequence chain, and binds
// whole hash blocks consistent with End.
func FuzzDF40SealDesc(f *testing.F) {
	desc, _, _, _ := df40SeedSealed(f)
	f.Add(desc[:len(desc)-32])
	f.Add([]byte(sealDescMagic))
	f.Fuzz(func(t *testing.T, body []byte) {
		sum := sha256.Sum256(body)
		b := append(append([]byte(nil), body...), sum[:]...)
		d, err := decodeSealDesc(b)
		if err != nil {
			return
		}
		if !bytes.Equal(d.encode(), b) {
			t.Fatal("noncanonical descriptor accepted")
		}
		at, seq := int64(0), uint64(1)
		for _, s := range d.Segs {
			if s.Start != at || s.End <= s.Start || s.FirstSeq != seq || s.LastSeq < s.FirstSeq || s.Size <= 0 {
				t.Fatalf("broken chain accepted: %+v", s)
			}
			at, seq = s.End, s.LastSeq+1
		}
		if at != d.End || (len(d.Segs) > 0 && seq-1 != d.LastSeq) || d.HashBlock <= 0 || int64(len(d.Blocks)) != d.End/d.HashBlock {
			t.Fatalf("descriptor bounds accepted: end %d seq %d blocks %d", d.End, d.LastSeq, len(d.Blocks))
		}
	})
}

// FuzzDF40SealSegment: an accepted header+index describes blocks that tile the
// segment's logical range, lie inside the file and do not overlap.
func FuzzDF40SealSegment(f *testing.F) {
	_, store, m, hdrIdx := df40SeedSealed(f)
	f.Add(hdrIdx)
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < sealSegHeaderSize {
			return
		}
		idx, err := parseSealSegment(store, m, b[:sealSegHeaderSize], b[sealSegHeaderSize:])
		if err != nil {
			return
		}
		at, comp := m.Start, int64(sealSegHeaderSize)
		for _, e := range idx {
			if e.logOff != at || e.logLen <= 0 || e.compOff != comp || e.compLen <= 0 {
				t.Fatalf("index accepted a gap or overlap: %+v", e)
			}
			at, comp = at+e.logLen, comp+e.compLen
		}
		if at != m.End || comp+int64(len(idx))*sealIndexEntrySize+32 != m.Size {
			t.Fatalf("index accepted a wrong extent: logical %d/%d file %d/%d", at, m.End, comp, m.Size)
		}
	})
}

// FuzzDF40SealBlock: the block decoder returns exactly logLen bytes whose
// CRC-32C is the index's, or an error; never a panic or an over-read.
func FuzzDF40SealBlock(f *testing.F) {
	plain := bytes.Repeat([]byte("ZSJ1 frame bytes "), 100)
	var c bytes.Buffer
	w, _ := flate.NewWriter(&c, 6)
	w.Write(plain)
	w.Close()
	f.Add(c.Bytes(), uint16(len(plain)), crc32.Checksum(plain, castagnoliTable))
	f.Fuzz(func(t *testing.T, comp []byte, n uint16, crc uint32) {
		out, err := inflateSealBlock(comp, sealIndexEntry{logLen: int64(n), crc: crc}, "fuzz")
		if err != nil {
			return
		}
		if len(out) != int(n) || crc32.Checksum(out, castagnoliTable) != crc {
			t.Fatal("block accepted with the wrong length or CRC")
		}
	})
}
