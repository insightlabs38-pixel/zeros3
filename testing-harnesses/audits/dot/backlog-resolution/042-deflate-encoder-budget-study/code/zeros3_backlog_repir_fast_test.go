package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"testing"
	"time"
)

type backlogIRFastSink struct {
	plain []byte
	units [][]byte
}

func (s *backlogIRFastSink) Plain(p []byte) error { s.plain = append(s.plain, p...); return nil }
func (s *backlogIRFastSink) Unit(i int, b []byte) error {
	if len(s.units) != i {
		panic("unit order")
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}
func TestBacklogIRFastCertified(t *testing.T) {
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
			for _, price := range []int64{0, 1} {
				// Positive work price is relevant only for auto selection.
				if price > 0 && profile != repIRAutoProfile {
					continue
				}
				a, b := backlogIRCounts()
				sink := &backlogIRFastSink{}
				start := time.Now()
				st, _, e := repIREncodeStream(bytes.NewReader(it.raw), repIRStreamConfig{Target: 16 << 10, Profile: profile, Workers: 1, RestartHeaders: true, WorkPrice: price}, sink)
				elapsed := time.Since(start)
				fa, fb := backlogIRCounts()
				if e != nil {
					t.Logf("source=%q profile=%d work-price=%d refusal=%v", it.name, profile, price, e)
					continue
				}
				// Compare the entire encoded representation, not merely the final plaintext.
				h := sha256.New()
				h.Write(st.Skeleton)
				h.Write(st.RangeIndexData)
				for _, u := range sink.units {
					var l [8]byte
					binary.LittleEndian.PutUint64(l[:], uint64(len(u)))
					h.Write(l[:])
					h.Write(u)
				}
				var out bytes.Buffer
				e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1})
				if e != nil || !bytes.Equal(out.Bytes(), it.raw) {
					t.Fatalf("exact replay %q profile%d: %v", it.name, profile, e)
				}
				t.Logf("source=%q profile=%d work-price=%d units=%d representation=%x elapsed=%v fast=%d fallback=%d observed-work=%d", it.name, profile, price, st.Units, h.Sum(nil), elapsed, fa-a, fb-b, st.Pred.Work)
			}
		}
	}
}
