package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Nx16 decoder with exact external expected extent and explicit intermediate
// allocation limit. Four/32 lanes, order0/1, optional compressed frequency
// tables, CAT/PACK/RLE and recursive stripes share checked byte parsing.
const cramNx16L = uint32(1 << 15)

type cramNxRead struct {
	raw []byte
	at  int
}

func (r *cramNxRead) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.raw)-r.at {
		return nil, io.ErrUnexpectedEOF
	}
	p := r.raw[r.at : r.at+n]
	r.at += n
	return p, nil
}
func (r *cramNxRead) byte() (byte, error) {
	p, e := r.take(1)
	if e != nil {
		return 0, e
	}
	return p[0], nil
}
func (r *cramNxRead) var7() (uint32, error) {
	var x uint64
	for i := 0; i < 5; i++ {
		b, e := r.byte()
		if e != nil {
			return 0, e
		}
		x = (x << 7) | uint64(b&127)
		if x > math.MaxUint32 {
			return 0, fmt.Errorf("Nx16 integer overflow")
		}
		if b < 128 {
			return uint32(x), nil
		}
	}
	return 0, fmt.Errorf("Nx16 integer width")
}
func (r *cramNxRead) alphabet() ([]byte, error) {
	s, e := r.byte()
	if e != nil {
		return nil, e
	}
	var seen [256]bool
	var a []byte
	run := 0
	for {
		if seen[s] {
			return nil, fmt.Errorf("Nx16 alphabet duplicate")
		}
		seen[s] = true
		a = append(a, s)
		if run > 0 {
			if s == 255 {
				return nil, fmt.Errorf("Nx16 alphabet run")
			}
			s++
			run--
		} else if s < 255 && r.at < len(r.raw) && r.raw[r.at] == s+1 {
			s, e = r.byte()
			if e != nil {
				return nil, e
			}
			n, e := r.byte()
			if e != nil {
				return nil, e
			}
			run = int(n)
		} else {
			s, e = r.byte()
			if e != nil {
				return nil, e
			}
		}
		if s == 0 {
			return a, nil
		}
	}
}

type cramNxTable struct {
	freq, cum [256]uint16
	sym       []byte
}

