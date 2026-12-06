package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var errRecipe89 = errors.New("invalid bounded LR89 recipe")

type wire89 struct {
	b   []byte
	n   int
	err bool
}

func (r *wire89) take(n int) []byte {
	if r.err || n < 0 || n > len(r.b)-r.n {
		r.err = true
		return nil
	}
	a := r.b[r.n : r.n+n : r.n+n]
	r.n += n
	return a
}
func (r *wire89) byte() byte {
	b := r.take(1)
	if len(b) == 1 {
		return b[0]
	}
	return 0
}
func (r *wire89) uv() uint64 {
	if r.err {
		return 0
	}
	x, n := binary.Uvarint(r.b[r.n:])
	if n <= 0 {
		r.err = true
		return 0
	}
	r.n += n
	return x
}
func (r *wire89) bound(max int) int {
	n := r.uv()
	if n > uint64(max) {
		r.err = true
		return 0
	}
	return int(n)
}
func (r *wire89) ended() bool { return !r.err && r.n == len(r.b) }

type slot89 struct {
	p                  wire89
	mode, width, index int
	previous           int64
	plain              []byte
}
type shape89 struct {
	visit int
	lit   [25][]byte
	col   [24]slot89
	n     int
}
type decoder89 struct {
	columns    bool
	digits     []byte
	shapes     []shape89
	descriptor []byte
	out        []byte
}

const cap89 = 64 << 10

var pairs89 = func() (t [256]uint16) {
	for a := 0; a < 10; a++ {
		for b := 0; b < 10; b++ {
			t[16*a+b] = uint16('0'+a) | uint16('0'+b)<<8
		}
	}
	return
}()
var powers89 = func() (s [19]int64) {
	s[0] = 1
	for i := 1; i < len(s); i++ {
		s[i] = s[i-1] * 10
	}
	return
}()

var asciiPairs89 = func() (t [100]uint16) {
	for a := 0; a < 10; a++ {
		for b := 0; b < 10; b++ {
			t[10*a+b] = uint16('0'+a) | uint16('0'+b)<<8
		}
	}
	return
}()

func ascii89(p []byte) bool {
	for len(p) >= 8 {
		v := binary.LittleEndian.Uint64(p[:8])
		if v&0xf0f0f0f0f0f0f0f0 != 0x3030303030303030 ||
			((v&0x0f0f0f0f0f0f0f0f)+0x0606060606060606)&0x1010101010101010 != 0 {
			return false
		}
		p = p[8:]
	}
	for _, v := range p {
		if v < '0' || v > '9' {
			return false
		}
	}
	return true
}
func decimal89(dst []byte, v int64) {
	i := len(dst)
	for i >= 2 {
		i -= 2
		binary.LittleEndian.PutUint16(dst[i:i+2], asciiPairs89[v%100])
		v /= 100
	}
	if i == 1 {
		dst[0] = '0' + byte(v)
	}
}
func bcdColumn89(p, dst []byte) bool {
	i := 0
	for ; i+1 < len(dst); i += 2 {
		v := pairs89[p[i/2]]
		if v == 0 {
			return false
		}
		binary.LittleEndian.PutUint16(dst[i:i+2], v)
	}
	if i < len(dst) {
		v := p[i/2] >> 4
		if v > 9 {
			return false
		}
		dst[i] = '0' + v
	}
	return true
}
func columns89(shapes []shape89, counts *[65]int, arena []byte) bool {
	at := 0
	for i := range shapes {
		s := &shapes[i]
		for j := 0; j < s.n; j++ {
			c := &s.col[j]
			n := c.width * counts[i+1]
			if c.mode == 0 {
				if !ascii89(c.p.b) {
					return false
				}
				c.plain = c.p.b
				c.p.n = len(c.p.b)
				continue
			}
			if at+n > len(arena) {
				return false
			}
			c.plain = arena[at : at+n : at+n]
			at += n
			if c.mode == 1 {
				if !bcdColumn89(c.p.b, c.plain) {
					return false
				}
				continue
			}
			var prev int64
			src := c.p.b
			limit := powers89[c.width]
			for off := 0; off < n; off += c.width {
				u, k := binary.Uvarint(src)
				if k <= 0 || u >= 2_000_000_000_000_000_000 {
					return false
				}
				src = src[k:]
				prev += int64(u>>1) ^ (-int64(u & 1))
				if prev < 0 || prev >= limit {
					return false
				}
				decimal89(c.plain[off:off+c.width], prev)
			}
			if len(src) != 0 {
				return false
			}
			c.p.n = len(c.p.b)
		}
	}
	return true
}

