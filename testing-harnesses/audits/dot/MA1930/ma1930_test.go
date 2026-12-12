//go:build linux

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func ma1930OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1930CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1930OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1930FreshQueryOpenPairs(t *testing.T) {

	root := t.TempDir()
	const n = 262144
	const gen = 25192
	report := authSimilarityStageReport{Directory: root, Objects: n, Generation: gen}
	f, e := os.Create(filepath.Join(root, "catalog.zsc"))
	ma1930OK(t, e)
	h := sha256.New()
	w := bufio.NewWriter(io.MultiWriter(f, h))
	_, e = w.Write(binary.LittleEndian.AppendUint64([]byte("ZSC1"), gen))
	ma1930OK(t, e)
	for i := 1; i <= n; i++ {
		var row [44]byte
		binary.LittleEndian.PutUint32(row[:4], uint32(i))
		sum := sha256.Sum256(row[:4])
		copy(row[4:36], sum[:])
		binary.LittleEndian.PutUint64(row[36:], uint64(i%12345))
		_, e = w.Write(row[:])
		ma1930OK(t, e)
	}
	ma1930OK(t, w.Flush())
	ma1930OK(t, f.Sync())
	ma1930OK(t, f.Close())
	report.CatalogSHA = fmt.Sprintf("%x", h.Sum(nil))
	counts := []int{262144, 24, 65536, 262144, 4096, 65536, 262144, 262144}
	for range authSimilarityCachedDirectories {
		counts = append(counts, 4096)
	}
	feature := make([]uint64, len(counts))
	for run, count := range counts {
		entries := make([]authSimilarityEntry, count)
		for i := range count {
			entries[i] = authSimilarityEntry{uint64(i+1)*0x9e3779b97f4a7c15 + uint64(run)<<24, uint32(i + 1)}
		}
		feature[run] = entries[count/2].feature
		desc, e := writeAuthSimilarityStageRun(root, gen, entries)
		ma1930OK(t, e)
		report.Runs = append(report.Runs, desc)
	}
	expect, e := openAuthSimilarityQuery(report)
	ma1930OK(t, e)
	expect.close()

	fixture := ma1930Fixture{Report: report, Features: feature, Counts: counts}
	b, e := json.Marshal(fixture)
	ma1930OK(t, e)
	path := filepath.Join(root, "fixture.json")
	ma1930OK(t, os.WriteFile(path, b, 0600))
	for rep := range 4 {
		for step := range 3 {
			mode := (rep + step) % 3
			child := exec.Command(os.Args[0], "-test.v", "-test.run", "^TestMA1930OpenChild$", "-test.timeout", "90s")
			child.Env = append(os.Environ(), "MA1930_FIXTURE="+path, "MA1930_MODE="+strconv.Itoa(mode))
			out, e := child.CombinedOutput()
			if e != nil {
				t.Fatalf("child validation failed: %v\n%s", e, out)
			}
			found := false
			for _, line := range bytes.Split(out, []byte("\n")) {
				if i := bytes.Index(line, []byte("MA1930 measurement")); i >= 0 {
					t.Logf("MA1930 row rep=%d %s", rep, line[i+len("MA1930 measurement "):])
					found = true
				}
			}
			if !found {
				t.Fatal("no child receipt")
			}
		}
	}
}

type ma1930Fixture struct {
	Report   authSimilarityStageReport
	Features []uint64
	Counts   []int
}

func TestMA1930OpenChild(t *testing.T) {
	file := os.Getenv("MA1930_FIXTURE")
	if file == "" {
		t.Skip("benchmark child")
	}
	content, e := os.ReadFile(file)
	ma1930OK(t, e)
	var init ma1930Fixture
	ma1930OK(t, json.Unmarshal(content, &init))
	mode, e := strconv.Atoi(os.Getenv("MA1930_MODE"))
	ma1930OK(t, e)
	ma1930Mode = mode
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c := ma1930CPU(t)
	start := time.Now()
	q, e := openAuthSimilarityQuery(init.Report)
	ma1930OK(t, e)
	wall := time.Since(start).Nanoseconds()
	cpu := ma1930CPU(t) - c
	runtime.ReadMemStats(&b)
	defer q.close()
	for i, v := range init.Features {
		got, e := q.runs[i].lookup(v, 8)
		ma1930OK(t, e)
		if !slices.Equal(got, []uint32{uint32(init.Counts[i]/2 + 1)}) {
			t.Fatal("derived posting could not be found", i, got)
		}
		if (len(q.runs[i].directory) != 0) != (i >= len(init.Counts)-authSimilarityCachedDirectories) {
			t.Fatal("existing directory retention policy changed")
		}
		if fmt.Sprintf("%x", q.runs[i].digest) != init.Report.Runs[i].SHA256 {
			t.Fatal("verified digest changed")
		}
	}
	t.Logf("MA1930 measurement mode=%d cpu_ns=%d wall_ns=%d alloc=%d", mode, cpu, wall, b.TotalAlloc-a.TotalAlloc)
}
