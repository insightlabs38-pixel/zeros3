//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strconv"
	"testing"
	"time"
)

// Split full 24-bit tag and 24-bit position; no tag/slot policy loss.
type backlogC48 struct {
	x    *dwDcoreIndex
	data []byte
}

func (c *backlogC48) low(i uint64) uint32 {
	at := i * 6
	return binary.LittleEndian.Uint32(c.data[at : at+6])
}
func (c *backlogC48) high(i uint64) uint16 {
	at := i * 6
	return binary.LittleEndian.Uint16(c.data[at+4 : at+6])
}
func (c *backlogC48) set(i uint64, lo uint32, hi uint16) {
	at := i * 6
	binary.LittleEndian.PutUint32(c.data[at:at+6], lo)
	binary.LittleEndian.PutUint16(c.data[at+4:at+6], hi)
}

func backlogBuildC48(bases [][]byte, p dwDcoreParams) (*backlogC48, error) {
	sizes := make([]int64, len(bases))
	for i, b := range bases {
		sizes[i] = int64(len(b))
	}
	starts, total, e := dwDcore_layout(sizes)
	if e != nil {
		return nil, e
	}
	if total >= 1<<24-1 {
		return nil, fmt.Errorf("not a 24-bit position domain")
	}
	x := &dwDcoreIndex{p: p, bases: bases, starts: starts, total: total}
	for x.nbits = uint(p.MinSampleBits); x.total>>x.nbits > int64(p.MaxAnchors); x.nbits++ {
	}
	tbits := x.tableBits()
	x.tmask = 1<<tbits - 1
	x.tshift = 64 - tbits
	c := &backlogC48{x: x, data: make([]byte, 6<<tbits)}
	for bi, b := range bases {
		w := p.Window
		if len(b) < w {
			continue
		}
		h := x.hash0(b)
		var ms [64]uint64
		var offs [64]int64
		n := 0
		flush := func() {
			for _, m := range ms[:n] {
				x.touch += uint64(c.low(m >> x.tshift))
			}
			for j, m := range ms[:n] {
				c.insert(m, offs[j])
			}
			n = 0
		}
		for i := 0; ; i++ {
			if x.sampled(h) {
				ms[n], offs[n] = dwDcore_mix64(h), starts[bi]+int64(i)
				n++
				if n == len(ms) {
					flush()
				}
			}
			if i+w >= len(b) {
				flush()
				break
			}
			h = dwDcore_rollNext(h, b[i], b[i+w], w)
		}
	}
	return c, nil
}
func (c *backlogC48) insert(m uint64, off int64) {
	x := c.x
	slot := m >> x.tshift
	tag := uint32(m>>8) & 0xffffff
	n := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := c.low(slot)
		if e == 0 {
			if n >= x.p.Slots {
				break
			}
			c.set(slot, (tag&255)<<24|uint32(off+1), uint16(tag>>8))
			x.Anchors++
			return
		}
		if e>>24 == tag&255 && c.high(slot) == uint16(tag>>8) {
			n++
			if n >= x.p.Slots {
				break
			}
		}
		slot = (slot + 1) & x.tmask
	}
	x.Dropped++
}
func (c *backlogC48) MatchLocal(t []byte, loc int) []dwDcoreOp {
	x := c.x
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
	if len(t) >= w && len(c.data)/6 > 0 {
		h := x.hash0(t)
		for i := 0; i+w <= len(t); {
			n, back, bi, off := 0, 0, 0, int64(0)
			if loc > 0 && hb >= 0 {
				n, back, off = x.near(t, i, start, hb, hoff+int64(i-hend), hoff)
				bi = hb
			}
			if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) {
				hint := int64(-1)
				if hb >= 0 {
					hint = x.starts[hb] + hoff + int64(i-hend)
				}
				if fn, fback, fbi, foff := c.bestNear(t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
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

func (c *backlogC48) bestNear(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {
	x := c.x
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := uint32(m>>8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := c.low(slot)
		if e == 0 {
			break
		}
		if e>>24 == tag&255 && c.high(slot) == uint16(tag>>8) {
			v := int64(e&0xffffff) - 1
			b, o := x.locate(v)
			f, bk, ok := dc.get(v-int64(i), i)
			if !ok {
				src := x.bases[b]
				f = dwDcore_commonPrefix(src[o:], t[i:])
				if f >= x.p.Window {
					bk = min(i-lo, int(o))
					bk = dwDcore_commonSuffix(src[int(o)-bk:o], t[i-bk:i])
					dc.put(v-int64(i), i-bk, i+f)
				}
			}
			if f >= x.p.Window {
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

func TestBacklogExactIndex(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	if root == "" {
		t.Fatal("source corpus required")
	}
	var data [][]byte
	for _, p := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e"} {
		b, e := os.ReadFile(filepath.Join(root, p+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	p := dwDcoreDefaultParams()
	p.MaxAnchors = 1 << 20
	mode := os.Getenv("ZEROS3_BACKLOG_INDEX_PRESSURE")
	if mode == "" {
		for _, bases := range [][][]byte{{data[0]}, {data[0], data[1]}} {
			for round := range 3 {
				var x *dwDcoreIndex
				var c *backlogC48
				for _, small := range []bool{round%2 == 1, round%2 == 0} {
					runtime.GC()
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					var e error
					if small {
						c, e = backlogBuildC48(bases, p)
					} else {
						x, e = dwDcoreBuildIndex(bases, p)
					}
					build := time.Since(start)
					runtime.ReadMemStats(&post)
					if e != nil {
						t.Fatal(e)
					}
					start = time.Now()
					var ops []dwDcoreOp
					if small {
						ops = c.MatchLocal(data[2], 64)
					} else {
						ops = x.MatchLocal(data[2], 64)
					}
					elapsed := time.Since(start)
					hash := sha256.New()
					for _, o := range ops {
						fmt.Fprintf(hash, "%d/%d/%d/%d;", o.TPos, o.N, o.Base, o.Off)
						hash.Write(o.Lit)
					}
					t.Logf("bases=%d compact=%v build=%v match=%v allocated=%d ops=%d digest=%x", len(bases), small, build, elapsed, post.TotalAlloc-pre.TotalAlloc, len(ops), hash.Sum(nil))
				}
				if x.Anchors != c.x.Anchors || x.Dropped != c.x.Dropped || len(x.table) != len(c.data)/6 {
					t.Fatal("geometry differs")
				}
				for i, e := range x.table {
					v := uint64(c.low(uint64(i)) & 0xffffff)
					tag := uint64(c.low(uint64(i))>>24) | uint64(c.high(uint64(i)))<<8
					if v|tag<<dwDcore_posBits != e {
						t.Fatalf("slot %d differs", i)
					}
				}
				for _, loc := range []int{0, 64, 256} {
					if !reflect.DeepEqual(x.MatchLocal(data[2], loc), c.MatchLocal(data[2], loc)) {
						t.Fatal("actual operations differ")
					}
				}
			}
		}
		return
	}
	for _, b := range data {
		if len(bytes.TrimSpace(b)) == 0 {
			t.Fatal("empty source")
		}
	}
	n, _ := strconv.Atoi(os.Getenv("ZEROS3_BACKLOG_INDEX_COUNT"))
	if n <= 0 {
		n = 8
	}
	debug.SetMemoryLimit(128 << 20)
	runtime.GC()
	var pre, post runtime.MemStats
	runtime.ReadMemStats(&pre)
	start := time.Now()
	var xs []*dwDcoreIndex
	var cs []*backlogC48
	for range n {
		if mode == "compact" {
			c, e := backlogBuildC48(data[:2], p)
			if e != nil {
				t.Fatal(e)
			}
			cs = append(cs, c)
		} else {
			x, e := dwDcoreBuildIndex(data[:2], p)
			if e != nil {
				t.Fatal(e)
			}
			xs = append(xs, x)
		}
	}
	build := time.Since(start)
	runtime.GC()
	runtime.ReadMemStats(&post)
	start = time.Now()
	sum := 0
	if mode == "compact" {
		for _, c := range cs {
			sum += len(c.MatchLocal(data[2], 64))
		}
	} else {
		for _, x := range xs {
			sum += len(x.MatchLocal(data[2], 64))
		}
	}
	t.Logf("pressure mode=%s count=%d build=%v match=%v live-heap=%d allocated=%d GC=%d ops=%d", mode, n, build, time.Since(start), post.HeapAlloc, post.TotalAlloc-pre.TotalAlloc, post.NumGC-pre.NumGC, sum)
	runtime.KeepAlive(xs)
	runtime.KeepAlive(cs)
}