func fill89(c *slot89, dst []byte) bool {
	if len(dst) != c.width || c.p.err {
		return false
	}
	switch c.mode {
	case 0:
		p := c.p.take(c.width)
		if len(p) != len(dst) {
			return false
		}
		if !ascii89(p) {
			return false
		}
		copy(dst, p)
	case 1:
		if c.index+c.width > 2*len(c.p.b) {
			return false
		}
		k := 0
		i := c.index
		if i&1 != 0 {
			v := c.p.b[i/2] & 15
			if v > 9 {
				return false
			}
			dst[0] = '0' + v
			i++
			k++
		}
		for k+1 < len(dst) {
			v := pairs89[c.p.b[i/2]]
			if v == 0 {
				return false
			}
			binary.LittleEndian.PutUint16(dst[k:k+2], v)
			i += 2
			k += 2
		}
		if k < len(dst) {
			v := c.p.b[i/2] >> 4
			if v > 9 {
				return false
			}
			dst[k] = '0' + v
		}
		c.index += c.width
	case 2:
		u := c.p.uv()
		if c.p.err || u >= 2_000_000_000_000_000_000 {
			return false
		}
		v := int64(u>>1) ^ (-int64(u & 1))
		n := c.previous + v
		if n < 0 || n >= powers89[c.width] {
			return false
		}
		c.previous = n
		decimal89(dst, n)
	default:
		return false
	}
	return !c.p.err
}

