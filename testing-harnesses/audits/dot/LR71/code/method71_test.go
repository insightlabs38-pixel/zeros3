package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"testing"
	"time"
)

type sample71 struct {
	ID                      [32]byte
	Row, Actual, Pred       uint32
	Code                    uint64
	Pos, BodyStart, BodyEnd int64
	Resolved                bool
}
type file71 struct {
	Name      string
	SourceSHA [32]byte
	Size      int
	Methods   []sample71
}
type point71 struct {
	Value  uint32
	Opaque bool
}
type mode71 uint8

const (
	absolute71 mode71 = iota
	delta71
	ordinal71
	ordinalShift71
	identity71
	identityShift71
	oracle71
	native71
)
const archiveMagic71 = "LR71v1"
const rowsMax71 = 1 << 18

type opt71 struct {
	name string
	mode mode71
}

var options71 = []opt71{
	{"absolute", absolute71}, {"delta", delta71}, {"ordinal", ordinal71}, {"ordinalShift", ordinalShift71},
	{"identity", identity71}, {"identityShift", identityShift71}, {"oracle", oracle71}, {"nativeCode", native71},
}
var vers71 = regexp.MustCompile(`^(.*)-(\d+)\.(\d+)\.(\d+)\.dll$`)

func histories71(t testing.TB) map[string][]file71 {
	t.Helper()
	gl := os.Getenv("LR71_CAPTURES")
	g, e := filepath.Glob(gl)
	if e != nil || len(g) == 0 {
		t.Fatal(gl, e)
	}
	all := make(map[string][]file71)
	for _, p := range g {
		b, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		var x file71
		e = gob.NewDecoder(b).Decode(&x)
		b.Close()
		if e != nil {
			t.Fatal(e)
		}
		k := vers71.FindStringSubmatch(x.Name)
		if k != nil {
			all[k[1]] = append(all[k[1]], x)
		}
	}
	for k, v := range all {
		sort.Slice(v, func(i, j int) bool {
			a, b := vers71.FindStringSubmatch(v[i].Name), vers71.FindStringSubmatch(v[j].Name)
			for l := 2; l <= 4; l++ {
				x, _ := strconv.Atoi(a[l])
				y, _ := strconv.Atoi(b[l])
				if x != y {
					return x < y
				}
			}
			return v[i].Name < v[j].Name
		})
		if len(v) < 2 {
			delete(all, k)
		}
	}
	return all
}
func points71(a []sample71) []point71 {
	o := make([]point71, len(a))
	for i, s := range a {
		o[i] = point71{s.Actual, s.Actual != 0 && s.Code&1 == 1}
	}
	return o
}
func match71(old, target []sample71) ([]int, int, int, int) {
	oi := map[[32]byte]int{}
	for j, x := range old {
		k := x.ID
		if k == ([32]byte{}) {
			continue
		}
		if _, ok := oi[k]; ok {
			oi[k] = -1
		} else {
			oi[k] = j
		}
	}
	ti := map[[32]byte]bool{}
	dups := map[[32]byte]bool{}
	for _, x := range target {
		if ti[x.ID] {
			dups[x.ID] = true
		}
		ti[x.ID] = true
	}
	dest := make([]int, len(target))
	hits, dupsN, same := 0, 0, 0
	for i, x := range target {
		dest[i] = -1
		j, ok := oi[x.ID]
		if !ok {
			continue
		}
		if j < 0 || dups[x.ID] {
			dupsN++
			continue
		}
		dest[i] = j
		hits++
		if j == i {
			same++
		}
	}
	return dest, hits, dupsN, same
}
func put71(b []byte, x uint64) []byte { return binary.AppendUvarint(b, x) }
func err71(x string) error            { return fmt.Errorf("LR71: %s", x) }
func get71(p *[]byte, limit uint64) (uint64, error) {
	x, w := binary.Uvarint(*p)
	if w <= 0 || x > limit {
		return 0, err71("invalid varint")
	}
	*p = (*p)[w:]
	return x, nil
}
func zig71(x int64) uint64   { return uint64(x<<1) ^ uint64(x>>63) }
func unzig71(x uint64) int64 { return int64(x>>1) ^ -int64(x&1) }
func compress71(raw []byte) ([]byte, error) {
	var b bytes.Buffer
	w, e := zlib.NewWriterLevel(&b, 6)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(raw); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	if b.Len() >= len(raw) {
		return append([]byte{0}, raw...), nil
	}
	return append([]byte{1}, b.Bytes()...), nil
}
func expand71(raw []byte, n int) ([]byte, error) {
	if len(raw) == 0 {
		return nil, err71("missing compression mode")
	}
	switch raw[0] {
	case 0:
		if len(raw)-1 > n {
			return nil, err71("raw bounds")
		}
		return raw[1:], nil
	case 1:
		r, e := zlib.NewReader(bytes.NewReader(raw[1:]))
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
		ce := r.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
		if len(b) > n {
			return nil, err71("expanded frame extent")
		}
		return b, nil
	default:
		return nil, err71("frame mode")
	}
}
func runMap71(m []int) []byte {
	var out []byte
	previous := 0
	for i := 0; i < len(m); {
		j := i + 1
		if m[i] < 0 {
			for j < len(m) && m[j] < 0 {
				j++
			}
			out = put71(out, uint64(j-i)<<1)
		} else {
			for j < len(m) && m[j] == m[j-1]+1 {
				j++
			}
			out = put71(out, uint64(j-i)<<1|1)
			out = put71(out, zig71(int64(m[i]-previous)))
			previous = m[j-1] + 1
		}
		i = j
	}
	return out
}
func readMap71(w []byte, n, nOld int) ([]int, error) {
	if n < 0 || n > rowsMax71 || nOld < 0 || nOld > rowsMax71 {
		return nil, err71("mapping bounds")
	}
	out := make([]int, 0, n)
	last := 0
	for len(out) < n {
		k, e := get71(&w, uint64(2*(n-len(out))+1))
		r := int(k >> 1)
		if e != nil || r == 0 {
			return nil, err71("map run")
		}
		if k&1 == 0 {
			for j := 0; j < r; j++ {
				out = append(out, -1)
			}
			continue
		}
		d, e := get71(&w, 2*rowsMax71+1)
		if e != nil {
			return nil, e
		}
		st := int64(last) + unzig71(d)
		if st < 0 || st+int64(r) > int64(nOld) {
			return nil, err71("old row range")
		}
		for j := 0; j < r; j++ {
			out = append(out, int(st)+j)
		}
		last = int(st) + r
	}
	if len(w) != 0 {
		return nil, err71("map trailing bytes")
	}
	return out, nil
}