func cramNxNorm(f [256]uint32, bits uint) (*cramNxTable, error) {
	var sum uint64
	for _, v := range f {
		sum += uint64(v)
	}
	target := uint64(1) << bits
	if sum == 0 {
		return nil, nil
	}
	if sum > target || sum&(sum-1) != 0 {
		return nil, fmt.Errorf("Nx16 frequency total")
	}
	scale := target / sum
	t := &cramNxTable{sym: make([]byte, int(target))}
	var pos uint64
	for i, v := range f {
		n := uint64(v) * scale
		t.cum[i] = uint16(pos)
		t.freq[i] = uint16(n)
		for j := uint64(0); j < n; j++ {
			t.sym[pos+j] = byte(i)
		}
		pos += n
	}
	if pos != target {
		return nil, fmt.Errorf("Nx16 normalized total")
	}
	return t, nil
}
func (r *cramNxRead) table0() (*cramNxTable, error) {
	a, e := r.alphabet()
	if e != nil {
		return nil, e
	}
	var f [256]uint32
	for _, s := range a {
		v, e := r.var7()
		if e != nil {
			return nil, e
		}
		if v == 0 {
			return nil, fmt.Errorf("Nx16 zero order0 frequency")
		}
		f[s] = v
	}
	t, e := cramNxNorm(f, 12)
	if e == nil && t == nil {
		return nil, fmt.Errorf("Nx16 empty table")
	}
	return t, e
}
func cramNxChecked(n uint32, limit int64) (int, error) {
	if int64(n) > limit || uint64(n) > uint64(int(^uint(0)>>1)) {
		return 0, fmt.Errorf("Nx16 allocation budget")
	}
	return int(n), nil
}
func cramNxCore(r *cramNxRead, n, lanes int, order bool, limit int64) ([]byte, error) {
	var tab [256]*cramNxTable
	bits := uint(12)
	if !order {
		t, e := r.table0()
		if e != nil {
			return nil, e
		}
		tab[0] = t
	} else {
		flag, e := r.byte()
		if e != nil {
			return nil, e
		}
		bits = uint(flag >> 4)
		if bits != 10 && bits != 12 || flag&14 != 0 {
			return nil, fmt.Errorf("Nx16 order1 flags")
		}
		source := r
		if flag&1 != 0 {
			u, e := r.var7()
			if e != nil {
				return nil, e
			}
			expected, e := cramNxChecked(u, limit)
			if e != nil {
				return nil, e
			}
			z, e := r.var7()
			if e != nil {
				return nil, e
			}
			size, e := cramNxChecked(z, limit)
			if e != nil {
				return nil, e
			}
			b, e := r.take(size)
			if e != nil {
				return nil, e
			}
			sub := &cramNxRead{raw: b}
			p, e := cramNxCore(sub, expected, 4, false, limit)
			if e != nil {
				return nil, e
			}
			if sub.at != len(b) {
				return nil, fmt.Errorf("Nx16 compressed table extent")
			}
			source = &cramNxRead{raw: p}
		}
		a, e := source.alphabet()
		if e != nil {
			return nil, e
		}
		for _, i := range a {
			var f [256]uint32
			run := 0
			for _, j := range a {
				if run > 0 {
					run--
					continue
				}
				v, e := source.var7()
				if e != nil {
					return nil, e
				}
				f[j] = v
				if v == 0 {
					b, e := source.byte()
					if e != nil {
						return nil, e
					}
					run = int(b)
				}
			}
			if run != 0 {
				return nil, fmt.Errorf("Nx16 frequency run exceeds alphabet")
			}
			t, e := cramNxNorm(f, bits)
			if e != nil {
				return nil, e
			}
			tab[i] = t
		}
		if source != r && source.at != len(source.raw) {
			return nil, fmt.Errorf("Nx16 table trailing bytes")
		}
	}
	if n < 0 || int64(n) > limit || lanes != 4 && lanes != 32 {
		return nil, fmt.Errorf("Nx16 core geometry")
	}
	var states [32]uint32
	var last [32]byte
	for i := 0; i < lanes; i++ {
		p, e := r.take(4)
		if e != nil {
			return nil, e
		}
		states[i] = binary.LittleEndian.Uint32(p)
		if states[i] < cramNx16L || states[i] >= 1<<31 {
			return nil, fmt.Errorf("Nx16 state bound")
		}
	}
	out := make([]byte, n)
	mask := uint32((1 << bits) - 1)
	get := func(j, pos int) error {
		t := tab[0]
		if order {
			t = tab[last[j]]
		}
		if t == nil {
			return fmt.Errorf("Nx16 context absent")
		}
		x := states[j]
		res := x & mask
		s := t.sym[res]
		f, c := uint32(t.freq[s]), uint32(t.cum[s])
		if f == 0 || res < c || res-c >= f {
			return fmt.Errorf("Nx16 symbol table")
		}
		x64 := uint64(x>>bits)*uint64(f) + uint64(res-c)
		if x64 >= 1<<32 {
			return fmt.Errorf("Nx16 state overflow")
		}
		x = uint32(x64)
		if x < cramNx16L {
			p, e := r.take(2)
			if e != nil {
				return e
			}
			x = x<<16 | uint32(binary.LittleEndian.Uint16(p))
			if x < cramNx16L {
				return fmt.Errorf("Nx16 renorm bound")
			}
		}
		states[j], last[j], out[pos] = x, s, s
		return nil
	}
	if !order {
		for i := range out {
			if e := get(i%lanes, i); e != nil {
				return nil, e
			}
		}
	} else {
		q := n / lanes
		for i := 0; i < q; i++ {
			for j := 0; j < lanes; j++ {
				if e := get(j, i+j*q); e != nil {
					return nil, e
				}
			}
		}
		for i := q * lanes; i < n; i++ {
			if e := get(lanes-1, i); e != nil {
				return nil, e
			}
		}
	}
	for _, x := range states[:lanes] {
		if x != cramNx16L {
			return nil, fmt.Errorf("Nx16 terminal state")
		}
	}
	return out, nil
}
func cramNxDecode(raw []byte, expected int, limit int64, depth int) ([]byte, error) {
	if expected < 0 || int64(expected) > limit || int64(len(raw)) > limit || depth > 32 {
		return nil, fmt.Errorf("Nx16 decode work bound")
	}
	r := &cramNxRead{raw: raw}
	flag, e := r.byte()
	if e != nil {
		return nil, e
	}
	if flag&2 != 0 {
		return nil, fmt.Errorf("Nx16 reserved flag")
	}
	if flag&16 == 0 {
		n, e := r.var7()
		if e != nil {
			return nil, e
		}
		if uint64(n) != uint64(expected) {
			return nil, fmt.Errorf("Nx16 decoded extent")
		}
	}
	if flag&8 != 0 {
		n, e := r.byte()
		if e != nil {
			return nil, e
		}
		if n == 0 {
			return nil, fmt.Errorf("Nx16 zero stripes")
		}
		lengths := make([]int, int(n))
		for i := range lengths {
			v, e := r.var7()
			if e != nil {
				return nil, e
			}
			lengths[i], e = cramNxChecked(v, limit)
			if e != nil {
				return nil, e
			}
		}
		out := make([]byte, expected)
		for i, l := range lengths {
			p, e := r.take(l)
			if e != nil {
				return nil, e
			}
			nn := expected / int(n)
			if i < expected%int(n) {
				nn++
			}
			d, e := cramNxDecode(p, nn, limit, depth+1)
			if e != nil {
				return nil, e
			}
			for j, x := range d {
				out[j*int(n)+i] = x
			}
		}
		if r.at != len(raw) {
			return nil, fmt.Errorf("Nx16 stripe trailing bytes")
		}
		return out, nil
	}
	lanes := 4
	if flag&4 != 0 {
		lanes = 32
	}
	length := expected
	var mapping []byte
	packLength := 0
	if flag&128 != 0 {
		packLength = length
		n, e := r.byte()
		if e != nil {
			return nil, e
		}
		if n == 0 || n > 16 {
			return nil, fmt.Errorf("Nx16 pack alphabet")
		}
		mapping, e = r.take(int(n))
		if e != nil {
			return nil, e
		}
		var seen [256]bool
		for _, x := range mapping {
			if seen[x] {
				return nil, fmt.Errorf("Nx16 pack duplicate")
			}
			seen[x] = true
		}
		x, e := r.var7()
		if e != nil {
			return nil, e
		}
		length, e = cramNxChecked(x, limit)
		if e != nil {
			return nil, e
		}
		per := 1
		if n <= 2 {
			per = 8
		} else if n <= 4 {
			per = 4
		} else {
			per = 2
		}
		want := 0
		if n > 1 {
			want = packLength / per
			if packLength%per != 0 {
				want++
			}
		}
		if want != length {
			return nil, fmt.Errorf("Nx16 packed extent")
		}
	}
	var selected [256]bool
	var runs *cramNxRead
	rleLength := 0
	if flag&64 != 0 {
		rleLength = length
		ml, e := r.var7()
		if e != nil {
			return nil, e
		}
		literal, e := r.var7()
		if e != nil {
			return nil, e
		}
		length, e = cramNxChecked(literal, limit)
		if e != nil {
			return nil, e
		}
		if length > rleLength {
			return nil, fmt.Errorf("Nx16 literal extent")
		}
		un, e := cramNxChecked(ml/2, limit)
		if e != nil {
			return nil, e
		}
		var meta []byte
		if ml&1 != 0 {
			meta, e = r.take(un)
		} else {
			cn, e := r.var7()
			if e != nil {
				return nil, e
			}
			l, e := cramNxChecked(cn, limit)
			if e != nil {
				return nil, e
			}
			p, e := r.take(l)
			if e != nil {
				return nil, e
			}
			sub := &cramNxRead{raw: p}
			meta, e = cramNxCore(sub, un, lanes, false, limit)
			if e == nil && sub.at != len(p) {
				return nil, fmt.Errorf("Nx16 RLE metadata extent")
			}
		}
		if e != nil {
			return nil, e
		}
		runs = &cramNxRead{raw: meta}
		ns, e := runs.byte()
		if e != nil {
			return nil, e
		}
		nn := int(ns)
		if nn == 0 {
			nn = 256
		}
		for i := 0; i < nn; i++ {
			x, e := runs.byte()
			if e != nil {
				return nil, e
			}
			if selected[x] {
				return nil, fmt.Errorf("Nx16 run duplicate")
			}
			selected[x] = true
		}
	}
	var p []byte
	if flag&32 != 0 {
		p, e = r.take(length)
	} else {
		p, e = cramNxCore(r, length, lanes, flag&1 != 0, limit)
	}
	if e != nil {
		return nil, e
	}
	if r.at != len(raw) {
		return nil, fmt.Errorf("Nx16 trailing input")
	}
	if runs != nil {
		out := make([]byte, 0, rleLength)
		for _, x := range p {
			n := uint64(1)
			if selected[x] {
				v, e := runs.var7()
				if e != nil {
					return nil, e
				}
				n += uint64(v)
			}
			if n > uint64(rleLength-len(out)) {
				return nil, fmt.Errorf("Nx16 run exceeds result")
			}
			for j := uint64(0); j < n; j++ {
				out = append(out, x)
			}
		}
		if len(out) != rleLength || runs.at != len(runs.raw) {
			return nil, fmt.Errorf("Nx16 run extent")
		}
		p = out
	}
	if mapping != nil {
		out := make([]byte, packLength)
		if len(mapping) == 1 {
			for i := range out {
				out[i] = mapping[0]
			}
		} else {
			bits := uint(1)
			if len(mapping) > 4 {
				bits = 4
			} else if len(mapping) > 2 {
				bits = 2
			}
			per := 8 / int(bits)
			mask := byte((1 << bits) - 1)
			for i := range out {
				if i/per >= len(p) {
					return nil, io.ErrUnexpectedEOF
				}
				x := (p[i/per] >> uint((i%per)*int(bits))) & mask
				if int(x) >= len(mapping) {
					return nil, fmt.Errorf("Nx16 packed symbol")
				}
				out[i] = mapping[x]
			}
		}
		p = out
	}
	if len(p) != expected {
		return nil, fmt.Errorf("Nx16 final extent")
	}
	return p, nil
}
func TestBacklogNativeNx16Decode2913(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Source                              string
		Method, Offset, Compressed, Decoded int
		OriginalSHA                         string `json:"original_sha"`
		PlainSHA                            string `json:"plain_sha"`
		WireSHA                             string `json:"wire_sha"`
		ObservedFlags                       int    `json:"observed_flags"`
	}
	var actual struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2897/out/result.json")
	must(e)
	must(json.Unmarshal(b, &actual))
	var generated []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2912/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &generated))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("cramNx16"))
	files := map[string][]byte{}
	flags := map[byte]int{}
	count, decoded, compressed := 0, 0, 0
	at := time.Now()
	check := func(raw []byte, x row, expectedSHA string) {
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != expectedSHA {
			t.Fatal("actual source pin")
		}
		node, e := s.PutObject("cramNx16", fmt.Sprintf("block-%d", count), raw, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
		must(e)
		rd := s.newManifestReaderAt(m)
		p := make([]byte, len(raw))
		n, e := rd.ReadAt(p, 0)
		rd.close()
		if n != len(p) || e != nil && e != io.EOF || !bytes.Equal(p, raw) {
			t.Fatal("native source")
		}
		result, e := cramNxDecode(p, x.Decoded, 2<<20, 0)
		if e != nil {
			t.Fatalf("actual Nx16 source=%s offset=%d flags=%02x size=%d decoded=%d: %v", x.Source, x.Offset, raw[0], len(raw), x.Decoded, e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(result)) != x.PlainSHA {
			t.Fatal("independent official decoder identity", x.Source, x.Offset, raw[0])
		}
		count++
		flags[raw[0]]++
		decoded += len(result)
		compressed += len(raw)
	}
	for _, x := range actual.Rows {
		if x.Method != 5 {
			continue
		}
		if files[x.Source] == nil {
			f, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cram2894", x.Source))
			must(e)
			files[x.Source] = f
		}
		check(files[x.Source][x.Offset:x.Offset+x.Compressed], x, x.OriginalSHA)
	}
	if count != 98 || compressed != 34876 {
		t.Fatal("actual original producer scope", count, compressed)
	}
	seen := map[string]bool{}
	for _, x := range generated {
		if seen[x.WireSHA] {
			continue
		}
		seen[x.WireSHA] = true
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-rans2912", x.WireSHA+".rans"))
		must(e)
		check(raw, x, x.WireSHA)
	}
	if len(seen) != 48 {
		t.Fatal("actual distinct producer profiles", len(seen))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native source Nx16 original=98 generated=%d unique-by-wire count=%d decoded=%d compressed=%d flags=%v wall=%s", len(seen), count, decoded, compressed, flags, time.Since(at))
}