func (d *decoder89) decode(payload []byte, logical int) ([]byte, error) {
	r := wire89{b: payload}
	if !bytes.Equal(r.take(4), []byte{'Z', 'R', '9', 1}) {
		return nil, errRecipe89
	}
	n := r.bound(cap89)
	nsh := r.bound(64)
	nr := r.bound(n)
	if n != logical {
		return nil, errRecipe89
	}
	rows := r.take(nr)
	escapes := wire89{b: r.take(r.bound(len(payload)))}
	var counts [65]int
	for _, v := range rows {
		if int(v) > nsh {
			return nil, errRecipe89
		}
		counts[v]++
	}
	if cap(d.shapes) < nsh {
		d.shapes = make([]shape89, nsh)
	}
	d.shapes = d.shapes[:nsh]
	clear(d.shapes)
	predicted := 0
	for i := range d.shapes {
		cur := &d.shapes[i]
		cur.n = r.bound(24)
		if cur.n == 0 || counts[i+1] == 0 {
			return nil, errRecipe89
		}
		k := 0
		for j := 0; j <= cur.n; j++ {
			cur.lit[j] = r.take(r.bound(n))
			k += len(cur.lit[j])
		}
		for j := 0; j < cur.n; j++ {
			w := int(r.byte())
			if w < 1 || w > 18 {
				return nil, errRecipe89
			}
			cur.col[j].width = w
			k += w
		}
		predicted += k * counts[i+1]
		if predicted > n {
			return nil, errRecipe89
		}
		for j := 0; j < cur.n; j++ {
			c := &cur.col[j]
			c.mode = int(r.byte())
			c.p.b = r.take(r.bound(len(payload)))
			switch c.mode {
			case 0:
				if len(c.p.b) != c.width*counts[i+1] {
					return nil, errRecipe89
				}
			case 1:
				if len(c.p.b) != (c.width*counts[i+1]+1)/2 {
					return nil, errRecipe89
				}
			case 2:
			default:
				return nil, errRecipe89
			}
		}
	}
	if !r.ended() {
		return nil, errRecipe89
	}
	if d.columns {
		if cap(d.digits) < n {
			d.digits = make([]byte, n)
		}
		if !columns89(d.shapes, &counts, d.digits[:n]) {
			return nil, errRecipe89
		}
	}
	if cap(d.out) < n {
		d.out = make([]byte, n)
	}
	out := d.out[:n]
	at := 0
	put := func(p []byte) bool {
		if len(p) > n-at {
			return false
		}
		copy(out[at:], p)
		at += len(p)
		return true
	}
	for _, v := range rows {
		if v == 0 {
			if !put(escapes.take(escapes.bound(n))) {
				return nil, errRecipe89
			}
			continue
		}
		sh := &d.shapes[v-1]
		if d.columns {
			for j := 0; j < sh.n; j++ {
				col := &sh.col[j]
				at0 := sh.visit * col.width
				if at0+col.width > len(col.plain) || !put(sh.lit[j]) || !put(col.plain[at0:at0+col.width]) {
					return nil, errRecipe89
				}
			}
			sh.visit++
		} else {
			for j := 0; j < sh.n; j++ {
				col := &sh.col[j]
				if !put(sh.lit[j]) || col.width > n-at || !fill89(col, out[at:at+col.width]) {
					return nil, errRecipe89
				}
				at += col.width
			}
		}
		if !put(sh.lit[sh.n]) {
			return nil, errRecipe89
		}
	}
	if at != n || !escapes.ended() {
		return nil, errRecipe89
	}
	for i := range d.shapes {
		sh := &d.shapes[i]
		for j := 0; j < sh.n; j++ {
			c := &sh.col[j]
			if c.mode != 1 && !c.p.ended() {
				return nil, errRecipe89
			}
		}
	}
	return out, nil
}

type row89 struct {
	n, baseKind, recipeKind, plain int
	base, rec                      []byte
	digest                         [32]byte
}

func vectors89(t testing.TB, family string) []row89 {
	t.Helper()
	folder := os.Getenv("ZS_LR89_VECTORS")
	if folder == "" {
		t.Skip("set ZS_LR89_VECTORS")
	}
	b, e := os.ReadFile(filepath.Join(folder, family+".bin"))
	if e != nil {
		t.Fatal(e)
	}
	r := wire89{b: b}
	n := int(binary.LittleEndian.Uint32(r.take(4)))
	if n < 1 || n > 1024 {
		t.Fatal("unexpected vector count", n)
	}
	ret := make([]row89, 0, n)
	for j := 0; j < n; j++ {
		h := r.take(18)
		if len(h) != 18 {
			t.Fatal("vector header missing")
		}
		row := row89{n: int(binary.LittleEndian.Uint32(h[:4])), baseKind: int(h[8]), recipeKind: int(h[9]), plain: int(binary.LittleEndian.Uint32(h[14:18]))}
		copy(row.digest[:], r.take(32))
		row.base = r.take(int(binary.LittleEndian.Uint32(h[4:8])))
		row.rec = r.take(int(binary.LittleEndian.Uint32(h[10:14])))
		if row.n < 1 || row.n > cap89 || row.baseKind > 1 || row.recipeKind > 2 {
			t.Fatal("invalid vector metadata")
		}
		ret = append(ret, row)
	}
	if !r.ended() {
		t.Fatal("vector length")
	}
	return ret
}

