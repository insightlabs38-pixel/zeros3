package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func toy58(b []byte) dataset {
	d := dataset{}
	for i, v := range b {
		n := 5 + uint64(v)
		if i%19 == 0 {
			n += 1 << 14
		}
		x := uint64(v % 11)
		d.data = append(d.data, pair{n, x})
		d.full = append(d.full, point{i, d.size, d.size + n, d.records})
		d.size += n
		d.records += x
	}
	d.full = append(d.full, point{len(d.data), d.size, d.size + 17, d.records})
	d.size += 17
	d.tail = 17
	d.source = sha256.Sum256(b)
	return d
}
func TestLR58Sealed(t *testing.T) {
	d := toy58(bytes.Repeat([]byte{45, 17, 8, 83, 0, 125, 222, 1, 15, 43}, 98))
	for n := 1; n <= 32; n *= 2 {
		for _, top := range []int{1, 2} {
			for m := range methods {
				x, k, _, _ := buildIndex(d.data, d.size, d.source, n, top, m)
				r := &meter{r: bytes.NewReader(x)}
				a, e := openIndex(r, k)
				if e != nil {
					t.Fatal(n, top, m, e)
				}
				for _, i := range []int{0, 1, len(d.full) / 2, len(d.full) - 2, len(d.full) - 1} {
					for _, v := range []uint64{d.full[i].start, d.full[i].end - 1} {
						p, e := a.locate(r, v)
						if e != nil || p != d.full[i] {
							t.Fatal(n, top, m, i, e, p, d.full[i])
						}
					}
				}
				// Corrupt the requested last leaf after validating the root. A trusted
				// directory must not turn leaf bytes into an unchecked lookup.
				bad := bytes.Clone(x)
				bad[len(bad)-1] ^= 1
				rb := &meter{r: bytes.NewReader(bad)}
				if _, e := a.locate(rb, d.full[len(d.full)-2].start); e == nil {
					t.Fatal("corrupt projection", n, top, m)
				}
			}
		}
	}
}
func FuzzLR58Projection(f *testing.F) {
	f.Add([]byte{19, 1, 0, 0, 50, 6})
	f.Add([]byte{1, 1, 1, 1, 2, 3, 4})
	f.Add([]byte{255, 255, 255, 32, 0, 3})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) == 0 || len(b) > 512 {
			return
		}
		d := toy58(b)
		n := 1 + int(b[0]%64)
		for _, top := range []int{1, 2} {
			for m := range methods {
				x, k, _, _ := buildIndex(d.data, d.size, d.source, n, top, m)
				q := &meter{r: bytes.NewReader(x)}
				a, e := openIndex(q, k)
				if e != nil {
					t.Fatal(n, top, m, e)
				}
				i := int(b[len(b)-1]) % len(d.full)
				for _, v := range []uint64{0, d.full[i].start, d.full[i].end - 1, d.size - 1} {
					p, e := a.locate(q, v)
					if e != nil || p != reference(d, v) {
						t.Fatal(n, top, m, e)
					}
				}
			}
		}
	})
}
