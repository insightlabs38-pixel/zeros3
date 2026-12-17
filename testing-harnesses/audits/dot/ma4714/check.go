package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
)

func TestMA4714FreshSignedProfile(t *testing.T) {
	dir := os.Getenv("MA4714_PROFILES")
	if dir == "" {
		t.Fatal("profile directory required")
	}
	file := func(name string) *os.File {
		t.Helper()
		f, e := os.Create(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		return f
	}
	srv, _, cfg0, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	oldWidth := nsBatchWidth
	nsBatchWidth = 128
	defer func() { nsBatchWidth = oldWidth }()
	const width = 128
	bodies := make([][]byte, width)
	for i := range width {
		size := 4096
		if i%16 == 0 {
			size = 3 << 20
		}
		bodies[i] = df121Rand(uint64(i+450), size)
		if _, e := srv.store.PutObject("src", fmt.Sprintf("corpus/%03d", i), bodies[i], "application/octet-stream", map[string]string{"profile": "fresh"}); e != nil {
			t.Fatal(e)
		}
	}
	counter := &df100CountRT{base: cfg0("src").HTTPClient.Transport, paths: map[string]int{}}
	cfg := func(bucket string) syncClientConfig {
		c := cfg0(bucket)
		c.HTTPClient = &http.Client{Transport: counter}
		return c
	}
	const rounds = 48
	runtime.GC()
	start := file("heap-before.pb.gz")
	if e := pprof.WriteHeapProfile(start); e != nil {
		t.Fatal(e)
	}
	if e := start.Close(); e != nil {
		t.Fatal(e)
	}
	cpu := file("cpu.pb.gz")
	if e := pprof.StartCPUProfile(cpu); e != nil {
		t.Fatal(e)
	}
	active := true
	defer func() {
		if active {
			pprof.StopCPUProfile()
			cpu.Close()
		}
	}()
	for i := range rounds {
		got, e := replicateNamespace(namespaceReplicateConfig{Source: cfg("src"), Dest: cfg("dst"), SourcePrefix: "corpus", DestPrefix: fmt.Sprintf("fresh/%03d", i), DestMustBeAbsent: true})
		if e != nil || got.Discovered != width || got.Replicated != width || got.Failed != 0 {
			t.Fatalf("fresh round %d: %+v %v", i, got, e)
		}
	}
	pprof.StopCPUProfile()
	active = false
	if e := cpu.Close(); e != nil {
		t.Fatal(e)
	}
	runtime.GC()
	end := file("heap-after.pb.gz")
	if e := pprof.WriteHeapProfile(end); e != nil {
		t.Fatal(e)
	}
	if e := end.Close(); e != nil {
		t.Fatal(e)
	}
	counter.mu.Lock()
	requests, fallback := counter.paths[nativeBatchNamespace], counter.paths[zeros3SyncCommitPath]
	counter.mu.Unlock()
	if requests != rounds || fallback != 0 {
		t.Fatalf("expected exactly %d signed batches, got %d / %d fallback", rounds, requests, fallback)
	}
	c := cfg0("dst")
	signer := testSigner{accessKey: c.Creds.AccessKeyID, secretKey: c.Creds.SecretAccessKey, region: c.Region}
	for _, j := range []int{0, rounds - 1} {
		for _, i := range []int{0, 1, 127} {
			status, got := doSyncRequest(t, c.HTTPClient, c.Endpoint, signer, http.MethodGet, fmt.Sprintf("/dst/fresh/%03d/%03d", j, i), nil)
			if status != 200 || !bytes.Equal(got, bodies[i]) {
				t.Fatalf("readback %d/%d: %d, %d bytes", j, i, status, len(got))
			}
		}
	}
	t.Logf("MA4714 exact signed profile: %d fresh batches, %d object publications, 6 exact GET readbacks", rounds, rounds*width)
}
