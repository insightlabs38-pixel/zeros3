package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	mrand "math/rand/v2"
	"runtime/debug"
	"slices"
	"testing"
)

// df94RefMatch is MatchLocal as it was before DF94 (every sampled position probed at every locality, every candidate
// verified), generalized by an anchor probe stride applied at loc > 0 (1 = the pre-DF94 matcher exactly).
func df94RefMatch(x *dwDcoreIndex, t []byte, loc, stride int) []dwDcoreOp {
	w := x.p.Window
	var ops []dwDcoreOp
	start := 0
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	best := func(i, lo int, h uint64, hint int64) (n, back, bi int, off int64) {
		m := dwDcore_mix64(h)
		slot := m >> x.tshift
		tag := (m >> 8) & 0xffffff
		score := 0
		for probe := 0; probe < x.p.MaxProbe; probe++ {
			e := x.table[slot]
			if e == 0 {
				break
			}
			if e>>dwDcore_posBits == tag {
				v := int64(e&dwDcore_posMask) - 1
				b, o := x.locate(v)
				src := x.bases[b]
				f := dwDcore_commonPrefix(src[o:], t[i:])
				if f >= x.p.Window {
					bk := min(i-lo, int(o))
					bk = dwDcore_commonSuffix(src[int(o)-bk:o], t[i-bk:i])
					sc := f + bk
					if loc > 0 && (hint < 0 || v-hint > dwDcoreNearRadius || hint-v > dwDcoreNearRadius) {
						sc -= loc
					}
					if sc > score {
						score, n, back, bi, off = sc, f+bk, bk, b, o-int64(bk)
					}
				}
			}
			slot = (slot + 1) & x.tmask
		}
		return
	}
	if loc == 0 {
		stride = 1
	}
	hb, hoff, hend := -1, int64(0), 0
	if len(t) >= w && len(x.table) > 0 {
		h := x.hash0(t)
		for i := 0; i+w <= len(t); {
			n, back, bi, off := 0, 0, 0, int64(0)
			if loc > 0 && hb >= 0 {
				n, back, off = x.near(t, i, start, hb, hoff+int64(i-hend), hoff)
				bi = hb
			}
			if x.sampled(h) && (i-start)%stride == 0 {
				hint := int64(-1)
				if hb >= 0 {
					hint = x.starts[hb] + hoff + int64(i-hend)
				}
				if fn, fback, fbi, foff := best(i, start, h, hint); fn > n+loc && (loc == 0 || fn >= loc) {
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

func df94Apply(t *testing.T, bases [][]byte, ops []dwDcoreOp) []byte {
	t.Helper()
	var out []byte
	for _, o := range ops {
		if int64(len(out)) != o.TPos {
			t.Fatalf("op at %d, output at %d", o.TPos, len(out))
		}
		if o.Base < 0 {
			out = append(out, o.Lit...)
		} else {
			out = append(out, bases[o.Base][o.Off:o.Off+o.N]...)
		}
	}
	return out
}

func df94OpsEqual(a, b []dwDcoreOp) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].TPos != b[i].TPos || a[i].N != b[i].N || a[i].Base != b[i].Base || (a[i].Base >= 0 && a[i].Off != b[i].Off) {
			return false
		}
	}
	return true
}

// df94Pairs are base/target pairs with repeated text (many candidates per anchor), shifted and edited copies, unrelated
// random bytes, and two-base unions.
func df94Pairs() (out []struct {
	name  string
	bases [][]byte
	t     []byte
}) {
	add := func(name string, t []byte, bases ...[]byte) {
		out = append(out, struct {
			name  string
			bases [][]byte
			t     []byte
		}{name, bases, t})
	}
	for k := range 4 {
		b := b5Text(uint64(9400+k), 96<<10+k*7919)
		add(fmt.Sprintf("text%d", k), b5Mutate(b, uint64(k), 40+k*30), b)
		r := genRandomBytes(int64(9500+k), 64<<10)
		mix := append(append(append([]byte{}, r[:20<<10]...), b[5000:40000]...), r[20<<10:]...)
		add(fmt.Sprintf("mixed%d", k), b5Mutate(mix, uint64(k+7), 25), b, r)
		add(fmt.Sprintf("unrelated%d", k), genRandomBytes(int64(9600+k), 48<<10), b)
	}
	// short repeats: a period-37 pattern with sparse edits (dense candidate buckets, rejected far matches)
	p := make([]byte, 64<<10)
	for i := range p {
		p[i] = byte("abcdefghijklmnopqrstuvwxyz0123456789-"[i%37])
	}
	add("periodic", b5Mutate(p, 3, 200), b5Mutate(p, 4, 200))
	// segments: fresh bytes, far snippets of 16..400 bytes (taken or rejected by locality) and near continuations
	// after small skips, so diagonals are verified, rejected, re-met and cut by later copies
	base := genRandomBytes(9900, 192<<10)
	for seed := range 6 {
		rng := mrand.New(mrand.NewPCG(uint64(seed), 94))
		var tg []byte
		prev := int64(-1)
		for len(tg) < 96<<10 {
			switch k := rng.IntN(3); {
			case k == 0:
				tg = append(tg, genRandomBytes(rng.Int64(), 1+rng.IntN(40))...)
			case k == 1 || prev < 0:
				n := 16 + rng.IntN(385)
				o := rng.Int64N(int64(len(base) - n))
				tg, prev = append(tg, base[o:o+int64(n)]...), o+int64(n)
			default:
				o := prev + int64(rng.IntN(24))
				n := 8 + rng.IntN(120)
				if o+int64(n) > int64(len(base)) {
					prev = -1
					continue
				}
				tg, prev = append(tg, base[o:o+int64(n)]...), o+int64(n)
			}
		}
		add(fmt.Sprintf("segments%d", seed), tg, base)
	}
	return
}

// The DF94 matcher equals the pre-DF94 one at locality 0, equals the strided reference at locality > 0 (the diagonal
// memo is exact), and reconstructs every target.
func TestDF94MatchLocalEquivalence(t *testing.T) {
	for _, c := range df94Pairs() {
		x, err := dwDcoreBuildIndex(c.bases, dwDcoreDefaultParams())
		mustOK(t, err)
		for _, loc := range []int{0, 8, 32, 256} {
			got := x.MatchLocal(c.t, loc)
			if !bytes.Equal(df94Apply(t, c.bases, got), c.t) {
				t.Fatalf("%s loc %d: reconstruction differs", c.name, loc)
			}
			if want := df94RefMatch(x, c.t, loc, dwDcoreLocStride(loc)); !df94OpsEqual(got, want) {
				t.Fatalf("%s loc %d: %d ops, strided reference %d", c.name, loc, len(got), len(want))
			}
			if loc == 0 || dwDcoreLocStride(loc) == 1 {
				if want := df94RefMatch(x, c.t, loc, 1); !df94OpsEqual(got, want) {
					t.Fatalf("%s loc %d: differs from the pre-DF94 matcher", c.name, loc)
				}
			}
		}
	}
	if dwDcoreLocStride(0) != 1 || dwDcoreLocStride(8) != 1 || dwDcoreLocStride(32) != 4 || dwDcoreLocStride(256) != 8 || dwDcoreLocStride(1<<20) != 8 {
		t.Fatal("stride rule")
	}
}

// The stride never hides a match long enough to be taken: a far match of loc+1 bytes or more, at every alignment
// against the last COPY, is found and starts where it starts.
func TestDF94StrideKeepsTakenMatches(t *testing.T) {
	base := genRandomBytes(9700, 256<<10)
	x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	mustOK(t, err)
	for _, loc := range []int{32, 256} {
		for shift := range 2 * dwDcoreLocStride(loc) {
			// near copy (sets the hint), a gap of fresh bytes, then a far match of exactly loc+1 bytes
			t0 := append([]byte{}, base[1000:3000]...)
			t0 = append(t0, genRandomBytes(int64(shift+1), 50+shift)...)
			at := len(t0)
			t0 = append(t0, base[200<<10:200<<10+loc+1]...)
			t0 = append(t0, genRandomBytes(int64(shift+100), 300)...)
			ops := x.MatchLocal(t0, loc)
			found := false
			for _, o := range ops {
				if o.Base == 0 && o.TPos == int64(at) && o.Off == 200<<10 && o.N >= int64(loc+1) {
					found = true
				}
			}
			if !found {
				t.Fatalf("loc %d shift %d: far match of %d bytes at %d not taken: %+v", loc, shift, loc+1, at, ops)
			}
			if !df94OpsEqual(ops, df94RefMatch(x, t0, loc, 1)) {
				t.Fatalf("loc %d shift %d: differs from the unstrided matcher", loc, shift)
			}
		}
	}
}

// The windowed matcher applies the same rule: its programs reconstruct the target at every locality.
func TestDF94WindowedLocalities(t *testing.T) {
	base := b5Text(9800, 600<<10)
	target := b5Mutate(base, 9801, 120)
	for _, loc := range []int{0, 32, 256} {
		wp := dwDcoreDefaultWParams()
		wp.Window, wp.Locality, wp.Workers = 128<<10, loc, 2
		idx, err := dwDcoreBuildWIndex(dwDcore_mem(base), int64(len(base)), wp.Anchor, 2, nil)
		mustOK(t, err)
		var rec bytes.Buffer
		_, err = dwDcoreWEncode(&rec, dwDcore_mem(target), int64(len(target)), dwDcore_mem(base), int64(len(base)), idx, wp)
		mustOK(t, err)
		wr, err := dwDcoreOpenWRecord(bytes.NewReader(rec.Bytes()), int64(rec.Len()))
		mustOK(t, err)
		var out bytes.Buffer
		if _, err := wr.Decode(&out, bytes.NewReader(base), wp); err != nil || !bytes.Equal(out.Bytes(), target) {
			t.Fatalf("loc %d: windowed delta does not reconstruct", loc)
		}
	}
}

// F31 -> DF94: the planning pass's decoded-source budget follows GOMEMLIMIT (at most lim/8, floor 24 MiB).
func TestDF94PlanSrcLimitCap(t *testing.T) {
	old := debug.SetMemoryLimit(math.MaxInt64)
	defer debug.SetMemoryLimit(old)
	if got := planSrcLimitCap(160 << 20); got != 160<<20 {
		t.Fatalf("no limit: %d", got)
	}
	debug.SetMemoryLimit(320 << 20)
	if got := planSrcLimitCap(160 << 20); got != 40<<20 {
		t.Fatalf("320 MiB limit: %d", got)
	}
	if got := planSrcLimitCap(32 << 20); got != 32<<20 {
		t.Fatalf("below the cap: %d", got)
	}
	debug.SetMemoryLimit(64 << 20)
	if got := planSrcLimitCap(160 << 20); got != rgPlanSrcCacheMin/2 {
		t.Fatalf("64 MiB limit: %d", got)
	}
	g := &rgGraph{}
	if got := g.planSourceBudget(); got != rgPlanSrcCacheMin/2 {
		t.Fatalf("planSourceBudget under 64 MiB limit: %d", got)
	}
}

// The cap changes only how many decoded sources stay cached: the optimize outcome is identical with and without it,
// although the capped pass evicts and reads sources again (about 60 MiB of versions against a 24 MiB budget).
func TestDF94PlanSrcLimitOutcomeExact(t *testing.T) {
	old := debug.SetMemoryLimit(math.MaxInt64)
	defer debug.SetMemoryLimit(old)
	var sigs [2]string
	var misses [2]int64
	for arm, lim := range []int64{math.MaxInt64, 64 << 20} {
		debug.SetMemoryLimit(lim)
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		cur := map[string][]byte{}
		for i := range 6 {
			k := fmt.Sprintf("f%d", i)
			if i%3 == 2 {
				cur[k] = genRandomBytes(int64(9400+i), 2<<20)
			} else {
				cur[k] = b5Text(uint64(9400+i), 3<<20)
			}
			for v := range 4 {
				if v > 0 {
					cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
				}
				_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
				mustOK(t, err)
			}
		}
		rep, err := s.AuthorityOptimize(t.Context(), defaultServeOptimizePolicy())
		mustOK(t, err)
		if rep.Applied == 0 {
			t.Fatalf("arm %d: nothing applied", arm)
		}
		misses[arm] = rep.SourceMisses
		for k, want := range cur {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("arm %d %s: %v", arm, k, err)
			}
		}
		sigs[arm] = df39Outcome(t, s)
		mustOK(t, s.Close())
	}
	if sigs[0] != sigs[1] {
		t.Fatalf("outcome differs with the limit cap:\n%s\n%s", sigs[0], sigs[1])
	}
	if misses[1] <= misses[0] {
		t.Fatalf("the capped pass read no source again: misses %d uncapped, %d capped", misses[0], misses[1])
	}
	t.Logf("source misses: %d uncapped, %d capped", misses[0], misses[1])
}

// A verified diagonal is forgotten when a COPY moves the backward limit: here a near continuation wins at a probe
// where a far diagonal was verified (far = near + 20 bytes, not loc longer), and the far diagonal's tail after the
// continuation must then be judged with backward extension stopped at the new start (20 bytes: dropped at loc 32).
func TestDF94DiagonalForgottenAfterCopy(t *testing.T) {
	base := genRandomBytes(9950, 256<<10)
	const n0, far = 30, 150000
	z := genRandomBytes(9951, 20)
	copy(base[far:], base[10004:10004+n0])
	copy(base[far+n0:], z)
	tg := append([]byte{}, base[9000:10000]...)
	tg = append(tg, genRandomBytes(9952, 4)...)
	tg = append(tg, base[10004:10004+n0]...)
	tg = append(tg, z...)
	tg = append(tg, genRandomBytes(9953, 200)...)
	x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	mustOK(t, err)
	got := x.MatchLocal(tg, 32)
	if !bytes.Equal(df94Apply(t, [][]byte{base}, got), tg) {
		t.Fatal("reconstruction differs")
	}
	if want := df94RefMatch(x, tg, 32, dwDcoreLocStride(32)); !df94OpsEqual(got, want) {
		t.Fatalf("differs from the strided reference:\n%+v\n%+v", got, want)
	}
	// the windowed matcher, on one frame over the same base
	wx, err := dwDcoreBuildWIndex(dwDcore_mem(base), int64(len(base)), dwDcoreDefaultParams(), 1, nil)
	mustOK(t, err)
	wops, err := wx.matchWindow(dwDcore_newPageView(dwDcore_mem(base), int64(len(base)), 64<<10, 8), tg, 32)
	mustOK(t, err)
	if !bytes.Equal(df94Apply(t, [][]byte{base}, wops), tg) {
		t.Fatal("windowed reconstruction differs")
	}
	if !df94OpsEqual(wops, got) {
		t.Fatalf("windowed program differs:\n%+v\n%+v", wops, got)
	}
}

// df94RefWTable is the windowed index table as the pre-DF94 build makes it: every sampled anchor of the base inserted
// one by one, in position order, after the scan.
func df94RefWTable(base []byte, p dwDcoreParams, like *dwDcoreWIndex) ([]uint64, int64) {
	x := &dwDcoreWIndex{p: p, size: int64(len(base)), nbits: like.nbits, table: make([]uint64, len(like.table)), tmask: like.tmask, tshift: like.tshift}
	var stored int64
	if len(base) < p.Window {
		return x.table, 0
	}
	h := dwDcore_rollInit(base[:p.Window])
	for i := 0; i+p.Window <= len(base); i++ {
		if x.sampled(h) && x.insertM(dwDcore_mix64(h), int64(i)) {
			stored++
		}
		if i+p.Window < len(base) {
			h = dwDcore_rollNext(h, base[i], base[i+p.Window], p.Window)
		}
	}
	return x.table, stored
}

type df94FailAt struct {
	b   []byte
	bad int64
}

func (r df94FailAt) ReadAt(p []byte, off int64) (int, error) {
	if off+int64(len(p)) > r.bad {
		return 0, fmt.Errorf("df94: injected read failure at %d", off)
	}
	return copy(p, r.b[off:]), nil
}

// TestDF94WIndexBuildBatched: the windowed index, whose anchors are now mixed by the scan workers and inserted in
// prefetched batches, is the table the one-by-one insert built, for any worker count, sampling level and reader;
// a failing read returns its error.
func TestDF94WIndexBuildBatched(t *testing.T) {
	rng := mrand.New(mrand.NewPCG(94, 7))
	base := make([]byte, 3<<20+12345) // four scan chunks, the last one partial
	for i := range base {
		base[i] = byte(rng.IntN(256))
	}
	for k := 0; k < 400; k++ { // repeats: tags that fill their Slots and drop
		n := 64 + rng.IntN(4096)
		src, dst := rng.IntN(len(base)-n), rng.IntN(len(base)-n)
		copy(base[dst:dst+n], base[src:src+n])
	}
	for i := 1 << 20; i < 1<<20+3000; i++ { // periodic run across a chunk boundary
		base[i] = byte(i % 7)
	}
	want := sha256.Sum256(base)
	for _, maxA := range []int{4 << 20, 1 << 16} {
		p := dwDcoreDefaultParams()
		p.MaxAnchors = maxA
		for _, w := range []int{1, 2, 4, 7} {
			for _, mem := range []bool{true, false} {
				var r io.ReaderAt = bytes.NewReader(base)
				if mem {
					r = dwDcore_mem(base)
				}
				x, err := dwDcoreBuildWIndex(r, int64(len(base)), p, w, nil)
				if err != nil {
					t.Fatal(err)
				}
				ref, stored := df94RefWTable(base, p, x)
				if !slices.Equal(x.table, ref) || x.Anchors != stored || x.SHA != want || x.BuildReads < int64(len(base)) {
					t.Fatalf("maxAnchors %d workers %d mem %v: table differs from the serial build (anchors %d vs %d)", maxA, w, mem, x.Anchors, stored)
				}
				if stored == 0 || (maxA == 1<<16) != (x.nbits > 0) {
					t.Fatalf("maxAnchors %d: stored %d nbits %d", maxA, stored, x.nbits)
				}
			}
		}
	}
	for _, bad := range []int64{10, 1<<20 + 5, 3 << 20} {
		for _, w := range []int{1, 4} {
			if _, err := dwDcoreBuildWIndex(df94FailAt{base, bad}, int64(len(base)), dwDcoreDefaultParams(), w, nil); err == nil {
				t.Fatalf("read failure at %d (workers %d) not reported", bad, w)
			}
			k := sha256.Sum256(base)
			if _, err := dwDcoreBuildWIndex(df94FailAt{base, bad}, int64(len(base)), dwDcoreDefaultParams(), w, &k); err == nil {
				t.Fatalf("read failure at %d (workers %d, known digest) not reported", bad, w)
			}
		}
	}
}
