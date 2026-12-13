package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA2760GroupedHistoryScan(t *testing.T) {
	ratio, e := strconv.Atoi(os.Getenv("MA2760_SURVIVE"))
	if e != nil {
		t.Skip("native paired fixture only")
	}
	const n = 2304
	b9Grouped(t, 256<<10)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	old, want := ma2744Records(t, n, 1)
	add := func(f [][]byte) {
		s.auth.pubMu.Lock()
		defer s.auth.pubMu.Unlock()
		mustOK(t, s.agAppend(f, nil))
	}
	var base [][]byte
	for i, frame := range old {
		base = append(base, frame)
		if i%41 == 0 {
			// A deciding retirement of a key with no older content, spread
			// through groups so the existing tomb-drop path is exercised.
			base = append(base, agTomb(ma2744Digest(1000000+i), 1))
		}
	}
	add(base)
	old, base = nil, nil
	// Repeated valid generations accumulate old sequence rosters.
	for g := uint64(2); g <= 5; g++ {
		var history [][]byte
		for i := 0; i < n; i++ {
			k := ma2744Digest(i)
			w, ok := want[k]
			if !ok || i%100 < ratio {
				continue
			}
			rec, e := unmarshalAuthRecord(w)
			mustOK(t, e)
			rec.Gen = g
			d, e := rec.marshal()
			mustOK(t, e)
			history = append(history, agFrame(agRecordFrame, d))
			want[k] = d
		}
		add(history)
	}
	var moved [][]byte
	for i := 0; i < n; i++ {
		k := ma2744Digest(i)
		w, ok := want[k]
		if !ok || i%100 < ratio {
			continue
		}
		if i%3 == 0 {
			moved = append(moved, agTomb(k, 6))
			delete(want, k)
		} else {
			rec, e := unmarshalAuthRecord(w)
			mustOK(t, e)
			rec.Gen++
			d, e := rec.marshal()
			mustOK(t, e)
			moved = append(moved, agFrame(agRecordFrame, d))
			want[k] = d
		}
	}
	add(moved)
	moved = nil
	var a, b, sampling runtime.MemStats
	var atCopy int64
	if os.Getenv("MA2760_HEAP") == "1" {
		withTestHook(t, func(p string) {
			if p == "ma2745-before-copy" {
				runtime.GC()
				runtime.ReadMemStats(&sampling)
				atCopy = int64(sampling.HeapAlloc) - int64(a.HeapAlloc)
			}
		})
	}
	runtime.GC()
	runtime.ReadMemStats(&a)
	c0, start := df72CPU(), time.Now()
	rep, e := s.agCompact(false)
	wall, cpu := time.Since(start), df72CPU()-c0
	runtime.ReadMemStats(&b)
	mustOK(t, e)
	if rep.Compacted < 5 || rep.FramesCopied == 0 || rep.TombsDropped == 0 {
		t.Fatal("did not exercise grouped carry and old tombs", rep)
	}
	if os.Getenv("MA2760_HEAP") == "1" && atCopy == 0 {
		t.Fatal("missing pre-copy sample")
	}
	mustOK(t, s.Close())
	files, e := os.ReadDir(filepath.Join(dir, "bodies", agDirName))
	mustOK(t, e)
	h := sha256.New()
	raw, e := json.Marshal(rep)
	mustOK(t, e)
	h.Write(raw)
	for _, p := range files {
		if p.IsDir() {
			continue
		}
		d, e := os.ReadFile(filepath.Join(dir, "bodies", agDirName, p.Name()))
		mustOK(t, e)
		if len(d) < agHeaderLen || string(d[:4]) != agMagic {
			continue
		}
		io.WriteString(h, p.Name())
		h.Write(d)
	}
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	for i := 0; i < n; i++ {
		k := ma2744Digest(i)
		w := want[k]
		d, _, e := re.agLoadRecord(k)
		mustOK(t, e)
		if !bytes.Equal(w, d) {
			t.Fatal("winner or retirement changed", i)
		}
	}
	t.Logf("MA2760 live_share=%d arm=%s pair=%s heap_mode=%s elapsed_ns=%d cpu_ns=%d alloc=%d live_delta=%d groups=%d copied=%d bytes=%d retired=%d select_ns=%d sha256=%x",
		ratio, os.Getenv("MA2760_MODE"), os.Getenv("MA2760_PAIR"), os.Getenv("MA2760_HEAP"), wall.Nanoseconds(), cpu.Nanoseconds(),
		b.TotalAlloc-a.TotalAlloc, atCopy, rep.Compacted, rep.FramesCopied, rep.BytesCopied, rep.TombsDropped, ma2760SelectNS.Load(), h.Sum(nil))
}
