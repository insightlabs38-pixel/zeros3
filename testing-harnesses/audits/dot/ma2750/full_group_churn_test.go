package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func ma2750Groups(t *testing.T, s *Store) (present, full int, bytes int64) {
	t.Helper()
	if _, _, e := s.agLive(); e != nil {
		t.Fatal(e)
	}
	x := &s.auth.ag
	x.mu.RLock()
	defer x.mu.RUnlock()
	for _, g := range x.groups {
		present++
		bytes += g.size
		if g.sealed && !g.hasTomb && g.frameBytes > 0 && g.live == g.frameBytes && g.frameBytes >= agTargetBytes-agHeaderLen {
			full++
		}
	}
	return
}

func TestMA2750FullyLiveGroupChurn(t *testing.T) {
	shape := os.Getenv("MA2750_SHAPE")
	if shape == "" {
		t.Skip("native fixture launcher only")
	}
	n, target := 24576, int64(16<<10)
	if shape == "default" {
		n, target = 56000, 1<<20
	}
	if shape == "growth" || shape == "tomb" {
		n = 2260
	}
	b9Grouped(t, target)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	f := make([][]byte, 0, n)
	want := make(map[[32]byte][]byte, n)
	for i := 0; i < n; i++ {
		r := &authRecord{SHA: ma2744Digest(i), Size: 64, Gen: 1, Form: authFormPin, Pieces: []authPiece{{SHA: ma2744Digest(616000 + i), Len: 64}}}
		d, e := r.marshal()
		mustOK(t, e)
		f = append(f, agFrame(agRecordFrame, d))
		want[r.SHA] = d
	}
	add := func(f [][]byte) { s.auth.pubMu.Lock(); defer s.auth.pubMu.Unlock(); mustOK(t, s.agAppend(f, nil)) }
	add(f)
	if shape == "tomb" {
		var tombs [][]byte
		for i := 0; i < n; i += 3 {
			id := ma2744Digest(i)
			tombs = append(tombs, agTomb(id, 2))
			delete(want, id)
		}
		add(tombs)
	}
	g0, full0, bytes0 := ma2750Groups(t, s)
	if shape == "growth" {
		agTargetBytes *= 4
	}
	if (shape == "dense" || shape == "default") && full0 < 4 {
		t.Fatal("not enough exactly full sealed groups", shape, g0, full0)
	}
	start := time.Now()
	var written int64
	var groupsCopied int
	for i := 0; i < 3; i++ {
		r, e := s.agCompact(false)
		mustOK(t, e)
		written += r.BytesCopied
		groupsCopied += r.Compacted
	}
	dur := time.Since(start)
	g1, _, bytes1 := ma2750Groups(t, s)
	if ma2750FullGuard && (shape == "dense" || shape == "default") && (written != 0 || g1 != g0 || bytes1 != bytes0) {
		t.Fatal("guard rewrote healthy full groups", g0, g1, written)
	}
	if !ma2750FullGuard && (shape == "dense" || shape == "default") && written == 0 {
		t.Fatal("stock churn did not reproduce")
	}
	if shape == "growth" && (groupsCopied < 1 || g1 >= g0) {
		t.Fatal("useful growth-coalescing did not occur", g0, g1, groupsCopied)
	}
	if shape == "tomb" && groupsCopied < 1 {
		t.Fatal("tomb/dead controls did not compact")
	}
	h := sha256.New()
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	for i := 0; i < n; i++ {
		id := ma2744Digest(i)
		body, _, e := re.agLoadRecord(id)
		mustOK(t, e)
		if !bytes.Equal(body, want[id]) {
			t.Fatal("healthy or retired record wrong after reopen", i)
		}
		h.Write(id[:])
		h.Write(body)
	}
	if _, e := os.Stat(filepath.Join(dir, "bodies", agDirName)); e != nil {
		t.Fatal(e)
	}
	io.WriteString(h, shape)
	t.Logf("MA2750 shape=%s arm=%s pair=%s start_groups=%d full=%d end_groups=%d start_bytes=%d end_bytes=%d bytes_copied=%d groups_compacted=%d elapsed_ns=%d survivors=%d sha256=%x",
		shape, os.Getenv("MA2750_ARM"), os.Getenv("MA2750_PAIR"), g0, full0, g1, bytes0, bytes1, written, groupsCopied, dur.Nanoseconds(), len(want), h.Sum(nil))
}
