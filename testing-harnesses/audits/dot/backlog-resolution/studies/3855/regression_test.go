package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"testing"
	"time"
)

type mumblingViewStock3828 struct {
	r        io.ReaderAt
	size     int64
	descs    []byte
	offsets  []int64
	card     int
	verified bool
}

func openMumblingStock3828(r io.ReaderAt, size int64) (*mumblingViewStock3828, error) {
	if size < 6 || size > 300000 {
		return nil, fmt.Errorf("mumbling wire size")
	}
	var h [6]byte
	if e := mumblingRead(r, size, 0, h[:]); e != nil {
		return nil, e
	}
	if h[0] != 1 {
		return nil, fmt.Errorf("mumbling version")
	}
	card := int(h[1]) | int(h[2])<<8 | int(h[3])<<16
	n := int(h[4]) | int(h[5])<<8
	if n > 8192 || card > n*256 {
		return nil, fmt.Errorf("mumbling cardinality")
	}
	x := &mumblingViewStock3828{r: r, size: size, card: card, descs: make([]byte, 0, n), offsets: make([]int64, n+1)}
	at := int64(6)
	for len(x.descs) < n {
		m := min(256, n-len(x.descs))
		var q [3]byte
		if e := mumblingRead(r, size, at, q[:]); e != nil {
			return nil, e
		}
		at += 3
		b, b2, exc, base := int(q[0]&15), int(q[0]>>4), int(q[1]), int(q[2])
		if b > 8 || b2 > 8-b || exc > m || (b2 == 0 && exc != 0) || (b2 != 0 && exc == 0) {
			return nil, fmt.Errorf("mumbling PFOR width")
		}
		primary := make([]byte, (m*b+7)/8)
		if e := mumblingRead(r, size, at, primary); e != nil {
			return nil, e
		}
		at += int64(len(primary))
		vals, e := mumblingUnpack(primary, m, b)
		if e != nil {
			return nil, e
		}
		indices := make([]byte, exc)
		if e = mumblingRead(r, size, at, indices); e != nil {
			return nil, e
		}
		at += int64(exc)
		packed := make([]byte, (exc*b2+7)/8)
		if e = mumblingRead(r, size, at, packed); e != nil {
			return nil, e
		}
		at += int64(len(packed))
		high, e := mumblingUnpack(packed, exc, b2)
		if e != nil {
			return nil, e
		}
		var seen [256]bool
		for j, i := range indices {
			if int(i) >= m || seen[i] || high[j] == 0 {
				return nil, fmt.Errorf("mumbling PFOR exception")
			}
			seen[i] = true
			vals[i] |= high[j] << b
		}
		for _, v := range vals {
			a := int(v) + base
			if a > 255 || a >= 64 {
				return nil, fmt.Errorf("mumbling descriptor")
			}
			x.descs = append(x.descs, byte(a))
		}
	}
	for i, d := range x.descs {
		x.offsets[i] = at
		size := int64(d)
		if d&32 != 0 {
			size = 32
		}
		at += size
	}
	x.offsets[n] = at
	if at != size {
		return nil, fmt.Errorf("mumbling payload size")
	}
	return x, nil
}
func (x *mumblingViewStock3828) container(i int, p *[32]byte) (int, bool, error) {
	if i < 0 || i >= len(x.descs) {
		return 0, false, nil
	}
	d := x.descs[i]
	dense := d&32 != 0
	n := int(d)
	if dense {
		n = 32
	}
	if e := mumblingRead(x.r, x.size, x.offsets[i], p[:n]); e != nil {
		return 0, false, e
	}
	if dense {
		count := 0
		for _, b := range p[:n] {
			count += bits.OnesCount8(b)
		}
		if count < 32 {
			return 0, false, fmt.Errorf("mumbling dense cardinality")
		}
	} else {
		for j := 1; j < n; j++ {
			if p[j-1] >= p[j] {
				return 0, false, fmt.Errorf("mumbling sparse order")
			}
		}
	}
	return n, dense, nil
}
func (x *mumblingViewStock3828) validate(ctx context.Context) error {
	var b [32]byte
	total := 0
	for i := range x.descs {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, d, e := x.container(i, &b)
		if e != nil {
			return e
		}
		if d {
			for _, v := range b {
				total += bits.OnesCount8(v)
			}
		} else {
			total += n
		}
	}
	if total != x.card {
		return fmt.Errorf("mumbling cardinality")
	}
	x.verified = true
	return nil
}
func (x *mumblingViewStock3828) contains(pos int) (bool, error) {
	if pos < 0 || pos >= mumblingPositionLimit {
		return false, nil
	}
	var p [32]byte
	n, d, e := x.container(pos/256, &p)
	if e != nil {
		return false, e
	}
	j := pos % 256
	if d {
		return p[j/8]&(128>>(j%8)) != 0, nil
	}
	i := sort.Search(n, func(i int) bool { return int(p[i]) >= j })
	return i < n && int(p[i]) == j, nil
}
func (x *mumblingViewStock3828) visit(ctx context.Context, lo, hi int, emit func(int) error) error {
	if lo < 0 || hi < lo || hi > mumblingPositionLimit {
		return fmt.Errorf("mumbling interval")
	}
	var p [32]byte
	for i := lo / 256; i < len(x.descs) && i*256 < hi; i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, d, e := x.container(i, &p)
		if e != nil {
			return e
		}
		a, b := max(0, lo-i*256), min(256, hi-i*256)
		if d {
			for j := a; j < b; j++ {
				if p[j/8]&(128>>(j%8)) != 0 {
					if e := emit(i*256 + j); e != nil {
						return e
					}
				}
			}
		} else {
			for j := 0; j < n; j++ {
				v := int(p[j])
				if v >= a && v < b {
					if e := emit(i*256 + v); e != nil {
						return e
					}
				}
			}
		}
	}
	return nil
}

