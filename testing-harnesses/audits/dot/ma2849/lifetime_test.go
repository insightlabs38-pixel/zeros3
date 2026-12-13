package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
)

func ma2849AppendInfo(i int) packInfo {
	return packInfo{id: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("appended-%d", i)))), tier: tier(i % 3)}
}

func TestMA2849SiblingsAndReplace(t *testing.T) {
	s := ma2848Fixture(5000)
	warm, err := s.withPack(ma2849AppendInfo(0), nil)
	mustOK(t, err)
	before := len(warm.packs)
	one, two := ma2849AppendInfo(1), ma2849AppendInfo(2)
	var branches [2]*packState
	var errors [2]error
	var wg sync.WaitGroup
	for i, p := range []packInfo{one, two} {
		wg.Add(1)
		go func() { defer wg.Done(); branches[i], errors[i] = warm.withPack(p, nil) }()
	}
	wg.Wait()
	for i, p := range []packInfo{one, two} {
		mustOK(t, errors[i])
		if len(branches[i].packs) != before+1 || branches[i].packs[before].id != p.id || len(warm.packs) != before {
			t.Fatal("snapshot fork damaged")
		}
		old, err := branches[i].withPack(p, nil)
		mustOK(t, err)
		if old != branches[i] {
			t.Fatal("matching live descriptor was not reused")
		}
	}
	a := branches[0].withoutPacks([]int32{int32(before)})
	revived, err := a.withPack(one, nil)
	mustOK(t, err)
	if len(revived.packs) != len(a.packs)+1 || !a.isGone(uint32(before)) {
		t.Fatal("retired descriptor blocked new publication")
	}
	// Replacement path constructs a new descriptor array without reusing
	// the optional column; the next lookup must fall back before rebuilding.
	p := append([]packInfo(nil), revived.packs...)
	p[len(p)-1] = ma2849AppendInfo(3)
	replaced := &packState{packs: p, levels: revived.levels, gone: revived.gone}
	unchanged, err := replaced.withPack(p[len(p)-1], nil)
	mustOK(t, err)
	if unchanged != replaced {
		t.Fatal("stale descriptor was reused after replacement")
	}
}

func TestMA2849PublicationSequence(t *testing.T) {
	n := 0
	switch os.Getenv("MA2849_SHAPE") {
	case "mid":
		n = 4096
	case "dense":
		n = 65536
	default:
		t.Skip("shaped append diagnostic")
	}
	s := ma2848Fixture(n)
	const attempts = 256
	var infos [attempts]packInfo
	var entries [attempts]packEntry
	var want [attempts]bool
	for i := range infos {
		info := ma2849AppendInfo(i)
		if i%4 == 1 {
			info = s.packs[1+(i*13)%(n-2)]
		}
		infos[i] = info
		want[i] = ma2848Stock(s, ma2848Key{info.tier, info.id})
		entries[i] = packEntry{sha: sha256.Sum256([]byte(fmt.Sprint("chunk-", i))), off: 60, stored: 64, logical: 64}
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := df72CPU()
	live := s
	added := 0
	for i, info := range infos {
		next, e := live.withPack(info, entries[i:i+1])
		if e != nil || (next == live) != want[i] {
			t.Fatalf("append membership mismatch %d: %v", i, e)
		}
		if next != live {
			added++
		}
		live = next
	}
	cpu := df72CPU() - start
	runtime.ReadMemStats(&b)
	if len(s.packs) != n || len(live.packs) != n+added {
		t.Fatal("snapshot size changed")
	}
	for i, w := range want {
		if !w {
			r := live.best(&entries[i].sha)
			if r == nil {
				t.Fatal("appended digest was not indexed", i)
			}
		}
	}
	t.Logf("MA2849 shape=%s arm=%s pair=%s rows=%d attempts=%d added=%d cpu=%d alloc=%d",
		os.Getenv("MA2849_SHAPE"), os.Getenv("MA2849_MODE"), os.Getenv("MA2849_PAIR"), n, attempts, added, cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
}
