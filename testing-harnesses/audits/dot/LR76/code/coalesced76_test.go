package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

const magic76 = "LR76"
const fixed76 = 16
const row76 = 4 + sha256.Size
const bits76 = 12

type coder76 struct {
	native bool
	lz     *lzrcEncoder
	fw     *flate.Writer
	out    bytes.Buffer
}

func newCoder76(native bool) *coder76 {
	c := &coder76{native: native}
	if native {
		c.lz = newLZRCEncoder()
	} else {
		c.fw, _ = flate.NewWriter(&c.out, packDeflateLevel)
	}
	return c
}

func (c *coder76) encode(src []byte) ([]byte, bool) {
	if c.native {
		b, ok := c.lz.encodeBlock(nil, src, len(src)-1)
		if ok {
			return b, false
		}
	} else {
		c.out.Reset()
		c.fw.Reset(&c.out)
		_, e := c.fw.Write(src)
		if e != nil {
			panic(e)
		}
		if e = c.fw.Close(); e != nil {
			panic(e)
		}
		if c.out.Len() < len(src) {
			return bytes.Clone(c.out.Bytes()), false
		}
	}
	return bytes.Clone(src), true
}

type sketch76 [bits76]uint32

func mix76(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}

func fingerprint76(x []byte) sketch76 {
	var m sketch76
	for i := range m {
		m[i] = ^uint32(0)
	}
	// Binned minima remember multiple content-selected positions. Byte stride
	// one makes the filter shift-tolerant; this is not a content digest.
	for i := 0; i+4 <= len(x); i++ {
		z := mix76(binary.LittleEndian.Uint32(x[i:]))
		k := z % bits76
		m[k] = min(m[k], bits.RotateLeft32(z, 13))
	}
	return m
}
func order76(src []byte, tile, group int, mode string) []int {
	n := (len(src) + tile - 1) / tile
	out := make([]int, n)
	for i := range n {
		out[i] = i
	}
	if mode == "identity" {
		return out
	}
	if strings.HasPrefix(mode, "band") || mode == "unit-key" {
		width := 64 << 10
		if mode == "band128-key" {
			width = 128 << 10
		}
		if mode == "unit-key" {
			width = group * tile
		}
		for at := 0; at < n; at += width / tile {
			end := min(n, at+width/tile)
			chosen := order76(src[at*tile:min(len(src), end*tile)], tile, group, "key")
			for i, id := range chosen {
				out[at+i] = at + id
			}
		}
		return out
	}
	if mode == "shuffle" {
		r := rand.New(rand.NewPCG(17, uint64(len(src))))
		r.Shuffle(n, func(i, j int) { out[i], out[j] = out[j], out[i] })
		return out
	}
	sig := make([]sketch76, n)
	for i := range sig {
		sig[i] = fingerprint76(src[i*tile : min(len(src), (i+1)*tile)])
	}
	if mode == "key" {
		slices.SortStableFunc(out, func(i, j int) int { return slices.Compare(sig[i][:], sig[j][:]) })
		return out
	}
	if mode != "neighbor" {
		panic(mode)
	}
	used := make([]bool, n)
	for b := 0; b < n; b += group {
		base := slices.Index(used, false)
		used[base] = true
		out[b] = base
		for pos := b + 1; pos < min(b+group, n); pos++ {
			best, score := -1, -1
			for i := range n {
				if used[i] {
					continue
				}
				k := 0
				for j, a := range sig[base] {
					if a != ^uint32(0) && a == sig[i][j] {
						k++
					}
				}
				if k > score {
					best, score = i, k
				}
			}
			out[pos] = best
			used[best] = true
		}
	}
	return out
}

type block76 struct {
	at, n  int
	raw    bool
	digest [32]byte
}
type parsed76 struct {
	length, tile, gsize, head int
	inv                       []int
	blocks                    []block76
	native                    bool
}

type record76 struct {
	wire []byte
	// Anchor lives outside the record, is charged, and authenticates the
	// mapped headers before any payload-only reads use their digests.
	anchor [32]byte
}

