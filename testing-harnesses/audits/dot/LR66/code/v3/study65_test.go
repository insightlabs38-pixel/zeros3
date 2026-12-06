package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type lr65IO struct {
	*bytes.Reader
	reads, bytes int
	signature    uint64
}

func (r *lr65IO) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.Reader.ReadAt(p, o)
	r.reads++
	r.bytes += n
	r.signature = (r.signature ^ uint64(o)) * 1099511628211
	r.signature = (r.signature ^ uint64(n)) * 1099511628211
	return n, e
}

type lr65History struct {
	name    string
	b, x, z []byte
}
type lr65Measure struct {
	name, mode           string
	bytes                int64
	frames, ops, res, nz int
	lower, median, upper int64
	sizes                []int64
}

func lr65P(v []int64, k int) int64 {
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v[(k*len(v)+99)/100-1]
}
func lr65Load(t testing.TB) []lr65History {
	t.Helper()
	r := os.Getenv("LR65_RAW")
	if r == "" {
		t.Skip("set LR65_RAW")
	}
	var hist []lr65History
	cases := [][3]string{
		{"newton-big", "Newtonsoft.Json-13.0.3.dll/raw", "Newtonsoft.Json-13.0.4.dll/raw"},
		{"immutable-major", "System.Collections.Immutable-9.0.4.dll/raw", "System.Collections.Immutable-10.0.4.dll/raw"},
		{"textjson-major", "System.Text.Json-9.0.4.dll/raw", "System.Text.Json-10.0.4.dll/raw"},
		{"inject-major", "Microsoft.Extensions.DependencyInjection-9.0.4.dll/raw", "Microsoft.Extensions.DependencyInjection-10.0.4.dll/raw"},
		{"immutable-small", "System.Collections.Immutable-10.0.3.dll/raw", "System.Collections.Immutable-10.0.4.dll/raw"},
	}
	for _, q := range cases {
		b, e := os.ReadFile(filepath.Join(r, q[1]))
		if e != nil {
			t.Fatal(e)
		}
		x, e := os.ReadFile(filepath.Join(r, q[2]))
		if e != nil {
			t.Fatal(e)
		}
		hist = append(hist, lr65History{q[0], b, x, nil})
	}
	if dir := os.Getenv("LR65_FRESH"); dir != "" {
		files, e := filepath.Glob(filepath.Join(dir, "*.new"))
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range files {
			n := strings.TrimSuffix(x, ".new")
			b, e := os.ReadFile(n + ".old")
			if e != nil {
				t.Fatal(e)
			}
			v, e := os.ReadFile(x)
			if e != nil {
				t.Fatal(e)
			}
			hist = append(hist, lr65History{filepath.Base(n), b, v, nil})
		}
	}
	if os.Getenv("LR65_LR64") == "1" {
		byName := map[string]int{"Newtonsoft.Json": 0, "System.Collections.Immutable": 1, "System.Text.Json": 2, "Microsoft.Extensions.DependencyInjection": 3}
		fs, e := filepath.Glob(filepath.Join(r, "*-65536-rich.lr64"))
		if e != nil {
			t.Fatal(e)
		}
		for _, f := range fs {
			key := strings.Split(filepath.Base(f), "-")[0]
			j, ok := byName[key]
			if !ok {
				continue
			}
			a := hist[j]
			b, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			h, more, e := xdParseHeader(b)
			if e != nil || more {
				t.Fatal(f, e)
			}
			if h.sha != sha256.Sum256(a.x) || len(h.bases) != 1 || h.bases[0].SHA != sha256.Sum256(a.b) {
				continue
			}
			hist = append(hist, lr65History{a.name + "-lr64", a.b, a.x, b})
		}
	}
	return hist
}
func lr65MakeNative(t testing.TB, b, x []byte) []byte {
	t.Helper()
	r := []xdSrc{{sha: sha256.Sum256(b), data: b}}
	i, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	z, _, e := xdEncodeOpsPol(r, xdFromDw(i.Match(x)), x, sha256.Sum256(x), xdEncOpts{span: 64 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	return z
}
func lr65Survey(t *testing.T, in lr65History) []lr65Measure {
	h, more, e := xdParseHeader(in.z)
	if e != nil || more || h.total != int64(len(in.z)) || h.size != int64(len(in.x)) {
		t.Fatal(in.name, more, e)
	}
	if len(h.bases) > 1 || (len(h.bases) == 1 && h.bases[0].SHA != sha256.Sum256(in.b)) {
		t.Fatal("basis receipt", in.name)
	}
	if h.sha != sha256.Sum256(in.x) {
		t.Fatal("target receipt", in.name)
	}
	ops := make([][]xdOp, len(h.frames))
	total, res, nz := 0, 0, 0
	for i, f := range h.frames {
		ops[i], e = xdDecodeFrame(&h, i, in.z[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		total += len(ops[i])
		for _, o := range ops[i] {
			res += len(o.res)
			for _, v := range o.res {
				if v != 0 {
					nz++
				}
			}
		}
	}
	type query struct {
		off int64
		n   int
	}
	rng := rand.New(rand.NewSource(650042))
	var qs []query
	for i := range 448 {
		n := min(len(in.x), []int{512, 4096, 4096, 16384}[i%4])
		off := rng.Intn(len(in.x) - n + 1)
		if i%7 == 0 {
			f := h.frames[(i/7)%len(h.frames)]
			off = min(len(in.x)-n, max(0, int(f.tpos)-n/3))
		}
		qs = append(qs, query{int64(off), n})
	}
	var oracle [][3]uint64
	var out []lr65Measure
	for mode, name := range []string{"dense", "list", "bitmap", "runs", "adaptive", "flat-list", "flat-bitmap", "flat-runs", "flat-adaptive", "packed", "tiled", "flat-packed", "tiled-packed"} {
		t0 := time.Now()
		ps := make([]lr65Plan, len(h.frames))
		var resident int64
		var sizes []int64
		for i, f := range h.frames {
			if mode == 0 {
				ps[i] = &lr65Prog{inner: xdCompile(f, ops[i])}
			} else if mode <= lr65Adaptive {
				ps[i] = lr65Compile(f, ops[i], mode)
			} else if mode <= 2*lr65Adaptive {
				ps[i] = lr65CompileFlat(f, ops[i], mode-lr65Adaptive)
			} else if mode == 2*lr65Adaptive+1 {
				ps[i] = lr65CompilePacked(f, ops[i])
			} else if mode == 2*lr65Adaptive+2 {
				ps[i] = lr65CompileTiles(f, ops[i])
			} else {
				ps[i] = lr65CompileCombo(f, ops[i], mode == 2*lr65Adaptive+4)
			}
			if !ps[i].ready() {
				t.Fatal("compile", in.name, i)
			}
			n := ps[i].resident()
			resident += n
			sizes = append(sizes, n)
		}
		compileUS := time.Since(t0).Microseconds()
		var x authExecState
		buf := make([]byte, min(16384, len(in.x)))
		r := &lr65IO{Reader: bytes.NewReader(in.b)}
		bases := []authBody{r}
		read := func(off int64, out []byte) {
			end := off + int64(len(out))
			for i := sort.Search(len(h.frames), func(i int) bool { return h.frames[i].tpos+h.frames[i].span > off }); i < len(h.frames); i++ {
				f := h.frames[i]
				if f.tpos >= end {
					break
				}
				a, b := max(off, f.tpos), min(end, f.tpos+f.span)
				n, e := ps[i].exec(&x, bases, out[a-off:b-off], a)
				if e != nil || int64(n) != b-a {
					t.Fatal(in.name, mode, "compiled read", i, n, e)
				}
			}
		}
		whole := make([]byte, len(in.x))
		read(0, whole)
		if !bytes.Equal(whole, in.x) {
			t.Fatal(in.name, mode, "whole diff")
		}
		var clocks []int64
		proof := sha256.New()
		for i, q := range qs {
			buf := buf[:q.n]
			r.reads, r.bytes, r.signature = 0, 0, 0
			s := time.Now()
			read(q.off, buf)
			clocks = append(clocks, time.Since(s).Nanoseconds())
			if !bytes.Equal(buf, in.x[q.off:q.off+int64(len(buf))]) {
				t.Fatal(in.name, mode, i, "range diff")
			}
			c := [3]uint64{uint64(r.reads), uint64(r.bytes), r.signature}
			if mode == 0 {
				oracle = append(oracle, c)
			} else if c != oracle[i] {
				t.Fatal(in.name, mode, i, "read receipt", c, oracle[i])
			}
			var scratch [16]byte
			binary.LittleEndian.PutUint32(scratch[:], uint32(c[0]))
			binary.LittleEndian.PutUint32(scratch[4:], uint32(c[1]))
			binary.LittleEndian.PutUint64(scratch[8:], c[2])
			proof.Write(scratch[:])
		}
		q := lr65Measure{in.name, name, resident, len(h.frames), total, res, nz, lr65P(clocks, 50), lr65P(clocks, 95), lr65P(clocks, 99), sizes}
		out = append(out, q)
		t.Logf("sample65\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x", q.name, q.mode, len(in.z), q.frames, q.ops, q.res, q.nz, q.bytes, compileUS, q.lower, q.median, proof.Sum(nil))
	}
	return out
}

type lr65CacheEntry struct{ key, bytes int64 }

func lr65Cache(t *testing.T, mode string, sizes []int64, qs []int64, budget int64) {
	l := list.New()
	live := map[int64]*list.Element{}
	ghost := map[int64]bool{}
	var resident int64
	hits, evict, admission := 0, 0, 0
	for _, q := range qs {
		if e := live[q]; e != nil {
			l.MoveToFront(e)
			hits++
			continue
		}
		if !ghost[q] {
			ghost[q] = true
			continue
		}
		if b := sizes[q]; b <= budget {
			for resident+b > budget {
				tail := l.Back()
				v := tail.Value.(lr65CacheEntry)
				delete(live, v.key)
				resident -= v.bytes
				l.Remove(tail)
				evict++
			}
			live[q] = l.PushFront(lr65CacheEntry{q, b})
			resident += b
			admission++
		}
	}
	t.Logf("cache65\t%s\t%d\t%d\t%d\t%d\t%d\t%d", mode, budget, len(qs), hits, evict, admission, resident)
}
func TestLR65Replay(t *testing.T) {
	h := lr65Load(t)
	byMode := map[string][]int64{}
	for _, v := range h {
		if len(v.z) == 0 {
			v.z = lr65MakeNative(t, v.b, v.x)
		}
		for _, a := range lr65Survey(t, v) {
			byMode[a.mode] = append(byMode[a.mode], a.sizes...)
		}
	}
	n := len(byMode["dense"])
	rng := rand.New(rand.NewSource(451))
	zip := rand.NewZipf(rng, 1.13, 1, uint64(n-1))
	var q []int64
	for i := range 24000 {
		var x int
		if i%5 == 0 {
			x = rng.Intn(n)
		} else {
			x = int(zip.Uint64())
		}
		q = append(q, int64(x))
	}
	for _, b := range []int64{1 << 18, 1 << 20, 4 << 20, 16 << 20} {
		for _, mode := range []string{"dense", "list", "bitmap", "runs", "adaptive", "flat-list", "flat-bitmap", "flat-runs", "flat-adaptive", "packed", "tiled", "flat-packed", "tiled-packed"} {
			lr65Cache(t, mode, byMode[mode], q, b)
		}
	}
}

func TestLR65Synthetic(t *testing.T) {
	r := rand.New(rand.NewSource(65041))
	trials := 0
	for _, n := range []int{64, 127, 4097, 16385, 65538} {
		for _, d := range []int{0, 1, 4, 10, 20, 35, 50, 80, 99, 100} {
			for _, shape := range []string{"scatter", "runs"} {
				target := make([]byte, n)
				base := make([]byte, n+16)
				r.Read(base)
				copy(target, base[8:])
				residual := make([]byte, n)
				for i := range residual {
					key := r.Intn(100)
					if shape == "runs" {
						key = (i / 31) % 100
					}
					if key < d {
						residual[i] = byte(1 + r.Intn(255))
						target[i] += residual[i]
					}
				}
				f := xdFrame{tpos: 17, span: int64(n)}
				op := []xdOp{{tpos: 17, n: int64(n), base: 0, off: 8, res: residual}}
				bases := []authBody{bytes.NewReader(base)}
				for mode := lr65List; mode <= 2*lr65Adaptive+6; mode++ {
					var p lr65Plan
					if mode <= lr65Adaptive {
						p = lr65Compile(f, op, mode)
					} else if mode <= 2*lr65Adaptive {
						p = lr65CompileFlat(f, op, mode-lr65Adaptive)
					} else if mode == 2*lr65Adaptive+1 {
						p = lr65CompilePacked(f, op)
					} else if mode == 2*lr65Adaptive+2 {
						p = lr65CompileTiles(f, op)
					} else if mode <= 2*lr65Adaptive+4 {
						p = lr65CompileCombo(f, op, mode == 2*lr65Adaptive+4)
					} else {
						p = lr66CompileFlatDirect(f, op, mode == 2*lr65Adaptive+6)
					}
					if !p.ready() {
						t.Fatal("synthetic compile", mode)
					}
					var st authExecState
					for i := 0; i < 59; i++ {
						off := r.Intn(n)
						sz := min(n-off, 1+r.Intn(min(n, 4096)))
						out := make([]byte, sz)
						got, e := p.exec(&st, bases, out, int64(off)+17)
						if e != nil || got != sz || !bytes.Equal(out, target[off:off+sz]) {
							t.Fatal(fmt.Sprint(n, d, shape, mode, off, sz), got, e)
						}
						trials++
					}
				}
			}
		}
	}
	t.Logf("synthetic65\t%d", trials)
}
