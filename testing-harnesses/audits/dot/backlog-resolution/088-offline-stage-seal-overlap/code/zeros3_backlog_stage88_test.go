package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type stage88File struct {
	path    string
	entries []packEntry
	hash    [32]byte
	info    packInfo
	proof   os.FileInfo
	err     error
}

func stage88CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func stage88Seal(p stage88File) stage88File {
	p.info, p.proof, p.err = sealStagedPack(p.path, p.entries, p.hash)
	return p
}
func stage88Source(t *testing.T, s *Store, files []string) ([][]compactCandidate, map[[32]byte][]byte) {
	t.Helper()
	samples := make(map[[32]byte][]byte)
	var ordered []compactCandidate
	for _, f := range files {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		// Spread the actual records through all input bytes to prevent an early-file bias.
		const block = 16 << 10
		step := max(block, len(b)/96)
		for off := 0; off+block <= len(b) && len(ordered) < 512; off += step {
			p := bytes.Clone(b[off : off+block])
			id := sha256.Sum256(p)
			if _, ok := samples[id]; ok {
				continue
			}
			samples[id] = p
			ordered = append(ordered, compactCandidate{sum: id, size: int64(len(p))})
		}
	}
	if len(ordered) < 128 {
		t.Fatal("insufficient live source records", len(ordered))
	}
	for i := 0; i < len(ordered); i += 128 {
		chunk := ordered[i:min(i+128, len(ordered))]
		b, e := s.newPackBuilder(tierHot, nil, len(chunk))
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range chunk {
			b.Add(c.sum, samples[c.sum])
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.publishPack(tierHot, path, entries); e != nil {
			t.Fatal(e)
		}
	}
	var batches [][]compactCandidate
	for i := 0; i < len(ordered); i += 64 {
		batches = append(batches, ordered[i:min(i+64, len(ordered))])
	}
	return batches, samples
}
func stage88Run(t *testing.T, s *Store, batches [][]compactCandidate, samples map[[32]byte][]byte, parallel bool, target tier, comp *packCompressor) []string {
	t.Helper()
	var sealed []stage88File
	// This is an offline, non-carry study, not a production concurrency change.
	// Verification owns an immutable staged descriptor; stage remains serial.
	var pending chan stage88File
	var stagedPaths []string
	defer func() {
		if pending != nil {
			<-pending
		}
		for _, p := range stagedPaths {
			os.Remove(p)
		}
	}()
	read := func(id [32]byte) ([]byte, error) { return s.casReadExcluding(id, nil) }
	abort := func(c compactCandidate, e error) error { return fmt.Errorf("source %x: %w", c.sum, e) }
	finish := func(p stage88File) {
		if p.err != nil {
			t.Fatal(p.err)
		}
		sealed = append(sealed, p)
	}
	at, cpu := time.Now(), stage88CPU()
	var stageWall, waitWall time.Duration
	var stageBytes int64
	for _, batch := range batches {
		st := time.Now()
		var hash [32]byte
		path, entries, e := s.stagePackWithin(target, batch, read, abort, comp, -1, nil, &hash)
		stageWall += time.Since(st)
		if e != nil {
			t.Fatal(e)
		}
		if path == "" {
			t.Fatal("empty stage")
		}
		stagedPaths = append(stagedPaths, path)
		fi, e := os.Stat(path)
		if e != nil {
			t.Fatal(e)
		}
		stageBytes += fi.Size()
		p := stage88File{path: path, entries: entries, hash: hash}
		if parallel {
			if pending != nil {
				w := time.Now()
				v := <-pending
				pending = nil
				waitWall += time.Since(w)
				finish(v)
			}
			pending = make(chan stage88File, 1)
			go func(q stage88File, ch chan<- stage88File) { ch <- stage88Seal(q) }(p, pending)
		} else {
			w := time.Now()
			finish(stage88Seal(p))
			waitWall += time.Since(w)
		}
	}
	if pending != nil {
		w := time.Now()
		v := <-pending
		pending = nil
		waitWall += time.Since(w)
		finish(v)
	}
	wall, used := time.Since(at), stage88CPU()-cpu
	// All files are sealed before any publication, matching offline ordering.
	var ids []string
	for _, p := range sealed {
		if !sameSealedPack(p.path, p.proof) {
			t.Fatal("lost exact stage proof")
		}
		ids = append(ids, p.info.id)
		info, e := s.publishCheckedPack(target, p.path, p.entries, p.info, p.proof)
		if e != nil || info.id != p.info.id {
			t.Fatal("publication", e)
		}
		_, got, e := verifyPackFile(info.path)
		if e != nil || !slices.Equal(got, p.entries) {
			t.Fatal("independent verification", e)
		}
	}
	for id, want := range samples {
		got, e := s.casReadExcluding(id, nil)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("exact readback", e)
		}
	}
	t.Logf("overlap=%t tier=%d batches=%d records=%d staged_bytes=%d wall=%s cpu=%s stage=%s wait=%s", parallel, target, len(batches), len(samples), stageBytes, wall, used, stageWall, waitWall)
	return ids
}
func TestBacklogStage88(t *testing.T) {
	savedCold := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = savedCold }()
	root := os.Getenv("ZEROS3_STAGE88_ROOT")
	source, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	opaque, _ := filepath.Glob(filepath.Join(root, "dex77-corpus", "*.apk"))
	slices.Sort(source)
	slices.Sort(opaque)
	if len(source) < 2 || len(opaque) < 2 {
		t.Fatal("external authentic corpus unavailable")
	}
	for _, family := range []struct {
		name       string
		files      []string
		target     tier
		compressed bool
	}{
		{"source-warm", source[:3], tierWarm, true},
		{"archive-warm", opaque, tierWarm, true},
		{"source-raw", source[:3], tierWarm, false},
		{"source-dense-cold", source[:3], tierCold, true},
		{"archive-dense-cold", opaque, tierCold, true},
	} {
		t.Run(family.name, func(t *testing.T) {
			var reference []string
			for _, overlap := range []bool{false, true, true, false} {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				batches, data := stage88Source(t, s, family.files)
				ids := stage88Run(t, s, batches, data, overlap, family.target, newBlockCompressor(family.compressed, 0))
				if reference == nil {
					reference = ids
				} else if !slices.Equal(ids, reference) {
					t.Fatal("not physically identical")
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
