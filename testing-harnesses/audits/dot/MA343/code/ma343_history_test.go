package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// The supplied local test directory can be seeded once, closed, and copied
// for both binaries. This fixes UUID-derived rotation membership between arms.
func TestMA343FixedHistoryMark(t *testing.T) {
	dir := os.Getenv("MA343_STORED_FIXTURE")
	if dir == "" {
		t.Skip("generated local fixture not supplied")
	}
	st, e := openStoreWith(dir, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	const n, keys = 8192, 1024
	if os.Getenv("MA343_CHECKPOINT_ONLY") == "1" {
		if e = st.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		return
	}
	if os.Getenv("MA343_CHECKPOINT_REQUIRED") == "1" && (st.ns.gen == nil || !st.ns.gen.meta.Published || st.ns.hist.pages() == 0) {
		t.Fatal("published history pages were not adopted")
	}
	if os.Getenv("MA343_PREPARE_ONLY") == "1" {
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
		h := httptest.NewServer(NewServer(st, creds, "us-east-1"))
		defer h.Close()
		cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
		for i := 0; i < n; i++ {
			body := fmt.Appendf(nil, "MA343 versioned native object %08d", i)
			resp, b, e := cfg.signAndDo(context.Background(), http.MethodPut, syncObjectPath("b", fmt.Sprintf("key-%08d", i%keys)), body, nil)
			if e != nil || resp.StatusCode != 200 {
				t.Fatal(i, e, string(b))
			}
		}
		return
	}
	if len(st.packSnap().packs) == 0 {
		t.Fatal("fixture should contain actual native packs")
	}
	full, e := ma339RunMark(st, false)
	if e != nil || !full.OK() || len(full.ManifestSHA) != n || full.HistoricalRootCount != n-keys {
		t.Fatal(e, len(full.ManifestSHA))
	}
	want := ma339Roots(full)
	for i := 0; i < 8; i++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		c, at := ma339CPU(), time.Now()
		got, e := ma339RunMark(st, true)
		wall := time.Since(at)
		c = ma339CPU() - c
		runtime.ReadMemStats(&b)
		if e != nil || !got.OK() || got.ManifestsReused == 0 || !reflect.DeepEqual(ma339Roots(got), want) || !reflect.DeepEqual(got.ManifestSHA, full.ManifestSHA) || got.HistoricalRootCount != n-keys {
			t.Fatal(i, e, got.ManifestsReused)
		}
		fmt.Printf("MA343 %d %d %d %d %d %d\n", n, i, got.ManifestsReused, wall.Nanoseconds(), c, b.TotalAlloc-a.TotalAlloc)
	}
}