type basis71 struct {
	old         []point71
	mapping     []int
	start       int
	mode        mode71
	prev, shift int64
}

func (b *basis71) estimate(i int) (int64, int64, bool) {
	j := b.start + i
	if b.mode == delta71 || b.mode == absolute71 || b.mode == native71 {
		return b.prev, 0, false
	}
	if b.mapping != nil {
		j = b.mapping[i]
	}
	if j < 0 || j >= len(b.old) || b.old[j].Value == 0 {
		return b.prev, 0, false
	}
	v := int64(b.old[j].Value)
	if b.mode == ordinalShift71 || b.mode == identityShift71 {
		q := v + b.shift
		if q >= 1 && q <= 0xffffffff {
			return q, v, true
		}
		return v, v, true
	}
	return v, v, true
}
func (b *basis71) next(p point71, old int64, matched bool) {
	if p.Value == 0 {
		return
	}
	b.prev = int64(p.Value)
	if matched {
		b.shift = b.prev - old
	}
}
func flag71(p point71) uint64 {
	if p.Opaque {
		return 1
	}
	return 0
}
func packFrame71(in []sample71, old []point71, m []int, mode mode71, base int) ([]byte, int, error) {
	var raw []byte
	b := basis71{old: old, mapping: m, start: base, mode: mode}
	mapBytes := 0
	if mode == identity71 || mode == identityShift71 {
		q := runMap71(m)
		mapBytes = len(q)
		raw = put71(raw, uint64(len(q)))
		raw = append(raw, q...)
	}
	for i, x := range in {
		p := point71{x.Actual, x.Actual != 0 && x.Code&1 == 1}
		switch {
		case mode == absolute71:
			raw = binary.LittleEndian.AppendUint32(raw, p.Value)
			raw = append(raw, byte(flag71(p)))
		case mode == native71:
			raw = put71(raw, x.Code)
		case p.Value == 0:
			raw = append(raw, 0)
		default:
			guess, ov, ok := b.estimate(i)
			k := zig71(int64(p.Value) - guess)
			raw = put71(raw, 2+k*2+flag71(p))
			b.next(p, ov, ok)
		}
	}
	got, e := compress71(raw)
	return got, mapBytes, e
}
func decodeFrame71(payload []byte, n, base int, old []point71, m []int, mode mode71, nativePred []sample71) ([]point71, error) {
	if n <= 0 || n > rowsMax71 {
		return nil, err71("target row limit")
	}
	raw, e := expand71(payload, 20*n+128)
	if e != nil {
		return nil, e
	}
	if mode == identity71 || mode == identityShift71 {
		width, e := get71(&raw, uint64(len(raw)))
		if e != nil {
			return nil, e
		}
		q := raw[:width]
		raw = raw[width:]
		m, e = readMap71(q, n, len(old))
		if e != nil {
			return nil, e
		}
	}
	b := basis71{old: old, mapping: m, start: base, mode: mode}
	out := make([]point71, 0, n)
	for i := 0; i < n; i++ {
		if mode == absolute71 {
			if len(raw) < 5 || raw[4] > 1 {
				return nil, err71("absolute field")
			}
			p := point71{binary.LittleEndian.Uint32(raw), raw[4] == 1}
			if p.Value == 0 && p.Opaque {
				return nil, err71("opaque null")
			}
			out = append(out, p)
			raw = raw[5:]
			continue
		}
		k, e := get71(&raw, 4*0xffffffff+8)
		if e != nil {
			return nil, e
		}
		if mode == native71 {
			if len(nativePred) != n {
				return nil, err71("native predictor requires the body route")
			}
			r := k >> 1
			if r == 1 {
				out = append(out, point71{})
				continue
			}
			q := int64(nativePred[i].Pred)
			if r > 1 {
				q += unzig71(r - 2)
			}
			if q < 1 || q > 0xffffffff {
				return nil, err71("native RVA bounds")
			}
			out = append(out, point71{uint32(q), k&1 != 0})
			continue
		}
		if k == 0 {
			out = append(out, point71{})
			continue
		}
		if k == 1 {
			return nil, err71("reserved tag")
		}
		guess, old, ok := b.estimate(i)
		n := guess + unzig71((k-2)>>1)
		if n < 1 || n > 0xffffffff {
			return nil, err71("relative RVA bounds")
		}
		p := point71{uint32(n), k&1 != 0}
		b.next(p, old, ok)
		out = append(out, p)
	}
	if len(raw) != 0 {
		return nil, err71("trailing row bytes")
	}
	return out, nil
}

