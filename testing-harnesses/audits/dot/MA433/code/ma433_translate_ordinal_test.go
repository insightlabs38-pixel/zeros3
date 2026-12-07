package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestMA433TranslatedOrdinalFallback(t *testing.T) {
	raw, src, r, id := ma429Rep(t)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	c := &repCall{Rep: r, ID: id, env: env}
	ordered, e := translateReadPlan(c)
	if e != nil || ordered.sizes != nil {
		t.Fatal("canonical binding retained map", e)
	}
	mix := *r
	mix.Members = append([]repMember(nil), r.Members...)
	a, z := 2, len(mix.Members)-4
	mix.Members[a], mix.Members[z] = mix.Members[z], mix.Members[a]
	wire, e := mix.marshal()
	if e != nil {
		t.Fatal(e)
	}
	other := &repCall{Rep: &mix, ID: sha256.Sum256(wire), env: env}
	unusual, e := translateReadPlan(other)
	if e != nil || unusual.sizes == nil {
		t.Fatal("noncanonical order lost existing hash map fallback", e)
	}
	for _, ref := range []*repCall{c, other} {
		for i := 0; i <= 170; i++ {
			off, n := 0, len(raw)
			if i > 0 {
				off = i * 7919 % (len(raw) - 4096)
				n = 4096
			}
			var got bytes.Buffer
			c := *ref
			if e := deflateTranslateRead(&c, int64(off), int64(n), &got); e != nil || !bytes.Equal(got.Bytes(), raw[off:off+n]) {
				t.Fatal(i, e)
			}
		}
	}
	t.Logf("MA433 authenticated ordered directory drops the map; disordered native read retains fallback; %d members and 342 whole/partial comparisons exact", len(r.Members))
}
