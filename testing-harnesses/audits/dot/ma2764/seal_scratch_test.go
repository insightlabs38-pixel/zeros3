package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2764ReloadSealedGroups(t *testing.T) {
	shape := os.Getenv("MA2764_SHAPE")
	if shape == "" {
		t.Skip("native paired fixture only")
	}
	n := 14720
	target := int64(256 << 10)
	if shape == "tiny" {
		n = 320
		target = 8 << 10
	}
	if shape == "default" {
		n = 56000
		target = 1 << 20
	}
	b9Grouped(t, target)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	want := map[[32]byte][]byte{}
	f := make([][]byte, 0, n+100)
	for i := 0; i < n; i++ {
		id := ma2744Digest(i)
		r := authRecord{SHA: id, Size: 64, Gen: 1, Form: authFormPin, Pieces: []authPiece{{SHA: ma2744Digest(623000 + i), Len: 64}}}
		b, e := r.marshal()
		mustOK(t, e)
		want[id] = b
		f = append(f, agFrame(agRecordFrame, b))
	}
	for i := 0; i < n; i += 31 {
		d := ma2744Digest(i)
		f = append(f, agTomb(d, 2))
		delete(want, d)
	}
	s.auth.pubMu.Lock()
	e = s.agAppend(f, nil)
	s.auth.pubMu.Unlock()
	mustOK(t, e)
	f = nil
	var groups, sealed int
	log := &s.auth.ag
	log.mu.RLock()
	groups = len(log.groups)
	for _, g := range log.groups {
		if g.sealed {
			sealed++
		}
	}
	log.mu.RUnlock()
	if sealed < 2 {
		t.Fatal("fixture did not create sealed indexes", shape, sealed)
	}
	const times = 8
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, start := df72CPU(), time.Now()
	for i := 0; i < times; i++ {
		log.mu.Lock()
		e = s.agReloadLocked()
		log.mu.Unlock()
		mustOK(t, e)
	}
	wall, cpu := time.Since(start), df72CPU()-c0
	runtime.ReadMemStats(&b)
	if len(log.groups) != groups {
		t.Fatal("reload altered group count")
	}
	h := sha256.New()
	keys := slices.SortedFunc(maps.Keys(want), func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for _, id := range keys {
		got, known, e := s.agLoadRecord(id)
		mustOK(t, e)
		if !known || !bytes.Equal(got, want[id]) {
			t.Fatal("reloaded record differed", id)
		}
		h.Write(id[:])
		h.Write(got)
	}
	for i := 0; i < n; i += 31 {
		id := ma2744Digest(i)
		got, known, e := s.agLoadRecord(id)
		mustOK(t, e)
		if !known || got != nil {
			t.Fatal("reloaded retired record", id)
		}
	}
	for _, p := range b9Groups(t, dir) {
		b, e := os.ReadFile(p)
		mustOK(t, e)
		io.WriteString(h, filepath.Base(p))
		h.Write(b)
	}
	io.WriteString(h, fmt.Sprintf("/%d/%d", groups, sealed))
	t.Logf("MA2764 shape=%s arm=%s pair=%s groups=%d sealed=%d frames=%d reloads=%d elapsed_ns=%d cpu_ns=%d alloc=%d sha256=%x",
		shape, os.Getenv("MA2764_MODE"), os.Getenv("MA2764_PAIR"), groups, sealed, n, times, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, h.Sum(nil))
}
