package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2845DirectLocator(t *testing.T) {
	path := os.Getenv("MA2845_INPUT")
	if kind := os.Getenv("MA2845_FIXTURE"); kind == "compressed" {
		root := t.TempDir()
		store, e := OpenStore(root)
		mustOK(t, e)
		defer store.Close()
		if os.Getenv("ZEROS3_PACK_FORMAT") == "2" {
			mustOK(t, store.ensureFeature(packHeaderV2Feature))
		}
		pieces := ma2808Payloads(t, "real-compressed", 8192)
		b, e := store.newPackBuilder(tierHot, newCompressor(true), len(pieces))
		mustOK(t, e)
		for _, d := range pieces {
			b.Add(sha256.Sum256(d), d)
		}
		staged, rows, e := b.Finish()
		mustOK(t, e)
		encoded := 0
		for _, r := range rows {
			if r.codec != packCodecRaw {
				encoded++
			}
		}
		if encoded < 1024 || b.v2 != (os.Getenv("ZEROS3_PACK_FORMAT") == "2") {
			t.Fatalf("not intended compressed/format fixture: %d %t", encoded, b.v2)
		}
		path = filepath.Join(root, fmt.Sprintf("%x", b.sum)+packFileSuffix)
		mustOK(t, os.Rename(staged, path))
	}
	if path == "" {
		t.Skip("native index scanner projection")
	}
	p, err := os.ReadFile(path)
	mustOK(t, err)
	rows, id, err := readPackLayout(bytes.NewReader(p), int64(len(p)))
	mustOK(t, err)
	if sha256.Sum256(p[:len(p)-64]) != id {
		t.Fatal("input identity mismatch")
	}
	actual := make([]locRec, len(rows))
	var worker packIndexWorker
	ref, start, end, err := worker.load(path, actual, 0, tierHot)
	mustOK(t, err)
	if start != 0 || end != len(rows) || ref.id != fmt.Sprintf("%x", id) {
		t.Fatal("native pack inventory disagreement")
	}
	out := make([]locRec, len(rows))
	br := bufio.NewReaderSize(nil, 256<<10)
	var seen packDigestSet
	parse := func(raw bool, dst []locRec) error {
		body, pick := p, scanPackLayout
		if raw {
			pick = ma2845Scan
		}
		var done int
		var info = packInfo{tier: tierHot}
		got, err := pick(bytes.NewReader(body), int64(len(body)), br, func(n uint64) {
			if n != uint64(len(dst)) {
				panic("fixture size")
			}
			seen.reset(n)
		}, func(i uint64, e *packEntry) error {
			dst[i].set(e, 0, tierHot)
			seen.add(&e.sha)
			info.count(e)
			done++
			return nil
		})
		if err != nil {
			return err
		}
		if got != id || done != len(dst) || info.stored != ref.stored || info.logical != ref.logical || info.deflated != ref.deflated {
			return fmt.Errorf("scan info mismatch")
		}
		return seen.check(done, func(i int) *[32]byte { return &dst[i].sum })
	}
	mustOK(t, parse(false, out))
	if !slices.Equal(actual, out) {
		t.Fatal("stock fixture locator mismatch")
	}
	mustOK(t, parse(true, out))
	if !slices.Equal(actual, out) {
		t.Fatal("compact fixture locator mismatch")
	}
	kind, arm := os.Getenv("MA2845_KIND"), os.Getenv("MA2845_MODE")
	const samples = 8
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	c, w := df72CPU(), time.Now()
	var state *packState
	for i := 0; i < samples; i++ {
		mustOK(t, parse(arm == "word", out))
		if kind == "locator" {
			// Actual index formation can mutate its passed in locator rows.
			state = &packState{packs: []packInfo{ref}}
			state.index(out)
		}
	}
	cpu, wall := df72CPU()-c, time.Since(w)
	runtime.ReadMemStats(&after)
	if state != nil {
		if state.distinct() != len(actual) {
			t.Fatal("native locator record count changed")
		}
		for i := 0; i < len(actual); i += 101 {
			got := state.best(&actual[i].sum)
			if got == nil || got.loc() != actual[i].loc() {
				t.Fatal("native locator point proof changed", i)
			}
		}
	}
	t.Logf("MA2845 shape=%s rows=%d arm=%s pair=%s exact=%s reps=%d alloc=%d cpu=%d wall=%d", kind, len(rows), arm, os.Getenv("MA2845_PAIR"), filepath.Base(path), samples, after.TotalAlloc-before.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
