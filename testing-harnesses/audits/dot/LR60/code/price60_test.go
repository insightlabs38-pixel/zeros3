package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type lr60Group struct {
	raw, payload []byte
	rows         [][]byte
	lenses       [][]int
}
type lr60File struct {
	name   string
	meta   []byte
	groups []lr60Group
	kind   repKind
	size   int64
}
type lr60Reader struct {
	b   []byte
	bad bool
}

func (r *lr60Reader) u() int {
	x, n := binary.Uvarint(r.b)
	if n <= 0 || x > 32<<20 {
		r.bad = true
		return 0
	}
	r.b = r.b[n:]
	return int(x)
}
func (r *lr60Reader) take(n int) []byte {
	if n < 0 || n > len(r.b) {
		r.bad = true
		return nil
	}
	a := r.b[:n]
	r.b = r.b[n:]
	return a
}
func lr60v(b []byte, n int) []byte { return binary.AppendUvarint(b, uint64(n)) }
func lr60blob(b, p []byte) []byte  { return append(lr60v(b, len(p)), p...) }
func lr60read(t testing.TB, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func lr60Load(t testing.TB) []lr60File {
	root := os.Getenv("LR60_CORPUS")
	es, e := os.ReadDir(root)
	if e != nil {
		t.Fatal(e)
	}
	var out []lr60File
	for _, ent := range es {
		if !ent.IsDir() {
			continue
		}
		name := ent.Name()
		dir := filepath.Join(root, name)
		f := lr60File{name: name, meta: lr60read(t, filepath.Join(dir, "meta.bin")), kind: repKindCLR}
		for _, path := range ma100Files(t) {
			if filepath.Base(path) == name {
				st, e := os.Stat(path)
				if e != nil {
					t.Fatal(e)
				}
				f.size = st.Size()
				break
			}
		}
		if f.size == 0 {
			t.Fatal("no source size", name)
		}
		n := repCLNumStreams
		if strings.HasSuffix(name, ".dex") {
			n = repDXnumStream
			f.kind = repKindDEX
		}
		paths, e := filepath.Glob(filepath.Join(dir, "*.comp"))
		if e != nil || len(paths) == 0 {
			t.Fatal(name, e)
		}
		for _, p := range paths {
			raw := lr60read(t, p)
			body, ss, e := repIXSplitComp(raw, n)
			if e != nil {
				t.Fatal(e)
			}
			tape := lr60Reader{b: lr60read(t, strings.TrimSuffix(p, ".comp")+".tape")}
			if tape.u() != n {
				t.Fatal("tape stream count", p)
			}
			x := lr60Group{raw: raw, payload: body, rows: ss, lenses: make([][]int, n)}
			for i, s := range ss {
				c := tape.u()
				if c > len(tape.b) {
					t.Fatal("tape count", p)
				}
				var sum int
				for range c {
					n := tape.u()
					x.lenses[i] = append(x.lenses[i], n)
					sum += n
				}
				if sum != len(s) {
					t.Fatal("tape extent", p, sum, len(s))
				}
			}
			if tape.bad || len(tape.b) != 0 {
				t.Fatal("tape framing", p)
			}
			f.groups = append(f.groups, x)
		}
		out = append(out, f)
	}
	return out
}

type lr60Dict struct {
	keys [][]byte
	ids  map[string]byte
}

func lr60Train(d map[string]int, maxEntries int) lr60Dict {
	type ent struct {
		t string
		v int
	}
	var a []ent
	for k, n := range d {
		gain := (len(k)-1)*n - (len(k) + 1)
		if n >= 3 && len(k) >= 2 && len(k) <= 64 && gain > 0 {
			a = append(a, ent{k, gain})
		}
	}
	slices.SortFunc(a, func(x, y ent) int {
		if x.v != y.v {
			return y.v - x.v
		}
		return strings.Compare(x.t, y.t)
	})
	if len(a) > maxEntries {
		a = a[:maxEntries]
	}
	out := lr60Dict{ids: make(map[string]byte, len(a))}
	for _, x := range a {
		out.keys = append(out.keys, []byte(x.t))
		out.ids[x.t] = byte(len(out.keys))
	}
	return out
}
func lr60Visit(r []byte, lens []int, fn func([]byte)) {
	for _, n := range lens {
		fn(r[:n])
		r = r[n:]
	}
}
func (d lr60Dict) append(b []byte) []byte {
	b = lr60v(b, len(d.keys))
	for _, k := range d.keys {
		b = lr60blob(b, k)
	}
	return b
}

// Record 0 means a literal RUN; code 1..127 is a token. No stream-internal
// token boundaries must be persisted for the restored bytes.
func lr60Encode(row []byte, lens []int, d lr60Dict) []byte {
	last, start := 0, 0
	var out []byte
	for _, n := range lens {
		end := start + n
		if code := d.ids[string(row[start:end])]; code != 0 {
			if start > last {
				out = lr60blob(append(out, 0), row[last:start])
			}
			out = append(out, code)
			last = end
		}
		start = end
	}
	if start > last {
		out = lr60blob(append(out, 0), row[last:start])
	}
	return out
}
func lr60Decode(in []byte, d [][]byte, want int) ([]byte, error) {
	if want < 0 || want > 16<<20 || (want+63)/64 > len(in) {
		return nil, fmt.Errorf("row expansion")
	}
	r := lr60Reader{b: in}
	out := make([]byte, 0, want)
	for len(r.b) > 0 && !r.bad {
		code := int(r.b[0])
		r.b = r.b[1:]
		var b []byte
		if code == 0 {
			b = r.take(r.u())
		} else if code <= len(d) {
			b = d[code-1]
		} else {
			return nil, fmt.Errorf("dict code")
		}
		if len(b) > want-len(out) {
			return nil, fmt.Errorf("row length")
		}
		out = append(out, b...)
	}
	if r.bad || len(out) != want {
		return nil, fmt.Errorf("row length or varint")
	}
	return out, nil
}
func lr60Local(g lr60Group) []lr60Dict {
	d := make([]lr60Dict, len(g.rows))
	for i, s := range g.rows {
		counts := map[string]int{}
		lr60Visit(s, g.lenses[i], func(a []byte) {
			if len(a) >= 2 && len(a) <= 64 {
				counts[string(a)]++
			}
		})
		d[i] = lr60Train(counts, 24)
	}
	return d
}

// Fixed discovery files, never evaluate a held-out family as if trained on it.
func lr60Discovery(name string) bool {
	return strings.HasPrefix(name, "fixture-") || strings.HasPrefix(name, "loop-") || strings.HasPrefix(name, "newtonsoft.")
}
func lr60Shared(fs []lr60File) map[repKind][]lr60Dict {
	seen := map[repKind][]map[string]int{repKindDEX: make([]map[string]int, 6), repKindCLR: make([]map[string]int, 8)}
	for _, a := range seen {
		for i := range a {
			a[i] = map[string]int{}
		}
	}
	for _, f := range fs {
		if !lr60Discovery(f.name) {
			continue
		}
		for _, g := range f.groups {
			for i, s := range g.rows {
				d := seen[f.kind][i]
				lr60Visit(s, g.lenses[i], func(a []byte) {
					if len(a) >= 2 && len(a) <= 64 {
						d[string(a)]++
					}
				})
			}
		}
	}
	out := map[repKind][]lr60Dict{}
	for k, ss := range seen {
		for _, s := range ss {
			out[k] = append(out[k], lr60Train(s, 127))
		}
	}
	return out
}
func lr60Frame(g lr60Group, d []lr60Dict, local bool) []byte {
	b := []byte{1}
	b = lr60blob(b, g.payload)
	for i, s := range g.rows {
		if local {
			b = d[i].append(b)
		}
		token := lr60Encode(s, g.lenses[i], d[i])
		if len(token) < len(s) {
			b = lr60v(append(b, 1), len(s))
			b = lr60blob(b, token)
		} else {
			b = lr60blob(append(b, 0), s)
		}
	}
	return b
}
func lr60Restore(in []byte, d []lr60Dict, local bool) ([]byte, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("frame")
	}
	if in[0] == 0 {
		return in[1:], nil
	}
	if in[0] != 1 {
		return nil, fmt.Errorf("frame version")
	}
	r := lr60Reader{b: in[1:]}
	body := r.take(r.u())
	out := make([][]byte, len(d))
	for i, dict := range d {
		keys := dict.keys
		if local {
			n := r.u()
			if n > 127 {
				return nil, fmt.Errorf("dict length")
			}
			keys = make([][]byte, n)
			for j := range keys {
				k := r.u()
				if k == 0 || k > 64 {
					return nil, fmt.Errorf("dict token")
				}
				keys[j] = r.take(k)
			}
		}
		flag := r.take(1)
		if len(flag) == 0 {
			return nil, fmt.Errorf("row flag")
		}
		want := r.u()
		switch flag[0] {
		case 0:
			out[i] = r.take(want)
		case 1:
			b := r.take(r.u())
			var e error
			out[i], e = lr60Decode(b, keys, want)
			if e != nil {
				return nil, e
			}
		default:
			return nil, fmt.Errorf("row mode")
		}
	}
	if r.bad || len(r.b) != 0 {
		return nil, fmt.Errorf("frame extent")
	}
	return repIXPackComp(body, out), nil
}

