package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func ma1656CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func ma1656DiskReadBytes(t *testing.T) int64 {
	t.Helper()
	data, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, line := range strings.Split(string(data), "\n") {
		if after, ok := strings.CutPrefix(line, "read_bytes: "); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(after), 10, 64)
			mustOK(t, e)
			return n
		}
	}
	t.Fatal("process storage-read counter unavailable")
	return 0
}

func ma1656Residency(t *testing.T, f *os.File) (int, int) {
	t.Helper()
	info, e := f.Stat()
	mustOK(t, e)
	n := info.Size()
	if n <= 0 || n > 64<<20 {
		t.Fatal("unexpected scratch segment size")
	}
	data, e := syscall.Mmap(int(f.Fd()), 0, int(n), syscall.PROT_NONE, syscall.MAP_SHARED)
	mustOK(t, e)
	defer func() { mustOK(t, syscall.Munmap(data)) }()
	vec := make([]byte, (len(data)+os.Getpagesize()-1)/os.Getpagesize())
	_, _, eno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&vec[0])))
	runtime.KeepAlive(data)
	runtime.KeepAlive(vec)
	if eno != 0 {
		t.Fatal("mincore failed", eno)
	}
	total := 0
	for _, v := range vec {
		total += int(v & 1)
	}
	return total, len(vec)
}

func ma1656Discard(t *testing.T, path string, cold bool) (int, int, int) {
	t.Helper()
	f, e := os.OpenFile(path, os.O_RDWR, 0)
	mustOK(t, e)
	defer func() { mustOK(t, f.Close()) }()
	pre, all := ma1656Residency(t, f)
	if !cold {
		return pre, pre, all
	}
	mustOK(t, f.Sync())
	_, _, e2 := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
	if e2 != 0 {
		t.Fatal("file-scoped DONTNEED not supported", e2)
	}
	after, _ := ma1656Residency(t, f)
	return pre, after, all
}

func TestMA1656TransactionCacheResidency(t *testing.T) {
	defer func() { ma1648Experiment = 0 }()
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
			key, e := loadTxnKey(dir)
			mustOK(t, e)
			dirents, e := os.ReadDir(filepath.Join(dir, segDirName))
			mustOK(t, e)
			var paths []string
			var scan []segScan
			for _, d := range dirents {
				if _, _, ok := parseSegName(d.Name()); !ok || d.IsDir() {
					continue
				}
				path := filepath.Join(dir, segDirName, d.Name())
				proof, e := scanSegmentFile(path)
				mustOK(t, e)
				if !proof.sealed && !proof.badHdr {
					paths = append(paths, path)
					scan = append(scan, proof)
				}
			}
			copyDir := t.TempDir()
			for i, p := range paths {
				input, e := os.Open(p)
				mustOK(t, e)
				dst := filepath.Join(copyDir, filepath.Base(p))
				output, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				mustOK(t, e)
				_, e = io.Copy(output, input)
				mustOK(t, e)
				mustOK(t, output.Sync())
				mustOK(t, output.Close())
				mustOK(t, input.Close())
				copied, e := scanSegmentFile(dst)
				mustOK(t, e)
				if !reflect.DeepEqual(scan[i], copied) {
					t.Fatal("copied segment proof differs")
				}
				paths[i] = dst
			}
			for _, cold := range []bool{false, true} {
				for pair := range 7 {
					for i := range 2 {
						arm := (pair + i) % 2
						ma1648Experiment = arm
						var pre, post, pages int
						for _, p := range paths {
							x, y, n := ma1656Discard(t, p, cold)
							pre += x
							post += y
							pages += n
						}
						ma1648Ops.Store(0)
						ma1648Bytes.Store(0)
						var a, b runtime.MemStats
						io0 := ma1656DiskReadBytes(t)
						runtime.ReadMemStats(&a)
						cpu, start := ma1656CPU(t), time.Now()
						var got []txnUnit
						for i, p := range paths {
							x, e := readTxnUnits(p, scan[i].entries, key, txnStoreTag(f.StoreID))
							mustOK(t, e)
							got = append(got, x...)
						}
						elapsed, wall := ma1656CPU(t)-cpu, time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						device := ma1656DiskReadBytes(t) - io0
						if !reflect.DeepEqual(verified, got) {
							t.Fatal("authenticated units changed", cold, arm)
						}
						t.Logf("MA1656 row lane=%s cold_advice=%v pair=%d arm=%d units=%d ops=%d bytes=%d disk_bytes=%d warm_pages=%d before_read_pages=%d total_pages=%d alloc=%d cpu_ns=%d wall_ns=%d", lane.name, cold, pair, arm, len(got), ma1648Ops.Load(), ma1648Bytes.Load(), device, pre, post, pages, b.TotalAlloc-a.TotalAlloc, elapsed, wall)
					}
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
