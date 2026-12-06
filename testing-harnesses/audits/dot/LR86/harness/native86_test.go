package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestLR86CarryPartialWords(t *testing.T) {
	useLooseLayout(t, "force the synthetic source into one sealed pack with normal compaction")
	previous := b4FixturePackBytes
	b4FixturePackBytes = 40 << 20
	t.Cleanup(func() { b4FixturePackBytes = previous })
	dir, want := b4Fixture(t, 12, 2<<20)
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	scan, e := s.computeReachability(false)
	mustOK(t, e)
	var victim packUsage
	for _, u := range s.packUsages(scan.ReferencedChunks) {
		if u.LiveRecords > victim.LiveRecords {
			victim = u
		}
	}
	if victim.LiveRecords < 128 {
		t.Fatalf("need real packed words, got %d", victim.LiveRecords)
	}
	_, entries, e := loadPackFile(s.packSnap().packs[victim.idx].path)
	mustOK(t, e)
	good := 0
	for i, r := range entries {
		if !scan.liveSet().has(r.sha) || (i*37)%100 >= 43 {
			continue
		}
		data, e := s.casRead(r.sha)
		mustOK(t, e)
		mustOK(t, s.casRepairPublish(r.sha, data))
		good++
	}
	if good < 32 || victim.LiveRecords-good < 32 {
		t.Fatal("need hits and misses across word boundaries", good, victim.LiveRecords)
	}
	var rep RepackResult
	mustOK(t, s.replacePacksLive([]packUsage{victim}, scan.liveSet(), 40<<20, packEncoding{Compress: true}, &rep))
	if rep.PacksWritten == 0 || rep.PacksDeleted == 0 {
		t.Fatal("actual replacement not exercised", rep)
	}
	b4Check(t, s, want)
	check, e := s.Verify(true)
	mustOK(t, e)
	if !check.OK() {
		t.Fatal("deep verification", check.Issues)
	}
	packs := packFileSet(t, dir)
	names := make([]string, 0, len(packs))
	for k := range packs {
		names = append(names, k)
	}
	slices.Sort(names)
	fmt.Printf("NATIVE86\t%d\t%d\t%d\t%d\t%d\t%x\n", victim.LiveRecords, good, rep.PacksWritten, rep.PacksDeleted, rep.BytesWritten, sha256.Sum256([]byte(strings.Join(names, "\n"))))
}
