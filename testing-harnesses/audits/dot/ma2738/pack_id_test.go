package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
)

func ma2738Info(i int, t tier) packInfo {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(i))
	h := sha256.Sum256(b[:])
	return packInfo{id: hex.EncodeToString(h[:]), tier: t}
}

func TestMA2738PackHintExact(t *testing.T) {
	st := &packState{packs: make([]packInfo, 65536), gone: make([]uint64, 1024)}
	for i := range st.packs {
		st.packs[i] = ma2738Info(i, tier(i%3))
		if i%13 == 0 {
			st.gone[i/64] |= 1 << uint(i%64)
		}
	}
	f := newPackIDPrefix(st.packs[:65000])
	st.packIDs = f
	for i, p := range st.packs {
		if i < f.rows && !f.maybe(p.id, p.tier) {
			t.Fatal("prefix false negative", i)
		}
		if i%97 != 0 {
			continue
		}
		if got := packIDAlreadyPresent(st, f, p); got != !st.isGone(uint32(i)) {
			t.Fatal("wrong exact identity", i, got)
		}
		if packIDAlreadyPresent(st, f, packInfo{id: p.id, tier: tier((i + 1) % 3)}) {
			t.Fatal("different tier accepted", i)
		}
	}
	n := 0
	for i := 65536; i < 85000; i++ {
		p := ma2738Info(i, tier(i%3))
		if f.maybe(p.id, p.tier) {
			n++
		}
		if packIDAlreadyPresent(st, f, p) {
			t.Fatal("absent identity accepted", i)
		}
	}
	t.Logf("MA2738 prefix=%d bits_bytes=%d absent=%d maybe=%d", f.rows, len(f.bits)*8, 85000-65536, n)
}

func TestMA2738PackHintTransitions(t *testing.T) {
	st := &packState{packs: make([]packInfo, packIDMinPacks+55)}
	for i := range st.packs {
		st.packs[i] = ma2738Info(i, tier(i%3))
	}
	p := ma2738Info(100000, tierHot)
	next, e := st.withPackF(p, nil, nil)
	mustOK(t, e)
	if next.packIDs == nil || next.packIDs.rows != len(st.packs) {
		t.Fatal("did not capture original prefix")
	}
	if st.packIDs != nil {
		t.Fatal("old snapshot mutated")
	}
	again, e := next.withPackF(p, nil, nil)
	mustOK(t, e)
	if again != next {
		t.Fatal("appended suffix id not found exactly")
	}
	old := next.packs[12]
	retired := next.withoutPacks([]int32{12})
	revived, e := retired.withPackF(old, nil, nil)
	mustOK(t, e)
	if len(revived.packs) != len(retired.packs)+1 || !revived.isGone(12) {
		t.Fatal("retired source was treated as active")
	}
	for i := 0; i < packIDMinTail+10; i++ {
		revived, e = revived.withPackF(ma2738Info(200000+i, tierCold), nil, nil)
		mustOK(t, e)
	}
	if revived.packIDs == next.packIDs || revived.packIDs.rows <= next.packIDs.rows {
		t.Fatal("suffix was not periodically rebound")
	}
	var s Store
	s.packSt.Store(revived)
	inside := revived.packs[21]
	newer := ma2738Info(500000, tierHot)
	mustOK(t, s.segReplaceInfo(inside.id, newer))
	replaced := s.packSnap()
	if replaced.packIDs != nil || !packIDAlreadyPresent(replaced, replaced.packIDs, newer) {
		t.Fatal("stale prefix accepted replacement")
	}
	if !packIDAlreadyPresent(revived, revived.packIDs, inside) {
		t.Fatal("older snapshot lost its exact ID")
	}
}

func TestMA2738NativeManyPackPublication(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	keep := make(map[[32]byte][]byte, packIDMinPacks+32)
	for i := range packIDMinPacks + 32 {
		b, e := s.newPackBuilder(tier(i%3), nil, 1)
		mustOK(t, e)
		// Deterministic real records, including variable digest/payload prefixes.
		v := b4Body(i, 128+i%17)
		k := sha256.Sum256(v)
		b.Add(k, v)
		p, en, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPackExact(tier(i%3), p, en, &b.sum)
		mustOK(t, e)
		keep[k] = v
	}
	ss := s.packSnap()
	if len(ss.packs) != len(keep) || ss.packIDs == nil {
		t.Fatal("large publishing path not active", len(ss.packs), len(keep))
	}
	dir := s.root
	mustOK(t, s.Close())
	after, e := OpenStore(dir)
	mustOK(t, e)
	defer after.Close()
	h := &packHandles{}
	defer h.close()
	for k, w := range keep {
		v, e := after.casReadH(k, nil, h)
		if e != nil || len(v) != len(w) || sha256.Sum256(v) != k {
			t.Fatal("record did not reopen", k, e)
		}
	}
	t.Logf("MA2738 native_packs=%d filtered_prefix=%d exact_reads=%d", len(ss.packs), ss.packIDs.rows, len(keep))
}

var ma2738Sink bool

func BenchmarkMA2738IdentityLookup(b *testing.B) {
	for _, n := range []int{4096, 32768, 65536} {
		st := &packState{packs: make([]packInfo, n)}
		for i := range st.packs {
			st.packs[i] = ma2738Info(i, tier(i%3))
		}
		f := newPackIDPrefix(st.packs[:n-128])
		var probes [256]packInfo
		for i := range probes {
			probes[i] = ma2738Info(n+i, tier(i%3))
			if i%10 == 0 {
				probes[i] = st.packs[(i*129)%n]
			}
		}
		for _, fast := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/fast_%v", n, fast), func(b *testing.B) {
				b.ReportAllocs()
				var cur *packIDPrefix
				if fast {
					cur = f
				}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					ma2738Sink = packIDAlreadyPresent(st, cur, probes[i&255])
				}
			})
		}
		b.Run(fmt.Sprintf("%d/build", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				ma2738Sink = newPackIDPrefix(st.packs).rows == n
			}
		})
	}
}
