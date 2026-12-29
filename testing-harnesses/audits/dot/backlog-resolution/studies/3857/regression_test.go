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
	"unsafe"
)

func TestBacklogNativeMumblingRelativeWide3857(t *testing.T) {
	var fixtures []struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixtures); e != nil {
		t.Fatal(e)
	}
	if len(fixtures) != 33 {
		t.Fatal("actual fixtures")
	}
	var wide []struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3829/out/wide-producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &wide); e != nil {
		t.Fatal(e)
	}
	if len(wide) != 2 {
		t.Fatal("wide actual producer")
	}
	for _, x := range wide {
		fixtures = append(fixtures, x)
	}
	var maxWide []struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3856/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &maxWide); e != nil {
		t.Fatal(e)
	}
	if len(maxWide) != 2 {
		t.Fatal("actual maximum wide")
	}
	for _, x := range maxWide {
		fixtures = append(fixtures, x)
	}

	ctx := context.Background()
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	for i, x := range fixtures {
		dir := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		if strings.HasSuffix(x.Name, "wide-wire") {
			dir = filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling-offset3829", x.Name)
		} else if strings.HasSuffix(x.Name, "max-wide") {
			dir = filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling-max3856", x.Name)
		}

		wire, e := os.ReadFile(filepath.Join(dir, "official.bin"))
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(filepath.Join(dir, "positions.bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != x.Ref || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Positions {
			t.Fatal("actual identity")
		}
		vals := make([]int, 0, x.Cardinality)
		for j := 0; j < len(raw); j += 4 {
			vals = append(vals, int(binary.LittleEndian.Uint32(raw[j:])))
		}
		oldOpen := func() *mumblingViewStock3828 {
			v, e := openMumblingStock3828(bytes.NewReader(bytes.Clone(wire)), int64(len(wire)))
			if e != nil {
				t.Fatal(e)
			}
			if e = v.validate(ctx); e != nil {
				t.Fatal(e)
			}
			return v
		}
		newOpen := func() *MumblingBitmap {
			v, e := OpenMumblingBitmap(ctx, wire)
			if e != nil {
				t.Fatal(e)
			}
			return v
		}
		old, new := oldOpen(), newOpen()
		if old.card != new.Cardinality() || !bytes.Equal(old.descs, new.view.descs) {
			t.Fatal("view differs")
		}
		for j, d := range old.descs {
			if new.view.offset(j) != old.offsets[j] {
				t.Fatal("exact descriptor offset", x.Name, j, d)
			}
			var a, b [32]byte
			n, da, e := old.container(j, &a)
			if e != nil {
				t.Fatal(e)
			}
			m, db, e := new.view.container(j, &b)
			if e != nil || m != n || da != db || !bytes.Equal(a[:n], b[:m]) {
				t.Fatal("exact container")
			}
		}
		oldBytes := cap(old.offsets) * int(unsafe.Sizeof(int64(0)))
		newBytes := cap(new.view.offsets16)*2 + cap(new.view.offsets32)*4 + cap(new.view.nonemptyMask)*8 + cap(new.view.nonemptyBase)*2 + cap(new.view.relativeBase)*4
		if newBytes > oldBytes/2 {
			t.Fatal("offset memory")
		}
		if len(wire) > 65535 && (new.view.offsets16 == nil || new.view.relativeBase == nil || new.view.offsets32 != nil) {
			t.Fatal("relative wide offset path")
		}
		if len(wire) <= 65535 && (new.view.offsets16 == nil || new.view.relativeBase != nil) {
			t.Fatal("narrow offset path")
		}
		if (x.Name == "max-sparse" || x.Name == "dense-high-wide-wire") && new.view.nonemptyMask == nil {
			t.Fatal("sparse rank directory")
		}
		if x.Name == "dense-low-wide-wire" && new.view.nonemptyMask != nil {
			t.Fatal("dense direct directory")
		}

		rnd := rand.New(rand.NewSource(int64(3828 + i)))
		positions := make([]int, 4096)
		for j := range positions {
			if j%2 == 0 && len(vals) > 0 {
				positions[j] = vals[rnd.Intn(len(vals))]
			} else {
				positions[j] = rnd.Intn(mumblingPositionLimit)
			}
		}
		expected := 0
		for _, p := range positions {
			at := sort.SearchInts(vals, p)
			want := at < len(vals) && vals[at] == p
			a, e := old.contains(p)
			if e != nil {
				t.Fatal(e)
			}
			b, e := new.Contains(p)
			if e != nil || a != want || b != want {
				t.Fatal("actual query")
			}
			if want {
				expected++
			}
		}
		if len(old.descs) <= 512 {
			continue
		}
		lookup := func(stock bool) time.Duration {
			start := time.Now()
			n := 0
			for _, p := range positions {
				var yes bool
				var e error
				if stock {
					yes, e = old.contains(p)
				} else {
					yes, e = new.Contains(p)
				}
				if e != nil {
					t.Fatal(e)
				}
				if yes {
					n++
				}
			}
			if n != expected {
				t.Fatal("warm count")
			}
			return time.Since(start)
		}
		open := func(stock bool) (uint64, time.Duration) {
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			for j := 0; j < 10; j++ {
				if stock {
					if oldOpen().card != x.Cardinality {
						t.Fatal("open count")
					}
				} else {
					if newOpen().Cardinality() != x.Cardinality {
						t.Fatal("open count")
					}
				}
			}
			d := time.Since(start)
			runtime.ReadMemStats(&b)
			return (b.TotalAlloc - a.TotalAlloc) / 10, d
		}
		runtime.GC()
		gc := debug.SetGCPercent(-1)
		var a, b []uint64
		var at, bt, al, bl []time.Duration
		for j := 0; j < 7; j++ {
			var aa, bb uint64
			var ta, tb, la, lb time.Duration
			if j%2 == 0 {
				aa, ta = open(true)
				bb, tb = open(false)
				la = lookup(true)
				lb = lookup(false)
			} else {
				bb, tb = open(false)
				aa, ta = open(true)
				lb = lookup(false)
				la = lookup(true)
			}
			a = append(a, aa)
			b = append(b, bb)
			at = append(at, ta)
			bt = append(bt, tb)
			al = append(al, la)
			bl = append(bl, lb)
		}
		debug.SetGCPercent(gc)
		sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
		sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
		for _, v := range [][]time.Duration{at, bt, al, bl} {
			sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
		}
		t.Logf("actual %s wire=%d descriptors=%d offset structure=%d->%d open allocation=%d->%d 10open median=%v->%v 4096lookup median=%v->%v", x.Name, len(wire), len(old.descs), oldBytes, newBytes, a[3], b[3], at[3], bt[3], al[3], bl[3])
	}
}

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