func (d *decoder89) get(x row89, candidate bool) ([]byte, error) {
	if !candidate || x.recipeKind == 0 {
		if x.baseKind == 0 {
			return x.base, nil
		}
		if cap(d.out) < x.n {
			d.out = make([]byte, x.n)
		}
		b := d.out[:x.n]
		return b, inflateExact(b, x.base, nil)
	}
	body := x.rec
	if x.recipeKind == 2 {
		if x.plain <= 0 || x.plain > 4*cap89 {
			return nil, errRecipe89
		}
		if cap(d.descriptor) < x.plain {
			d.descriptor = make([]byte, x.plain)
		}
		body = d.descriptor[:x.plain]
		if e := inflateExact(body, x.rec, nil); e != nil {
			return nil, e
		}
	}
	return d.decode(body, x.n)
}

func TestLR89NativeExact(t *testing.T) {
	for _, family := range []string{"HDFS", "Apache", "OpenSSH", "control-entropy", "control-engine-source"} {
		t.Run(family, func(t *testing.T) {
			var d decoder89
			frames := vectors89(t, family)
			use := 0
			for _, x := range frames {
				if x.recipeKind != 0 {
					use++
				}
				for _, mode := range []bool{false, true} {
					got, e := d.get(x, mode)
					if e != nil || sha256.Sum256(got) != x.digest {
						t.Fatal("decoded digest differed", e, family, mode)
					}
				}
			}
			fmt.Printf("VECT89\t%s\t%d\t%d\n", family, len(frames), use)
		})
	}
}

func BenchmarkLR89Native(b *testing.B) {
	for _, family := range []string{"Apache", "OpenSSH", "HDFS"} {
		frames := vectors89(b, family)
		var n int64
		for _, r := range frames {
			n += int64(r.n)
		}
		for _, v := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/%t", family, v), func(b *testing.B) {
				var d decoder89
				b.SetBytes(n)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					for _, x := range frames {
						got, e := d.get(x, v)
						if e != nil || sha256.Sum256(got) != x.digest {
							b.Fatal("bench decoded a wrong record", e)
						}
					}
				}
			})
		}
	}
}

func TestLR89NativePaired(t *testing.T) {
	for _, family := range []string{"Apache", "OpenSSH", "HDFS"} {
		frames := vectors89(t, family)
		for i := 0; i < 16; i++ {
			for j := 0; j < 2; j++ {
				cand := (i+j)%2 != 0
				var d decoder89
				for _, x := range frames {
					got, e := d.get(x, cand)
					if e != nil || sha256.Sum256(got) != x.digest {
						t.Fatal(family, e)
					}
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				for k := 0; k < 24; k++ {
					for _, x := range frames {
						got, e := d.get(x, cand)
						if e != nil || sha256.Sum256(got) != x.digest {
							t.Fatal(family, e)
						}
					}
				}
				ns := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("PAIR89\t%s\t%d\t%t\t%d\t%d\t%d\t%d\t%d\n", family, i, cand, len(frames), ns, b.TotalAlloc-a.TotalAlloc, cap(d.descriptor), cap(d.shapes))
			}
		}
	}
}

func TestLR89AlternatePaired(t *testing.T) {
	for _, family := range []string{"Apache", "OpenSSH", "HDFS", "control-engine-source", "control-entropy"} {
		frames := vectors89(t, family)
		for i := 0; i < 12; i++ {
			for j := 0; j < 3; j++ {
				mode := (i + j) % 3
				d := decoder89{columns: mode == 2}
				for _, x := range frames {
					got, e := d.get(x, mode != 0)
					if e != nil || sha256.Sum256(got) != x.digest {
						t.Fatal("alternate exactness", family, mode, e)
					}
				}
				if family == "control-engine-source" || family == "control-entropy" {
					continue
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				for k := 0; k < 24; k++ {
					for _, x := range frames {
						got, e := d.get(x, mode != 0)
						if e != nil || sha256.Sum256(got) != x.digest {
							t.Fatal("alternate timed", family, mode, e)
						}
					}
				}
				us := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("ALT89\t%s\t%d\t%d\t%d\t%d\t%d\n", family, i, mode, us, b.TotalAlloc-a.TotalAlloc, cap(d.digits))
			}
		}
	}
}
