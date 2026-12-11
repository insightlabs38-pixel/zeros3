package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type lr541Span struct{ start, end int64 }

func lr541Merge(s []lr541Span, maxGap, maxSpan int64) (int, int64) {
	var n int
	var k int64
	var a, b int64
	for i, x := range s {
		if i == 0 {
			a, b = x.start, x.end
			continue
		}
		if x.start-b <= maxGap && max(b, x.end)-a <= maxSpan {
			b = max(b, x.end)
		} else {
			n++
			k += b - a
			a, b = x.start, x.end
		}
	}
	if len(s) > 0 {
		n++
		k += b - a
	}
	return n, k
}

func TestLR541SegmentReadGeometry(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	old := segMinSealBytes
	segMinSealBytes = 64 << 20
	t.Cleanup(func() { segMinSealBytes = old })
	for _, lane := range []struct {
		name   string
		n, max int
	}{{"dedup", 2048, 0}, {"mixed", 256, 24 << 10}, {"wide", 80, 96 << 10}} {
		t.Run(lane.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			var expected []byte
			for i := range lane.n {
				body := []byte("common short published body")
				if lane.max != 0 && i%3 != 0 {
					body = b4Body(17222+i*509, min(lane.max, (i%13+1)*lane.max/10))
				}
				_, e = s.PutObject("b", fmt.Sprintf("o%05d", i), body, "application/octet-stream", nil)
				mustOK(t, e)
				if i == lane.n-1 {
					expected = body
				}
			}
			f := s.formatSnapshot()
			mustOK(t, s.Close())
			verified, e := txnUnitsOf(dir, f, false, nil)
			mustOK(t, e)
			if len(verified) < lane.n {
				t.Fatal("fixture not on unsealed native publication", len(verified))
			}
			files, e := os.ReadDir(filepath.Join(dir, segDirName))
			mustOK(t, e)
			var allReads int
			var allBytes int64
			var plans [][]lr541Span
			var markerUnits int
			for _, de := range files {
				if _, _, ok := parseSegName(de.Name()); !ok || de.IsDir() {
					continue
				}
				path := filepath.Join(dir, segDirName, de.Name())
				sc, e := scanSegmentFile(path)
				mustOK(t, e)
				if sc.sealed || sc.badHdr {
					continue
				}
				f, e := os.Open(path)
				mustOK(t, e)
				var spans []lr541Span
				for _, entry := range sc.entries {
					if entry.stored < txnFixedBytes {
						continue
					}
					var tag [4]byte
					off := int64(entry.off)
					_, e = f.ReadAt(tag[:], off)
					mustOK(t, e)
					allReads++
					allBytes += 4
					end := off + 4
					if string(tag[:]) == txnMagic {
						markerUnits++
						end = off + int64(entry.stored)
						allReads++
						allBytes += int64(entry.stored)
					}
					spans = append(spans, lr541Span{off, end})
				}
				mustOK(t, f.Close())
				plans = append(plans, spans)
			}
			if markerUnits != len(verified) {
				t.Fatal("read geometry did not match verified rows", markerUnits, len(verified))
			}
			for _, gap := range []int64{0, 128, 512, 4096} {
				for _, limit := range []int64{16 << 10, 32 << 10, 64 << 10} {
					var n int
					var b int64
					for _, p := range plans {
						x, y := lr541Merge(p, gap, limit)
						n += x
						b += y
					}
					t.Logf("LR541 row lane=%s units=%d gap=%d limit=%d base_ops=%d base_bytes=%d modeled_ops=%d modeled_bytes=%d", lane.name, markerUnits, gap, limit, allReads, allBytes, n, b)
				}
			}
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			h, signer := newTestServerAndSignerFor(t, s)
			uri := fmt.Sprintf("/b/o%05d", lane.n-1)
			req := httptest.NewRequest(http.MethodGet, uri, nil)
			signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), expected) {
				t.Fatal("valid signed reopened body changed", w.Code)
			}
		})
	}
}
