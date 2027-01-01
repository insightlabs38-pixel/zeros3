package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type mixed5366 struct {
	header, tags, ranks, narrow, wide []byte
	n, d                              int
}

func make5366(t TypedType, keys []string, vals [][]byte, stock []byte, b *vecBlock) mixed5366 {
	x := mixed5366{header: bytes.Clone(stock[:len(stock)-len(b.elems)]), n: len(keys), d: int(t.Dim)}
	n := (len(vals) + 63) / 64
	x.tags = make([]byte, n*8)
	x.ranks = make([]byte, (n+1)*4)
	count := 0
	for i, v := range vals {
		if i%64 == 0 {
			binary.LittleEndian.PutUint32(x.ranks[(i/64)*4:], uint32(count))
		}
		if t.vecLeast(v, vecU8) == vecU8 {
			word := x.tags[(i/64)*8:]
			binary.LittleEndian.PutUint64(word, binary.LittleEndian.Uint64(word)|uint64(1)<<uint(i%64))
			count++
			for j := 0; j < len(v); j += 4 {
				x.narrow = append(x.narrow, byte(math.Float32frombits(binary.LittleEndian.Uint32(v[j:]))))
			}
		} else {
			x.wide = append(x.wide, v...)
		}
	}
	binary.LittleEndian.PutUint32(x.ranks[n*4:], uint32(count))
	return x
}
func (x mixed5366) row(i int) []byte {
	word := binary.LittleEndian.Uint64(x.tags[(i/64)*8:])
	rank := int(binary.LittleEndian.Uint32(x.ranks[(i/64)*4:])) + bits.OnesCount64(word&((uint64(1)<<uint(i%64))-1))
	if word&(uint64(1)<<uint(i%64)) == 0 {
		off := (i - rank) * x.d * 4
		return x.wide[off : off+x.d*4]
	}
	off := rank * x.d
	out := make([]byte, 0, x.d*4)
	for _, v := range x.narrow[off : off+x.d] {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(float32(v)))
	}
	return out
}
func (x mixed5366) wire() []byte {
	// Test-only carrier grammar. Explicit size and original native tuple prefix; no production magic or parser.
	b := []byte("MXR1")
	b = binary.LittleEndian.AppendUint32(b, uint32(len(x.header)))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(x.narrow)))
	b = append(b, x.header...)
	b = append(b, x.tags...)
	b = append(b, x.ranks...)
	b = append(b, x.narrow...)
	return append(b, x.wide...)
}
func parse5366(b []byte, n, d int) (mixed5366, error) {
	if len(b) < 12 || string(b[:4]) != "MXR1" || n <= 0 || d <= 0 {
		return mixed5366{}, fmt.Errorf("header")
	}
	h, z := int(binary.LittleEndian.Uint32(b[4:8])), int(binary.LittleEndian.Uint32(b[8:12]))
	words := (n + 63) / 64
	tags, ranks := words*8, (words+1)*4
	if h < 12 || h > len(b)-12 || tags+ranks > len(b)-12-h || z > len(b)-12-h-tags-ranks {
		return mixed5366{}, fmt.Errorf("span")
	}
	at := 12 + h
	x := mixed5366{header: b[12:at], tags: b[at : at+tags], ranks: b[at+tags : at+tags+ranks], n: n, d: d}
	at += tags + ranks
	x.narrow = b[at : at+z]
	x.wide = b[at+z:]
	count := 0
	for i := 0; i < words; i++ {
		if binary.LittleEndian.Uint32(x.ranks[i*4:]) != uint32(count) {
			return mixed5366{}, fmt.Errorf("rank")
		}
		word := binary.LittleEndian.Uint64(x.tags[i*8:])
		if i == words-1 && n%64 != 0 && word>>uint(n%64) != 0 {
			return mixed5366{}, fmt.Errorf("padding")
		}
		count += bits.OnesCount64(word)
	}
	if binary.LittleEndian.Uint32(x.ranks[words*4:]) != uint32(count) || len(x.narrow) != count*d || len(x.wide) != (n-count)*d*4 {
		return mixed5366{}, fmt.Errorf("lane")
	}
	return x, nil
}
func TestMixedVectorCarrier5366(t *testing.T) {
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	if d != 128 || len(raw) != 10000 {
		t.Fatal("actual source")
	}
	var schema TypedSchema
	if e := json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.TypedCreate(&schema, "mixed carrier reference")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.TypedOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	field, ok := rd.Schema().Field("v")
	if !ok {
		t.Fatal("field")
	}
	typ := field.Type
	warm, cold := newPackCompressor(), newPackCompressor()
	cold.native = true
	for _, fraction := range []int{0, 1, 10, 50, 100} {
		n := 2048
		keys := make([]string, n)
		vals := make([][]byte, n)
		for i := range n {
			kt, e := rd.Schema().Tuple([]TypedValue{TypedInt(int64(i))})
			if e != nil {
				t.Fatal(e)
			}
			keys[i] = string(kt)
			vals[i] = bytes.Clone(raw[i])
		}
		r := rand.New(rand.NewSource(5366))
		for _, i := range r.Perm(n)[:n*fraction/100] {
			fs := floats5315(vals[i], d)
			norm := float64(0)
			for _, v := range fs {
				norm += v * v
			}
			norm = math.Sqrt(norm)
			if norm > 0 {
				for j, v := range fs {
					binary.LittleEndian.PutUint32(vals[i][4*j:], math.Float32bits(float32(v/norm)))
				}
			}
		}
		// Separate controlled signed zero ensures exact byte coding, not numerical equality.
		if fraction == 10 {
			binary.LittleEndian.PutUint32(vals[0], 1<<31)
		}
		start, size := 0, 0
		var rawOld, rawNew, warmOld, warmNew, coldOld, coldNew, blocks, selected int
		flush := func(end int) {
			k, v := keys[start:end], vals[start:end]
			stock := typ.vecEncode(k, v)
			b, e := typ.vecParseBlock(stock)
			if e != nil {
				t.Fatal(e)
			}
			x := make5366(typ, k, v, stock, b)
			alt := x.wire()
			x, e = parse5366(alt, len(k), d)
			if e != nil {
				t.Fatal(e)
			}
			for _, i := range r.Perm(len(k)) {
				if !bytes.Equal(v[i], b.bytes(i)) || !bytes.Equal(v[i], x.row(i)) {
					t.Fatal("row identity", fraction, start, i)
				}
				selected++
			}
			rawOld += len(stock)
			rawNew += len(alt)
			z, _ := warm.encode(stock)
			warmOld += len(z)
			z, _ = warm.encode(alt)
			warmNew += len(z)
			z, _ = cold.encode(stock)
			coldOld += len(z)
			z, _ = cold.encode(alt)
			coldNew += len(z)
			blocks++
			start = end
			size = 0
		}
		for i := range n {
			w := vecWeight(keys[i], len(vals[i]))
			size += w
			if vecEnds(keys[i], w, size) {
				flush(i + 1)
			}
		}
		if start < n {
			flush(n)
		}
		if selected != n {
			t.Fatal("coverage")
		}
		t.Logf("mixed%d actual rows%d blocks%d raw%d/%d warm%d/%d cold%d/%d", fraction, selected, blocks, rawOld, rawNew, warmOld, warmNew, coldOld, coldNew)
	}
}
