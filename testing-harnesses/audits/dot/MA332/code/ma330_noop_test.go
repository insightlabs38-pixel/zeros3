package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func ma330CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}

func TestMA330EquivalentAndReused(t *testing.T) {
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	var negotiate, commit atomic.Int64
	makeHost := func(observe bool) *httptest.Server {
		st, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		impl := NewServer(st, creds, "us-east-1")
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if observe {
				switch r.URL.Path {
				case zeros3SyncNegotiatePath, zeros3BulkNegotiatePath:
					negotiate.Add(1)
				case zeros3SyncCommitPath:
					commit.Add(1)
				}
			}
			impl.ServeHTTP(w, r)
		}))
		t.Cleanup(func() { h.Close(); st.Close() })
		return h
	}
	s, d := makeHost(false), makeHost(true)
	cfg := replicateConfig{
		Source:      syncClientConfig{Endpoint: s.URL, Creds: creds, Region: "us-east-1", Bucket: "b"},
		Dest:        syncClientConfig{Endpoint: d.URL, Creds: creds, Region: "us-east-1", Bucket: "b"},
		IfUnchanged: true, session: newSyncSession(),
	}
	const poolSize = 64
	pool := make([]syncLocalChunk, poolSize)
	for i := range pool {
		payload := []byte(fmt.Sprintf("MA330 deterministic CAS chunk %04d", i))
		digest := sha256.Sum256(payload)
		pool[i] = syncLocalChunk{SHA256: hex.EncodeToString(digest[:]), Length: int64(len(payload))}
		for _, c := range []syncClientConfig{cfg.Source, cfg.Dest} {
			if err := putSyncChunk(context.Background(), c, pool[i].SHA256, payload); err != nil {
				t.Fatal(err)
			}
		}
	}
	sizes := []int{256, 16384}
	if testing.Short() {
		sizes = []int{256}
	}
	for _, n := range sizes {
		chunks := make([]syncLocalChunk, n)
		for i := range chunks {
			chunks[i] = pool[i%len(pool)]
		}
		total := int64(n) * pool[0].Length
		plan := buildSyncPlan(chunks, total)
		cfg.Source.Key = fmt.Sprintf("src-%d", n)
		if _, e := commitSyncObject(cfg.Source, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		cfg.Dest.Key = fmt.Sprintf("dst-%d", n)
		for _, equivalent := range []bool{false, true} {
			if equivalent {
				if _, e := commitSyncObject(cfg.Dest, plan, syncPrecondition{expectAbsent: true}); e != nil {
					t.Fatal(e)
				}
			}
			startNeg, startCommit := negotiate.Load(), commit.Load()
			goPlan := func() {
				p, e := planReplication(cfg)
				if e != nil || p.skip != equivalent || len(p.desc.Chunks) != n || p.desc.Size != total || p.wouldTransferBytes != 0 || p.missingOccur != 0 || len(p.missing) != 0 {
					t.Fatal(n, e, equivalent, p.skip, p.wouldTransferBytes, p.missingOccur)
				}
			}
			goPlan()
			for r := 0; r < 5; r++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				c, start := ma330CPU(), time.Now()
				goPlan()
				wall := time.Since(start)
				cpu := ma330CPU() - c
				runtime.ReadMemStats(&b)
				fmt.Printf("MA330 %d %t %d %d %d %d\n", n, equivalent, r, wall.Nanoseconds(), cpu, b.TotalAlloc-a.TotalAlloc)
			}
			if commit.Load() != startCommit || (equivalent && negotiate.Load() != startNeg) || (!equivalent && negotiate.Load() <= startNeg) {
				t.Fatal(n, equivalent, negotiate.Load()-startNeg, commit.Load()-startCommit)
			}
			if equivalent {
				out, err := replicateObject(cfg)
				if err != nil || out.Unchanged != 1 || out.TotalChunks != n || out.ChunksReused != n || out.UploadedBytes != 0 || commit.Load() != startCommit || negotiate.Load() != startNeg {
					t.Fatal(n, out, err)
				}
			}
		}
	}
}
