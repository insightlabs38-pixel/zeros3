//go:build linux && amd64

package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func lr26CPU(t testing.TB) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func lr26IO(t testing.TB) int64 {
	t.Helper()
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if a, ok := strings.CutPrefix(l, "read_bytes:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(a), 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			return n
		}
	}
	t.Fatal("read_bytes unavailable")
	return 0
}
func lr26Cold(t testing.TB, st *packState) {
	t.Helper()
	for _, ix := range st.levels {
		if ix.run != nil {
			if _, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, ix.run.run.f.Fd(), 0, 0, 4, 0, 0); e != 0 {
				t.Fatal(e)
			}
		}
	}
}
func lr26Copy(src, dst string) error {
	return filepath.WalkDir(src, func(p string, f os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		q := filepath.Join(dst, rel)
		if f.IsDir() {
			return os.MkdirAll(q, 0o700)
		}
		if !f.Type().IsRegular() {
			return fmt.Errorf("unsupported fixture file %q", rel)
		}
		in, e := os.Open(p)
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := os.Create(q)
		if e != nil {
			return e
		}
		_, e = io.Copy(out, in)
		ce := out.Close()
		if e == nil {
			e = ce
		}
		return e
	})
}
func lr26Mem(t *testing.T, st *packState) (int64, int64) {
	t.Helper()
	var records, tables int64
	for _, ix := range st.levels {
		if ix.run == nil && ix.disk == nil {
			records += int64(cap(ix.recs)+cap(ix.dups)) * int64(unsafe.Sizeof(locRec{}))
			tables += int64(cap(ix.tbl)) * 4
		}
	}
	return records, tables
}
func lr26Meta(t *testing.T, s *Store, phase string) {
	t.Helper()
	l := s.LocatorStats()
	records, tables := lr26Mem(t, s.packSnap())
	t.Logf("LR26META phase=%s cap=%d levels=%d runs=%d rows=%d resident=%d diskB=%d diskSynopsisB=%d residentRecordB=%d residentTableB=%d builds=%d spills=%d merges=%d purges=%d writeB=%d writtenRows=%d fallbacks=%d", phase, locResidentRecords, l.Levels, l.Runs, l.RunRows, l.ResidentRecords, l.RunFileBytes, l.RunResidentByte, records, tables, l.Builds, l.Spills, l.Merges, l.Purges, l.BytesWritten, l.RowsWritten, l.Fallbacks)
}

type lr26Probe struct {
	k      [32]byte
	exists bool
}

func lr26ProbePerf(t *testing.T, s *Store, keys []lr26Probe, label string, cold bool) {
	t.Helper()
	st := s.packSnap()
	for rep := 0; rep < 6; rep++ {
		if cold {
			lr26Cold(t, st)
		} else {
			for _, p := range keys {
				st.best(&p.k)
			}
		}
		a := lr26IO(t)
		cpu := lr26CPU(t)
		w := time.Now()
		rs := s.LocatorStats().RowsRead
		n := 0
		for i := range keys {
			p := &keys[(i+rep*61)%len(keys)]
			r := st.best(&p.k)
			if (r != nil) != p.exists || r != nil && r.sum != p.k {
				t.Fatal("wrong indexed answer")
			}
			if r != nil {
				n++
			}
		}
		wall := time.Since(w).Microseconds()
		cpu = lr26CPU(t) - cpu
		physicalB := lr26IO(t) - a
		t.Logf("LR26PROBE phase=%s cap=%d coldHint=%t n=%d hits=%d rep=%d cpuUS=%d wallUS=%d deviceReadB=%d rightRows=%d", label, locResidentRecords, cold, len(keys), n, rep, cpu, wall, physicalB, s.LocatorStats().RowsRead-rs)
	}
}

func lr26Signed(t *testing.T, s *Store, bucket string, want map[string][]byte) {
	t.Helper()
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	n := 0
	for _, k := range keys {
		for i := 0; i < 2; i++ {
			b := want[k]
			hdr := map[string]string{}
			status := 200
			if i == 1 {
				hdr["Range"] = fmt.Sprintf("bytes=0-%d", len(b)/2-1)
				b = b[:len(b)/2]
				status = 206
			}
			r := doSignedRequest(t, ts.Client(), ts.URL, signer, "GET", "/"+bucket+"/"+k, nil, hdr)
			raw, e := io.ReadAll(r.Body)
			r.Body.Close()
			if e != nil || r.StatusCode != status || !bytes.Equal(raw, b) {
				t.Fatalf("signed %s status=%d: %v", k, r.StatusCode, e)
			}
			n++
		}
	}
	t.Logf("LR26SIGNED cap=%d requests=%d", locResidentRecords, n)
}
func lr26Single(t *testing.T, dir string) (*Store, int64) {
	t.Helper()
	b := lr26CPU(t)
	w := time.Now()
	s, e := openStoreWith(dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	s.locMergeWait()
	t.Logf("LR26OPEN cap=%d cpuUS=%d wallUS=%d", locResidentRecords, lr26CPU(t)-b, time.Since(w).Microseconds())
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return s, int64(m.HeapAlloc)
}
func TestLR26ResidentReopen(t *testing.T) {
	n := df18Env("LR26_N", 131072)
	base := t.TempDir()
	df18Fixture(t, base, df18Spec{Records: n, PackRecords: 1024, DupPermille: 125, Seed: 2629})
	capNow := 0
	if v := os.Getenv("LR26_LIMIT"); v != "" {
		var e error
		capNow, e = strconv.Atoi(v)
		if e != nil || capNow < 0 {
			t.Fatal("bad LR26_LIMIT")
		}
	}
	df21Resident(t, capNow)
	dir := filepath.Join(t.TempDir(), "clone")
	if e := lr26Copy(base, dir); e != nil {
		t.Fatal(e)
	}
	runtime.GC()
	var initial runtime.MemStats
	runtime.ReadMemStats(&initial)
	s, heap := lr26Single(t, dir)
	lr26Meta(t, s, "first")
	t.Logf("LR26HEAP cap=%d phase=first deltaHeapB=%d", capNow, heap-int64(initial.HeapAlloc))
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	s, heap = lr26Single(t, dir)
	defer s.Close()
	lr26Meta(t, s, "reopen")
	t.Logf("LR26HEAP cap=%d phase=reopen deltaHeapB=%d", capNow, heap-int64(initial.HeapAlloc))
	rnd := rand.New(rand.NewPCG(2629, 36))
	var keys []lr26Probe
	for i := 0; i < 768; i++ {
		k := rnd.IntN(n)
		exists := i%4 != 0
		if !exists {
			k += n
		}
		keys = append(keys, lr26Probe{df18Digest(k), exists})
	}
	for _, cold := range []bool{false, true} {
		lr26ProbePerf(t, s, keys, "uniform", cold)
	}
	if e := s.CreateBucket("verified"); e != nil {
		t.Fatal(e)
	}
	want := make(map[string][]byte)
	for i := range 16 {
		k := fmt.Sprintf("obj%03d", i)
		p := df18Payload((13 + i*3221) % n)
		if _, e := s.PutObject("verified", k, p, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		want[k] = p
	}
	lr26Signed(t, s, "verified", want)
}
