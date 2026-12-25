package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type pipeCensus1107 struct {
	tasks, single, multi, fallback          int
	maxQueue, maxReady                      int
	maxInflight, maxReadyBytes, maxCapacity int64
	boundaryCalls, notReady                 int
	boundaryNS, notReadyNS                  int64
}

func TestBacklogPipeGroup1107(t *testing.T) {
	for _, varied := range []bool{false, true} {
		for _, workers := range []int{2, 3} {
			t.Run(fmt.Sprintf("varied=%t/workers=%d", varied, workers), func(t *testing.T) { runBacklogPipeGroup1107(t, varied, workers) })
		}
	}
}
func runBacklogPipeGroup1107(t *testing.T, varied bool, workers int) {
	w := os.Getenv("ZEROS3_BACKLOG_1107_ROOT")
	files := []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "elf116-corpus/rg-14.1.1.elf", "dex111-corpus/kiss-228.dex"}
	src := make([][]byte, len(files))
	for i, f := range files {
		b, e := os.ReadFile(filepath.Join(w, f))
		if e != nil {
			t.Fatal(e)
		}
		src[i] = b[:min(len(b), 2<<20)]
	}
	oldSeg := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldSeg }()
	oldW, oldTasks := pipeWorkers, pipeMaxTasks
	pipeWorkers = workers
	defer func() { pipeWorkers, pipeMaxTasks = oldW, oldTasks }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var contiguous []byte
	var sources []ComposeSource
	var m []manifestV1
	for i, b := range src {
		k := fmt.Sprintf("src/%d", i)
		if _, e = s.PutObject("b", k, b, "", nil); e != nil {
			t.Fatal(e)
		}
		sources = append(sources, ComposeSource{Bucket: "b", Key: k})
		_, man, e := s.HeadObject("b", k)
		if e != nil {
			t.Fatal(e)
		}
		m = append(m, man)
		contiguous = append(contiguous, b...)
	}
	if _, e = s.PutObject("b", "contiguous", contiguous, "", nil); e != nil {
		t.Fatal(e)
	}
	// Round-robin immutable actual source manifest chunks.
	var ranges []ComposeRange
	var fragmented []byte
	offs := make([]int64, len(src))
	for j := 0; ; j++ {
		more := false
		for i, man := range m {
			if j >= len(man.Chunks) {
				continue
			}
			more = true
			c := man.Chunks[j]
			idx := i
			n := c.Length
			ranges = append(ranges, ComposeRange{Source: &idx, Offset: offs[i], Length: &n})
			fragmented = append(fragmented, src[i][offs[i]:offs[i]+n]...)
			offs[i] += n
		}
		if !more {
			break
		}
	}
	putCompose := func(key string, ss []ComposeSource, rs []ComposeRange, body []byte) {
		n := int64(len(body))
		sha := fmt.Sprintf("%x", sha256.Sum256(body))
		r, e := s.Compose(context.Background(), ComposeRequest{Version: 2, Bucket: "b", Key: key, Sources: ss, Ranges: rs, Size: &n, SHA256: sha, CutAtRanges: true})
		if e != nil || r.Size != n || r.SHA256 != sha {
			t.Fatal("compose", e, r)
		}
		t.Logf("pipegroup1107 compose=%s reused=%d pieces=%d", key, r.Reused, r.Pieces)
	}
	putCompose("fragmented", sources, ranges, fragmented)
	// Many native small loose roots composed without repacking; verify actual fallback count later.
	var looseSources []ComposeSource
	var loose []byte
	var looseSizes, looseOffsets []int
	for i := 0; i < 512; i++ {
		n := 8192
		if varied {
			n = []int{4096, 8192, 16384, 32768}[(i/4)%4]
		}
		looseOffsets = append(looseOffsets, len(loose))
		looseSizes = append(looseSizes, n)
		f := i % len(src)
		off := ((i / len(src)) * 16384) % (len(src[f]) - n)
		b := src[f][off : off+n]
		k := fmt.Sprintf("loose/%04d", i)
		if _, e = s.PutObject("b", k, b, "", nil); e != nil {
			t.Fatal(e)
		}
		looseSources = append(looseSources, ComposeSource{Bucket: "b", Key: k})
		loose = append(loose, b...)
	}
	putCompose("loose", looseSources, nil, loose)
	// Alternate runs of small loose objects with ranges from independently packed sources.
	mixedSources := append(append([]ComposeSource{}, looseSources...), sources...)
	var mixedRanges []ComposeRange
	var mixed []byte
	for i := 0; i < 128; i++ {
		for j := 0; j < 4; j++ {
			idx := i*4 + j
			length := int64(looseSizes[idx])
			mixedRanges = append(mixedRanges, ComposeRange{Source: &idx, Length: &length})
			mixed = append(mixed, loose[looseOffsets[idx]:looseOffsets[idx]+looseSizes[idx]]...)
		}
		idx := len(looseSources) + i%len(src)
		b := src[i%len(src)]
		off := int64((i / 4) * 32768 % (len(b) - 32768))
		n := int64(32768)
		mixedRanges = append(mixedRanges, ComposeRange{Source: &idx, Offset: off, Length: &n})
		mixed = append(mixed, b[off:off+n]...)
	}
	putCompose("mixed", mixedSources, mixedRanges, mixed)

	for _, key := range []string{"contiguous", "fragmented", "loose", "mixed"} {
		expected := map[string][]byte{"contiguous": contiguous, "fragmented": fragmented, "loose": loose, "mixed": mixed}[key]
		entry, man, e := s.HeadObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		sm, e := newServedManifest(man, entry.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		for _, limit := range []int{4, 16} {
			pipeMaxTasks = limit
			for trial := 0; trial < 6; trial++ {
				for j := 0; j < 4; j++ {
					mode := []int{0, 2, 4, 8}[(j+trial)%4]
					tr := &packTrace{}
					s.packTrace = tr
					s.pipeStreams.Add(1)
					r := s.newPipeReader(sm, byteRange{start: 0, end: int64(len(expected)) - 1})
					r.groupLoose = mode != 0
					r.looseTaskMax = mode
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					h := sha256.New()
					seen := map[int]bool{}
					var c pipeCensus1107
					for {
						boundary := r.cur == nil || r.curK >= r.cur.n
						notReady := false
						if boundary && len(r.queue) > 0 {
							select {
							case <-r.queue[0].done:
							default:
								notReady = true
							}
						}
						start := time.Now()
						x, e := r.next()
						elapsed := time.Since(start)
						if e == io.EOF {
							break
						}
						if e != nil {
							r.close()
							t.Fatal(e)
						}
						h.Write(x)
						if boundary {
							c.boundaryCalls++
							c.boundaryNS += elapsed.Nanoseconds()
							if notReady {
								c.notReady++
								c.notReadyNS += elapsed.Nanoseconds()
							}
						}
						c.maxQueue = max(c.maxQueue, len(r.queue))
						c.maxInflight = max(c.maxInflight, r.inflight)
						ready := 0
						var payload, capacity int64
						observe := func(task *pipeTask) {
							if task == nil {
								return
							}
							if !seen[task.first] {
								seen[task.first] = true
								c.tasks++
								if task.locs == nil {
									c.fallback++
								} else if task.n == 1 {
									c.single++
								} else {
									c.multi++
								}
							}
							select {
							case <-task.done:
								ready++
								payload += task.bytes
								if task.pr != nil {
									capacity += int64(cap(task.pr.buf) + cap(task.pr.arena))
								} else {
									for _, b := range task.data {
										capacity += int64(cap(b))
									}
								}
							default:
							}
						}
						observe(r.cur)
						for _, q := range r.queue {
							observe(q)
						}
						c.maxReady = max(c.maxReady, ready)
						c.maxReadyBytes = max(c.maxReadyBytes, payload)
						c.maxCapacity = max(c.maxCapacity, capacity)
					}
					r.close()
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					if [32]byte(h.Sum(nil)) != sha256.Sum256(expected) || r.inflight != 0 || r.cur != nil || len(r.queue) != 0 || s.pipeStreams.Load() != 0 {
						t.Fatal("exact stream/close")
					}
					t.Logf("pipegroup1107 varied=%t workers=%d key=%s limit=%d trial=%d mode=%d chunks=%d wall_ns=%d alloc=%d readats=%d runs=%d stored=%d census=%+v", varied, workers, key, limit, trial, mode, sm.chunkCount(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, tr.ReadAts.Load(), tr.Runs.Load(), tr.StoredBytes.Load(), c)
				}
			}
		}
		// Early close returns all ownership, without requiring full consumption.
		s.pipeStreams.Add(1)
		r := s.newPipeReader(sm, byteRange{start: 0, end: int64(len(expected)) - 1})
		b, e := r.next()
		if e != nil || !bytes.Equal(b, expected[:len(b)]) {
			t.Fatal("early range", e)
		}
		r.close()
		if r.inflight != 0 || r.cur != nil || len(r.queue) != 0 || s.pipeStreams.Load() != 0 {
			t.Fatal("early close ownership")
		}
	}
	s.packTrace = nil
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", v, e)
	}
}