type methodArchive71 struct {
	mode            mode71
	n, frame        int
	history, target [32]byte
	frames          [][]byte
}

func dependent71(m mode71) bool {
	return m == ordinal71 || m == ordinalShift71 || m == identity71 || m == identityShift71 || m == oracle71
}
func pointHash71(s []point71) [32]byte {
	h := sha256.New()
	var raw [5]byte
	for _, p := range s {
		binary.LittleEndian.PutUint32(raw[:], p.Value)
		raw[4] = byte(flag71(p))
		h.Write(raw[:])
	}
	var k [32]byte
	h.Sum(k[:0])
	return k
}
func build71(x []sample71, old []point71, m []int, mode mode71, frame int) ([]byte, int, error) {
	if len(x) == 0 || len(x) > rowsMax71 || frame <= 0 || frame > rowsMax71 {
		return nil, 0, err71("archive encoder extent")
	}
	if (mode == identity71 || mode == identityShift71 || mode == oracle71) && len(m) != len(x) {
		return nil, 0, err71("archive mapping extent")
	}
	out := append([]byte(archiveMagic71), byte(mode))
	out = put71(out, uint64(len(x)))
	out = put71(out, uint64(frame))
	want := pointHash71(points71(x))
	out = append(out, want[:]...)
	if dependent71(mode) {
		b := pointHash71(old)
		out = append(out, b[:]...)
	}
	var frames [][]byte
	var payload int
	for i := 0; i < len(x); i += frame {
		j := min(i+frame, len(x))
		var mapWin []int
		if len(m) > 0 && (mode == identity71 || mode == identityShift71 || mode == oracle71) {
			mapWin = m[i:j]
		}
		wire, ps, e := packFrame71(x[i:j], old, mapWin, mode, i)
		if e != nil {
			return nil, 0, e
		}
		out = put71(out, uint64(len(wire)))
		frames = append(frames, wire)
		payload += ps
	}
	for _, r := range frames {
		out = append(out, r...)
	}
	return out, payload, nil
}
func open71(w []byte) (methodArchive71, error) {
	var a methodArchive71
	if len(w) < len(archiveMagic71)+1 || !bytes.HasPrefix(w, []byte(archiveMagic71)) {
		return a, err71("archive magic")
	}
	w = w[len(archiveMagic71):]
	a.mode = mode71(w[0])
	w = w[1:]
	if a.mode > native71 {
		return a, err71("archive mode")
	}
	n, e := get71(&w, rowsMax71)
	if e != nil || n < 1 {
		return a, err71("archive rows")
	}
	f, e := get71(&w, rowsMax71)
	if e != nil || f < 1 {
		return a, err71("archive frame")
	}
	if len(w) < 32 {
		return a, err71("target digest")
	}
	copy(a.target[:], w[:32])
	w = w[32:]
	if dependent71(a.mode) {
		if len(w) < 32 {
			return a, err71("history digest")
		}
		copy(a.history[:], w[:32])
		w = w[32:]
	}
	a.n, a.frame = int(n), int(f)
	k := (a.n + a.frame - 1) / a.frame
	widths := make([]int, k)
	for i := 0; i < k; i++ {
		n, e := get71(&w, uint64(len(w)))
		if e != nil || n == 0 {
			return a, err71("wire frame length")
		}
		widths[i] = int(n)
	}
	for _, n := range widths {
		if n > len(w) {
			return a, err71("frame exceeds bytes")
		}
		a.frames = append(a.frames, w[:n])
		w = w[n:]
	}
	if len(w) != 0 {
		return a, err71("archive trailing bytes")
	}
	return a, nil
}
func (a methodArchive71) all(old []point71, m []int, nativePred []sample71) ([]point71, error) {
	if dependent71(a.mode) && pointHash71(old) != a.history {
		return nil, err71("basis digest")
	}
	out := make([]point71, 0, a.n)
	for j, w := range a.frames {
		i := j * a.frame
		k := min(i+a.frame, a.n)
		var prior []int
		var ps []sample71
		if a.mode == oracle71 {
			if len(m) != a.n {
				return nil, err71("oracle scope")
			}
			prior = m[i:k]
		}
		if a.mode == native71 {
			if len(nativePred) != a.n {
				return nil, err71("native scope")
			}
			ps = nativePred[i:k]
		}
		q, e := decodeFrame71(w, k-i, i, old, prior, a.mode, ps)
		if e != nil {
			return nil, e
		}
		out = append(out, q...)
	}
	if pointHash71(out) != a.target {
		return nil, err71("target method digest")
	}
	return out, nil
}
func price71(a, prior methodArchive71, target []sample71, assignment []int) (bytes95, req95, liveBasis int) {
	if a.mode == native71 {
		return -1, -1, 0
	}
	var bs, rs []int
	needed := map[int]bool{}
	repetitions := min(96, len(target))
	for k := 0; k < repetitions; k++ {
		at := k * len(target) / repetitions
		f := at / a.frame
		rt, bt := 1, len(a.frames[f])
		if dependent71(a.mode) {
			seen := map[int]bool{}
			for i := f * a.frame; i < min(a.n, (f+1)*a.frame); i++ {
				if target[i].Actual == 0 {
					continue
				}
				j := i
				if a.mode == identity71 || a.mode == identityShift71 || a.mode == oracle71 {
					j = assignment[i]
				}
				if j < 0 || j >= prior.n {
					continue
				}
				g := j / prior.frame
				needed[g] = true
				if !seen[g] {
					seen[g] = true
					rt++
					bt += len(prior.frames[g])
				}
			}
		}
		bs = append(bs, bt)
		rs = append(rs, rt)
	}
	sort.Ints(bs)
	sort.Ints(rs)
	for k := range needed {
		liveBasis += len(prior.frames[k])
	}
	return bs[(len(bs)*95+99)/100-1], rs[(len(rs)*95+99)/100-1], liveBasis
}

