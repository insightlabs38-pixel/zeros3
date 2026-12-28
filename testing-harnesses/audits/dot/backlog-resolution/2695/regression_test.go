package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeListTimestampAdmission2695(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	var keys []string
	var bodies [][]byte
	var staged []TransactionChange
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 1200 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 256<<10 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		bodies = append(bodies, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	if len(keys) < 1100 {
		t.Fatal("actual corpus", len(keys))
	}
	must(s.CreateBucket("control"))
	cred := Credentials{AccessKeyID: "LOCAL2695", SecretAccessKey: "OwnedListTimeFixture"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	page, e := s.listObjects("fixture", "", "", "", 1000, true)
	must(e)
	if len(page.contents) != 1000 {
		t.Fatal("actual large page")
	}
	if runtime.GOMAXPROCS(0) > 1 {
		if got := s.tryListTimes(&page); len(got) != 1000 {
			t.Fatal("large native admission", len(got))
		}
	}
	s.listTimeBusy.Store(true)
	if got := s.tryListTimes(&page); got != nil {
		t.Fatal("already occupied gate")
	}
	s.listTimeBusy.Store(false)
	small, e := s.listObjects("fixture", "", "", "", 32, true)
	must(e)
	if got := s.tryListTimes(&small); got != nil {
		t.Fatal("small page admitted")
	}
	type result struct {
		status int
		body   []byte
		typ    string
	}
	call := func(q string) (result, error) {
		r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, "/fixture?"+q, nil, nil)
		if e != nil {
			return result{}, e
		}
		return result{r.StatusCode, b, r.Header.Get("Content-Type")}, nil
	}
	equal := func(a, b result) bool { return a.status == b.status && a.typ == b.typ && bytes.Equal(a.body, b.body) }
	queries := []string{"list-type=2&max-keys=32", "list-type=2&max-keys=1000", "list-type=2&max-keys=1000&encoding-type=url", "list-type=2&max-keys=1000&delimiter=%2F", "max-keys=1000"}
	for _, q := range queries {
		s.listTimeBusy.Store(true)
		want, e := call(q)
		must(e)
		s.listTimeBusy.Store(false)
		if want.status != 200 {
			t.Fatal("native signed status", q, want.status)
		}
		for rep := 0; rep < 5; rep++ {
			for a0 := 0; a0 < 2; a0++ {
				arm := (a0 + rep) % 2
				s.purgeReadCaches()
				runtime.GC()
				s.listTimeBusy.Store(arm == 0)
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				got, e := call(q)
				must(e)
				wall := time.Since(at)
				runtime.ReadMemStats(&m1)
				s.listTimeBusy.Store(false)
				if !equal(want, got) {
					t.Fatal("exact signed native bytes/status", q, arm)
				}
				t.Logf("actual signed query=%s arm=%d rep=%d xml=%d wall=%s alloc=%d", q, arm, rep, len(got.body), wall, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
	// Private missing-manifest page checks the first native error in row
	// order even when the prepass independently discovers a later error.
	bad := page
	bad.contents = append([]listedObject(nil), page.contents...)
	bad.contents[12].entry = &objectEntry{manifestUUID: newUUIDv7(), manifestSHA256: [32]byte{1}}
	bad.contents[600].entry = &objectEntry{manifestUUID: newUUIDv7(), manifestSHA256: [32]byte{2}}
	first := httptest.NewRecorder()
	h := &packHandles{fds: &s.fds, scratch: true}
	defer h.close()
	writeListPage(first, "fixture", "", "", "", "", 1000, &bad, listFirst{}, func(i int) (time.Time, error) { return s.manifestCreatedAt(bad.contents[i].entry, h) })
	times := s.tryListTimes(&bad)
	if runtime.GOMAXPROCS(0) > 1 {
		if len(times) != 1000 || times[12].err == nil || times[600].err == nil {
			t.Fatal("actual ordered errors")
		}
		alt := httptest.NewRecorder()
		writeListPage(alt, "fixture", "", "", "", "", 1000, &bad, listFirst{}, func(i int) (time.Time, error) { return times[i].at, times[i].err })
		if first.Code != alt.Code || !bytes.Equal(first.Body.Bytes(), alt.Body.Bytes()) || first.Code == 200 {
			t.Fatal("first native ordered error differs", first.Code, alt.Code)
		}
	}
	q := queries[1]
	want, e := call(q)
	must(e)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				got, e := call(q)
				if e != nil || !equal(want, got) {
					t.Error("concurrent exact LIST", e)
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 24; j++ {
			if _, e := s.PutObject("control", fmt.Sprintf("row/%03d", j), []byte("independent current"), "", nil); e != nil {
				t.Error(e)
			}
		}
	}()
	wg.Wait()

	for i, k := range keys {
		_, v, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("actual current", fmt.Sprint(i))
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
