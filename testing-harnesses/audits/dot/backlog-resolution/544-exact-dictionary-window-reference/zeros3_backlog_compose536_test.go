package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func compose536CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

// Reuse only intersections of already matched single-base copies with literal
// regions of the current program. Existing copies are left alone, and target
// bytes are never inferred from hashes. This is an alternative candidate
// generator, not an exact cache key for the original algorithm.
func compose536Refine(ops, prior []dwDcoreOp, target []byte, newBase int) []dwDcoreOp {
	out := make([]dwDcoreOp, 0, len(ops))
	j := 0
	lit := func(a, b int64) {
		if a < b {
			out = append(out, dwDcoreOp{TPos: a, N: b - a, Base: -1, Lit: target[a:b]})
		}
	}
	for _, o := range ops {
		if o.Base >= 0 {
			out = append(out, o)
			continue
		}
		a, end := o.TPos, o.TPos+o.N
		for j < len(prior) && prior[j].TPos+prior[j].N <= a {
			j++
		}
		for k := j; k < len(prior) && prior[k].TPos < end; k++ {
			p := prior[k]
			if p.Base < 0 {
				continue
			}
			lo, hi := max(a, p.TPos), min(end, p.TPos+p.N)
			if hi-lo < int64(dwDcoreDefaultParams().MinCopy) {
				continue
			}
			lit(a, lo)
			out = append(out, dwDcoreOp{TPos: lo, N: hi - lo, Base: newBase, Off: p.Off + lo - p.TPos})
			a = hi
		}
		lit(a, end)
	}
	return out
}
func compose536Verify(t *testing.T, blob, target []byte, bases []xdSrc) {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) || h.size != int64(len(target)) || h.sha != sha256.Sum256(target) {
		t.Fatal("native header", e)
	}
	src := make([][]byte, len(h.bases))
	for i, r := range h.bases {
		for _, b := range bases {
			if r.SHA == b.sha && r.Size == int64(len(b.data)) {
				src[i] = b.data
				break
			}
		}
		if src[i] == nil {
			t.Fatal("header reference")
		}
	}
	for i, f := range h.frames {
		dict := func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, q := range segs {
				if q.base < 0 || int(q.base) >= len(src) || q.off < 0 || q.n <= 0 || q.off+q.n > int64(len(src[q.base])) {
					return nil, fmt.Errorf("dictionary geometry")
				}
				d = append(d, src[q.base][q.off:q.off+q.n]...)
			}
			return d, nil
		}
		prog, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], dict)
		if e != nil {
			t.Fatal("native lower", e)
		}
		var out []byte
		for _, o := range prog.ops(nil, prog.tpos, prog.tpos+prog.span, len(prog.rel)) {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			if o.base >= len(src) || o.off < 0 || o.off+o.n > int64(len(src[o.base])) {
				t.Fatal("native base geometry")
			}
			q := src[o.base][o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range q {
					out = append(out, v+o.res[j])
				}
			} else {
				out = append(out, q...)
			}
		}
		if !bytes.Equal(out, target[f.tpos:f.tpos+f.span]) {
			t.Fatal("exact frame", i)
		}
	}
}
func TestBacklogCompose536(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	cases := []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
		{"controlled-mixed", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "elf116-corpus/rg-15.1.0.elf", "dex111-corpus/calendar-23.dex"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var srcs []xdSrc
			for _, p := range c.paths {
				b := read(p)
				srcs = append(srcs, xdSrc{sha256.Sum256(b), b})
			}
			var target []byte
			if c.name == "controlled-mixed" {
				for i := 0; i < 64; i++ {
					src := srcs[i%len(srcs)].data
					off := (i / len(srcs) * 65536) % (len(src) - 65536)
					target = append(target, src[off:off+65536]...)
					if i%2 == 0 {
						target[len(target)-4096] ^= 1
					}
				}
			} else {
				target = srcs[len(srcs)-1].data
				srcs = srcs[:len(srcs)-1]
			}
			// Exactly same native full single-base matches and indices are available
			// to both arms: current literal rematching vs composing pre-existing ops.
			var indexes []*dwDcoreIndex
			var singles [][]dwDcoreOp
			var singleCPU time.Duration
			var opBytes uintptr
			for _, b := range srcs {
				at := compose536CPU()
				x, e := dwDcoreBuildIndex([][]byte{b.data}, dwDcoreDefaultParams())
				if e != nil {
					t.Fatal(e)
				}
				o := x.Match(target)
				singleCPU += compose536CPU() - at
				indexes = append(indexes, x)
				singles = append(singles, o)
				opBytes += uintptr(len(o)) * unsafe.Sizeof(dwDcoreOp{})
			}
			sets := [][]int{{0, 1}}
			if len(srcs) > 2 {
				sets = append(sets, []int{0, 2}, []int{0, 1, 2})
			}
			for rep := 0; rep < 3; rep++ {
				for _, reuse := range []bool{rep%2 == 1, rep%2 == 0} {
					var matchCPU, encCPU time.Duration
					var total int
					for si, set := range sets {
						at := compose536CPU()
						ops := singles[set[0]]
						bases := []xdSrc{srcs[set[0]]}
						for _, i := range set[1:] {
							if reuse {
								ops = compose536Refine(ops, singles[i], target, len(bases))
							} else {
								ops, _ = authRefine(ops, indexes[i], len(bases))
							}
							bases = append(bases, srcs[i])
						}
						mc := compose536CPU() - at
						matchCPU += mc
						var pos, copied int64
						for _, o := range ops {
							if o.TPos != pos || o.N <= 0 {
								t.Fatal("program order")
							}
							pos += o.N
							if o.Base >= 0 {
								copied += o.N
							}
						}
						if pos != int64(len(target)) {
							t.Fatal("program coverage")
						}
						cfg := xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: true}
						at = compose536CPU()
						blob, _, _, e := xdEncodeFramed(bases, xdFromDw(ops), target, sha256.Sum256(target), cfg.span, cfg.program, cfg)
						ec := compose536CPU() - at
						encCPU += ec
						if e != nil {
							t.Fatal(e)
						}
						compose536Verify(t, blob, target, bases)
						total += len(blob)
						t.Logf("family=%s set=%d rep=%d reuse=%v target=%d ops=%d copied=%d envelope=%d matchCPU=%s encodeCPU=%s", c.name, si, rep, reuse, len(target), len(ops), copied, len(blob), mc, ec)
					}
					t.Logf("TOTAL family=%s rep=%d reuse=%v sets=%d singleCPU=%s retained_op_bytes=%d composeCPU=%s encodeCPU=%s total_envelope=%d", c.name, rep, reuse, len(sets), singleCPU, opBytes, matchCPU, encCPU, total)
				}
			}
		})
	}
}