func encode76(src []byte, tile, unit int, mode string, c *coder76) (record76, int) {
	tiles := (len(src) + tile - 1) / tile
	g := unit / tile
	layout := order76(src, tile, g, mode)
	ident := true
	for i, j := range layout {
		if i != j {
			ident = false
			break
		}
	}
	maps := 0
	if !ident {
		maps = tiles
	}
	groups := (tiles + g - 1) / g
	head := make([]byte, fixed76+maps+groups*row76)
	copy(head, magic76)
	head[4] = byte(bits.TrailingZeros(uint(tile)))
	head[5] = byte(g)
	if !ident {
		head[6] = 1
	}
	if c.native {
		head[7] = 1
	}
	binary.LittleEndian.PutUint32(head[8:], uint32(len(src)))
	binary.LittleEndian.PutUint16(head[12:], uint16(tiles))
	binary.LittleEndian.PutUint16(head[14:], uint16(groups))
	for i, j := range layout {
		if !ident {
			head[fixed76+i] = byte(j)
		}
	}
	buf := make([]byte, unit)
	body := make([]byte, 0, len(src)/2)
	for k := range groups {
		lo, hi := k*g, min(tiles, (k+1)*g)
		dst := buf[:(hi-lo)*tile]
		for i, t := range layout[lo:hi] {
			b := dst[i*tile : (i+1)*tile]
			clear(b)
			copy(b, src[t*tile:min(len(src), (t+1)*tile)])
		}
		a, raw := c.encode(dst)
		sum := sha256.Sum256(dst)
		row := fixed76 + maps + k*row76
		n := uint32(len(a))
		if raw {
			n |= 1 << 31
		}
		binary.LittleEndian.PutUint32(head[row:], n)
		copy(head[row+4:], sum[:])
		body = append(body, a...)
	}
	return record76{append(head, body...), sha256.Sum256(head)}, maps
}

func opened76(r record76) (parsed76, error) {
	var p parsed76
	w := r.wire
	if len(w) < fixed76 || string(w[:4]) != magic76 || w[4] < 12 || w[4] > 13 || w[5] == 0 || w[6] > 1 || w[7] > 1 {
		return p, errors.New("unsupported record")
	}
	p.tile = 1 << w[4]
	p.gsize = int(w[5])
	p.native = w[7] == 1
	p.length = int(binary.LittleEndian.Uint32(w[8:]))
	tiles := int(binary.LittleEndian.Uint16(w[12:]))
	groups := int(binary.LittleEndian.Uint16(w[14:]))
	if tiles < 1 || tiles > 256 || tiles != (p.length+p.tile-1)/p.tile || groups != (tiles+p.gsize-1)/p.gsize {
		return p, errors.New("record shape")
	}
	maps := 0
	if w[6] != 0 {
		maps = tiles
	}
	p.head = fixed76 + maps + groups*row76
	if len(w) < p.head || sha256.Sum256(w[:p.head]) != r.anchor {
		return p, errors.New("header check")
	}
	p.inv = make([]int, tiles)
	seen := make([]bool, tiles)
	for i := range tiles {
		j := i
		if maps != 0 {
			j = int(w[fixed76+i])
		}
		if j >= tiles || seen[j] {
			return p, errors.New("permutation")
		}
		p.inv[j] = i
		seen[j] = true
	}
	p.blocks = make([]block76, groups)
	at := p.head
	for i := range groups {
		row := fixed76 + maps + i*row76
		v := binary.LittleEndian.Uint32(w[row:])
		z := int(v & 0x7fffffff)
		size := min(p.gsize, tiles-i*p.gsize) * p.tile
		raw := v>>31 != 0
		if z <= 0 || z > len(w)-at || raw && z != size || !raw && z >= size {
			return p, errors.New("payload extents")
		}
		p.blocks[i] = block76{at, z, raw, [32]byte(w[row+4 : row+row76])}
		at += z
	}
	if at != len(w) {
		return p, errors.New("payload tail")
	}
	return p, nil
}

type counters76 struct{ ops, bytes, output int }

