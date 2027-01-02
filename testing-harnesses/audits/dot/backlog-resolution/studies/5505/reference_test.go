package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

const slab5505 = 128

func scanSlab5505(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	var slabs [][]agEnt
	var curr []agEnt
	nEnt := 0
	push := func(x agEnt) {
		if len(curr) == cap(curr) {
			if len(curr) > 0 {
				slabs = append(slabs, curr)
			}
			curr = make([]agEnt, 0, slab5505)
		}
		curr = append(curr, x)
		nEnt++
	}
	finish := func(off int64, seal bool) ([]agEnt, int64, bool, []string) {
		if nEnt == 0 {
			return nil, off, seal, damaged
		}
		v := make([]agEnt, nEnt)
		at := 0
		for _, s := range slabs {
			at += copy(v[at:], s)
		}
		copy(v[at:], curr)
		return v, off, seal, damaged
	}
	off := from
	for off < int64(len(b)) {
		kind, p, n, ok := agParse(b[off:])
		if !ok {
			next := int64(-1)
			for i := off + 1; i < int64(len(b)); {
				j := bytes.Index(b[i:], []byte(agFrameMagic))
				if j < 0 {
					break
				}
				if _, _, _, ok := agParse(b[i+int64(j):]); ok {
					next = i + int64(j)
					break
				}
				i += int64(j) + 1
			}
			if next < 0 {
				return finish(off, false)
			}
			damaged = append(damaged, fmt.Sprintf("group %016x bytes %d-%d", seq, off, next))
			off = next
			continue
		}
		if kind == agSealFrame {
			return finish(off+n, true)
		}
		push(agEnt{agFrameSHA(kind, p), agLoc{seq, off, n, kind}})
		off += n
	}
	return finish(off, false)
}
func rebuild5505(es []agEnt, seq uint64, old []agEnt, transfer bool) (*agLog, *agGroup) {
	x := &agLog{groups: map[uint64]*agGroup{}, win: map[[32]byte]agSlot{}, wide: map[[32]byte]agLoc{}, older: map[[32]byte][]uint64{}}
	if len(old) > 0 {
		g := &agGroup{seq: seq - 1, sealed: true}
		x.groups[g.seq] = g
		x.apply(g, old)
	}
	g := &agGroup{seq: seq}
	x.groups[seq] = g
	if transfer {
		// apply() is literally shared; a temporary sealed flag solely suppresses its
		// append when the exact owned backing is already available.
		g.sealed = true
		x.apply(g, es)
		g.sealed = false
		g.ents = es
	} else {
		x.apply(g, es)
	}
	return x, g
}
func equalLog5505(a, b *agLog, ga, gb *agGroup) bool {
	if a.decided() != b.decided() || len(a.older) != len(b.older) || ga.live != gb.live || !slices.Equal(ga.ents, gb.ents) {
		return false
	}
	all := true
	a.each(func(k [32]byte, loc agLoc) {
		v, ok := b.get(k)
		if !ok || v != loc || !slices.Equal(a.older[k], b.older[k]) {
			all = false
		}
	})
	for k, g := range a.groups {
		if h := b.groups[k]; h == nil || h.live != g.live {
			return false
		}
	}
	return all
}
func TestNativeActiveGroupTight5505(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5505"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("actual"); e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 8192), 4<<20)
	var bodies [][]byte
	seen := map[[32]byte]bool{}
	for sc.Scan() && len(bodies) < 2048 {
		p := bytes.Clone(sc.Bytes())
		h := sha256.Sum256(p)
		if seen[h] {
			continue
		}
		seen[h] = true
		key := fmt.Sprintf("p%05d", len(bodies))
		if _, e = s.PutObject("actual", key, p, "application/json", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("actual", key)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.authEnsurePin(&authObj{sha: h, man: m, bucket: "actual", key: key}); e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, p)
	}
	if e = sc.Err(); e != nil || len(bodies) != 2048 {
		t.Fatal(len(bodies), e)
	}
	if e = s.agRefresh(); e != nil {
		t.Fatal(e)
	}
	g := s.auth.ag.groups[s.auth.ag.last]
	if g == nil || g.sealed || len(g.ents) < 256 {
		t.Fatal("need active group", g)
	}
	seq := g.seq
	b, e := os.ReadFile(s.agPath(seq))
	if e != nil {
		t.Fatal(e)
	}
	orig, end, seal, damage := agScan(b, seq, agHeaderLen)
	if seal || len(damage) != 0 || end != int64(len(b)) || !slices.Equal(orig, g.ents) {
		t.Fatal("native active capture", len(orig), end, seal, damage)
	}
	// These non-installing copies preserve genuine native frame bytes; appended
	// tombs and seal bytes below are controls, not a modified store.
	controls := map[string][]byte{"actual": b}
	for _, k := range []int{16, 64, 256, 1024} {
		if k < len(orig) {
			controls[fmt.Sprint("prefix", k)] = b[:orig[k].loc.off]
		}
	}
	controls["torn"] = b[:len(b)-7]
	corrupt := bytes.Clone(b)
	off := orig[len(orig)/2].loc.off
	corrupt[off+9] ^= 1
	controls["damaged"] = corrupt
	mixed := bytes.Clone(b)
	for i := 0; i < min(64, len(orig)); i++ {
		mixed = append(mixed, agTomb(orig[i].sha, 2)...)
	}
	controls["tombs"] = mixed
	controls["seal"] = append(bytes.Clone(b), agFrame(agSealFrame, agSealPayload(orig))...)
	var names []string
	for k := range controls {
		names = append(names, k)
	}
	slices.Sort(names)
	shadow := []agEnt{}
	for i := 0; i < min(25, len(orig)); i++ {
		x := orig[i]
		x.loc.seq = seq - 1
		shadow = append(shadow, x)
	}
	for _, name := range names {
		p := controls[name]
		a, ae, as, ad := agScan(p, seq, agHeaderLen)
		c, ce, cs, cd := scanSlab5505(p, seq, agHeaderLen)
		if ae != ce || as != cs || !slices.Equal(ad, cd) || !slices.Equal(a, c) {
			t.Fatal("scan disagreement", name)
		}
		al, ag := rebuild5505(a, seq, shadow, false)
		cl, cg := rebuild5505(c, seq, shadow, true)
		if !equalLog5505(al, cl, ag, cg) || cap(cg.ents) > cap(ag.ents) {
			t.Fatal("resident mismatch", name, cap(ag.ents), cap(cg.ents))
		}
		for _, which := range []string{"scan", "rebuild"} {
			for rep := 0; rep < 4; rep++ {
				for pass := 0; pass < 2; pass++ {
					variant := (rep + pass) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					st := time.Now()
					for i := 0; i < 12; i++ {
						var r []agEnt
						if variant == 0 {
							r, _, _, _ = agScan(p, seq, agHeaderLen)
						} else {
							r, _, _, _ = scanSlab5505(p, seq, agHeaderLen)
						}
						if which == "rebuild" {
							x, g := rebuild5505(r, seq, shadow, variant == 1)
							runtime.KeepAlive(x)
							runtime.KeepAlive(g)
						} else {
							runtime.KeepAlive(r)
						}
					}
					elapsed := time.Since(st) / 12
					runtime.ReadMemStats(&m1)
					t.Logf("%s %s rep%d variant%d bytes%d entries%d retained%d/%d ns%d alloc%d", name, which, rep, variant, len(p), len(a), cap(ag.ents), cap(cg.ents), elapsed.Nanoseconds(), (m1.TotalAlloc-m0.TotalAlloc)/12)
				}
			}
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	vr, ve := s.Verify(true)
	if ve != nil || !vr.OK() {
		t.Fatal("native deep verify", ve, vr)
	}
	for i := 0; i < len(bodies); i += 23 {
		r, er := s.authLoad(sha256.Sum256(bodies[i]))
		if er != nil || r == nil {
			t.Fatal("native pin reopen", i, er)
		}
		if _, _, er = s.authProve(r, 1); er != nil {
			t.Fatal("native pin proof", i, er)
		}
		_, p, e := s.GetObject("actual", fmt.Sprintf("p%05d", i))
		if e != nil || !bytes.Equal(p, bodies[i]) {
			t.Fatal("native reopen", i, e)
		}
	}
}