type lr60Price struct {
	large                                                map[[32]byte]bool
	c                                                    *packCompressor
	seen                                                 map[[32]byte]bool
	payload, rec, desc, logical, dups, nodes, root, dict int
}

func lr60Pricer() *lr60Price {
	return &lr60Price{c: newPackCompressor(), seen: map[[32]byte]bool{}, large: map[[32]byte]bool{}}
}
func (p *lr60Price) part(b []byte) {
	sum := sha256.Sum256(b)
	if p.seen[sum] {
		p.dups++
		return
	}
	p.seen[sum] = true
	z, _ := p.c.encode(b)
	p.payload += len(z)
	p.rec += packRecordBytes
	p.logical += len(b)
}
func (p *lr60Price) blob(b []byte) {
	if len(b) == 0 {
		return
	}
	if len(b) <= repDirectMax {
		p.part(b)
		return
	}
	sum := sha256.Sum256(b)
	if p.large[sum] {
		p.dups++
		return
	}
	p.large[sum] = true
	ch := newCDCChunker(bytes.NewReader(b))
	desc := repDesc{Size: int64(len(b))}
	for {
		raw, e := ch.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		p.part(raw)
		desc.Refs = append(desc.Refs, repChunkRef{SHA: sha256.Sum256(raw), Len: uint32(len(raw))})
	}
	p.desc += 32 + len(desc.appendTo(nil))
}
func (p *lr60Price) total() int { return p.payload + p.rec + p.desc + p.root + p.dict }
func (p *lr60Price) charge(f lr60File, cs [][]byte, dictionary []byte) {
	rep := repObject{Kind: f.kind, Size: f.size, Recipe: f.meta}
	if len(dictionary) != 0 {
		k := sha256.Sum256(dictionary)
		rep.Recipe = append(bytes.Clone(rep.Recipe), k[:]...)
		p.blob(dictionary)
	}
	var node []byte
	count := 0
	flush := func() {
		if len(node) == 0 {
			return
		}
		p.nodes++
		p.blob(node)
		rep.Members = append(rep.Members, repMember{Role: repStored, SHA: sha256.Sum256(node), Size: int64(len(node))})
		node = nil
		count = 0
	}
	for _, g := range cs {
		p.blob(g)
		id := sha256.Sum256(g)
		node = append(node, id[:]...)
		count++
		if (int(id[0])<<8|int(id[1]))%64 == 0 || count >= 256 {
			flush()
		}
	}
	flush()
	raw, e := rep.marshal()
	if e != nil {
		panic(e)
	}
	p.blob(raw) // root uses the normal physical representation price.
}
func lr60Print(t *testing.T, f, mode string, p *lr60Price) {
	t.Logf("price\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", f, mode, p.logical, p.payload, p.rec, p.desc, p.dups, p.nodes, p.total())
}
func TestLR60NativePrice(t *testing.T) {
	a := lr60Load(t)
	groups := lr60Shared(a)
	global := map[string]*lr60Price{"stock": lr60Pricer(), "local": lr60Pricer(), "shared": lr60Pricer()}
	held := map[string]*lr60Price{"stock": lr60Pricer(), "local": lr60Pricer(), "shared": lr60Pricer()}
	for _, f := range a {
		d := groups[f.kind]
		var dict []byte
		for _, x := range d {
			dict = x.append(dict)
		}
		price := newPackCompressor()
		lanes := map[string][][]byte{"stock": nil, "local": nil, "shared": nil}
		restore := map[string][][]byte{"local": nil, "shared": nil}
		took := map[string]int{}
		for _, g := range f.groups {
			lanes["stock"] = append(lanes["stock"], g.raw)
			fallback := append([]byte{0}, g.raw...)
			z, _ := price.encode(fallback)
			baseN := len(z)
			for _, mode := range []string{"local", "shared"} {
				unshared := mode == "local"
				dd := d
				if unshared {
					dd = lr60Local(g)
				}
				frame := lr60Frame(g, dd, unshared)
				z, _ := price.encode(frame)
				if len(z) >= baseN {
					frame = fallback
				} else {
					took[mode]++
				}
				raw, e := lr60Restore(frame, dd, unshared)
				if e != nil || !bytes.Equal(raw, g.raw) {
					t.Fatal("exact transformed component", f.name, mode, e)
				}
				lanes[mode] = append(lanes[mode], frame)
				restore[mode] = append(restore[mode], raw)
			}
		}
		for _, mode := range []string{"stock", "local", "shared"} {
			ix := []byte(nil)
			if mode == "shared" {
				ix = dict
			}
			p := lr60Pricer()
			p.charge(f, lanes[mode], ix)
			global[mode].charge(f, lanes[mode], ix)
			if !lr60Discovery(f.name) {
				held[mode].charge(f, lanes[mode], ix)
			}
			lr60Print(t, f.name, mode, p)
			if mode != "stock" {
				raw, e := ma100Decode(f.name, f.meta, restore[mode])
				if e != nil {
					t.Fatal(e)
				}
				expected := bytes.TrimSpace(lr60read(t, filepath.Join(os.Getenv("LR60_CORPUS"), f.name, "source.sha")))
				if fmt.Sprintf("%x", sha256.Sum256(raw)) != string(expected) {
					t.Fatal("full wire", f.name, mode)
				}
				t.Logf("chosen\t%s\t%s\t%d\t%d\t%d", f.name, mode, took[mode], len(f.groups), len(ix))
			}
		}
	}
	for _, k := range []string{"stock", "local", "shared"} {
		lr60Print(t, "GLOBAL", k, global[k])
		lr60Print(t, "HELDOUT", k, held[k])
	}
}