func TestAdaptiveOffsetControls3855(t *testing.T) {
	type fixture struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	var rows, wide []fixture
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3829/out/wide-producers.json")
	must(e)
	must(json.Unmarshal(b, &wide))
	if len(rows) != 33 || len(wide) != 2 {
		t.Fatal("actual fixtures")
	}
	rows = append(rows, wide...)
	ctx := context.Background()
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	names := []string{"stock", "adaptive", "direct", "direct-relative-wide", "adaptive-relative-wide"}
	for i, x := range rows {
		dir := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		if strings.HasSuffix(x.Name, "wide-wire") {
			dir = filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling-offset3829", x.Name)
		}
		wire, e := os.ReadFile(filepath.Join(dir, "official.bin"))
		must(e)
		raw, e := os.ReadFile(filepath.Join(dir, "positions.bin"))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != x.Ref || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Positions {
			t.Fatal("actual identity")
		}
		var vals []int
		for j := 0; j < len(raw); j += 4 {
			vals = append(vals, int(binary.LittleEndian.Uint32(raw[j:])))
		}
		stockOpen := func() *mumblingViewStock3828 {
			v, e := openMumblingStock3828(bytes.NewReader(bytes.Clone(wire)), int64(len(wire)))
			must(e)
			must(v.validate(ctx))
			return v
		}
		open := func(mode int) *MumblingBitmap {
			old := offsetControl3855
			offsetControl3855 = mode
			v, e := OpenMumblingBitmap(ctx, wire)
			offsetControl3855 = old
			must(e)
			return v
		}
		stock := stockOpen()
		var views [4]*MumblingBitmap
		structure := []int{cap(stock.offsets) * 8}
		for v := range views {
			views[v] = open(v)
			q := views[v].view
			if views[v].Cardinality() != x.Cardinality || !bytes.Equal(q.descs, stock.descs) {
				t.Fatal("exact bitmap")
			}
			structure = append(structure, cap(q.offsets16)*2+cap(q.offsets32)*4+cap(q.nonemptyMask)*8+cap(q.nonemptyBase)*2+cap(q.relativeBase3855)*4)
			for j := range stock.descs {
				if q.offset(j) != stock.offsets[j] {
					t.Fatal("exact offset", x.Name, v, j)
				}
				var a, b [32]byte
				n, da, e := stock.container(j, &a)
				must(e)
				m, db, e := q.container(j, &b)
				must(e)
				if n != m || da != db || !bytes.Equal(a[:n], b[:m]) {
					t.Fatal("exact container")
				}
			}
		}
		rnd := rand.New(rand.NewSource(int64(3828 + i)))
		positions := make([]int, 4096)
		expected := 0
		for j := range positions {
			if j%2 == 0 && len(vals) > 0 {
				positions[j] = vals[rnd.Intn(len(vals))]
			} else {
				positions[j] = rnd.Intn(mumblingPositionLimit)
			}
			p := positions[j]
			at := sort.SearchInts(vals, p)
			want := at < len(vals) && vals[at] == p
			if want {
				expected++
			}
			for v := range views {
				yes, e := views[v].Contains(p)
				must(e)
				if yes != want {
					t.Fatal("independent source position")
				}
			}
			yes, e := stock.contains(p)
			must(e)
			if yes != want {
				t.Fatal("stock independent")
			}
		}
		if len(stock.descs) <= 512 {
			t.Logf("structural fixture=%s descriptors=%d bytes=%v", x.Name, len(stock.descs), structure)
			continue
		}
		runtime.GC()
		oldGC := debug.SetGCPercent(-1)
		var times [5][]time.Duration
		var opens [5][]time.Duration
		var alloc [5][]uint64
		for rep := range 7 {
			for k := range 5 {
				mode := (rep + k) % 5
				start := time.Now()
				n := 0
				for _, p := range positions {
					var ok bool
					var e error
					if mode == 0 {
						ok, e = stock.contains(p)
					} else {
						ok, e = views[mode-1].Contains(p)
					}
					must(e)
					if ok {
						n++
					}
				}
				if n != expected {
					t.Fatal("exact timed queries")
				}
				times[mode] = append(times[mode], time.Since(start))
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start = time.Now()
				for j := range 10 {
					_ = j
					if mode == 0 {
						if stockOpen().card != x.Cardinality {
							t.Fatal("stock open")
						}
					} else {
						if open(mode-1).Cardinality() != x.Cardinality {
							t.Fatal("open")
						}
					}
				}
				opens[mode] = append(opens[mode], time.Since(start))
				runtime.ReadMemStats(&b)
				alloc[mode] = append(alloc[mode], (b.TotalAlloc-a.TotalAlloc)/10)
			}
		}
		debug.SetGCPercent(oldGC)
		for mode := range 5 {
			sort.Slice(times[mode], func(i, j int) bool { return times[mode][i] < times[mode][j] })
			sort.Slice(opens[mode], func(i, j int) bool { return opens[mode][i] < opens[mode][j] })
			sort.Slice(alloc[mode], func(i, j int) bool { return alloc[mode][i] < alloc[mode][j] })
			t.Logf("actual fixture=%s mode=%s wire=%d descriptors=%d structural=%d openAlloc=%d openMedianNS=%d lookupMedianNS=%d rangeNS=%d..%d", x.Name, names[mode], len(wire), len(stock.descs), structure[mode], alloc[mode][3], opens[mode][3].Nanoseconds(), times[mode][3].Nanoseconds(), times[mode][0].Nanoseconds(), times[mode][6].Nanoseconds())
		}
	}
}
