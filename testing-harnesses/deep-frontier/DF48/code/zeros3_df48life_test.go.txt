//go:build df48lab

package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

// TestDF48Life (confirmation harness): a chronological service trace driven through the real background
// runner's scheduled pass (maintRunner.pass: history prune keep-K, then an online pass). Per epoch: a mutation
// batch (overwrites, deletes, new keys; snapshot and multipart events), then one scheduled pass whose process
// CPU (user+sys), allocation and live heap are measured. Explicit passes (the runner's kick path) are measured
// at two epochs. After every pass the full scan (verify's scan, every manifest read) must be sound, every
// current object reads back by SHA-256, and every retained version too at the end, with verify -deep.
//
// ZEROS3_DF48_LIFE=family:n:seed  families: small (300 B-4 KiB, keep 0), mixed (300 B-1.5 MiB, keep 0), versioned (2 KiB,
// keep 3, 60% overwrite). One TSV row per pass.
func TestDF48Life(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF48_LIFE")
	if spec == "" {
		t.Skip("set ZEROS3_DF48_LIFE=family:n:seed")
	}
	var fam string
	var n, seed int
	if _, err := fmt.Sscanf(spec, "%s", &fam); err != nil {
		t.Fatal(err)
	}
	parts := splitColon(spec)
	fam = parts[0]
	fmt.Sscan(parts[1], &n)
	fmt.Sscan(parts[2], &seed)
	rng := rand.New(rand.NewPCG(uint64(seed), 48))
	size := func() int {
		switch fam {
		case "small":
			return 300 + rng.IntN(3800)
		case "mixed":
			if rng.IntN(10) == 0 {
				return 64<<10 + rng.IntN(1400<<10)
			}
			return 300 + rng.IntN(3800)
		}
		return 2048
	}
	keep := 0
	overwrite, del, add := 0.01, 0.003, 0.004
	if fam == "versioned" {
		keep, overwrite = 3, 0.06
	}
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	body := func(k string, gen int) []byte {
		h := sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%d", k, gen, seed)))
		r := rand.New(rand.NewPCG(uint64(h[0])|uint64(h[1])<<8|uint64(h[2])<<16|uint64(h[3])<<24, uint64(seed)))
		b := make([]byte, size())
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
	want := map[string][32]byte{}
	keys := []string{}
	gen := 0
	put := func(k string) {
		b := body(k, gen)
		_, err := s.PutObject("b", k, b, "application/octet-stream", nil)
		mustOK(t, err)
		if _, ok := want[k]; !ok {
			keys = append(keys, k)
		}
		want[k] = sha256.Sum256(b)
	}
	for i := range n {
		put(fmt.Sprintf("k%07d", i))
	}
	r := &maintRunner{s: s, opt: defaultMaintOptions(), keepLast: keep}
	fmt.Println("family\tn\tseed\tepoch\tkind\tchanged\tcpu_ms\twall_ms\talloc_mib\theap_mib\tscan_ms\tchunks_deleted\tmanifests_deleted\tpacks_retired\tpacks_written\tbytes_reclaimed\tlive_chunks")
	measure := func(epoch int, kind string, changed int, run func()) {
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		var r0, r1 syscall.Rusage
		syscall.Getrusage(0, &r0)
		t0 := time.Now()
		run()
		wall := time.Since(t0)
		syscall.Getrusage(0, &r1)
		runtime.ReadMemStats(&m1)
		cpu := time.Duration(r1.Utime.Nano() + r1.Stime.Nano() - r0.Utime.Nano() - r0.Stime.Nano())
		rep := r.last
		if rep == nil || rep.Error != "" {
			t.Fatalf("epoch %d: pass failed: %+v", epoch, rep)
		}
		oracle, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		if !oracle.OK() {
			t.Fatalf("epoch %d: full scan not sound: %+v", epoch, oracle.Issues)
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%s\t%d\t%.1f\t%.1f\t%.1f\t%.1f\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", fam, n, seed, epoch, kind, changed,
			float64(cpu.Microseconds())/1000, float64(wall.Microseconds())/1000, float64(m1.TotalAlloc-m0.TotalAlloc)/(1<<20),
			float64(m1.HeapInuse)/(1<<20), rep.ScanMS, rep.ChunksDeleted, rep.ManifestsDeleted, rep.PacksRetired, rep.PacksWritten,
			rep.BytesReclaimed, oracle.tbl.len())
	}
	checkCurrent := func(epoch int) {
		for _, k := range keys {
			h, ok := want[k]
			if !ok {
				continue
			}
			_, got, err := s.GetObject("b", k)
			if err != nil || sha256.Sum256(got) != h {
				t.Fatalf("epoch %d: %s reads wrong: %v", epoch, k, err)
			}
		}
	}
	scheduled := func() { r.pass(t.Context()) }
	explicit := func() { df48LifeExplicit(r, t) }
	measure(0, "scheduled", 0, scheduled)
	for epoch := 1; epoch <= 12; epoch++ {
		gen++
		changed := 0
		quiet := epoch == 3 || epoch == 7 || epoch == 11
		if !quiet {
			live := slices.DeleteFunc(slices.Clone(keys), func(k string) bool { _, ok := want[k]; return !ok })
			for range int(overwrite * float64(n)) {
				put(live[rng.IntN(len(live))])
				changed++
			}
			for range int(del * float64(n)) {
				k := live[rng.IntN(len(live))]
				if _, ok := want[k]; ok {
					mustOK(t, s.DeleteObject("b", k))
					delete(want, k)
					changed++
				}
			}
			for range int(add * float64(n)) {
				put(fmt.Sprintf("k%07d", len(keys)))
				changed++
			}
			if epoch == 4 {
				entries, err := s.captureSnapshotEntries("b", "k00")
				mustOK(t, err)
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: fmt.Sprintf("0190a000-0000-7000-8000-%012d", seed),
					CreatedAt: time.Unix(1800000000, 0).UTC(), SourceBucket: "b", SourcePrefix: "k00", Entries: entries}))
			}
			if epoch == 6 {
				id, err := s.CreateMultipartUpload("b", "mp", "application/octet-stream", nil)
				mustOK(t, err)
				_, err = s.UploadPart("b", "mp", id, 1, body("mp", gen))
				mustOK(t, err)
			}
		}
		kind := "scheduled"
		if epoch == 5 || epoch == 10 {
			kind = "explicit"
		}
		if kind == "explicit" {
			measure(epoch, kind, changed, explicit)
		} else {
			measure(epoch, kind, changed, scheduled)
		}
		if epoch%4 == 0 {
			checkCurrent(epoch)
		}
	}
	checkCurrent(99)
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	checkCurrent(100)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("deep verify: %+v", v.Issues)
	}
}

func splitColon(s string) []string {
	var out []string
	cur := ""
	for _, c := range s {
		if c == ':' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(c)
	}
	return append(out, cur)
}
