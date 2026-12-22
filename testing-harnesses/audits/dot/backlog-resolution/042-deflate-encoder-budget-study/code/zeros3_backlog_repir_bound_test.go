package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"io"
	"os"
	"testing"
	"time"
)

type backlogIRSink struct {
	plain []byte
	units [][]byte
}

func (s *backlogIRSink) Plain(p []byte) error { s.plain = append(s.plain, p...); return nil }
func (s *backlogIRSink) Unit(i int, b []byte) error {
	if len(s.units) != i {
		panic("unit order")
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}

type backlogBoundStats struct {
	n, eligible, budgetFail, violation int64
	work, upper, budget                int64
}

func TestBacklogIRLegacyBudgetBound(t *testing.T) {
	type item struct {
		name string
		raw  []byte
	}
	var items []item
	for _, p := range []string{os.Getenv("ZEROS3_BACKLOG_GZIP"), "/usr/share/kicad/resources/images.tar.gz"} {
		gz, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h, e := repDFGzipHeader(bytes.NewReader(gz))
		if e != nil {
			t.Fatal(e)
		}
		items = append(items, item{p, gz[len(h) : len(gz)-8]})
	}
	// Actual DEFLATE streams from the shipped ZIP/JAR, no re-encoding.
	z, e := zip.OpenReader("/usr/share/java/pdfbox-1.8.16.jar")
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	count := 0
	for _, f := range z.File {
		if f.Method != zip.Deflate || f.UncompressedSize64 < 32768 || f.UncompressedSize64 > 2<<20 {
			continue
		}
		r, e := f.OpenRaw()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		if e != nil {
			t.Fatal(e)
		}
		items = append(items, item{f.Name, b})
		count++
		if count == 6 {
			break
		}
	}
	// Source text compressed with the installed Go writer as a distinct control.
	src, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_IR_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	var fl bytes.Buffer
	w, e := flate.NewWriter(&fl, 6)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(src); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	items = append(items, item{"Go-writer-source", fl.Bytes()})
	for _, it := range items {
		for _, profile := range []uint8{0, 1, 7, 9, 10, repIRAutoProfile} {
			stats := map[uint8]*backlogBoundStats{}
			backlogIRUnitObserve = func(p uint8, work, budget, bound int64) {
				s := stats[p]
				if s == nil {
					s = &backlogBoundStats{}
					stats[p] = s
				}
				s.n++
				s.work += work
				s.upper += bound
				s.budget += budget
				if bound <= budget {
					s.eligible++
				}
				if work > budget {
					s.budgetFail++
				}
				if work > bound {
					s.violation++
				}
			}
			sink := &backlogIRSink{}
			start := time.Now()
			st, _, e := repIREncodeStream(bytes.NewReader(it.raw), repIRStreamConfig{Target: 16 << 10, Profile: profile, Workers: 1, RestartHeaders: true}, sink)
			backlogIRUnitObserve = nil
			for p, s := range stats {
				t.Logf("source=%q requested=%d profile=%d units=%d bound-certifiable=%d stock-over-budget=%d bound-violations=%d work=%d upper=%d budget=%d", it.name, profile, p, s.n, s.eligible, s.budgetFail, s.violation, s.work, s.upper, s.budget)
				if s.violation > 0 {
					t.Fatal("upper bound below actual legacy work")
				}
			}
			if e != nil {
				t.Logf("source=%q requested=%d encode-refusal=%v", it.name, profile, e)
				continue
			}
			var out bytes.Buffer
			e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1})
			if e != nil || !bytes.Equal(out.Bytes(), it.raw) {
				t.Fatalf("exact replay %q profile%d: %v", it.name, profile, e)
			}
			t.Logf("source=%q requested=%d encoded-units=%d elapsed=%v stream=%x", it.name, profile, st.Units, time.Since(start), sha256.Sum256(out.Bytes()))
		}
	}
}
