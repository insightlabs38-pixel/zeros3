package main

import (
	"bytes"
	"fmt"
	"net/http"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA4722SignedSplitScratchAndHandles(t *testing.T) {
	srv, _, cfg0, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	oldWidth := nsBatchWidth
	defer func() { nsBatchWidth = oldWidth; ma4722Mode.Store(0) }()
	nsBatchWidth = 128
	const objects = 128
	expect := make([][]byte, objects)
	for i := range objects {
		size := 4096
		if i%16 == 0 {
			size = 3 << 20
		}
		expect[i] = df121Rand(uint64(i+300), size)
		metadata := map[string]string{"project": "df121", "fixture": "holdout"}
		if _, e := srv.store.PutObject("src", fmt.Sprintf("mix/%03d", i), expect[i], "application/octet-stream", metadata); e != nil {
			t.Fatal(e)
		}
	}
	end := cfg0("dst")
	signer := testSigner{accessKey: end.Creds.AccessKeyID, secretKey: end.Creds.SecretAccessKey, region: end.Region}
	cpu := func() int64 {
		var r syscall.Rusage
		if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
			t.Fatal(e)
		}
		return r.Utime.Nano() + r.Stime.Nano()
	}
	var expectedFresh, expectedRerun string
	var freshRequests, rerunRequests int
	for round := range 8 {
		for offset := range 4 {
			arm := (offset + round) % 4
			ma4722Mode.Store(int32(arm))
			prefix := fmt.Sprintf("trial/%d/%d", round, arm)
			for phase := range 2 {
				counter := &df100CountRT{base: cfg0("src").HTTPClient.Transport, paths: map[string]int{}}
				cfg := func(bucket string) syncClientConfig {
					c := cfg0(bucket)
					c.HTTPClient = &http.Client{Transport: counter}
					return c
				}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				before := cpu()
				opens := packOpens.Load()
				start := time.Now()
				got, e := replicateNamespace(namespaceReplicateConfig{Source: cfg("src"), Dest: cfg("dst"), SourcePrefix: "mix", DestPrefix: prefix, DestMustBeAbsent: true, IfUnchanged: true})
				elapsed := time.Since(start)
				opened := packOpens.Load() - opens
				work := cpu() - before
				runtime.ReadMemStats(&m1)
				if e != nil || got.Failed != 0 || got.Discovered != objects {
					t.Fatalf("phase=%d result %+v %v", phase, got, e)
				}
				counter.mu.Lock()
				requests := counter.paths[nativeBatchNamespace]
				fallback := counter.paths[zeros3SyncCommitPath]
				counter.mu.Unlock()
				if requests == 0 || fallback != 0 {
					t.Fatalf("not a signed namespace batch: %d fallback %d", requests, fallback)
				}
				actual := df121Result(got)
				prior, count := &expectedFresh, &freshRequests
				if phase == 1 {
					prior, count = &expectedRerun, &rerunRequests
				}
				if *prior == "" {
					*prior, *count = actual, requests
				}
				if *prior != actual || *count != requests {
					t.Fatalf("changed signed phase output: %s vs %s, requests %d %d", actual, *prior, requests, *count)
				}
				fmt.Printf("MA4722 round=%d arm=%d phase=%d requests=%d ns=%d cpu_ns=%d alloc_bytes=%d pack_opens=%d\n", round, arm, phase, requests, elapsed.Nanoseconds(), work, m1.TotalAlloc-m0.TotalAlloc, opened)
			}
			for _, i := range []int{0, 1, 32, 63, 112, 127} {
				status, got := doSyncRequest(t, end.HTTPClient, end.Endpoint, signer, http.MethodGet, fmt.Sprintf("/dst/%s/%03d", prefix, i), nil)
				if status != 200 || !bytes.Equal(got, expect[i]) {
					t.Fatalf("signed GET %s%d: status %d bytes %d", prefix, i, status, len(got))
				}
			}
		}
	}
}
