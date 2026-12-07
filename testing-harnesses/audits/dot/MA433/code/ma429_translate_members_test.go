package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"sync"
	"testing"
)

type ma429Source func([32]byte) ([]byte, error)

func (s ma429Source) Size(id [32]byte) (int64, error) { p, e := s(id); return int64(len(p)), e }
func (s ma429Source) ReadAt(id [32]byte, b []byte, off int64) (int, error) {
	p, e := s(id)
	if e != nil {
		return 0, e
	}
	if off < 0 || off >= int64(len(p)) {
		return 0, io.EOF
	}
	n := copy(b, p[off:])
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
func ma429Rep(t testing.TB) ([]byte, ma429Source, *repObject, [32]byte) {
	t.Helper()
	p, raw, _, fetch := ma428Fixture(t, true)
	jsonBytes, e := json.Marshal(p.index)
	if e != nil {
		t.Fatal(e)
	}
	rec := append(binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset)), p.mode)
	rec = append(rec, xdDeflate(jsonBytes, packPriceLevel)...)
	r := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(raw)), Recipe: rec}
	for i, h := range p.index.Sources {
		r.Members = append(r.Members, repMember{Role: repStored, SHA: h, Size: int64(p.index.SourceSizes[i])})
	}
	for _, f := range p.index.Frames {
		p, e := fetch(f.Program)
		if e != nil {
			t.Fatal(e)
		}
		r.Members = append(r.Members, repMember{Role: repStored, SHA: f.Program, Size: int64(len(p))})
	}
	wire, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(wire)
	src := ma429Source(func(h [32]byte) ([]byte, error) {
		if h == id {
			return wire, nil
		}
		return fetch(h)
	})
	return raw, src, r, id
}
func TestMA429TranslateMemberBinding(t *testing.T) {
	raw, src, r, id := ma429Rep(t)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	verified, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []*repCall{{Rep: verified, ID: id, env: env}, {Rep: verified, env: env}} {
		if e := (deflateTranslateDecoder{}).Expand(c, nil); e != nil {
			t.Fatal(e)
		}
		var got bytes.Buffer
		if e := deflateTranslateRead(c, 0, int64(len(raw)), &got); e != nil || !bytes.Equal(got.Bytes(), raw) {
			t.Fatal("whole", e)
		}
	}
	a, e := translateReadPlan(&repCall{Rep: verified, ID: id, env: env})
	b, f := translateReadPlan(&repCall{Rep: verified, ID: id, env: env})
	if e != nil || f != nil || a != b {
		t.Fatal("expected immutable warm plan", e, f)
	}
	var wg sync.WaitGroup
	for lane := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 32 {
				p := int64(((lane*32 + i) * 28477) % (len(raw) - 4096))
				var got bytes.Buffer
				c := repCall{Rep: verified, ID: id, env: env}
				if e := deflateTranslateRead(&c, p, 4096, &got); e != nil || !bytes.Equal(got.Bytes(), raw[p:p+4096]) {
					t.Error("concurrent ranged replay", p, e)
				}
			}
		}()
	}
	wg.Wait()
	for _, mutate := range []func(*repObject){
		func(r *repObject) { r.Members[0].Role = repBody },
		func(r *repObject) { r.Members[0].Size = 0 },
		func(r *repObject) { m := r.Members[0]; m.Size++; r.Members = append(r.Members, m) },
	} {
		lane := *r
		lane.Members = append([]repMember(nil), r.Members...)
		mutate(&lane)
		// Fresh digest and a cache-disabled equivalent both reject invalid tables on inspection.
		wire, _ := lane.marshal()
		alt := sha256.Sum256(wire)
		if alt == id {
			t.Fatal("test ID collision")
		}
		for _, candidate := range [][32]byte{alt, {}} {
			if _, e := translateReadPlan(&repCall{Rep: &lane, ID: candidate, env: env}); e == nil {
				t.Fatal("bad table accepted")
			}
			if env.Cache.getDerived(candidate) != nil {
				t.Fatal("bad table cached")
			}
		}
	}
	t.Logf("MA429 authenticated rep with %d members: whole and 256 concurrent 4KiB ranges exact", len(r.Members))
}
func BenchmarkMA429TranslateMembers(b *testing.B) {
	data, src, r, id := ma429Rep(b)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	warm, e := translateReadPlan(&repCall{Rep: r, ID: id, env: env})
	if e != nil {
		b.Fatal(e)
	}
	for _, reuse := range []bool{false, true} {
		name := "rebuild-members-only"
		if reuse {
			name = "reuse-binding"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				c := repCall{Rep: r, ID: id, env: env}
				p := warm
				if reuse {
					p, e = translateReadPlan(&c)
					if e != nil {
						b.Fatal(e)
					}
				} else {
					sizes := make(map[[32]byte]int64, len(r.Members))
					for _, m := range r.Members {
						if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax {
							b.Fatal("fixture")
						}
						if prior, ok := sizes[m.SHA]; ok && prior != m.Size {
							b.Fatal("fixture conflict")
						}
						sizes[m.SHA] = m.Size
					}
					p = &translateReadBinding{warm.deflateTranslatePlan, sizes}
				}
				a := (i * 9979) % (len(data) - 4096)
				got, _, e := p.read(a, 4096, len(r.Recipe), func(h [32]byte) ([]byte, error) {
					if p.sizes != nil {
						return c.getExact(h, p.sizes[h])
					}
					size, err := c.env.Src.Size(h)
					if err != nil {
						return nil, err
					}
					return c.getExact(h, size)
				})
				if e != nil || len(got) != 4096 {
					b.Fatal(e)
				}
			}
		})
	}
}