func read76(r record76, p parsed76, o, n int, tableCold bool, rd io.ReaderAt) ([]byte, counters76, error) {
	var s counters76
	if o < 0 || n < 1 || n > p.length-o {
		return nil, s, errors.New("slice")
	}
	if tableCold {
		s.ops = 1
		s.bytes = p.head + 32
	}
	out := make([]byte, n)
	end := o + n
	stage := make([][]byte, len(p.blocks))
	var joined [][]byte
	if rd != nil {
		// Request the union of adjacent needed physical groups. Gaps are
		// never fetched. Unlike the in-memory broad sweep, these are actual
		// file ReadAt calls, and the packed extents are checked on receipt.
		want := make([]bool, len(p.blocks))
		joined = make([][]byte, len(p.blocks))
		for logical := o / p.tile; logical <= (end-1)/p.tile; logical++ {
			want[p.inv[logical]/p.gsize] = true
		}
		if tableCold {
			auth := make([]byte, p.head)
			if _, e := rd.ReadAt(auth, 0); e != nil {
				return nil, s, e
			}
			if sha256.Sum256(auth) != r.anchor {
				return nil, s, errors.New("read header anchor")
			}
		}
		for g := 0; g < len(want); {
			if !want[g] {
				g++
				continue
			}
			j := g + 1
			for j < len(want) && want[j] {
				j++
			}
			u, v := p.blocks[g], p.blocks[j-1]
			read := make([]byte, v.at+v.n-u.at)
			if _, e := rd.ReadAt(read, int64(u.at)); e != nil {
				return nil, s, e
			}
			for k := g; k < j; k++ {
				b := p.blocks[k]
				a := b.at - u.at
				joined[k] = read[a : a+b.n : a+b.n]
			}
			s.ops++
			s.bytes += len(read)
			g = j
		}
	}
	for logical := o / p.tile; logical <= (end-1)/p.tile; logical++ {
		pos := p.inv[logical]
		g := pos / p.gsize
		if stage[g] == nil {
			b := p.blocks[g]
			input := r.wire[b.at : b.at+b.n]
			if joined != nil {
				input = joined[g]
			}
			groupBytes := min(p.gsize, len(p.inv)-g*p.gsize) * p.tile
			decoded := input
			if !b.raw {
				decoded = make([]byte, groupBytes)
				if p.native {
					var model lzrcModel
					model.reset()
					if e := lzrcDecode(decoded, 0, input, &model); e != nil {
						return nil, s, e
					}
				} else {
					if e := inflateExact(decoded, input, nil); e != nil {
						return nil, s, e
					}
				}
			}
			if sha256.Sum256(decoded) != b.digest {
				return nil, s, errors.New("group digest")
			}
			stage[g] = decoded
			if joined == nil {
				s.ops++
				s.bytes += b.n
			}
			s.output += groupBytes
		}
		a, b := max(o, logical*p.tile), min(end, (logical+1)*p.tile)
		start := (pos%p.gsize)*p.tile + (a - logical*p.tile)
		copy(out[a-o:b-o], stage[g][start:start+b-a])
	}
	return out, s, nil
}

type tune76 struct {
	mode          string
	probes, bytes int
	elapsed       time.Duration
}

func choose76(src []byte, tile, unit int, c *coder76) (record76, int, tune76) {
	// Size and read-locality gate fitted only on the current write window;
	// fixed thresholds are not re-fit against evaluation reads.
	start := time.Now()
	best, bm := encode76(src, tile, unit, "identity", c)
	status := tune76{mode: "identity", probes: 3}
	base := len(best.wire)
	status.bytes = base
	for _, m := range []string{"key", "neighbor"} {
		a, am := encode76(src, tile, unit, m, c)
		status.bytes += len(a.wire)
		q, e := opened76(a)
		if e != nil {
			panic(e)
		}
		over := 0
		for j := 0; j < q.length; j += 64 << 10 {
			distinct := uint64(0)
			for t := j / q.tile; t < len(q.inv) && t < (j+64<<10)/q.tile; t++ {
				distinct |= 1 << uint(q.inv[t]/q.gsize)
			}
			over = max(over, bits.OnesCount64(distinct))
		}
		if len(a.wire)*100 <= base*98 && len(a.wire) < len(best.wire) && over <= (64<<10)/unit+1 {
			best, bm = a, am
			status.mode = m
		}
	}
	status.elapsed = time.Since(start)
	return best, bm, status
}

func synth76(n, tile int) []byte {
	src := make([]byte, n)
	r := rand.New(rand.NewPCG(73, 97))
	bases := make([][]byte, 8)
	for j := range bases {
		bases[j] = make([]byte, tile)
		for i := range tile {
			bases[j][i] = byte(r.Uint64())
		}
	}
	for i := 0; i*tile < n; i++ {
		b := src[i*tile : min(n, (i+1)*tile)]
		copy(b, bases[i%8])
		for j := range 11 {
			idx := (i*193 + j*383) % len(b)
			b[idx] ^= byte(i*13 + j + 1)
		}
	}
	return src
}

type measure76 struct{ ops, bytes, decoded []int }

func (m *measure76) add(v counters76) {
	m.ops = append(m.ops, v.ops)
	m.bytes = append(m.bytes, v.bytes)
	m.decoded = append(m.decoded, v.output)
}
func p9576(a []int) int {
	b := slices.Clone(a)
	sort.Ints(b)
	return b[(len(b)*95+99)/100-1]
}
func sum76(a []int) int {
	v := 0
	for _, n := range a {
		v += n
	}
	return v
}

