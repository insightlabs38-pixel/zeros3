package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

func ma2740Publish(t *testing.T, s *Store, i int) [32]byte {
	t.Helper()
	level := tier(i % 3)
	v := b4Body(i, 128+i%17)
	k := sha256.Sum256(v)
	b, e := s.newPackBuilder(level, nil, 1)
	mustOK(t, e)
	b.Add(k, v)
	p, en, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPackExact(level, p, en, &b.sum)
	mustOK(t, e)
	return k
}

func TestMA2740Base(t *testing.T) {
	dir := os.Getenv("MA2740_BUILD")
	if dir == "" {
		t.Skip("fixture launcher only")
	}
	n, e := strconv.Atoi(os.Getenv("MA2740_N"))
	mustOK(t, e)
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	for i := 0; i < n; i++ {
		ma2740Publish(t, s, i)
	}
	if len(s.packSnap().packs) != n {
		t.Fatal("fixture source count", len(s.packSnap().packs), n)
	}
	mustOK(t, s.Close())
}

func TestMA2740FullPublication(t *testing.T) {
	source := os.Getenv("MA2740_FIXTURE")
	if source == "" {
		t.Skip("paired fixture launcher only")
	}
	n, e := strconv.Atoi(os.Getenv("MA2740_N"))
	mustOK(t, e)
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", source, dir).Run())
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	if len(s.packSnap().packs) != n {
		t.Fatal("reopened wrong base", len(s.packSnap().packs), n)
	}
	const items = 384
	costs := make([]int64, 0, items+items/8)
	checks := make(map[[32]byte]int, items)
	runtime.GC()
	var first, last runtime.MemStats
	runtime.ReadMemStats(&first)
	c0, start := df72CPU(), time.Now()
	for i := 0; i < items; i++ {
		tick := time.Now()
		k := ma2740Publish(t, s, n+i)
		costs = append(costs, time.Since(tick).Nanoseconds())
		checks[k] = 128 + (n+i)%17
		if i%8 == 0 {
			tick = time.Now()
			again := ma2740Publish(t, s, n+i)
			costs = append(costs, time.Since(tick).Nanoseconds())
			if k != again {
				t.Fatal("repeat did not address same content")
			}
		}
	}
	wall, cpu := time.Since(start), df72CPU()-c0
	runtime.ReadMemStats(&last)
	firstNS := costs[0]
	maxNS := slices.Max(costs)
	slices.Sort(costs)
	p95 := costs[(len(costs)-1)*95/100]
	for i := 0; i < 128; i++ {
		j := (i * 9941) % n
		v := b4Body(j, 128+j%17)
		checks[sha256.Sum256(v)] = len(v)
	}
	if len(s.packSnap().packs) != n+items {
		t.Fatal("duplicate identities published twice", len(s.packSnap().packs))
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	pp := re.packSnap().packs
	if len(pp) != n+items {
		t.Fatal("wrong pack count after reopen")
	}
	h := sha256.New()
	ids := make([]string, 0, len(pp))
	for _, p := range pp {
		ids = append(ids, p.tier.String()+"/"+p.id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		io.WriteString(h, id)
		io.WriteString(h, "\n")
	}
	seed := hex.EncodeToString(h.Sum(nil))
	ph := &packHandles{}
	defer ph.close()
	for k, m := range checks {
		v, e := re.casReadH(k, nil, ph)
		if e != nil || len(v) != m || sha256.Sum256(v) != k {
			t.Fatal("published chunk changed", k, e)
		}
	}
	t.Logf("MA2740 n=%d arm=%s pair=%s elapsed_ns=%d cpu_ns=%d first_ns=%d p95_ns=%d max_ns=%d alloc=%d packs=%d checks=%d sha256=%s",
		n, os.Getenv("MA2740_ARM"), os.Getenv("MA2740_PAIR"), wall.Nanoseconds(), cpu.Nanoseconds(),
		firstNS, p95, maxNS, last.TotalAlloc-first.TotalAlloc, len(pp), len(checks), seed)
}
