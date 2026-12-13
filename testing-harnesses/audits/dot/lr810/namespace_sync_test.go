package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type lr810Stage struct {
	staged, final string
	rank          tier
	hash          [32]byte
	proof         os.FileInfo
}

func lr810Create(t *testing.T, s *Store, list []lr810Stage, tiers int) (map[[32]byte][]byte, int) {
	t.Helper()
	want := map[[32]byte][]byte{}
	// Existing regular packs keep all old contents independent of the
	// experimental path. Also durably prepare the tier directories.
	for i := 0; i < tiers; i++ {
		v := b4Body(-100-i, 4096)
		k := sha256.Sum256(v)
		want[k] = v
		b, e := s.newPackBuilder(tier(i), nil, 1)
		mustOK(t, e)
		b.Add(k, v)
		p, rows, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPackExact(tier(i), p, rows, &b.sum)
		mustOK(t, e)
	}
	for i := range list {
		rank := tier(i % tiers)
		b, e := s.newPackBuilder(rank, nil, 3)
		mustOK(t, e)
		for j := 0; j < 3; j++ {
			v := b4Body(81000+i*19+j, 2048+(i*7+j*19)%3072)
			k := sha256.Sum256(v)
			b.Add(k, v)
			want[k] = v
		}
		p, en, e := b.Finish()
		mustOK(t, e)
		t.Cleanup(func() { _ = os.Remove(p) })
		proof, e := os.Stat(p)
		mustOK(t, e)
		checked, e := verifyPackExact(p, en, b.sum)
		mustOK(t, e)
		final := filepath.Join(tierPackDir(s.root, rank), checked.id+packFileSuffix)
		if _, e = os.Stat(final); !os.IsNotExist(e) {
			t.Fatal("expected new identity", final, e)
		}
		list[i] = lr810Stage{p, final, rank, b.sum, proof}
	}
	return want, tiers
}

func TestLR810NamespaceBarrierBatch(t *testing.T) {
	size, e := strconv.Atoi(os.Getenv("LR810_GROUP"))
	if e != nil {
		t.Skip("native comparison launcher only")
	}
	tiers, e := strconv.Atoi(os.Getenv("LR810_TIERS"))
	mustOK(t, e)
	if size <= 0 || tiers < 1 || tiers > 3 {
		t.Fatal("bad workload")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	list := make([]lr810Stage, 96)
	keep, anchors := lr810Create(t, s, list, tiers)
	sorted := slices.Clone(list)
	// Hold rename order fixed while varying only the sync grouping.
	slices.SortStableFunc(sorted, func(a, b lr810Stage) int { return int(a.rank) - int(b.rank) })
	var syncNS int64
	var syncs int
	runtime.GC()
	c0, start := df72CPU(), time.Now()
	for lo := 0; lo < len(list); lo += size {
		hi := min(lo+size, len(list))
		var touch [numTiers]bool
		for _, x := range sorted[lo:hi] {
			if !sameSealedPack(x.staged, x.proof) {
				t.Fatal("staged file changed", x.staged)
			}
			mustOK(t, os.Rename(x.staged, x.final))
			touch[x.rank] = true
		}
		for k, yes := range touch {
			if yes {
				s0 := time.Now()
				mustOK(t, syncDir(tierPackDir(dir, tier(k))))
				syncs++
				syncNS += time.Since(s0).Nanoseconds()
			}
		}
		for _, x := range sorted[lo:hi] {
			if !sameSealedPack(x.final, x.proof) {
				t.Fatal("published inode not the verified staged file")
			}
		}
	}
	wall, cpu := time.Since(start), df72CPU()-c0
	mustOK(t, s.Close())
	after, e := OpenStore(dir)
	mustOK(t, e)
	defer after.Close()
	if len(after.packSnap().packs) != anchors+len(list) {
		t.Fatal("a pack was not rediscovered")
	}
	for k, w := range keep {
		d, e := after.casRead(k)
		if e != nil || !bytes.Equal(d, w) {
			t.Fatal("reopen mismatch", k, e)
		}
	}
	h := sha256.New()
	var ids []string
	for _, p := range after.packSnap().packs {
		ids = append(ids, p.tier.String()+"/"+p.id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		io.WriteString(h, id)
		io.WriteString(h, "\n")
	}
	t.Logf("LR810 tiers=%d group=%d pair=%s written=%d syncs=%d sync_ns=%d elapsed_ns=%d cpu_ns=%d exact_reads=%d sha256=%x",
		tiers, size, os.Getenv("LR810_PAIR"), len(list), syncs, syncNS, wall.Nanoseconds(), cpu.Nanoseconds(), len(keep), h.Sum(nil))
}

func TestLR810AbortedGroupLeavesOriginals(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	list := make([]lr810Stage, 12)
	keep, anchors := lr810Create(t, s, list, 3)
	// Process-level stop after rename but before this group's directory
	// barriers. Reopen shows same-host visibility, not a power-loss test.
	const cut = 5
	for _, x := range list[:cut] {
		mustOK(t, os.Rename(x.staged, x.final))
	}
	mustOK(t, s.Close())
	after, e := OpenStore(dir)
	mustOK(t, e)
	defer after.Close()
	if len(after.packSnap().packs) != anchors+cut {
		t.Fatal("unexpected media view after process stop")
	}
	for k, w := range keep {
		body, e := after.casRead(k)
		if e == nil && !bytes.Equal(body, w) {
			t.Fatal("visible replacement bytes changed", k)
		}
	}
	for i := 0; i < 3; i++ {
		w := b4Body(-100-i, 4096)
		k := sha256.Sum256(w)
		b, e := after.casRead(k)
		if e != nil || !bytes.Equal(b, w) {
			t.Fatal("old source not retained", k, e)
		}
	}
	t.Logf("LR810 aborted early; %d source anchors intact, %d replacements visible", anchors, cut)
}