func verified76(t *testing.T, src []byte, r record76, tag string, disk bool) {
	t.Helper()
	opened, e := opened76(r)
	if e != nil {
		t.Fatal(tag, e)
	}
	var f io.ReaderAt
	if disk {
		tmp, e := os.CreateTemp(t.TempDir(), "layout76-*")
		if e != nil {
			t.Fatal(e)
		}
		defer tmp.Close()
		if _, e = tmp.Write(r.wire); e != nil {
			t.Fatal(e)
		}
		f = tmp
	}
	full, _, e := read76(r, opened, 0, len(src), true, f)
	if e != nil || !bytes.Equal(full, src) {
		t.Fatal(tag, "full restore", e)
	}
	for _, w := range []int{4 << 10, 64 << 10} {
		if w > len(src) {
			continue
		}
		for _, pat := range []string{"random", "aligned", "hot"} {
			var m measure76
			gen := rand.New(rand.NewPCG(29, 73))
			for i := range 12 {
				o := gen.IntN(len(src) - w + 1)
				switch pat {
				case "aligned":
					o = (i * w) % (len(src) - w + 1)
					o = o / 4096 * 4096
				case "hot":
					o = min(o%(16<<10), len(src)-w)
				}
				data, c, e := read76(r, opened, o, w, true, f)
				if e != nil || !bytes.Equal(data, src[o:o+w]) {
					t.Fatal(tag, pat, o, w, e)
				}
				m.add(c)
			}
			fmt.Printf("SPAN76\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", tag, w, pat, len(m.ops), sum76(m.ops), sum76(m.bytes), sum76(m.decoded), p9576(m.ops), p9576(m.bytes))
		}
	}
}

func TestLR76Assay(t *testing.T) {
	for _, n := range []int{22019, 256 << 10} {
		for _, native := range []bool{false, true} {
			c := newCoder76(native)
			src := synth76(n, 4096)
			modes := []string{"identity", "unit-key", "band64-key", "key", "neighbor", "guard"}
			for _, mode := range modes {
				r, mb := encode76(src, 4096, 32<<10, "identity", c)
				if mode == "guard" {
					r, mb, _ = choose76(src, 4096, 32<<10, c)
				} else if mode != "identity" {
					r, mb = encode76(src, 4096, 32<<10, mode, c)
				}
				tag := fmt.Sprintf("assay\t%t\t%d\t%s", native, n, mode)
				fmt.Printf("ASSAY76\t%s\t%d\t%d\n", tag, len(r.wire)+32, mb)
				verified76(t, src, r, tag, true)
			}
		}
	}
}

func TestLR76Panel(t *testing.T) {
	pathList := os.Getenv("LR76_INPUTS")
	if pathList == "" {
		t.Skip("set LR76_INPUTS")
	}
	cohort := os.Getenv("LR76_COHORT")
	compact := os.Getenv("LR76_COMPACT") == "1"
	widths := []int{256 << 10, 1 << 20}
	for _, file := range strings.Split(pathList, ":") {
		f, e := os.Open(file)
		if e != nil {
			t.Fatal(e)
		}
		stat, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		total := int(stat.Size())
		if filepath.Ext(file) == ".ext4" {
			total = min(total, 16<<20)
		}
		for _, width := range widths {
			if width > total {
				continue
			}
			for j := range 2 {
				src := make([]byte, width)
				off := (total - width) * (1 + 2*j) / 4
				if _, e := f.ReadAt(src, int64(off)); e != nil {
					t.Fatal(e)
				}
				for _, native := range []bool{false, true} {
					c := newCoder76(native)
					for _, tile := range []int{4 << 10, 8 << 10} {
						for _, unit := range []int{32 << 10, 64 << 10} {
							if compact && (tile != 4096 || unit != 32<<10) {
								continue
							}
							modes := []string{"identity", "unit-key", "band64-key", "key", "neighbor", "guard"}
							for _, mode := range modes {
								tag := fmt.Sprintf("%s\t%s\t%d\t%d\t%d\t%d\t%t\t%s", cohort, filepath.Base(file), width, off, tile, unit, native, mode)
								s := time.Now()
								var r record76
								var mp int
								tune := tune76{mode: mode, probes: 1}
								if mode == "guard" {
									r, mp, tune = choose76(src, tile, unit, c)
								} else {
									r, mp = encode76(src, tile, unit, mode, c)
									tune.bytes = len(r.wire)
								}
								ns := time.Since(s).Nanoseconds()
								fmt.Printf("PACK76\t%s\t%d\t%d\t%d\t%d\t%s\t%d\n", tag, len(r.wire)+32, mp, ns, tune.probes, tune.mode, tune.bytes)
								verified76(t, src, r, tag, true)
							}
						}
					}
				}
			}
		}
		f.Close()
	}
}
