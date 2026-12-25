package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cp1184() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return 1e9*(r.Utime.Sec+r.Stime.Sec) + 1e3*(r.Utime.Usec+r.Stime.Usec)
}
func eqOps1184(a, b []dwDcoreOp) bool {
	return slices.EqualFunc(a, b, func(a, b dwDcoreOp) bool {
		return a.TPos == b.TPos && a.N == b.N && a.Base == b.Base && a.Off == b.Off && bytes.Equal(a.Lit, b.Lit)
	})
}
func verifyOps1184(t *testing.T, ops []dwDcoreOp, base, target []byte) {
	t.Helper()
	at := int64(0)
	for _, o := range ops {
		if o.TPos != at || o.N <= 0 || o.N > int64(len(target))-at {
			t.Fatal("exact program span")
		}
		var x []byte
		if o.Base == -1 {
			x = o.Lit
		} else {
			if o.Base != 0 || o.Off < 0 || o.Off > int64(len(base))-o.N {
				t.Fatal("exact base span")
			}
			x = base[o.Off : o.Off+o.N]
		}
		if !bytes.Equal(x, target[at:at+o.N]) {
			t.Fatal("exact reconstruction")
		}
		at += o.N
	}
	if at != int64(len(target)) {
		t.Fatal("exact total")
	}
}
func TestBacklogDeltaProbe1184(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1184_ROOT")
	cases := [][3]string{
		{"go", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"calendar", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex"},
		{"loop", "dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20302.dex"},
		{"clr", "clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll"},
		{"qwen", "ckshard700-native/base-qkv.safetensors", "ckshard700-native/instruct-qkv.safetensors"},
	}
	for _, c := range cases {
		t.Run(c[0], func(t *testing.T) {
			base, e := os.ReadFile(filepath.Join(root, c[1]))
			if e != nil {
				t.Fatal(e)
			}
			target, e := os.ReadFile(filepath.Join(root, c[2]))
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("input1184 family=%s base=%x target=%x bn=%d tn=%d", c[0], sha256.Sum256(base), sha256.Sum256(target), len(base), len(target))
			for _, loc := range []int{0, 16, 32, 64} {
				p := dwDcoreLocalParams([]int{loc})
				idx, e := dwDcoreBuildIndex([][]byte{base}, p)
				if e != nil {
					t.Fatal(e)
				}
				stock := idx.MatchLocal(target, loc)
				control := idx.matchDense1184(target, loc, 0)
				if !eqOps1184(stock, control) {
					t.Fatal("unmodified exact control differs")
				}
				verifyOps1184(t, stock, base, target)
				expected := dwDcoreEnvelopeSize(stock, 128<<10)
				for rot := 0; rot < 3; rot++ {
					for j := 0; j < 4; j++ {
						arm := (rot + j) % 4
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						cpu, at := cp1184(), time.Now()
						var ops []dwDcoreOp
						if arm == 0 {
							ops = idx.MatchLocal(target, loc)
						} else {
							ops = idx.matchDense1184(target, loc, uint64(1<<arm)-1)
						}
						elapsed, cycles := time.Since(at), cp1184()-cpu
						runtime.ReadMemStats(&m1)
						verifyOps1184(t, ops, base, target)
						stat := dwDcoreStats(ops)
						sz := dwDcoreEnvelopeSize(ops, 128<<10)
						if arm == 0 && (sz != expected || !eqOps1184(ops, stock)) {
							t.Fatal("stock determinism")
						}
						t.Logf("probe1184 family=%s loc=%d step=%d rot=%d arm=%d envelope=%d stock=%d ops=%d copied=%d cpu_ns=%d wall_ns=%d alloc=%d", c[0], loc, idx.step, rot, arm, sz, expected, len(ops), stat.CopyBytes, cycles, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
					}
				}
			}
		})
	}
}
func (x *dwDcoreIndex) matchDense1184(t []byte, loc int, mask uint64) []dwDcoreOp {
	if x.step > 0 {
		return x.matchStep1184(t, loc, mask)
	}
	w := x.p.Window
	var ops []dwDcoreOp
	start := 0
	stride := dwDcoreLocStride(loc)
	var dc dwDcore_diags
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	hb, hoff, hend := -1, int64(0), 0 // previous COPY: base, base end, target end
	if len(t) >= w && len(x.table) > 0 {
		h := x.hash0(t)
		for i := 0; i+w <= len(t); {
			n, back, bi, off := 0, 0, 0, int64(0)
			if loc > 0 && hb >= 0 {
				n, back, off = x.near(t, i, start, hb, hoff+int64(i-hend), hoff)
				bi = hb
			}
			if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) && dwDcore_mix64(h^0xd6e8feb86659fd93)&mask == 0 {
				hint := int64(-1)
				if hb >= 0 {
					hint = x.starts[hb] + hoff + int64(i-hend)
				}
				if fn, fback, fbi, foff := x.bestNear(t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
					n, back, bi, off = fn, fback, fbi, foff
				}
			}
			if n >= x.p.MinCopy && (n >= w || loc > 0) {
				s := i - back
				emitLit(s)
				if k := len(ops); k > 0 && ops[k-1].Base == bi && ops[k-1].Off+ops[k-1].N == off && start == s {
					ops[k-1].N += int64(n)
				} else {
					ops = append(ops, dwDcoreOp{TPos: int64(s), N: int64(n), Base: bi, Off: off})
				}
				i = s + n
				start = i
				dc = dwDcore_diags{} // backward extents were bounded by the old start
				hb, hoff, hend = bi, off+int64(n), i
				if i+w <= len(t) {
					h = x.hash0(t[i:])
				}
				continue
			}
			if i+w >= len(t) {
				break
			}
			h = dwDcore_rollNext(h, t[i], t[i+w], w)
			i++
		}
	}
	emitLit(len(t))
	return ops
}

func (x *dwDcoreIndex) matchStep1184(t []byte, loc int, mask uint64) []dwDcoreOp {
	const w = dwDcoreStepWindow
	var ops []dwDcoreOp
	start := 0
	var dc dwDcore_diags
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	hb, hoff, hend := -1, int64(0), 0 // previous COPY: base, base end, target end
	var src []byte
	for i := 0; ; {
		var ahead []byte // the base after the previous COPY's diagonal at i
		a := hoff + int64(i-hend)
		if a < int64(len(src)) {
			ahead = src[a:]
		}
		j, nearby, anchor := x.nextStep(t[i:], ahead, src[min(hoff, int64(len(src))):])
		if j < 0 {
			break
		}
		i, a = i+j, a+int64(j)
		h := dwDcore_stepHash(t[i:])
		n, back, bi, off := 0, 0, 0, int64(0)
		if nearby {
			n, back, off = x.near(t, i, start, hb, a, hoff)
			bi = hb
		}
		if anchor && dwDcore_mix64(h^0xd6e8feb86659fd93)&mask == 0 {
			hint := int64(-1)
			if hb >= 0 {
				hint = x.starts[hb] + a
			}
			if fn, fback, fbi, foff := x.bestStep(t, i, start, h, hint, loc, &dc); fn > n+loc && fn >= loc {
				if hb >= 0 {
					if j := x.resumes(t, i, i-fback+fn, src, a, hoff); j > 0 {
						i += j
						continue
					}
				}
				n, back, bi, off = fn, fback, fbi, foff
			}
		}
		if n < x.p.MinCopy {
			i++
			continue
		}
		s := i - back
		emitLit(s)
		if k := len(ops); k > 0 && ops[k-1].Base == bi && ops[k-1].Off+ops[k-1].N == off && start == s {
			ops[k-1].N += int64(n)
		} else {
			ops = append(ops, dwDcoreOp{TPos: int64(s), N: int64(n), Base: bi, Off: off})
		}
		i = s + n
		start = i
		dc = dwDcore_diags{} // backward extents were bounded by the old start
		hb, hoff, hend, src = bi, off+int64(n), i, x.bases[bi]
	}
	emitLit(len(t))
	return ops
}
