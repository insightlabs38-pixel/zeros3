package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type zexpr1849 struct {
	src   int
	delta int64
}
type zsummary1849 struct {
	out      [3]zexpr1849
	maxBy    [3]int64
	need     [3]int64
	constant int64
	bad      bool
}

func zidentity1849() zsummary1849 {
	x := zsummary1849{constant: math.MinInt64}
	for i := range 3 {
		x.out[i] = zexpr1849{i, 0}
		x.maxBy[i] = math.MinInt64
		x.need[i] = 1
	}
	return x
}
func zsubst1849(x zexpr1849, from [3]zexpr1849) zexpr1849 {
	if x.src < 0 {
		return x
	}
	y := from[x.src]
	y.delta += x.delta
	return y
}
func zeval1849(x zexpr1849, in [3]uint32) int64 {
	if x.src < 0 {
		return x.delta
	}
	return int64(in[x.src]) + x.delta
}
func (x *zsummary1849) emit(v zexpr1849) {
	if v.src < 0 {
		if v.delta <= 0 {
			x.bad = true
		}
		x.constant = max(x.constant, v.delta)
		return
	}
	x.need[v.src] = max(x.need[v.src], 1-v.delta)
	x.maxBy[v.src] = max(x.maxBy[v.src], v.delta)
}
func (x *zsummary1849) step(s repZSseqRec) zexpr1849 {
	var v zexpr1849
	if s.of > 3 {
		v = zexpr1849{-1, int64(s.of - 3)}
		x.out[2], x.out[1], x.out[0] = x.out[1], x.out[0], v
	} else {
		k := int(s.of) - 1
		if s.ll == 0 {
			k++
		}
		switch k {
		case 0:
			v = x.out[0]
		case 1:
			v = x.out[1]
			x.out[1], x.out[0] = x.out[0], v
		case 2:
			v = x.out[2]
			x.out[2], x.out[1], x.out[0] = x.out[1], x.out[0], v
		default:
			v = x.out[0]
			v.delta--
			x.out[2], x.out[1], x.out[0] = x.out[1], x.out[0], v
		}
	}
	x.emit(v)
	return v
}
func zcompose1849(a, b zsummary1849) zsummary1849 {
	out := a
	out.bad = out.bad || b.bad
	out.constant = max(out.constant, b.constant)
	for i := range 3 {
		v := a.out[i]
		if v.src < 0 {
			if v.delta < b.need[i] {
				out.bad = true
			}
		} else {
			out.need[v.src] = max(out.need[v.src], b.need[i]-v.delta)
		}
		if b.maxBy[i] != math.MinInt64 {
			v.delta += b.maxBy[i]
			out.emit(v)
		}
		out.out[i] = zsubst1849(b.out[i], a.out)
	}
	return out
}
func (x zsummary1849) eval(in [3]uint32) (out [3]uint32, high uint32, ok bool) {
	if x.bad {
		return
	}
	h := max(int64(0), x.constant)
	for i := range 3 {
		if int64(in[i]) < x.need[i] {
			return
		}
		if x.maxBy[i] != math.MinInt64 {
			h = max(h, int64(in[i])+x.maxBy[i])
		}
		v := zeval1849(x.out[i], in)
		if v <= 0 || v > math.MaxUint32 {
			return
		}
		out[i] = uint32(v)
	}
	if h > math.MaxUint32 {
		return
	}
	return out, uint32(h), true
}
func TestBacklogNativeZstdRepeatSummary1849(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216"
	files := []string{"ma4144/fixture/curl-long.zst", "ma4144/fixture/nginx-long.zst", "ma4144/fixture/curl-concat.zst", "ma4144/fixture/nginx-multi.zst", "ma3674/fixtures/text.zst", "ma3674/fixtures/binary.zst"}
	all := 0
	for _, name := range files {
		raw, e := os.ReadFile(filepath.Join(dir, name))
		ok(e)
		var plain, units bytes.Buffer
		st := time.Now()
		r, e := repZSParse(bytes.NewReader(raw), &plain, &units, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: true})
		ok(e)
		parseNS := time.Since(st).Nanoseconds()
		var rebuilt bytes.Buffer
		_, e = repZSReplay(&rebuilt, r.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(plain.Bytes()), repZstdLimits())
		ok(e)
		if !bytes.Equal(rebuilt.Bytes(), raw) {
			t.Fatal("native original bytes", name)
		}
		if r.Stats.FallbackBytes != 0 {
			t.Logf("%s sha=%x fallback_bytes=%d skipped symbolic (all original exact)", name, sha256.Sum256(raw), r.Stats.FallbackBytes)
			continue
		}
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		st = time.Now()
		input := bytes.NewReader(units.Bytes())
		n, blocks, minus, depend := 0, 0, 0, 0
		var maxOff uint32
		for _, f := range r.Skeleton.Frames {
			serial := [3]uint32{1, 4, 8}
			frame := zidentity1849()
			var maxFrame uint32
			for _, k := range f.Blocks {
				if k.NSeq == 0 {
					continue
				}
				tr, e := repZSreadTriples(input, int(k.NSeq))
				ok(e)
				init := serial
				local := zidentity1849()
				var hi uint32
				for _, q := range tr {
					x := local.step(q)
					off, e := repZSresolveOffset(&serial, q)
					ok(e)
					if zeval1849(x, init) != int64(off) {
						t.Fatal("per-command affine", name, n)
					}
					hi = max(hi, off)
					n++
					if q.of == 3 && q.ll == 0 {
						minus++
					}
				}
				out, m, good := local.eval(init)
				if !good || out != serial || m != hi {
					t.Fatal("block exact summary", name, blocks, out, serial, m, hi)
				}
				if local.out[0].src >= 0 || local.out[1].src >= 0 || local.out[2].src >= 0 {
					depend++
				}
				frame = zcompose1849(frame, local)
				maxFrame = max(maxFrame, hi)
				state, m, good := frame.eval([3]uint32{1, 4, 8})
				if !good || state != serial || m != maxFrame {
					t.Fatal("composed prefix", name, blocks, state, serial, m, maxFrame)
				}
				blocks++
			}
			maxOff = max(maxOff, maxFrame)
		}
		if input.Len() != 0 {
			t.Fatal("unit trail", name, input.Len())
		}
		runtime.ReadMemStats(&b)
		elapsed := time.Since(st).Nanoseconds()
		all += n
		t.Logf("%s sha=%x raw=%d plain=%d unit_bytes=%d blocks=%d sequences=%d minus_one=%d output_dep_blocks=%d max_offset=%d parse_ns=%d combined_tape_summary_ns=%d alloc=%d", name, sha256.Sum256(raw), len(raw), plain.Len(), units.Len(), blocks, n, minus, depend, maxOff, parseNS, elapsed, b.TotalAlloc-a.TotalAlloc)
		for trial := range 3 {
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			input := bytes.NewReader(units.Bytes())
			var maximum uint32
			for _, f := range r.Skeleton.Frames {
				state := [3]uint32{1, 4, 8}
				for _, k := range f.Blocks {
					if k.NSeq == 0 {
						continue
					}
					tr, e := repZSreadTriples(input, int(k.NSeq))
					ok(e)
					for _, q := range tr {
						off, e := repZSresolveOffset(&state, q)
						ok(e)
						maximum = max(maximum, off)
					}
				}
			}
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&m1)
			if maximum != maxOff || input.Len() != 0 {
				t.Fatal("stock max scan")
			}
			t.Logf("%s trial=%d native_serial_tape_ns=%d alloc=%d", name, trial, ns, m1.TotalAlloc-m0.TotalAlloc)
		}
	}
	if all == 0 {
		t.Fatal("no native sequence tape covered")
	}
	// Exact simple abstract control: conditional decrement of a valid input
	// first repeat distance, and refusal of the invalid zero outcome.
	x := zidentity1849()
	x.step(repZSseqRec{of: 3, ll: 0, ml: 3})
	if _, _, good := x.eval([3]uint32{1, 4, 8}); good {
		t.Fatal("zero constraint")
	}
	if out, hi, good := x.eval([3]uint32{2, 4, 8}); !good || out[0] != 1 || hi != 1 {
		t.Fatal(fmt.Sprint(out, hi, good))
	}
}
