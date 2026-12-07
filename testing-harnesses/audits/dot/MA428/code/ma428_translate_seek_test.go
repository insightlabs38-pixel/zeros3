package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math/rand"
	"testing"
)

func ma428Fixture(t testing.TB, many bool) (*deflateTranslatePlan, []byte, int, func([32]byte) ([]byte, error)) {
	t.Helper()
	rng := rand.New(rand.NewSource(428))
	objects := map[[32]byte][]byte{}
	emit := func(b []byte) [32]byte { h := sha256.Sum256(b); objects[h] = bytes.Clone(b); return h }
	var raw, wire []byte
	if many {
		data := make([]byte, 1024*1291)
		_, _ = rng.Read(data)
		var gz bytes.Buffer
		w := gzip.NewWriter(&gz)
		for i := 0; i < len(data); i += 1291 {
			if _, e := w.Write(data[i : i+1291]); e != nil {
				t.Fatal(e)
			}
			if e := w.Flush(); e != nil {
				t.Fatal(e)
			}
		}
		if e := w.Close(); e != nil {
			t.Fatal(e)
		}
		raw = gz.Bytes()
		var parts []repMember
		for i := 0; i < len(raw); i += 8192 {
			b := raw[i:min(i+8192, len(raw))]
			parts = append(parts, repMember{Role: repStored, SHA: emit(b), Size: int64(len(b))})
		}
		var e error
		wire, _, _, e = compileDeflateTranslation(context.Background(), raw, raw, "direct", parts, emit)
		if e != nil {
			t.Fatal(e)
		}
	} else {
		// Deliberately share bytes across frame boundaries; the bit masks and pad must OR exactly.
		header := []byte{31, 139, 8, 0, 0, 0, 0, 0, 0, 255}
		body := []byte{0x97, 0x72, 0x81, 0x2a}
		tail := make([]byte, 8)
		raw = append(append(bytes.Clone(header), body...), tail...)
		m := translateIndex{BaseSize: len(raw), Size: len(raw), DeflateLen: len(body), HeaderLen: 10,
			Header: header, Trailer: tail, Root: sha256.Sum256(raw), Sources: [][32]byte{emit(raw)}, SourceSizes: []int{len(raw)}, Pad: 3, Tail: 1}
		start := 0
		for _, end := range []int{2, 5, 7, 10, 16, 17, 29} {
			pp := translateRawBlock(body, start, end)
			m.Frames = append(m.Frames, translateFrame{Start: start, End: end, Raw: true, Program: emit(pp), Sum: sha256.Sum256(pp)})
			start = end
		}
		data, e := json.Marshal(m)
		if e != nil {
			t.Fatal(e)
		}
		wire = append([]byte{10, 0, 0, 0, 0}, xdDeflate(data, 1)...)
	}
	p, e := parseDeflateTranslate(wire)
	if e != nil {
		t.Fatal(e)
	}
	if many && len(p.index.Frames) < 1000 {
		t.Fatal("fixture unexpectedly small", len(p.index.Frames))
	}
	return p, raw, len(wire), func(h [32]byte) ([]byte, error) {
		b, ok := objects[h]
		if !ok {
			return nil, errors.New("missing test program")
		}
		return b, nil
	}
}

func TestMA428NativeTranslateSeek(t *testing.T) {
	for _, many := range []bool{false, true} {
		p, raw, wire, fetch := ma428Fixture(t, many)
		old := *p
		old.validatedFrames = false
		rr := rand.New(rand.NewSource(83))
		check := func(start, n int) {
			t.Helper()
			a, x, e := old.read(start, n, wire, fetch)
			b, y, f := p.read(start, n, wire, fetch)
			if e != nil || f != nil || x != y || !bytes.Equal(a, b) || !bytes.Equal(b, raw[start:start+n]) {
				t.Fatal(many, start, n, x, y, e, f)
			}
		}
		check(0, len(raw))
		for i := 0; i <= len(raw) && i <= 32; i++ {
			for j := 0; j <= min(7, len(raw)-i); j++ {
				check(i, j)
			}
		}
		for i := range 180 {
			a := rr.Intn(len(raw) + 1)
			n := min(len(raw)-a, []int{0, 1, 4, 4096, 65536}[i%5])
			check(a, n)
		}
		frame := p.index.Frames[len(p.index.Frames)/2]
		bad := func(h [32]byte) ([]byte, error) {
			x, e := fetch(h)
			if h == frame.Program && e == nil {
				x = bytes.Clone(x)
				x[0] ^= 1
			}
			return x, e
		}
		for _, v := range []*deflateTranslatePlan{&old, p} {
			if _, _, e := v.read(p.index.HeaderLen+frame.Start/8, 1, wire, bad); e == nil {
				t.Fatal("bad frame accepted")
			}
			ctx, end := context.WithCancel(context.Background())
			end()
			if _, _, e := v.readContext(ctx, p.index.HeaderLen+frame.Start/8, 1, wire, fetch); e != context.Canceled {
				t.Fatal("cancellation changed", e)
			}
		}
		t.Logf("MA428 real_gzip=%t frames=%d payload=%d wire=%d whole/random/seam/silent-corruption/cancel exact", many, len(p.index.Frames), len(raw), wire)
	}
}

func BenchmarkMA428NativeTranslateSeek(b *testing.B) {
	p, raw, wire, fetch := ma428Fixture(b, true)
	old := *p
	old.validatedFrames = false
	for _, lane := range []struct {
		name string
		plan *deflateTranslatePlan
	}{{"linear", &old}, {"seek", p}} {
		for _, row := range []struct {
			name string
			n    int
		}{{"header", 0}, {"range4k", 4096}, {"range64k", 65536}, {"whole", len(raw)}} {
			b.Run(row.name+"/"+lane.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					n := row.n
					a := 0
					if n == 0 {
						n = 8
					} else if n < len(raw) {
						a = (i * 9979) % (len(raw) - n + 1)
					}
					out, _, e := lane.plan.read(a, n, wire, fetch)
					if e != nil || len(out) != n {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
