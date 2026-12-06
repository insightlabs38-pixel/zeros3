package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"runtime"
	"testing"
)

var modes68 = []string{"fixed4", "fixed8", "ragged", "radix4", "rank4", "rankword4"}

type set68 struct {
	name string
	pi   *repIXPrefixIndex
}

func real68(t testing.TB) []set68 {
	t.Helper()
	var sets []set68
	for _, a := range assets116(t) {
		c := a.context(t)
		for _, k := range []string{"str", "us", "guid", "blob-pre", "blob-all", "row"} {
			var found = map[*repIXPrefixIndex]bool{}
			for i, x := range probe116(t, c, k) {
				if found[x.pi] {
					continue
				}
				found[x.pi] = true
				name := a.name + "/" + k
				if k == "row" {
					name += fmt.Sprintf("-%02d", i)
				}
				sets = append(sets, set68{name, x.pi})
			}
		}
	}
	return sets
}

func generated68(n, model, k0 int) *repIXPrefixIndex {
	ids := make([]repIXIdentity, n)
	for i := range ids {
		var b [16]byte
		binary.LittleEndian.PutUint64(b[:8], uint64(i))
		binary.LittleEndian.PutUint64(b[8:], uint64(model))
		h := sha256.Sum256(b[:])
		switch model {
		case 1:
			// Multiple benign, narrow leading groups with the remaining
			// bytes still determined by each distinct generated ID.
			clear(h[:2])
			h[2] = byte(i % 11)
		case 2:
			clear(h[:9])
			h[9] = byte(i % 5)
		case 3:
			clear(h[:30])
			binary.BigEndian.PutUint16(h[30:], uint16(i/3))
		}
		ids[i] = h
	}
	return repIXNewPrefixIndex(ids, k0)
}

func sameGet68(t testing.TB, p *repIXPrefixIndex, q *compact68, b []byte) {
	t.Helper()
	i, left, e := p.Get(b)
	j, right, e2 := q.Get(b)
	info := func(e error) string {
		if e == nil {
			return ""
		}
		return e.Error()
	}
	if i != j || !bytes.Equal(left, right) || (left == nil) != (right == nil) || info(e) != info(e2) {
		t.Fatalf("k0=%d n=%d %x: %d %x %v != %d %x %v", p.k0, len(p.ids), b, i, left, e, j, right, e2)
	}
}
func screen68(t testing.TB, name string, p *repIXPrefixIndex, n int) {
	t.Helper()
	if len(p.ids) < 1 {
		n = min(n, 64)
	}
	r := rand.New(rand.NewSource(6800 + int64(len(p.ids))))
	var queries [][]byte
	// Exercise whole legal prefixes followed by part of the next reference,
	// and normal boundary cases with fewer available bytes.
	for x := 0; x < n; x++ {
		var b [40]byte
		r.Read(b[:])
		if len(p.ids) > 0 && x%4 != 0 {
			k := r.Intn(len(p.ids))
			res, _ := p.Put(b[:0], uint32(k))
			z := len(res)
			if x%4 == 1 && z > 0 {
				z--
			}
			if x%4 == 3 && z < 30 {
				z += 7
			}
			queries = append(queries, bytes.Clone(b[:z]))
		} else {
			queries = append(queries, bytes.Clone(b[:r.Intn(40)]))
		}
	}
	hist := make([]int, 34)
	for _, w := range p.widths {
		hist[w]++
	}
	for _, m := range modes68 {
		q := pack68(p, m)
		for i := 0; i < len(p.ids); i++ {
			a, e := p.Put([]byte{42}, uint32(i))
			b, f := q.Put([]byte{42}, uint32(i))
			if !bytes.Equal(a, b) || fmt.Sprint(e) != fmt.Sprint(f) {
				t.Fatal(name, m, i, e, f)
			}
		}
		for _, b := range queries {
			sameGet68(t, p, q, b)
		}
		t.Logf("memory68\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v",
			name, m, p.k0, len(p.ids), stockBytes68(p), q.live(), len(q.spill), len(q.sub), len(queries), hist)
	}
}

func TestLR68Exact(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 37, 511, 512, 1933, 16384} {
		for model := 0; model < 4; model++ {
			for k0 := 1; k0 <= 4; k0++ {
				p := generated68(n, model, k0)
				screen68(t, fmt.Sprintf("synthetic-%d-%d", n, model), p, min(896, n*4+48))
			}
		}
	}
}
func TestLR68Real(t *testing.T) {
	for _, s := range real68(t) {
		screen68(t, s.name, s.pi, min(1344, len(s.pi.ids)*4+48))
	}
}

type get68 interface {
	Get([]byte) (uint32, []byte, error)
}

var hit68 uint32
var keep68 *compact68

func bench68(b *testing.B, set set68) {
	n := len(set.pi.ids)
	if n < 16 {
		return
	}
	p := set.pi
	r := rand.New(rand.NewSource(86 + int64(n)))
	in := make([][]byte, 1<<13)
	for i := range in {
		key := r.Intn(n)
		if p.widths[key] > 32 {
			continue
		}
		q, _ := p.Put(nil, uint32(key))
		in[i] = append(q, 23, 0, 25, 210)
	}
	for _, m := range append([]string{"stock"}, modes68...) {
		var finder get68 = p
		if m != "stock" {
			finder = pack68(p, m)
		}
		b.Run("find/"+m, func(b *testing.B) {
			b.ReportAllocs()
			j := 0
			for b.Loop() {
				q := in[j&(len(in)-1)]
				if q != nil {
					v, _, e := finder.Get(q)
					if e != nil {
						b.Fatal(set.name, m, e)
					}
					hit68 = v
				}
				j++
			}
			runtime.KeepAlive(finder)
		})
		if m != "stock" {
			b.Run("pack/"+m, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					keep68 = pack68(p, m)
				}
			})
		}
	}
}
func BenchmarkLR68Real(b *testing.B) {
	for _, s := range real68(b) {
		b.Run(s.name, func(b *testing.B) { bench68(b, s) })
	}
}
func BenchmarkLR68Scale(b *testing.B) {
	for _, n := range []int{4096, 65536, 262144, 1048576} {
		for _, m := range []int{0, 1, 2} {
			s := set68{fmt.Sprintf("%d-%d", n, m), generated68(n, m, repIXAutoK0(n, 12))}
			b.Run(s.name, func(b *testing.B) { bench68(b, s) })
		}
	}
}
