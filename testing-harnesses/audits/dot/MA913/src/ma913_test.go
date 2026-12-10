package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"testing"
)

func ma913Blocks(t *testing.T, fn string, width int) [][]byte {
	f, e := os.Open("../../ma849/archives/" + fn + ".tar.gz")
	mustOK(t, e)
	defer f.Close()
	gz, e := gzip.NewReader(f)
	mustOK(t, e)
	defer gz.Close()
	tr := tar.NewReader(gz)
	var out [][]byte
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag != tar.TypeReg || h.Size == 0 {
			continue
		}
		for left := h.Size; left > 0; {
			k := min(left, int64(width))
			b := make([]byte, k)
			_, e = io.ReadFull(tr, b)
			mustOK(t, e)
			out = append(out, b)
			left -= k
		}
	}
	if len(out) < 100 {
		t.Fatal("unexpectedly few regular-file source blocks")
	}
	return out
}
func ma913Cuts(t *testing.T, table []byte, width int) []int {
	if width == 0 {
		return []int{0, len(table)}
	}
	n, p := binary.Uvarint(table)
	if n == 0 || p <= 0 {
		t.Fatal("empty native table")
	}
	cuts := []int{0}
	prev := byte(0)
	for i := uint64(0); i < n; i++ {
		if len(table)-p < 33 {
			t.Fatal("short native row")
		}
		x := table[p] >> uint(8-width)
		if i > 0 && x != prev {
			cuts = append(cuts, p)
		}
		prev = x
		_, q := binary.Uvarint(table[p+32:])
		if q <= 0 {
			t.Fatal("bad native row")
		}
		p += 32 + q
	}
	if p != len(table) {
		t.Fatal("trailing table bytes")
	}
	return append(cuts, p)
}
func TestMA913CARTableHistory(t *testing.T) {
	type priceSet map[[32]byte]int64
	histories := [][]string{
		{"curl-8_10_1", "curl-8_15_0", "curl-8_17_0"},
		{"release-1.26.3", "release-1.28.0", "release-1.29.4"},
		{"jq-1.6", "jq-1.7", "jq-1.8.1"},
	}
	for fam, versions := range histories {
		for _, width := range []int{4096, 32768} {
			t.Run(fmt.Sprintf("%d/%d", fam, width), func(t *testing.T) {
				var comps, all [4][]priceSet
				memo := priceSet{}
				charge := func(set priceSet, id [32]byte, b []byte) {
					if memo[id] == 0 {
						memo[id] = packPriceLen(b) + packRecordBytes
					}
					set[id] = memo[id]
				}
				for _, fn := range versions {
					blocks := ma913Blocks(t, fn, width)
					original := repTestCAR(blocks)
					p, e := buildCAR(bytes.NewReader(original), int64(len(original)))
					mustOK(t, e)
					head, table, tail := p.marshalParts()
					for arm, bits := range []int{0, 3, 5, 7} {
						src := newRepMem()
						bodies := priceSet{}
						for _, b := range blocks {
							id := src.put(b)
							charge(bodies, id, b)
						}
						cuts := ma913Cuts(t, table, bits)
						out := repObject{Kind: repKindCAR, Size: int64(len(original))}
						tables := priceSet{}
						for g := 1; g < len(cuts); g++ {
							c := newCDCChunker(bytes.NewReader(table[cuts[g-1]:cuts[g]]))
							for {
								v, e := c.nextView()
								if e == io.EOF {
									break
								}
								mustOK(t, e)
								id := src.put(v)
								if id != sha256.Sum256(v) {
									t.Fatal("wrong component digest")
								}
								charge(tables, id, v)
								out.Members = append(out.Members, repMember{Role: repStored, SHA: id, Size: int64(len(v))})
							}
							c.release()
						}
						out.Recipe = binary.AppendUvarint(nil, uint64(len(head)))
						out.Recipe = append(append(out.Recipe, head...), tail...)
						root, e := out.marshal()
						mustOK(t, e)
						id := src.put(root)
						charge(tables, id, root)
						c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(id)
						mustOK(t, e)
						var replay bytes.Buffer
						c.W = &replay
						mustOK(t, (repCARDecoder{}).Decode(c))
						if !bytes.Equal(replay.Bytes(), original) {
							t.Fatal("archive bytes changed")
						}
						comps[arm] = append(comps[arm], tables)
						for h, k := range tables {
							bodies[h] = k
						}
						all[arm] = append(all[arm], bodies)
						t.Logf("input=%s blockWidth=%d blocks=%d tableLen=%d bits=%d members=%d rootLen=%d archiveHash=%x", fn, width, len(blocks), len(table), bits, len(out.Members), len(root), sha256.Sum256(original))
					}
				}
				price := func(in []priceSet) (int64, int) {
					u := priceSet{}
					for _, s := range in {
						for d, n := range s {
							u[d] = n
						}
					}
					var n int64
					for _, a := range u {
						n += a
					}
					return n, len(u)
				}
				for _, keep := range []int{1, 2, 3} {
					for arm, bits := range []int{0, 3, 5, 7} {
						m, c := price(comps[arm][3-keep:])
						a, n := price(all[arm][3-keep:])
						t.Logf("MA913 family=%d width=%d keep=%d bits=%d metadata=%d full=%d metaObjects=%d totalObjects=%d", fam, width, keep, bits, m, a, c, n)
					}
				}
			})
		}
	}
}
