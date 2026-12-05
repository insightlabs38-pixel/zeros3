package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestMA71FrameProof(t *testing.T) {
	x := m71Synthetic(t, 512)
	p := *x.plan
	p.index.Frames = append([]translateFrame(nil), p.index.Frames...)
	frame := len(p.index.Frames) / 2
	f := p.index.Frames[frame]
	// An internally consistent CAS member with a mismatching target frame
	// proof must be rejected even though only a small range was requested.
	p.index.Frames[frame].Sum[4] ^= 1
	j, e := json.Marshal(&p.index)
	m71OK(t, e)
	wire := binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset))
	wire = append(wire, p.mode)
	wire = append(wire, xdDeflate(j, packPriceLevel)...)
	r := *x.call.Rep
	r.Recipe = wire
	enc, e := r.marshal()
	m71OK(t, e)
	c, e := x.call.env.open(x.store.add(enc))
	m71OK(t, e)
	a := int64(x.plan.index.HeaderLen + (f.Start+7)/8)
	var w bytes.Buffer
	e = deflateTranslateRead(c, a, 7, &w)
	if !errors.Is(e, errDeflateTranslate) || w.Len() != 0 {
		t.Fatalf("failed independent frame proof: %v %d", e, w.Len())
	}
	if sha256.Sum256(x.target) == p.index.Frames[frame].Sum {
		t.Fatal("fixture invalid")
	}
}

func BenchmarkMA71GeometryOnly(b *testing.B) {
	for _, n := range []int{128, 1024, 3072} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			x := m71Synthetic(b, n)
			a := len(x.target) - 128
			fetch := func(id [32]byte) ([]byte, error) {
				if d, ok := x.store.p[id]; ok {
					return d, nil
				}
				return nil, errRepMissing
			}
			b.ReportAllocs()
			for b.Loop() {
				out, _, e := x.plan.read(a, 7, len(x.call.Rep.Recipe), fetch)
				if e != nil || !bytes.Equal(out, x.target[a:a+7]) {
					b.Fatal(e)
				}
			}
		})
	}
}

func m71Detached(t testing.TB) []detachedDeflateInput {
	t.Helper()
	b, e := m71Corpus("log")
	m71OK(t, e)
	b = b[:384<<10]
	var out []detachedDeflateInput
	for i := 0; i < 3; i++ {
		if i > 0 {
			for off := 7307 * i; off < len(b); off += 49211 {
				b[off] ^= byte(i + 5)
			}
		}
		gz := m71Gzip(t, b, 32<<10)
		m := manifestV1{ManifestUUID: fmt.Sprintf("audit-%d", i), TotalLength: int64(len(gz)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(gz))}
		out = append(out, detachedDeflateInput{manifest: m, wire: gz})
	}
	return out
}
func TestMA71DetachedNative(t *testing.T) {
	in := m71Detached(t)
	res, e := prepareDetachedDeflate(t.Context(), in)
	m71OK(t, e)
	if len(res) != len(in) {
		t.Fatal("wrong detached count")
	}
	for i, z := range res {
		got, l, e := (&repEnv{Src: m71Readonly(z.records), Limits: repProdLimits}).reconstruct(z.root.Rep, io.Discard)
		m71OK(t, e)
		if got != int64(len(in[i].wire)) || l != sha256.Sum256(in[i].wire) {
			t.Fatalf("bad native detached proof in %d", i)
		}
		n := 0
		for _, b := range z.records {
			n += len(b)
		}
		t.Logf("detached version=%d id=%x records=%d logical_B=%d", i, z.root.Rep, len(z.records), n)
	}
}
func BenchmarkMA71DetachedNative(b *testing.B) {
	in := m71Detached(b)
	b.ReportAllocs()
	var entries int
	for b.Loop() {
		res, e := prepareDetachedDeflate(context.Background(), in)
		m71OK(b, e)
		entries = len(res)
	}
	b.ReportMetric(float64(entries), "versions")
}
