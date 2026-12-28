package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type planePack3336 struct {
	out     []byte
	pending byte
	used    uint
}

func (p *planePack3336) put(v uint64, n uint) {
	for n > 0 {
		k := min(n, 8-p.used)
		p.pending |= byte(v&((uint64(1)<<k)-1)) << p.used
		p.used += k
		v >>= k
		n -= k
		if p.used == 8 {
			p.out = append(p.out, p.pending)
			p.pending, p.used = 0, 0
		}
	}
}
func (p *planePack3336) finish() []byte {
	if p.used != 0 {
		p.out = append(p.out, p.pending)
		p.pending, p.used = 0, 0
	}
	return p.out
}

type planeRead3336 struct {
	buf  []byte
	at   int
	used uint
}

func (p *planeRead3336) get(n uint) uint64 {
	var v uint64
	var pos uint
	for n > 0 {
		k := min(n, 8-p.used)
		v |= (uint64(p.buf[p.at]>>p.used) & ((uint64(1) << k) - 1)) << pos
		p.used += k
		pos += k
		n -= k
		if p.used == 8 {
			p.at++
			p.used = 0
		}
	}
	return v
}
func planeRaw3336(b []byte) uint64 {
	switch len(b) {
	case 1:
		return uint64(b[0])
	case 4:
		return uint64(binary.LittleEndian.Uint32(b))
	case 8:
		return binary.LittleEndian.Uint64(b)
	}
	panic("width")
}
func planePut3336(b []byte, x uint64) {
	switch len(b) {
	case 1:
		b[0] = byte(x)
	case 4:
		binary.LittleEndian.PutUint32(b, uint32(x))
	case 8:
		binary.LittleEndian.PutUint64(b, x)
	default:
		panic("width")
	}
}
func planeOrder3336(x uint64, width int) uint64 {
	if width == 1 {
		return x
	}
	sign := uint64(1) << uint(width*8-1)
	mask := uint64(1)<<uint(width*8) - 1
	if width == 8 {
		mask = ^uint64(0)
	}
	if x&sign != 0 {
		return (^x) & mask
	}
	return x ^ sign
}
func planeInvert3336(x uint64, width int) uint64 {
	if width == 1 {
		return x
	}
	sign := uint64(1) << uint(width*8-1)
	mask := uint64(1)<<uint(width*8) - 1
	if width == 8 {
		mask = ^uint64(0)
	}
	if x&sign != 0 {
		return x ^ sign
	}
	return (^x) & mask
}
func split3336(raw []byte, width, high int) ([]byte, []byte) {
	lo := uint(width*8 - high)
	var h, l planePack3336
	mask := uint64(1)<<lo - 1
	for i := 0; i < len(raw); i += width {
		u := planeOrder3336(planeRaw3336(raw[i:i+width]), width)
		h.put(u>>lo, uint(high))
		l.put(u&mask, lo)
	}
	return h.finish(), l.finish()
}
func merge3336(h, l []byte, n, width, high int) []byte {
	a, b := planeRead3336{buf: h}, planeRead3336{buf: l}
	lo := uint(width*8 - high)
	out := make([]byte, n*width)
	for i := 0; i < n; i++ {
		u := (a.get(uint(high)) << lo) | b.get(lo)
		planePut3336(out[i*width:(i+1)*width], planeInvert3336(u, width))
	}
	return out
}
func TestBacklogNativePlaneCodec3336(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open("/workspace/scratch/59970b1bf780/zs-fashion3319/t10k-images-idx3-ubyte.gz")
	must(e)
	h := sha256.New()
	_, e = io.Copy(h, f)
	must(e)
	if fmt.Sprintf("%x", h.Sum(nil)) != "346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073" {
		t.Fatal("fashion pin")
	}
	_, e = f.Seek(0, 0)
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	header := make([]byte, 16)
	_, e = io.ReadFull(gz, header)
	must(e)
	if binary.BigEndian.Uint32(header) != 2051 {
		t.Fatal("idx")
	}
	fashion := make([]byte, 4096*784)
	_, e = io.ReadFull(gz, fashion)
	must(e)
	must(gz.Close())
	must(f.Close())
	type corpus struct {
		name             string
		raw              []byte
		rows, dim, width int
		bits             []int
	}
	rows := []corpus{{"fashion-u8", fashion, 4096, 784, 1, []int{2, 4}}}
	for _, m := range []struct {
		name, sha string
		width     int
	}{{"f32", "148affbe8470b2fb976e984d8d6171c2d3923a7828c17bcd1d38ba3a37a8a5de", 4}, {"f64", "7c73f2e81d9d7dc1f8e621c845deb3244ad9194cce0a03046bc9bc185b9522a6", 8}} {
		p := filepath.Join("/workspace/scratch/59970b1bf780/zs-har3332", m.name+".parquet")
		f, e := os.Open(p)
		must(e)
		info, e := f.Stat()
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != m.sha {
			t.Fatal("HAR pin")
		}
		meta, e := repPQOpen(f, info.Size(), repPQLimits{})
		must(e)
		if meta.NumRows != 2048 || len(meta.Columns) != 1 {
			t.Fatal("HAR metadata")
		}
		var raw []byte
		for _, g := range meta.RowGroups {
			must(pqSemanticColumn(f, meta, &g.Chunks[0], g.NumRows, repPQLimits{}, func(rep, def int, b []byte) error {
				if def != meta.Columns[0].MaxDef || len(b) != m.width {
					return fmt.Errorf("real source physical vector level/width %d %d", def, len(b))
				}
				raw = append(raw, b...)
				return nil
			}))
		}
		must(f.Close())
		if len(raw) != 2048*561*m.width {
			t.Fatal("actual HAR source length", len(raw))
		}
		rows = append(rows, corpus{"HAR-" + m.name, raw, 2048, 561, m.width, []int{8, 12, 16}})
	}
	for _, c := range rows {
		for _, block := range []int{32, 64, 128} {
			step := block * c.dim * c.width
			var baseline int
			start := time.Now()
			for i := 0; i < len(c.raw); i += step {
				raw := c.raw[i:min(i+step, len(c.raw))]
				b := arrayZstd(raw, true)
				q, e := arrayUnzstd(b, int64(len(raw)))
				must(e)
				if !bytes.Equal(q, raw) {
					t.Fatal("native baseline replay")
				}
				baseline += len(b) + 48
			}
			baseWall := time.Since(start)
			for _, b := range c.bits {
				start = time.Now()
				total, high, low := 0, 0, 0
				var global []byte
				for i := 0; i < len(c.raw); i += step {
					raw := c.raw[i:min(i+step, len(c.raw))]
					h, l := split3336(raw, c.width, b)
					global = append(global, h...)
					hh, ll := arrayZstd(h, true), arrayZstd(l, true)
					ph, e := arrayUnzstd(hh, int64(len(h)))
					must(e)
					pl, e := arrayUnzstd(ll, int64(len(l)))
					must(e)
					if !bytes.Equal(merge3336(ph, pl, len(raw)/c.width, c.width, b), raw) {
						t.Fatal("native split codec replay", c.name, block, b)
					}
					high += len(hh)
					low += len(ll)
					total += len(hh) + len(ll) + 96
				}
				globalSize := len(arrayZstd(global, true))
				t.Logf("actual %s block=%d highbits=%d native baseline=%d segmented=%d high=%d residual=%d global high=%d baselinewall=%v totalwall=%v", c.name, block, b, baseline, total, high, low, globalSize, baseWall, time.Since(start))
			}
		}
	}
}