// Native same-wire preset control. The installed codec is used as is; a
// sample fixture is not a claim that a new dictionary pipeline is needed.
func TestLR60NativePreset(t *testing.T) {
	fs := lr60Load(t)
	train := map[repKind][]byte{}
	for _, f := range fs {
		if !lr60Discovery(f.name) {
			continue
		}
		for i, grp := range f.groups {
			if i%7 == 0 && len(grp.raw) <= 4096 {
				train[f.kind] = append(train[f.kind], grp.raw...)
				if len(train[f.kind]) > 32768 {
					train[f.kind] = train[f.kind][len(train[f.kind])-32768:]
				}
			}
		}
	}
	for _, f := range fs {
		if lr60Discovery(f.name) {
			continue
		}
		d := train[f.kind]
		if len(d) == 0 {
			t.Fatal("empty training")
		}
		c := newPackCompressor()
		c.preset = true
		c.blk = &packDict{data: d}
		sans := newPackCompressor()
		base, after, wins := 0, 0, 0
		for _, g := range f.groups {
			z, _ := sans.encode(g.raw)
			base += len(z)
			z, kind := c.encode(g.raw)
			after += len(z)
			if kind == packCodecPreset {
				wins++
				r := flate.NewReaderDict(bytes.NewReader(z), d)
				re, e := io.ReadAll(r)
				r.Close()
				if e != nil || !bytes.Equal(re, g.raw) {
					t.Fatal("preset decode", f.name, e)
				}
			}
		}
		charge := 2*(len(d)+packRecordBytes) + len(packDictCopyMagic)
		t.Logf("preset\t%s\t%d\t%d\t%d\t%d\t%d\t%d", f.name, len(f.groups), wins, base, after, len(d), after+charge)
	}
}
