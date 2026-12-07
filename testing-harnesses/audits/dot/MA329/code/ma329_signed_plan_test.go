package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func readMA329CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}

func TestMA329SignedPlanScale(t *testing.T) {
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	open := func() (*Store, *httptest.Server) {
		st, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		h := httptest.NewServer(NewServer(st, creds, "us-east-1"))
		t.Cleanup(func() { h.Close(); st.Close() })
		return st, h
	}
	_, source := open()
	_, dest := open()
	cfg := replicateConfig{
		Source: syncClientConfig{Endpoint: source.URL, Creds: creds, Region: "us-east-1", Bucket: "b"},
		Dest:   syncClientConfig{Endpoint: dest.URL, Creds: creds, Region: "us-east-1", Bucket: "b"},
	}
	pool := make([]syncLocalChunk, 64)
	for i := range pool {
		b := []byte(fmt.Sprintf("MA329 signed real CAS generated chunk number %03d", i))
		d := sha256.Sum256(b)
		pool[i] = syncLocalChunk{SHA256: hex.EncodeToString(d[:]), Length: int64(len(b))}
		for _, c := range []syncClientConfig{cfg.Source, cfg.Dest} {
			if e := putSyncChunk(context.Background(), c, pool[i].SHA256, b); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, n := range []int{4096, 16384} {
		cfg.Source.Key = fmt.Sprint(n)
		cfg.Dest.Key = cfg.Source.Key
		chunks := make([]syncLocalChunk, n)
		for i := range chunks {
			chunks[i] = pool[i%len(pool)]
		}
		if _, e := commitSyncObject(cfg.Source, buildSyncPlan(chunks, int64(n)*pool[0].Length), syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		run := func() {
			p, e := planReplication(cfg)
			if e != nil || len(p.desc.Chunks) != n || p.desc.Size != int64(n)*pool[0].Length || p.wouldTransferBytes != 0 || p.missingOccur != 0 || p.action != destActionPublish {
				t.Fatal(n, e, p.wouldTransferBytes, p.missingOccur, p.action)
			}
		}
		run()
		for i := 0; i < 5; i++ {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := readMA329CPU(), time.Now()
			run()
			elapsed := time.Since(start)
			cpu = readMA329CPU() - cpu
			runtime.ReadMemStats(&b)
			fmt.Printf("MA329E2E %d %d %d %d %d\n", n, i, elapsed.Nanoseconds(), cpu, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
