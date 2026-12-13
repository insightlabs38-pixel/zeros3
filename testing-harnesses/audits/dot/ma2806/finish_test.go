package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA2806Finish(t *testing.T) {
	name := os.Getenv("MA2806_SHAPE")
	if name == "" {
		t.Skip("native paired pack writer fixture only")
	}
	n, e := strconv.Atoi(os.Getenv("MA2806_ROWS"))
	mustOK(t, e)
	corpus := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	expected := os.Getenv("MA2806_VERSION")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	if expected == "2" {
		mustOK(t, s.ensureFeature(packHeaderV2Feature))
	}
	var comp *packCompressor
	if name == "mixed" {
		comp = newCompressor(true)
	}
	b, e := s.newPackBuilder(tierHot, comp, n)
	mustOK(t, e)
	defer b.Abort()
	if b.v2 != (expected == "2") {
		t.Fatal("incorrect physical variant", expected, b.v2)
	}
	for i := 0; i < n; i++ {
		p := corpus[64*i : 64*(i+1)]
		if name == "mixed" && i%2 == 1 {
			const sentence = "native authority record pack index sequence\n"
			p = make([]byte, 1024)
			for j := range p {
				p[j] = sentence[j%len(sentence)]
			}
			binary.LittleEndian.PutUint32(p[:4], uint32(i))
		}
		b.Add(sha256.Sum256(p), p)
	}
	// Flush payload outside timing. Finish still writes, verifies CRC,
	// hashes and fsyncs the complete index/footer in both arms.
	mustOK(t, b.w.Flush())
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, t0 := df72CPU(), time.Now()
	path, es, e := b.Finish()
	elapsed, cpu := time.Since(t0), df72CPU()-c
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	defer os.Remove(path)
	if len(es) != n {
		t.Fatal("wrong entry count")
	}
	r, e := os.Open(path)
	mustOK(t, e)
	defer r.Close()
	f, e := r.Stat()
	mustOK(t, e)
	entries, decl, e := readPackLayout(r, f.Size())
	mustOK(t, e)
	if n != len(entries) || decl != b.sum {
		t.Fatal("native index verification differs")
	}
	enc := 0
	for i, x := range entries {
		if x != es[i] {
			t.Fatal("native entry differs", i)
		}
		if x.codec != packCodecRaw {
			enc++
		}
	}
	if name == "mixed" && enc == 0 {
		t.Fatal("expected genuine compressed records")
	}
	h := sha256.New()
	_, e = io.Copy(h, io.NewSectionReader(r, 0, f.Size()-packFooterSize))
	mustOK(t, e)
	if !bytes.Equal(h.Sum(nil), decl[:]) {
		t.Fatal("native body checksum differs")
	}
	full := sha256.New()
	_, e = io.Copy(full, io.NewSectionReader(r, 0, f.Size()))
	mustOK(t, e)
	t.Logf("MA2806 shape=%s version=%s arm=%s pair=%s rows=%d encoded=%d bytes=%d sha=%x body=%x wall=%d cpu=%d alloc=%d",
		name, expected, os.Getenv("MA2806_FINISH"), os.Getenv("MA2806_PAIR"), n, enc, f.Size(), full.Sum(nil), decl, elapsed.Nanoseconds(), cpu.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
}
