package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type shape152 struct {
	label string
	n     int
}

func pack152(tb testing.TB, s *Store, c shape152, id int, tier0 tier) packInfo {
	tb.Helper()
	n := 2048
	var encoder *packCompressor
	if c.label == "blocked" {
		n = 52 << 10
		encoder = &packCompressor{blockLog: 14}
	}
	if c.label == "tail" || c.label == "periodic" {
		n = 64 << 10
	}
	w, e := s.newPackBuilder(tier0, encoder, c.n)
	if e != nil {
		tb.Fatal(e)
	}
	defer w.Abort()
	src := make([]byte, n)
	r := rand.New(rand.NewSource(int64(id) + 271968))
	text := b5Text(uint64(id)+89675, n)
	for j := range c.n {
		for k := range src {
			src[k] = byte(k)
		}
		if c.label != "periodic" {
			r.Shuffle(len(src), func(i, j int) { src[i], src[j] = src[j], src[i] })
		}
		switch c.label {
		case "blocked", "compressible":
			copy(src, text)
		case "tail":
			if j == c.n-1 {
				copy(src[n/2:], text[n/2:])
			}
		case "rare":
			if j == c.n-1 {
				copy(src, text)
			}
		}
		binary.LittleEndian.PutUint64(src, uint64(id)<<32|uint64(j))
		w.Add(sha256.Sum256(src), src)
	}
	path, entries, e := w.Finish()
	if e != nil {
		tb.Fatal(e)
	}
	if len(entries) != c.n {
		tb.Fatal("distinct inputs collapsed")
	}
	pi, e := s.publishPack(tier0, path, entries)
	if e != nil {
		tb.Fatal(e)
	}
	return pi
}

var modes152 = []struct {
	name string
	f    func(packInfo) bool
}{
	{"base", looks152base}, {"single", looks152single}, {"lean", looks152lean}, {"lazy", looks152lazy}, {"all", looks152all},
}

func check152(t *testing.T, p packInfo, shape string) {
	t.Helper()
	expect := packLooksCompressible(p)
	for _, v := range modes152 {
		if got := v.f(p); got != expect {
			t.Fatal("sample decision changed", v.name, shape, expect, got)
		}
	}
	fmt.Printf("PARITY152\t%s\t%t\t%d\n", shape, expect, p.records)
}

