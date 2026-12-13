package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

// A physical but controlled store. All source packs are partly dead.
// Roots are explicit retained digest references, so setup is not a CLI
// ingest or namespace benchmark.
func TestMA2728PackBatchMacro(t *testing.T) {
	arm := os.Getenv("MA2728_ARM")
	if arm == "" {
		t.Skip("paired macro only")
	}
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	const sources, per = 96, 1024
	refs := make(map[string]bool, sources*per/3)
	lens := make(map[[32]byte]int, sources*per/3)
	r := rand.New(rand.NewSource(2728))
	var buf [720]byte
	for i := 0; i < sources; i++ {
		b, e := s.newPackBuilder(tierHot, nil, per)
		mustOK(t, e)
		for j := 0; j < per; j++ {
			data := buf[:512+(i+2*j)%193]
			if _, e := r.Read(data); e != nil {
				t.Fatal(e)
			}
			k := sha256.Sum256(data)
			b.Add(k, data)
			if (i+j)%3 == 0 {
				refs[hex.EncodeToString(k[:])] = true
				lens[k] = len(data)
			}
		}
		p, en, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPackExact(tierHot, p, en, &b.sum)
		mustOK(t, e)
	}
	rr := reachabilityResult{ReferencedChunks: refs, JournalOK: true}
	opt := repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 50}
	cpu := func() int64 {
		var u syscall.Rusage
		if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
			t.Fatal(e)
		}
		return u.Utime.Nano() + u.Stime.Nano()
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	startCPU, start := cpu(), time.Now()
	report, e := s.repack(&rr, opt)
	elapsed, cp := time.Since(start), cpu()-startCPU
	runtime.ReadMemStats(&b)
	mustOK(t, e)
	if report.PacksSelected != sources || report.PacksDeleted != sources || report.RecordsCopied != len(refs) {
		t.Fatal("bad physical ratio", report.PacksSelected, report.PacksDeleted, report.RecordsCopied, len(refs))
	}
	var ids []string
	for _, u := range s.packUsages(refs) {
		ids = append(ids, u.ID)
	}
	slices.Sort(ids)
	signature := sha256.Sum256([]byte(fmt.Sprint(ids)))
	mustOK(t, s.Close())
	opened, e := OpenStore(d)
	mustOK(t, e)
	defer opened.Close()
	h := &packHandles{}
	defer h.close()
	for k, n := range lens {
		v, e := opened.casReadH(k, nil, h)
		if e != nil || len(v) != n || sha256.Sum256(v) != k {
			t.Fatal("retained chunk differs", k, e)
		}
	}
	t.Logf("MA2728 arm=%s worker=%s pair=%s wall_ns=%d cpu_ns=%d alloc=%d gc=%d outputs=%d written=%d kept=%d sha256=%x", arm, os.Getenv("ZEROS3_MAINT_WORKERS"), os.Getenv("MA2728_PAIR"), elapsed.Nanoseconds(), cp, b.TotalAlloc-a.TotalAlloc, b.NumGC-a.NumGC, report.PacksWritten, report.BytesWritten, len(refs), signature)
}
