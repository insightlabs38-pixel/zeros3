package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

type sparse4932Row struct {
	c []uint32
	v []byte
}

func sparse4932UV(p []byte, at *int) uint64 {
	v, n := binary.Uvarint(p[*at:])
	if n <= 0 {
		panic("varint")
	}
	*at += n
	return v
}
func sparse4932Pack(a []uint32, w int) []byte {
	var v uint64
	var o []byte
	n := 0
	for _, x := range a {
		v |= uint64(x) << n
		n += w
		for n >= 8 {
			o = append(o, byte(v))
			v >>= 8
			n -= 8
		}
	}
	if n > 0 {
		o = append(o, byte(v))
	}
	return o
}
func sparse4932Unpack(p []byte, n, w int) []uint32 {
	out := make([]uint32, n)
	var v uint64
	at, b := 0, 0
	for i := range out {
		for b < w {
			v |= uint64(p[at]) << b
			at++
			b += 8
		}
		out[i] = uint32(v & ((uint64(1) << w) - 1))
		v >>= w
		b -= w
	}
	if at != len(p) || v != 0 {
		panic("packed tail")
	}
	return out
}
func sparse4932Encode(c []uint32, dim uint32, mode string) []byte {
	p := binary.AppendUvarint(nil, uint64(len(c)))
	if len(c) == 0 {
		return p
	}
	if mode == "fixed" {
		for _, v := range c {
			p = binary.LittleEndian.AppendUint32(p, v)
		}
		return p
	}
	d := make([]uint32, len(c))
	d[0] = c[0]
	var mx uint32 = d[0]
	for i := 1; i < len(c); i++ {
		d[i] = c[i] - c[i-1] - 1
		mx = max(mx, d[i])
	}
	switch mode {
	case "varint":
		for _, v := range d {
			p = binary.AppendUvarint(p, uint64(v))
		}
	case "for":
		w := bits.Len32(mx)
		p = append(p, byte(w))
		p = append(p, sparse4932Pack(d, w)...)
	case "ef":
		w := max(0, bits.Len32(dim/uint32(len(c)))-1)
		p = append(p, byte(w))
		lo := make([]uint32, len(c))
		for i, x := range c {
			lo[i] = x & uint32((uint64(1)<<w)-1)
		}
		p = append(p, sparse4932Pack(lo, w)...)
		hi := make([]byte, (int(c[len(c)-1]>>w)+len(c)+7)/8)
		for i, x := range c {
			j := int(x>>w) + i
			hi[j/8] |= 1 << uint(j%8)
		}
		p = binary.AppendUvarint(p, uint64(len(hi)))
		p = append(p, hi...)
	}
	return p
}
func sparse4932Decode(p []byte, nrows int, mode string) [][]uint32 {
	out := make([][]uint32, nrows)
	at := 0
	for row := range out {
		n := int(sparse4932UV(p, &at))
		c := make([]uint32, n)
		if n > 0 {
			switch mode {
			case "fixed":
				for i := range c {
					c[i] = binary.LittleEndian.Uint32(p[at:])
					at += 4
				}
			case "varint":
				for i := range c {
					c[i] = uint32(sparse4932UV(p, &at))
					if i > 0 {
						c[i] += c[i-1] + 1
					}
				}
			case "for":
				w := int(p[at])
				at++
				b := (n*w + 7) / 8
				c = sparse4932Unpack(p[at:at+b], n, w)
				at += b
				for i := 1; i < n; i++ {
					c[i] += c[i-1] + 1
				}
			case "ef":
				w := int(p[at])
				at++
				b := (n*w + 7) / 8
				c = sparse4932Unpack(p[at:at+b], n, w)
				at += b
				h := int(sparse4932UV(p, &at))
				j := 0
				for i, v := range p[at : at+h] {
					for v != 0 {
						b := bits.TrailingZeros8(v)
						c[j] |= uint32(i*8+b-j) << w
						j++
						v &= v - 1
					}
				}
				at += h
				if j != n {
					panic("ef count")
				}
			}
		}
		out[row] = c
	}
	if at != len(p) {
		panic("trailing coordinates")
	}
	return out
}
func sparse4932Shuffle(p []byte, w int, undo bool) []byte {
	n := len(p) / w
	out := make([]byte, len(p))
	for i := 0; i < n; i++ {
		for j := 0; j < w; j++ {
			if undo {
				out[i*w+j] = p[j*n+i]
			} else {
				out[j*n+i] = p[i*w+j]
			}
		}
	}
	return out
}
func sparse4932File(t *testing.T, path, sha string) (uint32, int, []sparse4932Row) {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != sha {
		t.Fatal("source sha")
	}
	n, d, w := binary.LittleEndian.Uint32(b), binary.LittleEndian.Uint32(b[4:]), int(binary.LittleEndian.Uint32(b[8:]))
	at := 12
	rows := make([]sparse4932Row, n)
	for i := range rows {
		k := int(binary.LittleEndian.Uint32(b[at:]))
		at += 4
		r := &rows[i]
		for j := 0; j < k; j++ {
			r.c = append(r.c, binary.LittleEndian.Uint32(b[at:]))
			at += 4
			r.v = append(r.v, b[at:at+w]...)
			at += w
		}
	}
	if at != len(b) {
		t.Fatal("source extent")
	}
	return d, w, rows
}
func sparse4932PG(t *testing.T, path string) (uint32, int, []sparse4932Row) {
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	a, e := csv.NewReader(f).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	var dim uint32
	var rows []sparse4932Row
	for _, x := range a[1:] {
		b, e := hex.DecodeString(x[2])
		if e != nil {
			t.Fatal(e)
		}
		d, n := binary.BigEndian.Uint32(b), binary.BigEndian.Uint32(b[4:])
		if len(b) != 12+int(n)*8 || dim != 0 && d != dim {
			t.Fatal("pg vector")
		}
		dim = d
		r := sparse4932Row{}
		for j := uint32(0); j < n; j++ {
			r.c = append(r.c, binary.BigEndian.Uint32(b[12+j*4:]))
			r.v = binary.LittleEndian.AppendUint32(r.v, binary.BigEndian.Uint32(b[12+4*n+j*4:]))
		}
		rows = append(rows, r)
	}
	return dim, 4, rows
}
func TestSparseNativeCoordinate4932(t *testing.T) {
	var source []struct {
		Corpus, Mode string
		Files        []struct{ File, Sha string }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3358/out/source.json")
	if e != nil || json.Unmarshal(b, &source) != nil {
		t.Fatal(e)
	}
	var oracle []struct {
		Name      string
		Rows, NNZ int
		Models    []struct {
			Block         int
			Mode, Values  string
			CoordinateRaw int64
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4931/out/reference.json")
	if e != nil || json.Unmarshal(b, &oracle) != nil {
		t.Fatal(e)
	}
	by := map[string]map[string]int64{}
	for _, x := range oracle {
		m := map[string]int64{}
		for _, v := range x.Models {
			m[fmt.Sprintf("%d/%s", v.Block, v.Mode)] = v.CoordinateRaw
		}
		by[x.Name] = m
	}
	check := func(name string, dim uint32, w int, rows []sparse4932Row) {
		for _, block := range []int{16, 64, 128} {
			for _, mode := range []string{"fixed", "varint", "for", "ef"} {
				var coord, stored, shstored int64
				for i := 0; i < len(rows); i += block {
					part := rows[i:min(i+block, len(rows))]
					var c, v []byte
					for _, r := range part {
						c = append(c, sparse4932Encode(r.c, dim, mode)...)
						v = append(v, r.v...)
					}
					coord += int64(len(c))
					z := sparse4932Decode(c, len(part), mode)
					for j, cs := range z {
						if len(cs) != len(part[j].c) {
							t.Fatal("coords length")
						}
						for k, x := range cs {
							if x != part[j].c[k] {
								t.Fatal("coordinate identity")
							}
						}
					}
					for _, shuffle := range []bool{false, true} {
						v0 := v
						if shuffle {
							v0 = sparse4932Shuffle(v, w, false)
						}
						raw := binary.LittleEndian.AppendUint32(nil, uint32(len(c)))
						raw = binary.LittleEndian.AppendUint32(raw, uint32(len(v0)))
						raw = append(append(raw, c...), v0...)
						wire := arrayZstd(raw, true)
						q, e := arrayUnzstd(wire, int64(len(raw)))
						if e != nil || !bytes.Equal(raw, q) {
							t.Fatal("native exact wire", e)
						}
						if shuffle {
							if !bytes.Equal(sparse4932Shuffle(q[8+len(c):], w, true), v) {
								t.Fatal("shuffle")
							}
							shstored += int64(len(wire)) + 112
						} else {
							stored += int64(len(wire)) + 112
						}
					}
				}
				if coord != by[name][fmt.Sprintf("%d/%s", block, mode)] {
					t.Fatal("independent coordinate bytes", name, block, mode, coord)
				}
				t.Logf("%s block=%d mode=%s coord=%d native raw=%d shuffle=%d", name, block, mode, coord, stored+256, shstored+256)
			}
		}
	}
	for _, x := range source {
		d, w, r := sparse4932File(t, filepath.Join(os.Getenv("ZS3358_ROOT"), x.Files[0].File), x.Files[0].Sha)
		check(x.Corpus+"-"+x.Mode, d, w, r)
	}
	for _, name := range []string{"kos", "nips"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4926_ROOT"), name, "oracle.csv"))
		check("pg-real-"+name, d, w, r)
	}
	for _, name := range []string{"a", "b", "c"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4919_ROOT"), name, "oracle.csv"))
		check("pg-mutation-"+name, d, w, r)
	}
}
