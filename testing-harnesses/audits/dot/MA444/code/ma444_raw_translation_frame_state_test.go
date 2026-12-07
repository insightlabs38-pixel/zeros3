package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"unsafe"
)

func TestMA444CompactRawTranslationFrames(t *testing.T) {
	for _, many := range []bool{false, true} {
		p, raw, wire, fetch := ma428Fixture(t, many)
		tiny := *p
		if !tiny.compactRawFrames() {
			t.Fatal("raw plan not compacted")
		}
		if tiny.frameCount() != p.frameCount() || len(tiny.index.Frames) != 0 {
			t.Fatal("missing frames")
		}
		for i := range p.frameCount() {
			a, b := p.frameAt(i), tiny.frameAt(i)
			if a.Start != b.Start || a.End != b.End || a.Program != b.Program || a.Sum != b.Sum || a.Raw != b.Raw {
				t.Fatal("frame differs", i)
			}
		}
		for i := 0; i <= 160; i++ {
			start, n := 0, len(raw)
			if i != 0 {
				start = i * 12731 % (len(raw) + 1)
				n = min([]int{0, 1, 4, 4096, 65536}[i%5], len(raw)-start)
			}
			a, x, e := p.read(start, n, wire, fetch)
			b, y, f := tiny.read(start, n, wire, fetch)
			if e != nil || f != nil || x != y || !bytes.Equal(a, b) || !bytes.Equal(b, raw[start:start+n]) {
				t.Fatal(i, e, f, x, y)
			}
		}
		frame := p.frameAt(p.frameCount() / 2)
		bad := func(h [32]byte) ([]byte, error) {
			a, e := fetch(h)
			if h == frame.Program && e == nil {
				a = bytes.Clone(a)
				a[0] ^= 1
			}
			return a, e
		}
		if _, _, e := tiny.read(p.index.HeaderLen+frame.Start/8, 1, wire, bad); e == nil {
			t.Fatal("bad frame accepted")
		}
		negatives := *p
		negatives.index.Frames = append([]translateFrame(nil), p.index.Frames...)
		negatives.index.Frames[0].Raw = false
		if negatives.compactRawFrames() {
			t.Fatal("translated frame state should be retained")
		}
		t.Logf("MA444 frames=%d typed_frame_slice_B=%d compact_frame_slice_B=%d", p.frameCount(),
			unsafe.Sizeof(translateFrame{})*uintptr(cap(p.index.Frames)), unsafe.Sizeof(translateRawFrame{})*uintptr(cap(tiny.rawFrames)))
	}
	raw, src, _, id := ma429Rep(t)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(8 << 20)}
	verified, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	c := &repCall{Rep: verified, ID: id, env: env}
	baseline, oldCharge, e := translateParseBinding(c, true)
	if e != nil {
		t.Fatal(e)
	}
	p, e := translateReadPlan(c)
	if e != nil || p.rawFrames == nil {
		t.Fatal("not resident compact cache", e)
	}
	entry := env.Cache.derived[id]
	if entry.v != p || entry.cost >= oldCharge || p.frameCount() != baseline.frameCount() {
		t.Fatal("wrong cache accounting", entry.cost, oldCharge)
	}
	var out bytes.Buffer
	if e := deflateTranslateRead(c, 0, int64(len(raw)), &out); e != nil || sha256.Sum256(out.Bytes()) != sha256.Sum256(raw) {
		t.Fatal("full native output check", e)
	}
	t.Logf("MA444 native raw binding accounting B %d -> %d; 8 MiB cache admits compact entry", oldCharge, entry.cost)
}
func BenchmarkMA444CompactRawTranslationFrames(b *testing.B) {
	p, raw, wire, fetch := ma428Fixture(b, true)
	tiny := *p
	if !tiny.compactRawFrames() {
		b.Fatal("fixture")
	}
	for _, l := range []struct {
		name string
		plan *deflateTranslatePlan
	}{{"typed", p}, {"compact", &tiny}} {
		for _, where := range []struct {
			name string
			n    int
		}{{"range4k", 4096}, {"whole", len(raw)}} {
			b.Run(where.name+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					off := 0
					if where.n < len(raw) {
						off = i * 27691 % (len(raw) - where.n + 1)
						i++
					}
					got, _, e := l.plan.read(off, where.n, wire, fetch)
					if e != nil || len(got) != where.n {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
