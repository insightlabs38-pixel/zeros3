package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma2763Frame(t *testing.T, i int) ([32]byte, []byte, []byte) {
	t.Helper()
	id := ma2744Digest(i + 630000)
	piece := authPiece{SHA: ma2744Digest(i + 760000), Len: 64}
	r := authRecord{SHA: id, Size: 64, Gen: 1, Form: authFormPin, Pieces: []authPiece{piece}}
	b, e := r.marshal()
	mustOK(t, e)
	return id, b, agFrame(agRecordFrame, b)
}

func TestMA2763SharedReaderAppendTail(t *testing.T) {
	shape := os.Getenv("MA2763_SHAPE")
	if shape == "" {
		t.Skip("paired confirmation only")
	}
	const rounds = 192
	target, initial, batch := int64(1<<20), 8500, 1
	if shape == "small" {
		target, initial, batch = 64<<10, 384, 4
	}
	if shape == "wide-batch" {
		initial, batch = 6400, 32
	}
	if shape != "small" && shape != "single" && shape != "wide-batch" {
		t.Fatal("bad shape", shape)
	}
	b9Grouped(t, target)
	dir := t.TempDir()
	w, e := OpenStore(dir)
	mustOK(t, e)
	defer w.Close()
	mustOK(t, w.ensureFeature(agFeature))
	appendFrames := func(fs [][]byte) {
		w.auth.pubMu.Lock()
		defer w.auth.pubMu.Unlock()
		mustOK(t, w.agAppend(fs, nil))
	}
	f := make([][]byte, initial)
	for i := range f {
		_, _, f[i] = ma2763Frame(t, i)
	}
	appendFrames(f)
	rd, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer rd.Close()
	mustOK(t, rd.agRefresh())
	type expected struct {
		id       [32]byte
		b, frame []byte
	}
	next := make([]expected, rounds*batch)
	for i := range next {
		next[i].id, next[i].b, next[i].frame = ma2763Frame(t, i+initial)
	}
	fills := make([][][]byte, rounds)
	for i := range fills {
		for _, x := range next[i*batch : (i+1)*batch] {
			fills[i] = append(fills[i], x.frame)
		}
	}
	runtime.GC()
	cpu, elapsed := time.Duration(0), time.Duration(0)
	var grown, tailRead, allocated uint64
	for turn := range rounds {
		appendFrames(fills[turn])
		var a, b runtime.MemStats
		var got int64
		runtime.ReadMemStats(&a)
		c, t0 := df72CPU(), time.Now()
		ma2763TailBytes = &got
		// This is the call ordinary record lookup uses.
		mustOK(t, rd.agRefresh())
		ma2763TailBytes = nil
		elapsed += time.Since(t0)
		cpu += df72CPU() - c
		runtime.ReadMemStats(&b)
		tailRead += uint64(got)
		allocated += b.TotalAlloc - a.TotalAlloc
		if got != 0 {
			grown++
		}
		for _, x := range next[turn*batch : (turn+1)*batch] {
			got, known, err := rd.agLoadRecord(x.id)
			if err != nil || !known || !bytes.Equal(got, x.b) {
				t.Fatal("new registry frame changed", turn, known, err)
			}
		}
	}
	if grown < rounds-2 {
		t.Fatal("not enough incremental reads", grown)
	}
	// Check every exact location and independently the canonical durable bytes on reopen.
	h := sha256.New()
	h2 := sha256.New()
	k, e := rd.authFiles()
	mustOK(t, e)
	if len(k) != initial+rounds*batch {
		t.Fatal("wrong final authority count", len(k))
	}
	for _, id := range k {
		loc, ok, e := rd.agLookup(id)
		mustOK(t, e)
		if !ok {
			t.Fatal("missing location", id)
		}
		h.Write(id[:])
		h.Write(binary.LittleEndian.AppendUint64(nil, loc.seq))
		h.Write(binary.LittleEndian.AppendUint64(nil, uint64(loc.off)))
		h.Write(binary.LittleEndian.AppendUint64(nil, uint64(loc.n)))
	}
	mustOK(t, rd.Close())
	mustOK(t, w.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	k2, e := re.authFiles()
	mustOK(t, e)
	if !slices.Equal(k, k2) {
		t.Fatal("reopened key list differs")
	}
	for i := range initial + rounds*batch {
		id, b, _ := ma2763Frame(t, i)
		got, ok, e := re.agLoadRecord(id)
		if e != nil || !ok || !bytes.Equal(b, got) {
			t.Fatal("reopened record differs", i, ok, e)
		}
		h2.Write(got)
	}
	files := b9Groups(t, dir)
	if shape != "single" && len(files) < 2 {
		t.Fatal("fixture did not grow past an active group", shape, len(files))
	}
	slices.Sort(files)
	for _, p := range files {
		f, e := os.Open(p)
		mustOK(t, e)
		_, e = io.Copy(h2, f)
		mustOK(t, e)
		mustOK(t, f.Close())
	}
	t.Logf("MA2763 shape=%s arm=%s pair=%s grown=%d read=%d alloc=%d elapsed_ns=%d cpu_ns=%d groups=%d checked=%d loc_sha=%x disk_sha=%x",
		shape, os.Getenv("MA2763_ARM"), os.Getenv("MA2763_PAIR"), grown, tailRead, allocated, elapsed.Nanoseconds(), cpu.Nanoseconds(), len(files), len(k), h.Sum(nil), h2.Sum(nil))
}

// Independent invariants at each legitimate torn-write boundary; offsets
// are absolute and the last valid frame is emitted exactly once.
func TestMA2763ScanWindowOffsets(t *testing.T) {
	id0, _, f0 := ma2763Frame(t, 94)
	id1, _, f1 := ma2763Frame(t, 95)
	const seq, base = 5, 1048711
	for cut := 0; cut <= len(f1); cut++ {
		b := append(slices.Clone(f0), f1[:cut]...)
		ents, end, sealed, damaged := agScanWindow(b, seq, base)
		want := 1
		wantEnd := base + int64(len(f0))
		if cut == len(f1) {
			want = 2
			wantEnd += int64(len(f1))
		}
		if sealed || len(damaged) != 0 || len(ents) != want || end != wantEnd ||
			ents[0].sha != id0 || ents[0].loc.off != base || ents[0].loc.seq != seq {
			t.Fatal("incorrect scan after partial append", cut, wantEnd, end, ents)
		}
		if want == 2 && (ents[1].sha != id1 || ents[1].loc.off != base+int64(len(f0))) {
			t.Fatal("wrong restored second location")
		}
	}
}
