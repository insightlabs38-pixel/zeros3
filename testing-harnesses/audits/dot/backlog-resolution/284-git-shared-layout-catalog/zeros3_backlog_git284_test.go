package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type git284Version struct {
	raw, meta []byte
	tab       []gitEntry
	c         *repCall
}

func git284Entry(dst []byte, e gitEntry) []byte {
	dst = append(dst, e.sha[:]...)
	return binary.AppendUvarint(dst, uint64(e.size))
}
func git284Stock(meta []byte, tab []gitEntry) []byte {
	out := binary.AppendUvarint(nil, uint64(len(meta)))
	out = append(out, meta...)
	out = binary.AppendUvarint(out, uint64(len(tab)))
	for _, e := range tab {
		out = git284Entry(out, e)
	}
	return out
}
func git284Catalog(versions []git284Version, selective bool) ([]byte, [][]byte, int, int) {
	freq := map[gitEntry]int{}
	for _, v := range versions {
		seen := map[gitEntry]bool{}
		for _, e := range v.tab {
			if !seen[e] {
				seen[e] = true
				freq[e]++
			}
		}
	}
	var cat []gitEntry
	ord := map[gitEntry]uint64{}
	for _, v := range versions {
		for _, e := range v.tab {
			if selective && freq[e] < 2 {
				continue
			}
			if _, ok := ord[e]; !ok {
				ord[e] = uint64(len(cat)) + 1
				cat = append(cat, e)
			}
		}
	}
	cb := binary.AppendUvarint(nil, uint64(len(cat)))
	for _, e := range cat {
		cb = git284Entry(cb, e)
	}
	id := sha256.Sum256(cb)
	var tables [][]byte
	direct, shared := 0, 0
	for _, v := range versions {
		out := append([]byte(nil), id[:]...)
		out = binary.AppendUvarint(out, uint64(len(v.meta)))
		out = append(out, v.meta...)
		out = binary.AppendUvarint(out, uint64(len(v.tab)))
		for _, e := range v.tab {
			n := ord[e]
			out = binary.AppendUvarint(out, n)
			if n == 0 {
				direct++
				out = git284Entry(out, e)
			} else {
				shared++
			}
		}
		tables = append(tables, out)
	}
	return cb, tables, direct, shared
}
func git284Decode(cat, table []byte) ([]byte, []gitEntry, error) {
	takeUV := func(p *[]byte) (uint64, error) {
		v, n := binary.Uvarint(*p)
		if n <= 0 {
			return 0, fmt.Errorf("varint")
		}
		*p = (*p)[n:]
		return v, nil
	}
	entry := func(p *[]byte) (gitEntry, error) {
		var e gitEntry
		if len(*p) < 32 {
			return e, fmt.Errorf("entry")
		}
		copy(e.sha[:], (*p)[:32])
		*p = (*p)[32:]
		n, err := takeUV(p)
		e.size = int64(n)
		return e, err
	}
	id := sha256.Sum256(cat)
	if len(table) < 32 || !bytes.Equal(id[:], table[:32]) {
		return nil, nil, fmt.Errorf("catalog identity")
	}
	table = table[32:]
	c := cat
	n, e := takeUV(&c)
	if e != nil || n > uint64(len(c)/33) {
		return nil, nil, fmt.Errorf("catalog count")
	}
	entries := make([]gitEntry, n)
	for i := range entries {
		entries[i], e = entry(&c)
		if e != nil {
			return nil, nil, e
		}
	}
	if len(c) != 0 {
		return nil, nil, fmt.Errorf("catalog trailing bytes")
	}
	ml, e := takeUV(&table)
	if e != nil || ml > uint64(len(table)) {
		return nil, nil, fmt.Errorf("meta")
	}
	meta := table[:ml]
	table = table[ml:]
	n, e = takeUV(&table)
	if e != nil || n > uint64(len(table)) {
		return nil, nil, fmt.Errorf("table count")
	}
	result := make([]gitEntry, n)
	for i := range result {
		ix, e := takeUV(&table)
		if e != nil || ix > uint64(len(entries)) {
			return nil, nil, fmt.Errorf("ordinal")
		}
		if ix == 0 {
			result[i], e = entry(&table)
			if e != nil {
				return nil, nil, e
			}
		} else {
			result[i] = entries[ix-1]
		}
	}
	if len(table) != 0 {
		return nil, nil, fmt.Errorf("table trailing bytes")
	}
	return meta, result, nil
}
func TestBacklogGit284SharedCatalog(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_284_ROOT")
	for _, family := range []string{"hiredis", "versioned"} {
		t.Run(family, func(t *testing.T) {
			var versions []git284Version
			var stockRaw, stockPrice int64
			totalRows := 0
			for i := 0; i < 4; i++ {
				raw, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("%s-%d.pack", family, i)))
				if e != nil {
					t.Fatal(e)
				}
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				s.repEnsure()
				b := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer b.close()
				b.sink.Abort()
				b.src.mem = make(map[[32]byte][]byte)
				b.sink = b.newSink()
				b.depth = 1
				rep, e := b.encodeGit(bytes.NewReader(raw), int64(len(raw)))
				if e != nil {
					t.Fatal("native Git encode", e)
				}
				id, e := b.finishRep(rep)
				if e != nil {
					t.Fatal(e)
				}
				if e = b.flush(); e != nil {
					t.Fatal(e)
				}
				if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
					t.Fatal("exact native pack proof", e)
				}
				c := b.env.call(id, rep, 1, nil, io.Discard)
				meta, tab, e := gitTable(c)
				if e != nil {
					t.Fatal(e)
				}
				v := git284Version{raw, meta, tab, c}
				versions = append(versions, v)
				st := git284Stock(meta, tab)
				stockRaw += int64(len(st))
				stockPrice += packPriceLen(st) + packRecordBytes
				totalRows += len(tab)
				t.Logf("family=%s version=%d pack=%d rows=%d meta=%d native_table_bytes=%d", family, i, len(raw), len(tab), len(meta), len(st))
			}
			for _, selective := range []bool{false, true} {
				cat, tables, direct, shared := git284Catalog(versions, selective)
				rawBytes, price := int64(len(cat)), packPriceLen(cat)+packRecordBytes
				for i, v := range versions {
					meta, tab, e := git284Decode(cat, tables[i])
					if e != nil || !bytes.Equal(meta, v.meta) || !reflect.DeepEqual(tab, v.tab) {
						t.Fatal("exact table", i, e)
					}
					if !bytes.Equal(git284Stock(meta, tab), git284Stock(v.meta, v.tab)) {
						t.Fatal("canonical table bytes")
					}
					var out bytes.Buffer
					sizes := map[[32]byte]int64{}
					for _, e := range tab {
						sizes[e.sha] = e.size
					}
					e = repGitRebuildSeq(meta, tab, func(h [32]byte) ([]byte, error) { return v.c.getExact(h, sizes[h]) }, &out)
					if e != nil || !bytes.Equal(out.Bytes(), v.raw) || sha256.Sum256(out.Bytes()) != sha256.Sum256(v.raw) {
						t.Fatal("native exact pack from reconstructed table", i, e)
					}
					rawBytes += int64(len(tables[i]))
					price += packPriceLen(tables[i]) + packRecordBytes
				}
				t.Logf("family=%s selective=%t total_rows=%d direct=%d shared=%d catalog=%d stock_raw=%d stock_pack_estimate=%d new_raw=%d new_pack_estimate=%d", family, selective, totalRows, direct, shared, len(cat), stockRaw, stockPrice, rawBytes, price)
			}
		})
	}
}