func TestMA152SamplerParity(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	var off, clean packInfo
	var data []byte
	for i, c := range []shape152{
		{"noise", 1}, {"noise", 7}, {"noise", 9}, {"noise", 257}, {"noise", 2051},
		{"blocked", 13}, {"compressible", 93}, {"rare", 47}, {"tail", 15}, {"periodic", 9},
	} {
		path := pack152(t, s, c, 9711+i, tierCold)
		check152(t, path, fmt.Sprint(c))
		if c.label == "compressible" {
			clean = path
			data, e = os.ReadFile(path.path)
			if e != nil || !packLooksCompressible(path) {
				t.Fatal("wrong path fixture is not positive", e)
			}
		}
		if c.label == "tail" {
			off = path
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	r := newDF22Remote(t)
	s = df23Offload(t, root, r, "")
	defer s.Close()
	if remoteBodyAt(off.path) == nil {
		t.Fatal("sample holdout wasn't offloaded")
	}
	check152(t, off, "remote")
	wrong := filepath.Join(t.TempDir(), "incorrect.pack")
	if e = os.WriteFile(wrong, data, 0600); e != nil {
		t.Fatal(e)
	}
	clean.path = wrong
	if packLooksCompressible(clean) {
		t.Fatal("accepted wrong pack name")
	}
	check152(t, clean, "wrong filename")
	wrong = filepath.Join(t.TempDir(), clean.id+packFileSuffix)
	if e = os.WriteFile(wrong, data[:47], 0600); e != nil {
		t.Fatal(e)
	}
	clean.path = wrong
	if packLooksCompressible(clean) {
		t.Fatal("accepted truncated layout")
	}
	check152(t, clean, "truncated layout")
}

func makePlan152(tb testing.TB, c shape152) (*Store, *packState, int32, *tierTargets) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	p := pack152(tb, s, c, 4911+c.n, tierWarm)
	_, es, e := loadPackFile(p.path)
	if e != nil {
		tb.Fatal(e)
	}
	tg := &tierTargets{want: make(map[string]chunkWant, len(es))}
	for _, x := range es {
		tg.want[hex.EncodeToString(x.sha[:])] = chunkWant{t: tierCold}
	}
	st := s.packSnap()
	for i, x := range st.packs {
		if x.id == p.id {
			return s, st, int32(i), tg
		}
	}
	tb.Fatal("pack wasn't published")
	return nil, nil, 0, nil
}

func TestMA152PlanParity(t *testing.T) {
	for _, c := range []shape152{{"noise", 257}, {"blocked", 28}, {"rare", 39}, {"periodic", 10}} {
		s, st, idx, tg := makePlan152(t, c)
		for _, ratio := range []int{100, 40, 1, 0} {
			i := 0
			for k := range tg.want {
				dest := tierWarm
				if (i*100)/c.n < ratio {
					dest = tierCold
				}
				tg.want[k] = chunkWant{t: dest}
				i++
			}
			for _, opt := range []rebalanceOptions{{Compress: true}, {Compress: false}, {Compress: true, MinMisplacedPercent: 15}} {
				base, e := s.classifyPack(st, idx, tg, nil)
				if e != nil {
					t.Fatal(e)
				}
				a, d := s.rebalanceAction(st.packs[idx], base, opt)
				c1, b, f, e := s.classifyRebalancePack152(st, idx, tg, nil, opt)
				if e != nil || base != c1 || a != b || d != f {
					t.Fatal("planner parity", ratio, base, c1, a, b, d, f, e)
				}
				if ratio == 100 {
					fmt.Printf("PLAN152\t%s\t%t\t%s\n", c.label, opt.Compress, a)
				}
			}
		}
		s.Close()
	}
}

var sampleSink152 bool
var actionSink152 string

func BenchmarkMA152(b *testing.B) {
	for _, c := range []shape152{{"noise", 33}, {"noise", 512}, {"noise", 8192}, {"blocked", 96}, {"compressible", 2048}} {
		s, st, i, tg := makePlan152(b, c)
		p := st.packs[i]
		for _, v := range modes152 {
			b.Run(fmt.Sprintf("%s/%d/%s", c.label, c.n, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					sampleSink152 = v.f(p)
				}
			})
		}
		for _, v := range []string{"plan-base", "plan-fused"} {
			b.Run(fmt.Sprintf("%s/%d/%s", c.label, c.n, v), func(b *testing.B) {
				b.ReportAllocs()
				o := rebalanceOptions{Compress: true}
				for b.Loop() {
					if v == "plan-base" {
						cl, e := s.classifyPack(st, i, tg, nil)
						if e != nil {
							b.Fatal(e)
						}
						actionSink152, _ = s.rebalanceAction(p, cl, o)
					} else {
						_, a, _, e := s.classifyRebalancePack152(st, i, tg, nil, o)
						if e != nil {
							b.Fatal(e)
						}
						actionSink152 = a
					}
				}
			})
		}
		s.Close()
	}
}

func TestMA152PolicyWitnesses(t *testing.T) {
	enc := newBlockCompressor(true, nativeBlockLog)
	enc.native = true
	for _, c := range []string{"noise", "periodic", "tail", "text", "tiny-uniform"} {
		n := 64 << 10
		if c == "tiny-uniform" {
			n = 384
		}
		raw := make([]byte, n)
		for i := range raw {
			raw[i] = byte(i)
		}
		r := rand.New(rand.NewSource(9218))
		if c != "periodic" {
			r.Shuffle(n, func(i, j int) { raw[i], raw[j] = raw[j], raw[i] })
		}
		if c == "tail" {
			copy(raw[n/2:], b5Text(7263, n/2))
		}
		if c == "text" {
			copy(raw, b5Text(7913, n))
		}
		stored, codec := enc.encode(raw)
		got, e := decodePackPayloadD(codec, stored, uint32(n), sha256.Sum256(raw), nil, nil, true)
		if e != nil || sha256.Sum256(got) != sha256.Sum256(raw) {
			t.Fatal("native witness didn't round-trip", c, e)
		}
		fmt.Printf("WITNESS152\t%s\t%t\t%t\t%d\t%d\t%d\n", c, lzrcWorthTrying(raw[:min(n, 16<<10)]), lzrcWorthTrying(raw[n-min(n, 16<<10):]), n, len(stored), codec)
	}
}
