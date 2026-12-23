package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// A reference codec for the immutable snapshot of core count tables only.
// Never used as GC authority or for production graph startup.
func graph214Encode(t *rcTable, mode string) []byte {
	ix := make([]int, 0, t.live)
	for i, n := range t.cnt {
		if n != 0 {
			ix = append(ix, i)
		}
	}
	sort.Slice(ix, func(i, j int) bool { return bytes.Compare(t.keys[ix[i]][:], t.keys[ix[j]][:]) < 0 })
	var header byte
	if t.ids != nil {
		header |= 1
	}
	if t.hw != nil {
		header |= 2
	}
	b := []byte{header}
	b = binary.AppendUvarint(b, uint64(len(ix)))
	if mode == "columns" {
		for _, i := range ix {
			b = append(b, t.keys[i][:]...)
		}
		for _, i := range ix {
			b = binary.AppendVarint(b, t.lens[i])
		}
		for _, i := range ix {
			b = binary.AppendUvarint(b, uint64(t.cnt[i]))
		}
		if t.ids != nil {
			for _, i := range ix {
				b = append(b, t.ids[i][:]...)
			}
			for _, i := range ix {
				b = binary.LittleEndian.AppendUint64(b, t.aux[i])
			}
		}
		if t.hw != nil {
			for _, i := range ix {
				b = binary.AppendUvarint(b, uint64(t.hw[i][0]))
			}
			for _, i := range ix {
				b = binary.AppendUvarint(b, uint64(t.hw[i][1]))
			}
		}
		h := sha256.Sum256(b)
		return append(b, h[:]...)
	}
	var prev [32]byte
	for _, i := range ix {
		k := t.keys[i]
		if mode == "compact" {
			n := 0
			for n < 32 && k[n] == prev[n] {
				n++
			}
			b = append(b, byte(n))
			b = append(b, k[n:]...)
			b = binary.AppendVarint(b, t.lens[i])
			b = binary.AppendUvarint(b, uint64(t.cnt[i]))
		} else {
			b = append(b, k[:]...)
			b = binary.LittleEndian.AppendUint64(b, uint64(t.lens[i]))
			b = binary.LittleEndian.AppendUint32(b, t.cnt[i])
		}
		if t.ids != nil {
			b = append(b, t.ids[i][:]...)
			b = binary.LittleEndian.AppendUint64(b, t.aux[i])
		}
		if t.hw != nil {
			if mode == "compact" {
				b = binary.AppendUvarint(b, uint64(t.hw[i][0]))
				b = binary.AppendUvarint(b, uint64(t.hw[i][1]))
			} else {
				b = binary.LittleEndian.AppendUint32(b, t.hw[i][0])
				b = binary.LittleEndian.AppendUint32(b, t.hw[i][1])
			}
		}
		prev = k
	}
	h := sha256.Sum256(b)
	return append(b, h[:]...)
}
func graph214Decode(src []byte, mode string) (*rcTable, error) {
	if len(src) < 34 {
		return nil, io.ErrUnexpectedEOF
	}
	body := src[:len(src)-32]
	h := sha256.Sum256(body)
	if !bytes.Equal(h[:], src[len(src)-32:]) {
		return nil, fmt.Errorf("digest")
	}
	flag := body[0]
	if flag > 3 {
		return nil, fmt.Errorf("flags")
	}
	b := body[1:]
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b))/4 {
		return nil, fmt.Errorf("count")
	}
	b = b[k:]
	if mode == "columns" {
		return graph214DecodeColumns(b, int(n), flag)
	}
	t := newRCTable(int(n), flag&1 != 0)
	if flag&2 != 0 {
		t.hw = make([]tierHW, 0, int(n))
	}
	var prev [32]byte
	readU := func() (uint64, error) {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, io.ErrUnexpectedEOF
		}
		b = b[k:]
		return v, nil
	}
	for range int(n) {
		var key [32]byte
		var length int64
		var count uint64
		if mode == "compact" {
			if len(b) < 1 || b[0] > 31 {
				return nil, fmt.Errorf("prefix")
			}
			p := int(b[0])
			b = b[1:]
			if len(b) < 32-p {
				return nil, io.ErrUnexpectedEOF
			}
			key = prev
			copy(key[p:], b[:32-p])
			b = b[32-p:]
			v, k := binary.Varint(b)
			if k <= 0 {
				return nil, io.ErrUnexpectedEOF
			}
			b = b[k:]
			length = v
			var e error
			count, e = readU()
			if e != nil {
				return nil, e
			}
		} else {
			if len(b) < 44 {
				return nil, io.ErrUnexpectedEOF
			}
			copy(key[:], b[:32])
			length = int64(binary.LittleEndian.Uint64(b[32:40]))
			count = uint64(binary.LittleEndian.Uint32(b[40:44]))
			b = b[44:]
		}
		if count == 0 || count > uint64(^uint32(0)) {
			return nil, fmt.Errorf("count")
		}
		if t.find(key) >= 0 {
			return nil, fmt.Errorf("duplicate")
		}
		i := t.slot(key)
		t.cnt[i] = uint32(count)
		t.lens[i] = length
		t.live++
		if flag&1 != 0 {
			if len(b) < 24 {
				return nil, io.ErrUnexpectedEOF
			}
			copy(t.ids[i][:], b[:16])
			t.aux[i] = binary.LittleEndian.Uint64(b[16:24])
			b = b[24:]
		}
		if flag&2 != 0 {
			if mode == "compact" {
				a, e := readU()
				if e != nil {
					return nil, e
				}
				z, e := readU()
				if e != nil || a > uint64(^uint32(0)) || z > uint64(^uint32(0)) {
					return nil, fmt.Errorf("tier count")
				}
				t.hw[i] = tierHW{uint32(a), uint32(z)}
			} else {
				if len(b) < 8 {
					return nil, io.ErrUnexpectedEOF
				}
				t.hw[i] = tierHW{binary.LittleEndian.Uint32(b[:4]), binary.LittleEndian.Uint32(b[4:8])}
				b = b[8:]
			}
		}
		prev = key
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing bytes")
	}
	return t, nil
}
func graph214DecodeColumns(b []byte, n int, flag byte) (*rcTable, error) {
	if n > len(b)/32 {
		return nil, io.ErrUnexpectedEOF
	}
	t := newRCTable(n, flag&1 != 0)
	if flag&2 != 0 {
		t.hw = make([]tierHW, 0, n)
	}
	for i := 0; i < n; i++ {
		key := [32]byte(b[:32])
		b = b[32:]
		if t.find(key) >= 0 {
			return nil, fmt.Errorf("duplicate")
		}
		if t.slot(key) != i {
			return nil, fmt.Errorf("slot order")
		}
	}
	readU := func() (uint64, error) {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, io.ErrUnexpectedEOF
		}
		b = b[k:]
		return v, nil
	}
	for i := range n {
		v, k := binary.Varint(b)
		if k <= 0 {
			return nil, io.ErrUnexpectedEOF
		}
		b = b[k:]
		t.lens[i] = v
	}
	for i := range n {
		v, e := readU()
		if e != nil || v == 0 || v > uint64(^uint32(0)) {
			return nil, fmt.Errorf("count")
		}
		t.cnt[i] = uint32(v)
		t.live++
	}
	if t.ids != nil {
		if n > len(b)/24 {
			return nil, io.ErrUnexpectedEOF
		}
		for i := range n {
			copy(t.ids[i][:], b[:16])
			b = b[16:]
		}
		for i := range n {
			t.aux[i] = binary.LittleEndian.Uint64(b[:8])
			b = b[8:]
		}
	}
	if t.hw != nil {
		for c := range 2 {
			for i := range n {
				v, e := readU()
				if e != nil || v > uint64(^uint32(0)) {
					return nil, fmt.Errorf("tier count")
				}
				t.hw[i][c] = uint32(v)
			}
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing bytes")
	}
	return t, nil
}
func graph214Equal(a, b *rcTable) bool {
	if a.live != b.live || (a.ids == nil) != (b.ids == nil) || (a.hw == nil) != (b.hw == nil) {
		return false
	}
	for i, n := range a.cnt {
		if n == 0 {
			continue
		}
		j := b.find(a.keys[i])
		if j < 0 || b.cnt[j] != n || a.lens[i] != b.lens[j] {
			return false
		}
		if a.ids != nil && (b.ids[j] != a.ids[i] || b.aux[j] != a.aux[i]) {
			return false
		}
		if a.hw != nil && b.hw[j] != a.hw[i] {
			return false
		}
	}
	return true
}
func TestBacklogGraph214TableCodec(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, count := range []int{2048, 8192} {
		for _, family := range []string{"unique", "shared"} {
			t.Run(fmt.Sprintf("%d/%s", count, family), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				for i := 0; i < count; i++ {
					body := []byte(fmt.Sprintf("actual record %d group %d", i, i%53))
					if family == "shared" {
						off := (i % 1024) * 4096
						body = raw[off : off+4096]
					}
					if _, e = seal199Put(s, "b", fmt.Sprintf("obj/%06d", i), body, "text/plain", nil); e != nil {
						t.Fatal(e)
					}
				}
				rr, rep := df49Mark(t, s, true)
				if !rr.OK() || s.graph == nil {
					t.Fatal(rep.GraphMark, rr.Issues)
				}
				checkAt := time.Now()
				df49Check(t, s, "native graph", rr)
				oracleWall := time.Since(checkAt)
				end, seq := s.journalEnd()
				fpAt := time.Now()
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(s.journal.log, 0, end))
				if e != nil || n != end {
					t.Fatal(n, e)
				}
				t.Logf("family=%s count=%d graph_bytes=%d journal_bytes=%d seq=%d journal_sha=%x fingerprint_wall=%s full_oracle_wall=%s", family, count, s.graph.bytes(), end, seq, h.Sum(nil), time.Since(fpAt), oracleWall)
				for _, x := range []struct {
					name string
					tab  *rcTable
				}{{"chunks", s.graph.chunks}, {"manifests", s.graph.mans}} {
					for _, mode := range []string{"fixed", "compact", "columns"} {
						at := time.Now()
						encoded := graph214Encode(x.tab, mode)
						enc := time.Since(at)
						var compressed bytes.Buffer
						w, e := flate.NewWriter(&compressed, 6)
						if e != nil {
							t.Fatal(e)
						}
						if _, e = w.Write(encoded); e != nil {
							t.Fatal(e)
						}
						if e = w.Close(); e != nil {
							t.Fatal(e)
						}
						at = time.Now()
						dec, e := graph214Decode(encoded, mode)
						rebuild := time.Since(at)
						if e != nil || !graph214Equal(x.tab, dec) {
							t.Fatal("table mismatch", x.name, e)
						}
						r := flate.NewReader(bytes.NewReader(compressed.Bytes()))
						b, e := io.ReadAll(r)
						r.Close()
						if e != nil || !bytes.Equal(b, encoded) {
							t.Fatal("archive mismatch", e)
						}
						t.Logf("family=%s count=%d table=%s mode=%s records=%d native_table_bytes=%d wire_bytes=%d deflate_bytes=%d encode=%s rebuild=%s", family, count, x.name, mode, x.tab.live, x.tab.bytes(), len(encoded), compressed.Len(), enc, rebuild)
					}
				}
			})
		}
	}
}
