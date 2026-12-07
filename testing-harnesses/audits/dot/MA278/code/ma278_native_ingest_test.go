package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA278WholeIngestControl(t *testing.T) {
	fixture, e := os.ReadFile(os.Getenv("MA278_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	phase := os.Getenv("MA278_PHASE")
	size, e := strconv.Atoi(os.Getenv("MA278_SIZE"))
	if e != nil {
		t.Fatal(e)
	}
	k, e := strconv.Atoi(os.Getenv("MA278_KIND"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	data := make([]byte, size)
	r := rand.New(rand.NewPCG(uint64(k+1378), 911))
	for i := range data {
		switch k {
		case 0:
			data[i] = fixture[i%len(fixture)]
		case 1:
			data[i] = byte(r.Uint32())
		case 2:
			if i%(128<<10) < (12 << 10) {
				data[i] = byte((i >> 8) % 251)
			}
		}
	}
	want := sha256.Sum256(data)
	opt := ingestOptions{size: int64(size), overlapFlush: true}
	if phase == "warm" {
		g, e := s.ingestStream(bytes.NewReader(data), true, opt)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", "prepare", g, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	runtime.GC()
	var h0, h1 runtime.MemStats
	runtime.ReadMemStats(&h0)
	b := time.Now()
	ing, e := s.ingestStream(bytes.NewReader(data), true, opt)
	if e != nil || ing.size != int64(size) || ing.objSHA256 != want {
		t.Fatal(e)
	}
	nChunks := len(ing.chunks)
	beforeCommit := time.Since(b)
	root, e := s.commitIngested("b", "exact", ing, "application/octet-stream", nil, putCondition{})
	ns := time.Since(b).Nanoseconds()
	runtime.ReadMemStats(&h1)
	if e != nil || root == nil || root.size != int64(size) {
		t.Fatal(e)
	}
	sm, e := s.loadServedManifest(root.manifestUUID, root.manifestSHA256)
	if e != nil || nChunks != sm.chunkCount() || sm.man.ObjectSHA256 != fmt.Sprintf("%x", want) {
		t.Fatal(e)
	}
	// Freeze the full reference list identity without formatting inside the timer.
	canonical := sha256.New()
	for i := 0; i < sm.chunkCount(); i++ {
		d := sm.sum(i)
		fmt.Fprintf(canonical, "%x/%d;", d, sm.length(i))
	}
	fmt.Printf("MA278 %s %d %d %d %d %d %d %x\n", phase, k, size, nChunks, beforeCommit.Nanoseconds(), ns, h1.TotalAlloc-h0.TotalAlloc, canonical.Sum(nil))
}
