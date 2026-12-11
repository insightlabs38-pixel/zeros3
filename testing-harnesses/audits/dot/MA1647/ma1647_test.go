package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1647CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA1647SegmentScannerAllocations(t *testing.T) {
	defer func() { ma1647Experiment = 0 }()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	old := segMinSealBytes
	segMinSealBytes = 64 << 20
	t.Cleanup(func() { segMinSealBytes = old })
	for _, lane := range []struct {
		name              string
		rows, skip, width int
	}{{"dense", 4096, 4096, 0}, {"variable", 256, 0, 32 << 10}, {"wide-after-narrow", 272, 192, 96 << 10}} {
		t.Run(lane.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			var golden []byte
			for i := range lane.rows {
				b := []byte("immutable release body")
				if i >= lane.skip && lane.width > 0 && i%3 != 0 {
					b = b4Body(781659+i*31, min(lane.width, (i%7+1)*lane.width/5))
				}
				_, e = s.PutObject("b", fmt.Sprintf("k%05d", i), b, "application/octet-stream", nil)
				mustOK(t, e)
				if i == lane.rows-1 {
					golden = b
				}
			}
			mustOK(t, s.Close())
			var paths []string
			var expected []segScan
			var total int
			entries, e := os.ReadDir(filepath.Join(dir, segDirName))
			mustOK(t, e)
			ma1647Experiment = 0
			for _, d := range entries {
				if _, _, ok := parseSegName(d.Name()); !ok || d.IsDir() {
					continue
				}
				p := filepath.Join(dir, segDirName, d.Name())
				v, e := scanSegmentFile(p)
				mustOK(t, e)
				if v.sealed || v.badHdr {
					continue
				}
				paths, expected = append(paths, p), append(expected, v)
				total += len(v.entries)
			}
			if total < lane.rows {
				t.Fatal("too few rows in actual active segments", total)
			}
			for pair := range 7 {
				for slot := range 4 {
					arm := (pair + slot) % 4
					ma1647Experiment = arm
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1647CPU(t)
					scan := make([]segScan, len(paths))
					capacity := 0
					for i, p := range paths {
						scan[i], e = scanSegmentFile(p)
						mustOK(t, e)
						capacity += cap(scan[i].entries)
					}
					ns := ma1647CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(scan, expected) {
						t.Fatal("changed scanner output", arm)
					}
					t.Logf("MA1647 row lane=%s pair=%d arm=%d entries=%d cap=%d alloc=%d count=%d cpu_ns=%d", lane.name, pair, arm, total, capacity, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ns)
				}
			}
			for arm := range 4 {
				ma1647Experiment = arm
				s, e = OpenStore(dir)
				mustOK(t, e)
				h, signer := newTestServerAndSignerFor(t, s)
				uri := fmt.Sprintf("/b/k%05d", lane.rows-1)
				q := httptest.NewRequest(http.MethodGet, uri, nil)
				signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), golden) {
					t.Fatal("exact signed reopen", arm)
				}
				mustOK(t, s.Close())
			}
		})
	}
}
