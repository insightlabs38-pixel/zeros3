package main

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type row [56]byte
type checksum func(*row) uint32

var pol = crc32.MakeTable(crc32.Castagnoli)
var tables = func() [8][256]uint32 {
	var t [8][256]uint32
	for i := range 256 {
		t[0][i] = pol[i]
	}
	for k := 1; k < len(t); k++ {
		for i, v := range t[k-1] {
			t[k][i] = t[0][byte(v)] ^ (v >> 8)
		}
	}
	return t
}()
var rowPool = sync.Pool{New: func() any { return new(row) }}

//go:noinline
func stock(p *row) uint32 {
	var x row
	x = *p
	return crc32.Checksum(x[:52], pol)
}

//go:noinline
func simple(p *row) uint32 {
	var x row
	x = *p
	c := ^uint32(0)
	for _, b := range x[:52] {
		c = tables[0][byte(c)^b] ^ (c >> 8)
	}
	return ^c
}

//go:noinline
func slice8(p *row) uint32 {
	var x row
	x = *p
	c := ^uint32(0)
	for i := 0; i < 48; i += 8 {
		a := binary.LittleEndian.Uint32(x[i:]) ^ c
		b := binary.LittleEndian.Uint32(x[i+4:])
		c = tables[7][byte(a)] ^ tables[6][byte(a>>8)] ^ tables[5][byte(a>>16)] ^ tables[4][byte(a>>24)] ^
			tables[3][byte(b)] ^ tables[2][byte(b>>8)] ^ tables[1][byte(b>>16)] ^ tables[0][byte(b>>24)]
	}
	for _, b := range x[48:52] {
		c = tables[0][byte(c)^b] ^ (c >> 8)
	}
	return ^c
}

//go:noinline
func pooled(p *row) uint32 {
	x := rowPool.Get().(*row)
	*x = *p
	c := crc32.Checksum(x[:52], pol)
	rowPool.Put(x)
	return c
}

var choices = []struct {
	name string
	fn   checksum
}{{"stock", stock}, {"table", simple}, {"slice8", slice8}, {"pool", pooled}}
var sink uint32

func fixture(t *testing.T, root string) []row {
	files, e := filepath.Glob(filepath.Join(root, "locator", "*.zlr"))
	if e != nil {
		t.Fatal(e)
	}
	if len(files) < 3 {
		t.Fatal("not enough frozen run levels", root, len(files))
	}
	var all []row
	for _, name := range files {
		b, e := os.ReadFile(name)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) < 64 || string(b[:8]) != "ZSLRUN01" || crc32.Checksum(b[:60], pol) != binary.LittleEndian.Uint32(b[60:64]) {
			t.Fatal("source file header is not the pinned valid layout", name)
		}
		n := binary.LittleEndian.Uint64(b[8:16])
		if n > uint64(len(b)-64)/56 {
			t.Fatal("source layout bound", name)
		}
		for i := 0; i < int(n); i++ {
			var r row
			copy(r[:], b[64+i*56:64+(i+1)*56])
			all = append(all, r)
		}
	}
	return all
}
func TestMA2802CopiedRows(t *testing.T) {
	root := os.Getenv("MA2802_ROOT")
	if root == "" {
		t.Skip("pinned valid runs only")
	}
	cells := fixture(t, root)
	for i := range cells {
		r := &cells[i]
		w := binary.LittleEndian.Uint32(r[52:])
		for _, m := range choices {
			if got := m.fn(r); got != w {
				t.Fatalf("valid row checksum differs: row=%d arm=%s", i, m.name)
			}
		}
	}
	// Check fresh well-formed arbitrary byte geometries separately.
	x := uint64(0x280228022802)
	for z := 0; z < 60000; z++ {
		var r row
		for i := range 52 {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			r[i] = byte(x)
		}
		d := stock(&r)
		binary.LittleEndian.PutUint32(r[52:], d)
		for _, m := range choices {
			if m.fn(&r) != d {
				t.Fatal("generated valid CRC differs", z, m.name)
			}
		}
	}
	for _, m := range choices {
		n := testing.AllocsPerRun(20, func() {
			for i := range 4096 {
				sink ^= m.fn(&cells[i])
			}
		})
		t.Logf("MA2802 alloc shape=%s arm=%s allocations=%.0f rows=4096", os.Getenv("MA2802_SHAPE"), m.name, n)
	}
	t.Logf("MA2802 checked shape=%s rows=%d generated=60000", os.Getenv("MA2802_SHAPE"), len(cells))
	for _, order := range []string{"linear", "stride"} {
		for p := 0; p < 8; p++ {
			for k := 0; k < 4; k++ {
				m := choices[(p+k)%len(choices)]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				var h uint32
				for i := range 65536 {
					at := i % len(cells)
					if order == "stride" {
						at = (i*7919 + p) % len(cells)
					}
					h += m.fn(&cells[at])
				}
				elapsed := time.Since(now)
				runtime.ReadMemStats(&b)
				sink = h
				t.Logf("MA2802 shape=%s order=%s pair=%d arm=%s rows=65536 elapsed=%d alloc=%d checksum=%d", os.Getenv("MA2802_SHAPE"), order, p, m.name, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, h)
			}
		}
	}
}
