package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func repeat123Groups(t *testing.T, root string, typ string, random bool) [][][]byte {
	var paths []string
	if err := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && strings.HasSuffix(p, typ) {
			paths = append(paths, p)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	var out [][][]byte
	var batch [][]byte
	var last string
	filesInBatch := 0
	rng := rand.New(rand.NewPCG(123, 32))
	for _, p := range paths {
		if len(batch) > 0 && (last != filepath.Dir(p) || filesInBatch >= 4) {
			out = append(out, batch)
			batch = nil
			filesInBatch = 0
		}
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if random {
			for i := range b {
				b[i] = byte(rng.Uint32())
			}
		}
		ch := newCDCChunker(bytes.NewReader(b))
		for {
			part, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			batch = append(batch, bytes.Clone(part))
		}
		ch.release()
		filesInBatch++
		last = filepath.Dir(p)
	}
	if len(batch) > 0 {
		out = append(out, batch)
	}
	return out
}
func repeat123Arm(t *testing.T, groups [][][]byte) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	bySHA := map[[32]byte][]byte{}
	live := &liveSet{chunks: newDigestTable(256), manifests: newDigestTable(0)}
	skip := func(_ compactCandidate, e error) error { return e }
	read := func(sum [32]byte) ([]byte, error) {
		b := bySHA[sum]
		if b == nil {
			return nil, fmt.Errorf("record missing")
		}
		return b, nil
	}
	eplist := map[[2]string]bool{}
	batches := map[string][]compactCandidate{}
	var rawBytes, rawAlloc, total int64
	for _, group := range groups {
		var batch []compactCandidate
		for _, b := range group {
			id := sha256.Sum256(b)
			if bySHA[id] != nil {
				continue
			}
			bySHA[id] = b
			live.chunks.put(id, int64(len(b)))
			batch = append(batch, compactCandidate{sum: id, size: int64(len(b))})
			total += int64(len(b))
		}
		if len(batch) == 0 {
			continue
		}
		p, es, e := s.stagePack(tierHot, batch, read, skip, nil)
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, p, es)
		if e != nil {
			t.Fatal(e)
		}
		batches[info.id] = batch
		rawBytes += info.size
		rawAlloc += allocatedBytes(info.path)
		eplist[[2]string{tierHot.String(), info.id}] = true
	}
	st := s.packSnap()
	us := s.packUsagesLive(live)
	if len(us) < 2 {
		t.Fatal("need distinct published packs")
	}
	// Include only actual usage rows for the published raw sources.
	us = slices.DeleteFunc(us, func(u packUsage) bool { return batches[u.ID] == nil })
	for _, u := range us {
		if u.CompressedRecs != 0 || u.DeadRecords != 0 {
			t.Fatalf("not fully live raw: %+v", u)
		}
	}
	var rep MaintReport
	at, cpu := time.Now(), heat93CPU()
	fixed := s.maintScreenRaw(st, live, us, 0, &rep)
	screenCPU := heat93CPU() - cpu
	t.Logf("source packs=%d records=%d input=%d raw_file=%d raw_alloc=%d screen_fixed=%d raw_declined=%d probes=%d screen_cpu=%s", len(us), len(bySHA), total, rawBytes, rawAlloc, len(fixed), rep.RawDeclined, rep.RawProbeBytes, screenCPU)
	ep := &maintEpoch{packs0: eplist}
	opt := MaintOptions{TargetBytes: max(int64(8<<20), total*2)}
	// Native selection and the narrowly changed eligibility (only the gate reads
	// CompressedRecs in this function). Actual physical usage/record data remain raw.
	stock := s.maintMergeRepeats(st, live, us, nil, slices.Clone(fixed), ep, opt, &rep)
	proposedUs := slices.Clone(us)
	for i := range proposedUs {
		proposedUs[i].CompressedRecs = 1
	}
	s.maintSketches = nil
	var candidateRep MaintReport
	at, cpu = time.Now(), heat93CPU()
	cand := s.maintMergeRepeats(st, live, proposedUs, nil, slices.Clone(fixed), ep, opt, &candidateRep)
	sketchCPU, sketchWall := heat93CPU()-cpu, time.Since(at)
	t.Logf("stock_selected=%d candidate_selected=%d candidate_repeat=%d cached=%d sketch_cpu=%s sketch_wall=%s", len(stock), len(cand), candidateRep.RepeatMerged, len(s.maintSketches), sketchCPU, sketchWall)
	// Measure real native stage for both selected sets, with exact full decoding.
	for _, arm := range []struct {
		name string
		sel  []packUsage
	}{{"stock", stock}, {"candidate", cand}, {"all-ceiling", us}} {
		var batch []compactCandidate
		var source, allocated int64
		for _, u := range arm.sel {
			source += u.Size
			allocated += allocatedBytes(st.packs[u.idx].path)
			batch = append(batch, batches[u.ID]...)
		}
		if len(batch) == 0 {
			t.Logf("arm=%s no rewrite", arm.name)
			continue
		}
		comp := newBlockCompressor(true, 0)
		at, cpu = time.Now(), heat93CPU()
		p, _, e := s.stagePack(tierHot, batch, read, skip, comp)
		if e != nil {
			t.Fatal(e)
		}
		stageCPU, stageWall := heat93CPU()-cpu, time.Since(at)
		info, entries, e := verifyPackFile(p)
		if e != nil {
			t.Fatal(e)
		}
		seen := map[[32]byte]bool{}
		var relative, pages int
		for _, v := range entries {
			if isRefRecord(v.codec) {
				pages++
			}
			if isPackDict(v.codec) {
				continue
			}
			if isRelRecord(v.codec) {
				relative++
			}
			if bySHA[v.sha] == nil || seen[v.sha] {
				t.Fatal("unexpected native verified record")
			}
			seen[v.sha] = true
		}
		if len(seen) != len(batch) {
			t.Fatal("missing native verified record")
		}
		t.Logf("arm=%s selected=%d records=%d source=%d packed=%d source_alloc=%d packed_alloc=%d realized_gain=%d pages=%d relative=%d stage_cpu=%s stage_wall=%s", arm.name, len(arm.sel), len(batch), source, info.size, allocated, allocatedBytes(p), source-info.size, pages, relative, stageCPU, stageWall)
		if e = os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
}
func TestBacklogRepeat123(t *testing.T) {
	root := os.Getenv("ZEROS3_REPEAT123_ROOT")
	if root == "" {
		t.Fatal("fixture root")
	}
	for _, c := range []struct {
		name, dir, ext string
		random         bool
	}{
		{"charset", "holdout", ".whl", false}, {"multidict", "extra-multidict", ".whl", false}, {"xxhash", "extra-xxhash", ".whl", false},
		{"fonts", "confirmation-fonts", ".woff2", false}, {"random", "holdout", ".whl", true},
	} {
		t.Run(c.name, func(t *testing.T) { repeat123Arm(t, repeat123Groups(t, filepath.Join(root, c.dir), c.ext, c.random)) })
	}
}
