package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2841DirectLocator(t *testing.T) {
	path := os.Getenv("MA2841_INPUT")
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
	at := binary.LittleEndian.Uint64(p[len(p)-48:])
	lab := make([]byte, int(at)+8+40*len(rows)+64)
	copy(lab, p[:at])
	copy(lab[at:], "LABRAW40")
	index := lab[at+8 : len(lab)-64]
	for i, r := range rows {
		if !r.v2 || r.codec != packCodecRaw || r.stored != r.logical || r.off >= 1<<32 {
			t.Fatal("not eligible raw V2")
		}
		b := index[40*i:][:40]
		copy(b, r.sha[:])
		binary.LittleEndian.PutUint32(b[32:], uint32(r.off))
		binary.LittleEndian.PutUint32(b[36:], r.stored)
	}
	f := lab[len(lab)-64:]
	copy(f, "LABF")
	binary.LittleEndian.PutUint64(f[8:], uint64(len(rows)))
	binary.LittleEndian.PutUint64(f[16:], at)
	copy(f[24:], id[:])
	binary.LittleEndian.PutUint32(f[56:], crc32.Checksum(index, packCRC))
	binary.LittleEndian.PutUint32(f[60:], crc32.Checksum(f[:60], packCRC))
	// Write both inputs with the same OS-file path and flush them before
	// timing. The alternate footer is intentionally only a lab format.
	write := func(name string, contents []byte) string {
		file := filepath.Join(t.TempDir(), name)
		f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		mustOK(t, err)
		n, err := f.Write(contents)
		mustOK(t, err)
		if n != len(contents) {
			t.Fatal("short fixture write", n)
		}
		mustOK(t, f.Sync())
		mustOK(t, f.Close())
		return file
	}
	realPath, labPath := write("stock.lab", p), write("raw40.lab", lab)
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
		body, pick, path := p, scanPackLayout, realPath
		if raw {
			body, pick, path = lab, ma2840Scan, labPath
		}
		var done int
		var info = packInfo{tier: tierHot}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		var reader io.ReaderAt = f
		got, err := pick(reader, int64(len(body)), br, func(n uint64) {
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
	kind, arm := os.Getenv("MA2841_KIND"), os.Getenv("MA2841_MODE")
	const samples = 8
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	c, w := df72CPU(), time.Now()
	var state *packState
	for i := 0; i < samples; i++ {
		mustOK(t, parse(arm == "raw40", out))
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
	t.Logf("MA2841 shape=%s rows=%d arm=%s pair=%s exact=%s reps=%d alloc=%d cpu=%d wall=%d", kind, len(rows), arm, os.Getenv("MA2841_PAIR"), filepath.Base(path), samples, after.TotalAlloc-before.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
