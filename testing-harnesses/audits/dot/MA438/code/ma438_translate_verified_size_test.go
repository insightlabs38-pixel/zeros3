package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestMA438TranslateVerifiedSize(t *testing.T) {
	raw, src, _, id := ma429Rep(t)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	r, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	c := &repCall{Rep: r, ID: id, env: env}
	a, ac, e := translateParseBinding(c, false)
	if e != nil {
		t.Fatal(e)
	}
	z, zc, e := translateParseBinding(c, true)
	if e != nil || ac != zc || a.sizes != nil || z.sizes != nil {
		t.Fatal("candidate changed canonical binding", ac, zc, e)
	}
	// A different object pointer, even with the claimed original ID, cannot borrow
	// the structural premise when no derived-plan hit exists for that ID.
	altered := *r
	altered.Members = append([]repMember(nil), r.Members...)
	dup := altered.Members[0]
	dup.Size++
	altered.Members = append(altered.Members, dup)
	alternate := sha256.Sum256([]byte("unbound alternate"))
	for _, rr := range []*repCall{{Rep: &altered, env: env}, {Rep: &altered, ID: alternate, env: env}, {Rep: &altered, ID: id, env: env}} {
		if _, e := translateReadPlan(rr); e == nil {
			t.Fatal("unproven duplicate sizing accepted")
		}
	}
	var out bytes.Buffer
	if e := deflateTranslateRead(c, 0, int64(len(raw)), &out); e != nil || !bytes.Equal(out.Bytes(), raw) {
		t.Fatal("auth exact", e)
	}
	t.Logf("MA438 %d authenticated ordered members, same decoded bytes and %d cache charge with or without redundant allocation", len(r.Members), ac)
}
func BenchmarkMA438TranslateVerifiedSize(b *testing.B) {
	_, src, _, id := ma429Rep(b)
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	r, e := env.loadRep(id)
	if e != nil {
		b.Fatal(e)
	}
	c := &repCall{Rep: r, ID: id, env: env}
	for _, l := range []struct {
		name    string
		checked bool
	}{{"validate-again", false}, {"validated", true}} {
		b.Run(l.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p, _, e := translateParseBinding(c, l.checked)
				if e != nil || p.sizes != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
