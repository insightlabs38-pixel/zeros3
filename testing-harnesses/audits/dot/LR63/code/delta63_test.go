package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type lr63Range struct{ a, z int }
type lr63Hint struct{ a, z, base int }

func lr63Index(t *testing.T, path string) map[string][]lr63Range {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	out := make(map[string][]lr63Range)
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			t.Fatal(path, line)
		}
		a, e := strconv.Atoi(f[1])
		if e != nil {
			t.Fatal(e)
		}
		z, e := strconv.Atoi(f[2])
		if e != nil {
			t.Fatal(e)
		}
		out[f[0]] = append(out[f[0]], lr63Range{a, z})
	}
	return out
}
func lr63Hints(b, x []byte, bi, xi map[string][]lr63Range) (out []lr63Hint, eligible, aligned int) {
	for id, rs := range xi {
		bs := bi[id]
		if len(rs) != 1 || len(bs) != 1 {
			continue
		}
		v, w := rs[0], bs[0]
		if v.a < 0 || w.a < 0 || v.z > len(x) || w.z > len(b) || v.z < v.a || w.z < w.a {
			continue
		}
		n := min(v.z-v.a, w.z-w.a)
		eligible++
		aligned += n
		for j := 0; j < n; {
			while := j
			for j < n && x[v.a+j] == b[w.a+j] {
				j++
			}
			if j-while >= xdMinCopy {
				out = append(out, lr63Hint{v.a + while, v.a + j, w.a + while})
			}
			if j < n {
				j++
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].a != out[j].a {
			return out[i].a < out[j].a
		}
		if out[i].z != out[j].z {
			return out[i].z > out[j].z
		}
		return out[i].base < out[j].base
	})
	return
}
func lr63Merge(ops []xdOp, hints []lr63Hint, x []byte) (out []xdOp, used int) {
	i := 0
	for _, o := range ops {
		if o.base >= 0 {
			out = append(out, o)
			continue
		}
		a, z := int(o.tpos), int(o.tpos+o.n)
		for i < len(hints) && hints[i].z <= a {
			i++
		}
		lit := func(end int) {
			if end > a {
				out = append(out, xdOp{tpos: int64(a), n: int64(end - a), base: -1, lit: x[a:end]})
				a = end
			}
		}
		for j := i; j < len(hints) && hints[j].a < z; j++ {
			h := hints[j]
			lo, hi := max(a, h.a), min(z, h.z)
			if hi-lo < xdMinCopy {
				continue
			}
			lit(lo)
			out = append(out, xdOp{tpos: int64(lo), n: int64(hi - lo), base: 0, off: int64(h.base + lo - h.a)})
			a = hi
			used += hi - lo
		}
		lit(z)
	}
	return
}
func lr63Proof(t *testing.T, blob, b, x []byte) (int, int64, int64) {
	h, more, e := xdParseHeader(blob)
	if more || e != nil || h.total != int64(len(blob)) || h.size != int64(len(x)) || h.sha != sha256.Sum256(x) {
		t.Fatal(more, e)
	}
	if len(h.bases) > 1 || (len(h.bases) == 1 && (h.bases[0].Size != int64(len(b)) || h.bases[0].SHA != sha256.Sum256(b))) {
		t.Fatal("basis receipt")
	}
	got := make([]byte, 0, len(x))
	var maxBase, maxSpan int64
	for i, f := range h.frames {
		o, e := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		var baseBytes int64
		for _, op := range o {
			if int64(len(got)) != op.tpos {
				t.Fatal("target address")
			}
			if op.base < 0 {
				got = append(got, op.lit...)
				continue
			}
			if op.base != 0 || op.off < 0 || op.n > int64(len(b))-op.off {
				t.Fatal("basis address")
			}
			r := b[op.off : op.off+op.n]
			baseBytes += op.n
			if len(op.res) == 0 {
				got = append(got, r...)
			} else {
				for i, v := range r {
					got = append(got, v+op.res[i])
				}
			}
		}
		maxBase = max(maxBase, baseBytes)
		maxSpan = max(maxSpan, f.span)
	}
	if !bytes.Equal(got, x) {
		t.Fatal("target bytes")
	}
	return len(h.frames), maxBase, maxSpan
}
func TestLR63NativeDelta(t *testing.T) {
	root := os.Getenv("LR63_OUTPUT")
	for _, p := range [][2]string{
		{"Newtonsoft.Json-13.0.2", "Newtonsoft.Json-13.0.3"},
		{"Newtonsoft.Json-13.0.3", "Newtonsoft.Json-13.0.4"},
		{"System.Collections.Immutable-9.0.3", "System.Collections.Immutable-9.0.4"},
		{"System.Collections.Immutable-10.0.3", "System.Collections.Immutable-10.0.4"},
		{"System.Collections.Immutable-9.0.4", "System.Collections.Immutable-10.0.4"},
	} {
		from, to := filepath.Join(root, p[0]+".dll"), filepath.Join(root, p[1]+".dll")
		r := func(dir string) []byte {
			b, e := os.ReadFile(filepath.Join(dir, "raw"))
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
		b, x := r(from), r(to)
		sha, sum := sha256.Sum256(b), sha256.Sum256(x)
		start := time.Now()
		idx, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
		if e != nil {
			t.Fatal(e)
		}
		base := xdFromDw(idx.Match(x))
		generic := time.Since(start)
		start = time.Now()
		hints, cov, aligned := lr63Hints(b, x, lr63Index(t, filepath.Join(from, "methods.tsv")), lr63Index(t, filepath.Join(to, "methods.tsv")))
		merged, used := lr63Merge(base, hints, x)
		prep := time.Since(start)
		t.Logf("align\t%s\t%s\t%d\t%d\t%d\t%d\t%d", p[0], p[1], cov, aligned, len(hints), used, prep.Microseconds())
		for _, span := range []int64{65536, 262144} {
			for i, ops := range [][]xdOp{base, merged} {
				for j, pol := range []xdEncOpts{{span: span}, {span: span, coding: true, resid: true, demote: true}} {
					start := time.Now()
					blob, _, e := xdEncodeOpsPol([]xdSrc{{sha: sha, data: b}}, ops, x, sum, pol)
					if e != nil {
						t.Fatal(e)
					}
					enc := time.Since(start)
					start = time.Now()
					frames, reads, worst := lr63Proof(t, blob, b, x)
					t.Logf("native\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", p[0], p[1], span, i, j, len(blob), frames, reads, worst, generic.Microseconds(), enc.Microseconds(), time.Since(start).Microseconds())
					dest := filepath.Join(root, fmt.Sprintf("%s-%s-%d-%d-%d.zd", p[0], p[1], span, i, j))
					if e = os.WriteFile(dest, blob, 0644); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}
