package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const row1069 = 60

type rowIdx1069 struct {
	off, bit, at uint64
	n            uint32
	sha          [32]byte
}

func encodeIndex1069(idx index1065, dedup bool) ([]byte, int, error) {
	origin, e := hex.DecodeString(idx.Origin)
	if e != nil || len(origin) != 32 {
		return nil, 0, fmt.Errorf("origin")
	}
	diff, e := hex.DecodeString(idx.DiffID)
	if e != nil || len(diff) != 32 {
		return nil, 0, fmt.Errorf("diff")
	}
	head := append([]byte("ZS3IDX1\x00"), origin...)
	head = append(head, diff...)
	head = binary.LittleEndian.AppendUint64(head, uint64(idx.Span))
	head = binary.LittleEndian.AppendUint32(head, uint32(len(idx.Rows)))
	table := make([]byte, 0, row1069*len(idx.Rows))
	var payload []byte
	type location struct {
		off uint64
		n   int
	}
	known := map[[32]byte]location{}
	unique := 0
	for _, x := range idx.Rows {
		h := sha256.Sum256(x.Dict)
		loc, ok := known[h]
		if !dedup || !ok {
			loc = location{uint64(len(payload)), len(x.Dict)}
			payload = append(payload, x.Dict...)
			known[h] = loc
			unique++
		} else if !bytes.Equal(payload[loc.off:loc.off+uint64(loc.n)], x.Dict) {
			return nil, 0, fmt.Errorf("digest collision")
		}
		table = binary.LittleEndian.AppendUint64(table, uint64(x.Off))
		table = binary.LittleEndian.AppendUint64(table, uint64(x.Bit))
		table = binary.LittleEndian.AppendUint64(table, loc.off)
		table = binary.LittleEndian.AppendUint32(table, uint32(loc.n))
		table = append(table, h[:]...)
	}
	h := sha256.Sum256(table)
	head = append(head, h[:]...)
	return append(append(head, table...), payload...), unique, nil
}
func openIndex1069(r io.ReaderAt, size int64, expectedOrigin, expectedDiff string) ([]rowIdx1069, int64, error) {
	const hs = 8 + 32 + 32 + 8 + 4 + 32
	h := make([]byte, hs)
	if _, e := r.ReadAt(h, 0); e != nil {
		return nil, 0, e
	}
	if string(h[:8]) != "ZS3IDX1\x00" || hex.EncodeToString(h[8:40]) != expectedOrigin || hex.EncodeToString(h[40:72]) != expectedDiff {
		return nil, 0, fmt.Errorf("index identity")
	}
	n := binary.LittleEndian.Uint32(h[80:84])
	if n == 0 || n > 65536 || int64(n)*row1069 > size-hs {
		return nil, 0, fmt.Errorf("table bound")
	}
	tab := make([]byte, int(n)*row1069)
	if _, e := r.ReadAt(tab, hs); e != nil {
		return nil, 0, e
	}
	if sha256.Sum256(tab) != [32]byte(h[84:116]) {
		return nil, 0, fmt.Errorf("table checksum")
	}
	rows := make([]rowIdx1069, n)
	start := int64(hs + len(tab))
	for i := range rows {
		t := tab[i*row1069:]
		row := rowIdx1069{binary.LittleEndian.Uint64(t), binary.LittleEndian.Uint64(t[8:]), binary.LittleEndian.Uint64(t[16:]), binary.LittleEndian.Uint32(t[24:]), [32]byte(t[28:60])}
		if row.at > uint64(size-start) || uint64(row.n) > uint64(size-start)-row.at || row.n > 64<<10 || i > 0 && (row.off <= rows[i-1].off || row.bit <= rows[i-1].bit) {
			return nil, 0, fmt.Errorf("row bounds")
		}
		rows[i] = row
	}
	return rows, start, nil
}
func TestBacklogGzipIndex1069(t *testing.T) {
	const origin = "a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7"
	const diff = "56d999ca053fe00efedf6a3d6f09fc87eb3897b0883adc7c35cdf6d007b17aa6"
	f, e := os.Open("/tmp/zs-oci1057-corpus/" + origin + ".gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil || fmtHex1069(h.Sum(nil)) != origin {
		t.Fatal("original hash", e)
	}
	f.Seek(0, 0)
	head, e := repDFGzipHeader(f)
	if e != nil {
		t.Fatal(e)
	}
	rawLen := st.Size() - int64(len(head)) - 8
	w := repDFNewWindow(64 << 10)
	br := &build1065{w: w, h: sha256.New(), limit: 512 << 20, lists: []index1065{{Origin: origin, DiffID: diff, Span: 1 << 20}, {Origin: origin, DiffID: diff, Span: 4 << 20}}}
	rr, e := repDFStreamParse(io.NewSectionReader(f, int64(len(head)), rawLen), w, br, repDFOptions{MaxBlocks: 1 << 18})
	if e != nil {
		t.Fatal(e)
	}
	if e = br.flush(); e != nil {
		t.Fatal(e)
	}
	if rr.Plain != 280243712 || rr.Consumed != rawLen || fmtHex1069(br.h.Sum(nil)) != diff {
		t.Fatal("complete original plain")
	}
	for _, ix := range br.lists {
		js, e := json.Marshal(ix)
		if e != nil {
			t.Fatal(e)
		}
		for _, dedup := range []bool{false, true} {
			wire, unique, e := encodeIndex1069(ix, dedup)
			if e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(t.TempDir(), "index")
			if e = os.WriteFile(p, wire, 0600); e != nil {
				t.Fatal(e)
			}
			in, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			// Whole index identity proof (external receipt) before relying on its local table.
			ih := sha256.New()
			if _, e = io.Copy(ih, in); e != nil || [32]byte(ih.Sum(nil)) != sha256.Sum256(wire) {
				t.Fatal("sidecar hash", e)
			}
			start := time.Now()
			rows, base, e := openIndex1069(in, int64(len(wire)), origin, diff)
			if e != nil || len(rows) != len(ix.Rows) {
				t.Fatal("index", e)
			}
			if len(rows) == 0 {
				t.Fatal("empty")
			}
			for i, row := range rows {
				if row.off != uint64(ix.Rows[i].Off) || row.bit != uint64(ix.Rows[i].Bit) {
					t.Fatal("row positioning")
				}
				b := make([]byte, row.n)
				if _, e = in.ReadAt(b, base+int64(row.at)); e != nil || sha256.Sum256(b) != row.sha || !bytes.Equal(b, ix.Rows[i].Dict) {
					t.Fatal("dict", e)
				}
			}
			lookup := time.Since(start)
			// Check four actual local decoded ranges with original native restart reference
			// using binary sidecar's independently addressed dictionaries.
			for _, o := range []int64{1000, 35030464, 140121856, 280178176} {
				i, _ := slices.BinarySearchFunc(rows, o, func(c rowIdx1069, o int64) int {
					if c.off < uint64(o) {
						return -1
					}
					if c.off > uint64(o) {
						return 1
					}
					return 0
				})
				if i == len(rows) || rows[i].off > uint64(o) {
					i--
				}
				row := rows[i]
				b := make([]byte, row.n)
				if _, e = in.ReadAt(b, base+int64(row.at)); e != nil || sha256.Sum256(b) != row.sha {
					t.Fatal("selected dict", e)
				}
				q := flate.NewReader(bytes.NewReader(b))
				dict, e := io.ReadAll(io.LimitReader(q, (32<<10)+1))
				q.Close()
				if e != nil || len(dict) != int(min(int64(row.off), 32<<10)) {
					t.Fatal("dictionary bytes", e)
				}
				ww := repDFNewWindow(64 << 10)
				ww.n = int64(row.off) - int64(len(dict))
				ww.Write(dict)
				r := &range1065{w: ww, lo: o, hi: o + 4096, at: int64(row.off)}
				off := int64(row.bit / 8)
				_, e = repDFStreamParseAt1065(io.NewSectionReader(f, int64(len(head))+off, rawLen-off), ww, r, repDFOptions{MaxBlocks: 1 << 18}, uint(row.bit%8))
				// Compare independent origin parse from raw source at same range, no reuse of sidecar data.
				ow := repDFNewWindow(64 << 10)
				originRange := &range1065{w: ow, lo: o, hi: o + 4096}
				_, oe := repDFStreamParseAt1065(io.NewSectionReader(f, int64(len(head)), rawLen), ow, originRange, repDFOptions{MaxBlocks: 1 << 18}, 0)
				if !errors.Is(e, enough1065) || !errors.Is(oe, enough1065) || !bytes.Equal(r.value, originRange.value) {
					t.Fatal("exact selected range", e, oe, o)
				}
			}
			in.Close()
			t.Logf("gzipindex1069 span=%d dedup=%t rows=%d unique=%d json=%d binary=%d table=%d verified_open_and_rows_ns=%d", ix.Span, dedup, len(rows), unique, len(js), len(wire), base, lookup)
		}
	}
}
func fmtHex1069(p []byte) string { return hex.EncodeToString(p) }
