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
		x.applyOwned(g, es, true)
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
func TestNativeActiveGroupTight5520(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5520"))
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
	oldTarget := agTargetBytes
	agTargetBytes = 197000
	defer func() { agTargetBytes = oldTarget }()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			_ = s.Close()
		}
	}()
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
	fresh, e := agOpenGroup(s.agPath(seq), seq)
	if e != nil || !slices.Equal(fresh.ents, orig) || fresh.end != end || fresh.sealed {
		t.Fatal("actual candidate open", e)
	}
	fresh.f.Close()
	s.auth.ag.mu.Lock()
	e = s.agReloadLocked()
	s.auth.ag.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	after := s.auth.ag.groups[seq]
	if after == nil || !slices.Equal(after.ents, orig) || cap(after.ents) > len(orig)+64 {
		t.Fatal("actual reload exact capacity")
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
		c, ce, cs, cd := agScanRows(p, seq, agHeaderLen, true)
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
							r, _, _, _ = agScanRows(p, seq, agHeaderLen, true)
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
	shared, e := OpenStoreShared(dir)
	if e != nil {
		t.Fatal("shared reader", e)
	}
	defer func() {
		if shared != nil {
			shared.Close()
		}
	}()
	if e = shared.agRefresh(); e != nil {
		t.Fatal(e)
	}
	if shared.auth.ag.last != seq {
		t.Fatal("shared initial group", shared.auth.ag.last, seq)
	}
	if r, er := shared.authLoad(sha256.Sum256(bodies[0])); er != nil || r == nil {
		t.Fatal("shared initial pin", er)
	}
	// Reopen native store after group restoration, then publish more real
	// distinct source objects until a small seam forces rollover. Existing
	// full-group format and seal proof remain unchanged.
	for i := 0; i < 32 && sc.Scan(); i++ {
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
	if s.auth.ag.last <= seq || !s.auth.ag.groups[seq].sealed {
		t.Fatal("rollover was not exercised")
	}
	if e = shared.agRefresh(); e != nil {
		t.Fatal("shared refresh", e)
	}
	if shared.auth.ag.last != s.auth.ag.last || !shared.auth.ag.groups[seq].sealed {
		t.Fatal("shared tail did not advance")
	}
	if r, er := shared.authLoad(sha256.Sum256(bodies[len(bodies)-1])); er != nil || r == nil {
		t.Fatal("shared newly appended pin", er)
	}
	if e = shared.Close(); e != nil {
		t.Fatal(e)
	}
	shared = nil

	s.auth.ag.mu.Lock()
	e = s.agReloadLocked()
	s.auth.ag.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	if !s.auth.ag.groups[seq].sealed || s.auth.ag.groups[seq].ents != nil {
		t.Fatal("sealed reload retained rows")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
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
