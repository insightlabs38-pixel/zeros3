package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const ix139Width = 39

func ix139Encode(es []packEntry) ([]byte, error) {
	b := append([]byte("IX139"), binary.LittleEndian.AppendUint32(nil, uint32(len(es)))...)
	off := uint64(packHeaderSize)
	for _, e := range es {
		if !e.v2 || e.off != off+packRecordHeaderSizeV2 || e.stored >= 1<<24 || e.logical >= 1<<24 {
			return nil, fmt.Errorf("not contiguous exact v2 record")
		}
		b = append(b, e.sha[:]...)
		var z [7]byte
		putU24(z[:3], e.stored)
		putU24(z[3:6], e.logical)
		z[6] = e.codec
		b = append(b, z[:]...)
		off = e.off + uint64(e.stored)
	}
	b = binary.LittleEndian.AppendUint64(b, off)
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, packCRC))
	return b, nil
}
func ix139Decode(b []byte) ([]packEntry, error) {
	bad := fmt.Errorf("invalid compact index prototype")
	if len(b) < 21 || string(b[:5]) != "IX139" || binary.LittleEndian.Uint32(b[len(b)-4:]) != crc32.Checksum(b[:len(b)-4], packCRC) {
		return nil, bad
	}
	count := int(binary.LittleEndian.Uint32(b[5:9]))
	if count < 0 || count != (len(b)-21)/ix139Width || (len(b)-21)%ix139Width != 0 {
		return nil, bad
	}
	end := binary.LittleEndian.Uint64(b[len(b)-12 : len(b)-4])
	d := b[9 : len(b)-12]
	es := make([]packEntry, count)
	off := uint64(packHeaderSize)
	for i := range es {
		p := d[i*ix139Width:]
		e := &es[i]
		copy(e.sha[:], p[:32])
		e.stored = getU24(p[32:35])
		e.logical = getU24(p[35:38])
		e.codec = p[38]
		e.v2 = true
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return nil, err
		}
		e.off = off + packRecordHeaderSizeV2
		off = e.off + uint64(e.stored)
		if off > end {
			return nil, bad
		}
	}
	if off != end {
		return nil, bad
	}
	return es, nil
}
func ix139Test(t *testing.T, s *Store, data [][]byte, compress bool) {
	t.Helper()
	all := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, q := range data {
		h := sha256.Sum256(q)
		if all[h] == nil {
			all[h] = q
			batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
		}
	}
	comp := newBlockCompressor(compress, 0)
	p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) {
		q := all[h]
		if q == nil {
			return nil, fmt.Errorf("missing")
		}
		return q, nil
	}, func(_ compactCandidate, e error) error { return e }, comp)
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	info, es, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	v, e := ix139Encode(es)
	if e != nil {
		t.Fatal(e)
	}
	got, e := ix139Decode(v)
	if e != nil || len(got) != len(es) {
		t.Fatal(e)
	}
	var index []byte
	for i, x := range got {
		if x != es[i] {
			t.Fatal("exact index row")
		}
		var row [packIndexEntrySize]byte
		putPackIndexEntry(row[:], x)
		index = append(index, row[:]...)
	}
	idxOff := info.size - int64(len(index)) - packFooterSize
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	originalIndex := make([]byte, len(index))
	if _, e = f.ReadAt(originalIndex, idxOff); e != nil || !bytes.Equal(index, originalIndex) {
		t.Fatal("exact native index bytes", e)
	}
	footer := make([]byte, packFooterSize)
	if _, e = f.ReadAt(footer, info.size-packFooterSize); e != nil {
		t.Fatal(e)
	}
	// Prototype container holds unchanged body and original footer, compact
	// index separately checks CRC; it is not readable by current native engine
	// until expanded. This directly measures filesystem allocation.
	x, e := os.CreateTemp(t.TempDir(), "compact-index-*.prototype")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = io.CopyN(x, f, idxOff); e != nil {
		t.Fatal(e)
	}
	if _, e = x.Write(v); e != nil {
		t.Fatal(e)
	}
	if _, e = x.Write(footer); e != nil {
		t.Fatal(e)
	}
	if e = x.Sync(); e != nil {
		t.Fatal(e)
	}
	fi, e := x.Stat()
	if e != nil {
		t.Fatal(e)
	}
	compactAlloc := allocatedBytes(x.Name())
	x.Close()
	// Decode from actually written file, reinstate original layout, and
	// verify unchanged original envelope ID and each decoded record.
	xf, e := os.Open(x.Name())
	if e != nil {
		t.Fatal(e)
	}
	defer xf.Close()
	vv := make([]byte, len(v))
	if _, e = xf.ReadAt(vv, idxOff); e != nil {
		t.Fatal(e)
	}
	again, e := ix139Decode(vv)
	if e != nil {
		t.Fatal(e)
	}
	expand, e := os.CreateTemp(t.TempDir(), "expanded-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = io.CopyN(expand, xf, idxOff); e != nil {
		t.Fatal(e)
	}
	for _, r := range again {
		var row [packIndexEntrySize]byte
		putPackIndexEntry(row[:], r)
		if _, e = expand.Write(row[:]); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = expand.Write(footer); e != nil {
		t.Fatal(e)
	}
	if e = expand.Close(); e != nil {
		t.Fatal(e)
	}
	exact, rows, e := verifyPackFile(expand.Name())
	if e != nil || exact.id != info.id || len(rows) != len(es) {
		t.Fatal("native re-expanded verification", e)
	}
	for i := range rows {
		if rows[i] != es[i] {
			t.Fatal("expanded row identity")
		}
	}
	var timing [2]time.Duration
	for arm := 0; arm < 2; arm++ {
		c := heat93CPU()
		for range 8 {
			if arm == 0 {
				r, _, e := readPackLayout(f, info.size)
				if e != nil || len(r) != len(es) {
					t.Fatal(e)
				}
			} else {
				buf := make([]byte, len(v))
				if _, e := xf.ReadAt(buf, idxOff); e != nil {
					t.Fatal(e)
				}
				r, e := ix139Decode(buf)
				if e != nil || len(r) != len(es) {
					t.Fatal(e)
				}
			}
		}
		timing[arm] = heat93CPU() - c
	}
	t.Logf("records=%d source_pack=%d compact_prototype=%d source_alloc=%d compact_alloc=%d native_index=%d compact_index=%d indexSHA=%x native_id=%s native_layoutCPU=%s compact_indexCPU=%s", len(es), info.size, fi.Size(), allocatedBytes(p), compactAlloc, len(index), len(v), sha256.Sum256(index), info.id, timing[0], timing[1])
}
func TestBacklogIndex139(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	t.Run("actual-dense-small-records", func(t *testing.T) {
		var data [][]byte
		seen := map[[32]byte]bool{}
		for off := 0; off < len(b) && len(data) < 40000; {
			n := min(128+int(b[off]), len(b)-off)
			q := b[off : off+n]
			off += n
			h := sha256.Sum256(q)
			if seen[h] {
				continue
			}
			seen[h] = true
			data = append(data, q)
		}
		if len(data) < 30000 {
			t.Fatal("fixture")
		}
		ix139Test(t, s, data, false)
	})
	t.Run("reference-rich-real-small-objects", func(t *testing.T) {
		ix139Test(t, s, def134Files(t, filepath.Join(root, "ref72-structured", "cldr-numbers", "01")), true)
	})
	t.Run("actual-ordinary-cdc", func(t *testing.T) {
		var d [][]byte
		ch := newCDCChunker(bytes.NewReader(b[:8<<20]))
		defer ch.release()
		for {
			q, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			d = append(d, bytes.Clone(q))
		}
		ix139Test(t, s, d, true)
	})
}
