package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"slices"
	"testing"
)

func generated72(b []byte, id uint16) []repIXSec {
	s := repIXSec{Type: id, Off: 0, End: len(b)}
	for i := 0; i < len(b); i += 256 {
		s.Items = append(s.Items, i)
		h := sha256.Sum256(b[i:min(i+256, len(b))])
		s.Hash = append(s.Hash, binary.LittleEndian.Uint64(h[:]))
	}
	return []repIXSec{s}
}
func TestLR72AnchorControls(t *testing.T) {
	r := rand.New(rand.NewPCG(72, 400))
	raw := make([]byte, 1<<16)
	for i := range raw {
		raw[i] = byte(r.Uint32())
	}
	obs := generated72(raw, 320)
	var prev before72
	var st stats72
	initial, e := planner72(t, policy72{target: 4096}, nil, &prev, &st)(bytes.NewReader(raw), obs)
	if e != nil || len(initial) == 0 {
		t.Fatal(e)
	}
	for _, p := range policyList72() {
		cur := new(before72)
		var m stats72
		q, e := planner72(t, p, &prev, cur, &m)(bytes.NewReader(raw), obs)
		if e != nil || q[len(q)-1] != len(raw) {
			t.Fatal(p, e)
		}
		if p.target == 0 && p.fixed == 0 && !p.floor {
			if m.reuseN < 2 || m.reuseB < len(raw)/2 {
				t.Fatal(p, "missing identical reuse", m)
			}
		}
		t.Logf("ANCHOR72\tidentical\t%s\t%d\t%d", p.name, m.reuseN, m.reuseB)
	}
	cut := make([]byte, 0, len(raw)+512)
	cut = append(cut, raw[:1<<15]...)
	cut = append(cut, bytes.Repeat([]byte{'q'}, 512)...)
	cut = append(cut, raw[1<<15:]...)
	moved := generated72(cut, 320)
	for _, p := range []policy72{{name: "typed", typed: true}, {name: "weighted", weighted: true, typed: true}} {
		var cur before72
		var m stats72
		q, e := planner72(t, p, &prev, &cur, &m)(bytes.NewReader(cut), moved)
		if e != nil || !sortCut72(q, len(cut)) || m.reuseB < len(raw)/2 {
			t.Fatal(p, e, m)
		}
		t.Logf("ANCHOR72\tinsert\t%s\t%d\t%d", p.name, m.reuseN, m.reuseB)
	}
	moved = generated72(raw, 320)
	for i := range moved[0].Hash {
		moved[0].Hash[i] ^= 1
	}
	for _, p := range []policy72{{name: "payload"}, {name: "typed", typed: true}} {
		var cur before72
		var m stats72
		q, e := planner72(t, p, &prev, &cur, &m)(bytes.NewReader(raw), moved)
		if e != nil || !sortCut72(q, len(raw)) {
			t.Fatal(p, e)
		}
		if p.typed && (m.reuseN != 0 || m.atomReject == 0) {
			t.Fatal("changed reference hash reused", m)
		}
		if !p.typed && m.reuseN == 0 {
			t.Fatal("payload probe rejected matching bytes")
		}
		t.Logf("ANCHOR72\tchanged-refs\t%s\t%d\t%d", p.name, m.reuseN, m.atomReject)
	}
	differ := make([]byte, len(raw))
	for i := range differ {
		differ[i] = byte(r.Uint32())
	}
	s := generated72(differ, 320)
	b, e := repMCUnitCutAt(bytes.NewReader(differ), s, 4096)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []policy72{{name: "payload"}, {name: "weighted", typed: true, weighted: true}} {
		var c before72
		var m stats72
		q, e := planner72(t, p, &prev, &c, &m)(bytes.NewReader(differ), s)
		if e != nil || m.reuseN != 0 || !slices.Equal(b, q) {
			t.Fatal("no-prior-match baseline", p, e, m)
		}
	}
}
func sortCut72(x []int, n int) bool {
	p := 0
	for _, q := range x {
		if p >= q {
			return false
		}
		p = q
	}
	return p == n
}
