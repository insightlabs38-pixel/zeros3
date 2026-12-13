package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA2732PackMaintenanceEnsemble(t *testing.T) {
	lane, arm := os.Getenv("MA2732_LANE"), os.Getenv("MA2732_ARM")
	if lane == "" || arm == "" {
		t.Skip("paired qualification harness")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	cfg := repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 50}
	sources, records := 0, 0
	switch lane {
	case "bounded":
		sources, records = 300, 16
		cfg.MaxSourcePacks = 32
	case "consolidation":
		sources, records = 96, 24
		cfg.ConsolidateBelow = 256 << 10
		cfg.ConsolidateMin = 24
	case "raw-pricing":
		sources, records = 96, 24
		cfg.Compress = true
		cfg.RawMinBenefit = 0.15
	default:
		t.Fatal("invalid lane", lane)
	}
	r := rand.New(rand.NewSource(2732))
	var buf [4384]byte
	live := map[string]bool{}
	length := map[[32]byte]int{}
	for i := 0; i < sources; i++ {
		level := tierHot
		if lane == "consolidation" && i >= sources/2 {
			level = tierWarm
		}
		pack, e := s.newPackBuilder(level, nil, records)
		mustOK(t, e)
		for j := 0; j < records; j++ {
			n := 512 + (i*13+j*17)%333
			if lane == "raw-pricing" {
				n += 3177
			}
			d := buf[:n]
			if lane == "raw-pricing" && i < sources/2 {
				clear(d)
				binary.LittleEndian.PutUint64(d, uint64(i*records+j+1))
			} else {
				_, e := r.Read(d)
				mustOK(t, e)
			}
			k := sha256.Sum256(d)
			pack.Add(k, d)
			if lane != "bounded" || (i+j)%4 == 0 {
				live[hex.EncodeToString(k[:])] = true
				length[k] = len(d)
			}
		}
		p, en, e := pack.Finish()
		mustOK(t, e)
		_, e = s.publishPackExact(level, p, en, &pack.sum)
		mustOK(t, e)
	}
	rr := reachabilityResult{ReferencedChunks: live, JournalOK: true}
	cpu := func() int64 {
		var u syscall.Rusage
		mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
		return u.Utime.Nano() + u.Stime.Nano()
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	startCPU, start := cpu(), time.Now()
	report, e := s.repack(&rr, cfg)
	elapsed, cp := time.Since(start), cpu()-startCPU
	runtime.ReadMemStats(&b)
	mustOK(t, e)
	switch lane {
	case "bounded":
		if report.PacksSelected != 32 || report.PacksDeferred != 268 {
			t.Fatal("bounded branch not exercised", report.PacksSelected, report.PacksDeferred)
		}
	case "consolidation":
		if report.ConsolidatedPacks != 96 || report.PacksDeleted != 96 {
			t.Fatal("consolidation branch not exercised", report.ConsolidatedPacks, report.PacksDeleted)
		}
	case "raw-pricing":
		if report.PacksSelected < 16 || report.PacksSelected == sources || report.CompressedRecords == 0 {
			t.Fatal("screen branch not exercised", report.PacksSelected, report.CompressedRecords)
		}
	}
	var ids []string
	for _, p := range s.packUsages(live) {
		ids = append(ids, p.Tier+"/"+p.ID)
	}
	slices.Sort(ids)
	raw, e := json.Marshal(report)
	mustOK(t, e)
	signature := sha256.Sum256(append(raw, []byte(fmt.Sprint(ids))...))
	mustOK(t, s.Close())
	opened, e := OpenStore(dir)
	mustOK(t, e)
	defer opened.Close()
	h := &packHandles{}
	defer h.close()
	for k, n := range length {
		d, e := opened.casReadH(k, nil, h)
		if e != nil || len(d) != n || sha256.Sum256(d) != k {
			t.Fatal("survivor changed", k, e)
		}
	}
	t.Logf("MA2732 lane=%s worker=%s pair=%s arm=%s elapsed_ns=%d cpu_ns=%d allocated=%d selected=%d output_packs=%d written=%d kept=%d sha256=%x", lane, os.Getenv("ZEROS3_MAINT_WORKERS"), os.Getenv("MA2732_PAIR"), arm, elapsed.Nanoseconds(), cp, b.TotalAlloc-a.TotalAlloc, report.PacksSelected, report.PacksWritten, report.BytesWritten, len(live), signature)
}