func TestLR71Pairs(t *testing.T) {
	groups := histories71(t)
	keys := make([]string, 0, len(groups))
	for f := range groups {
		keys = append(keys, f)
	}
	sort.Strings(keys)
	fmt.Println("MATCH\tfamily\tbasis\tbase\ttarget\trows\thit\tduplicate_excluded\tsame_row\tnonzero\tnative_exact_pred\tnative_codes_B")
	fmt.Println("TRIAL\tfamily\tbasis\tbase\ttarget\tmode\tframe_rows\tarchive_B\tunpacked_mapping_B\tpay_basis_whole_B\tsampled_basis_payload_B\tcold95_B\tcold95_reads\tencode_us\tdecode_us\tsha")
	for _, f := range keys {
		g := groups[f]
		for i := 1; i < len(g); i++ {
			tgt := g[i]
			points := points71(tgt.Methods)
			for a := 0; a < i; a++ {
				if a != 0 && a != i-1 {
					continue
				}
				kind := "previous"
				if a == 0 && i > 1 {
					kind = "oldest"
				}
				prev := g[a]
				old := points71(prev.Methods)
				m, hit, dup, same := match71(prev.Methods, tgt.Methods)
				nonzero, stock, stockB := 0, 0, 0
				for _, x := range tgt.Methods {
					if x.Actual != 0 {
						nonzero++
					}
					if x.Code>>1 == 0 {
						stock++
					}
					stockB += len(put71(nil, x.Code))
				}
				fmt.Printf("MATCH\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", f, kind, prev.Name, tgt.Name, len(points), hit, dup, same, nonzero, stock, stockB)
				for _, frame := range []int{64, 256, 1024, rowsMax71} {
					bb, _, e := build71(prev.Methods, nil, nil, absolute71, frame)
					if e != nil {
						t.Fatal(e)
					}
					ba, e := open71(bb)
					if e != nil {
						t.Fatal(e)
					}
					for _, o := range options71 {
						ts := time.Now()
						w, mb, e := build71(tgt.Methods, old, m, o.mode, frame)
						en := time.Since(ts).Microseconds()
						if e != nil {
							t.Fatal(e)
						}
						td := time.Now()
						arc, e := open71(w)
						if e != nil {
							t.Fatal(e)
						}
						got, e := arc.all(old, m, tgt.Methods)
						de := time.Since(td).Microseconds()
						if e != nil || len(got) != len(points) {
							t.Fatal(f, tgt.Name, o, e)
						}
						for k := range got {
							if got[k] != points[k] {
								t.Fatal(f, tgt.Name, o, "exact row", k)
							}
						}
						byte95, reads, basisB := price71(arc, ba, tgt.Methods, m)
						charge := 0
						if dependent71(o.mode) {
							charge = len(bb)
						}
						fmt.Printf("TRIAL\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", f, kind, prev.Name, tgt.Name, o.name, frame, len(w), mb, charge, basisB, byte95, reads, en, de, sha256.Sum256(w))
					}
				}
			}
		}
	}
}
