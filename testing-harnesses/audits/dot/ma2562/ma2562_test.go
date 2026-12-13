package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA2562ExistingNativeFixture(t *testing.T) {
	s, e := OpenStore(os.Getenv("MA2562_STORE"))
	mustOK(t, e)
	defer s.Close()
	for _, deep := range []bool{true} {
		var reference []byte
		for rep := range 3 {
			for j := range 3 {
				arm := (j + rep) % 3
				var src VerifyResult
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				if arm < 2 {
					src, e = s.ma2562OriginalVerify(deep)
				} else {
					src, e = s.Verify(deep)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if !src.OK() || src.CurrentRootCount != 120000 || src.Deep != deep {
					t.Fatalf("invalid fixture or Verify result: roots=%d ok=%v", src.CurrentRootCount, src.OK())
				}
				raw, e := json.Marshal(src)
				mustOK(t, e)
				if reference == nil {
					reference = raw
				} else if !bytes.Equal(raw, reference) {
					t.Fatal("full report changed")
				}
				t.Logf("MA2562 deep=%v roots=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d", deep, src.CurrentRootCount, rep, arm, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
}
func TestMA2562RepresentationJobReportIdentity(t *testing.T) {
	s := repOpenStore(t, repModeShadow)
	for i := range 6 {
		b := repTestSQLite(2450+i, 4096, int64(i))
		_, e := s.PutObject("b", fmt.Sprintf("r-%02d", i), b, "application/octet-stream", nil)
		mustOK(t, e)
	}
	for i := range 20 {
		_, e := s.PutObject("b", fmt.Sprintf("raw-%02d", i), []byte(fmt.Sprint("not a representation ", i)), "text/plain", nil)
		mustOK(t, e)
	}
	rr, e := s.reachabilityScan(true, nil)
	mustOK(t, e)
	var stock, got VerifyResult
	s.ma2452StockDeepRepresentations(rr, &stock)
	s.verifyRepresentationsDeep(rr, &got)
	if stock.RepresentationsVerified != 6 || !reflect.DeepEqual(stock, got) {
		t.Fatalf("job set or result order differs (%d,%d)", stock.RepresentationsVerified, got.RepresentationsVerified)
	}
	// An ordinary unrelated file does not become a verification job.
	mustOK(t, os.WriteFile(filepath.Join(s.repRootsDir(), "unrelated.note"), []byte("example"), 0600))
	got = VerifyResult{}
	s.verifyRepresentationsDeep(rr, &got)
	if !reflect.DeepEqual(stock, got) {
		t.Fatal("unrelated directory entry changed result")
	}
}

func TestMA2562ListingFailure(t *testing.T) {
	s := repOpenStore(t, repModeShadow)
	for i := range 3 {
		_, e := s.PutObject("b", fmt.Sprintf("r-%02d", i), repTestSQLite(2562+i, 4096, int64(i)), "application/octet-stream", nil)
		mustOK(t, e)
	}
	rr, e := s.reachabilityScan(true, nil)
	mustOK(t, e)
	dir := s.repRootsDir()
	moved := dir + "-offline-test"
	mustOK(t, os.Rename(dir, moved))
	for _, kind := range []string{"absent", "not-a-directory"} {
		if kind == "not-a-directory" {
			mustOK(t, os.WriteFile(dir, []byte("not a directory"), 0600))
		}
		_, e := os.ReadDir(dir)
		if e == nil || os.IsNotExist(e) != (kind == "absent") {
			t.Fatal("unexpected fixture listing state", e)
		}
		var stock, got VerifyResult
		s.ma2452StockDeepRepresentations(rr, &stock)
		s.verifyRepresentationsDeep(rr, &got)
		if !reflect.DeepEqual(stock, got) || got.RepresentationsVerified != 0 {
			t.Fatal("fallback changed exact report", stock, got)
		}
	}
}
