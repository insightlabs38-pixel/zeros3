package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
	"time"
)

func longSuffix70(a, b []byte) int {
	i := 0
	for ; i < min(len(a), len(b)) && a[len(a)-1-i] == b[len(b)-1-i]; i++ {
	}
	return i
}
func longLess70(a, b []byte) int {
	for i := 0; i < min(len(a), len(b)); i++ {
		c, d := a[len(a)-1-i], b[len(b)-1-i]
		if c < d {
			return -1
		}
		if c > d {
			return 1
		}
	}
	return len(a) - len(b)
}
func writeCols70(raw []byte, sorted, rev, boolgroup bool) []byte {
	list := bytes.Split(raw, []byte{0})
	ids := make([]int, len(list))
	for i := range ids {
		ids[i] = i
	}
	if sorted {
		sort.Slice(ids, func(i, j int) bool {
			q := longLess70(list[ids[i]], list[ids[j]])
			return q < 0 || q == 0 && ids[i] < ids[j]
		})
	}
	meta := put70(nil, len(ids))
	var prev []byte
	if sorted {
		next := 0
		for _, i := range ids {
			k := i - next
			z := 2 * k
			if k < 0 {
				z = -2*k - 1
			}
			meta = put70(meta, z)
			next = i + 1
		}
	}
	var stems, length, prefix []byte
	for j, i := range ids {
		q := list[i]
		if boolgroup && j%16 == 0 {
			prev = nil
		}
		n := longSuffix70(prev, q)
		cut := len(q) - n
		stems = put70(stems, cut)
		length = put70(length, n)
		if rev {
			prefix = append(prefix, rev70(q[:cut])...)
		} else {
			prefix = append(prefix, q[:cut]...)
		}
		prev = q
	}
	meta = put70(meta, len(stems))
	meta = put70(meta, len(length))
	meta = append(meta, stems...)
	meta = append(meta, length...)
	return append(meta, prefix...)
}
func readCols70(b []byte, n int, sorted, rev, boolgroup bool) ([]byte, error) {
	c, e := read70(&b, n+1)
	if e != nil || c < 1 {
		return nil, ferr70("column count")
	}
	ids := make([]int, c)
	for i := range ids {
		ids[i] = i
	}
	if sorted {
		at := 0
		seen := make([]bool, c)
		for j := range ids {
			k, e := read70(&b, 2*c+1)
			if e != nil {
				return nil, e
			}
			z := k / 2
			if k&1 != 0 {
				z = -1 - z
			}
			i := at + z
			if i < 0 || i >= c || seen[i] {
				return nil, ferr70("column permutation")
			}
			ids[j] = i
			seen[i] = true
			at = i + 1
		}
	}
	l, e := read70(&b, len(b))
	if e != nil {
		return nil, e
	}
	w, e := read70(&b, len(b))
	if e != nil || l+w > len(b) {
		return nil, ferr70("column extents")
	}
	stems, suffixes, lits := b[:l], b[l:l+w], b[l+w:]
	f := make([][]byte, c)
	var prev []byte
	used := c - 1
	for j, i := range ids {
		if boolgroup && j%16 == 0 {
			prev = nil
		}
		r, e := read70(&stems, len(lits))
		if e != nil || r > len(lits) {
			return nil, ferr70("literal extent")
		}
		s, e := read70(&suffixes, len(prev))
		if e != nil || r+s > n-used {
			return nil, ferr70("suffix extent")
		}
		q := lits[:r]
		lits = lits[r:]
		if rev {
			q = rev70(q)
		} else {
			q = bytes.Clone(q)
		}
		q = append(q, prev[len(prev)-s:]...)
		f[i] = q
		prev = q
		used += r + s
	}
	if used != n || len(stems)+len(suffixes)+len(lits) != 0 {
		return nil, ferr70("column inverse length")
	}
	return bytes.Join(f, []byte{0}), nil
}
func TestLR70Columns(t *testing.T) {
	fmt.Println("COLUMNS\tfile\tframe_size\tplan\tbytes\tbase_bytes\tdecode_us\tbase_decode_us\tphysical_checks")
	for _, x := range corpus70(t) {
		for _, n := range []int{4096, 16384, 0} {
			cuts := cuts70(x.Raw, plan70{"", zip70, n, false})
			for _, p := range []struct {
				k       string
				s, r, g bool
			}{
				{"column", false, false, false}, {"revliteral", false, true, false}, {"deltasort", true, false, false}, {"restart16", false, false, true},
			} {
				a, b, at, encodeDec, baseDec := 0, 0, 0, int64(0), int64(0)
				for _, end := range cuts {
					q := x.Raw[at:end]
					at = end
					stock, e := comp70(q, nil)
					if e != nil {
						t.Fatal(e)
					}
					data, e := comp70(writeCols70(q, p.s, p.r, p.g), nil)
					if e != nil {
						t.Fatal(e)
					}
					b += min(len(q), len(stock)) + 1
					a += min(len(q), len(data)) + 1
					ts := time.Now()
					z, e := uncomp70(data, nil, 8*len(q)+64)
					if e != nil {
						t.Fatal(e)
					}
					z, e = readCols70(z, len(q), p.s, p.r, p.g)
					encodeDec += time.Since(ts).Microseconds()
					if e != nil || !bytes.Equal(z, q) {
						t.Fatal(x.Name, n, p, e)
					}
					ts = time.Now()
					z, e = uncomp70(stock, nil, len(q))
					baseDec += time.Since(ts).Microseconds()
					if e != nil || !bytes.Equal(z, q) {
						t.Fatal(x.Name, n, "stock", e)
					}
				}
				h := 45 + 8*len(cuts)
				fmt.Printf("COLUMNS\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\n", x.Name, n, p.k, a+h, b+h, encodeDec, baseDec, len(cuts))
			}
		}
	}
}
