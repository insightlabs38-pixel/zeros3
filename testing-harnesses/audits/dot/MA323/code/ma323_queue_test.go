package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma323CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA323EmptyTransferPairs(t *testing.T) {
	for _, n := range []int{0, 128, 16384, 131072} {
		plan := syncPlan{unique: make([]syncChunkDescriptor, n)}
		for i := range plan.unique {
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			s := sha256.Sum256(b[:])
			plan.unique[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(s[:]), Length: 64}
		}
		cfg := syncClientConfig{Workers: 1}
		missing := map[string]bool{}
		funcs := []func(syncClientConfig, syncPlan, map[string]bool) (int64, error){ma323UploadStock, uploadMissingSyncChunks, ma323UploadStock,
			func(c syncClientConfig, p syncPlan, m map[string]bool) (int64, error) {
				return ma323BulkStock(c, bulkPolicy{}, p, m)
			},
			func(c syncClientConfig, p syncPlan, m map[string]bool) (int64, error) {
				return uploadMissingSyncChunksBulk(c, bulkPolicy{}, p, m)
			}}
		iter := min(2048, max(3, 100000/max(1, n)))
		for round := 0; round < 7; round++ {
			for i := 0; i < 5; i++ {
				arm := (i + round) % 5
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma323CPU()
				at := time.Now()
				for j := 0; j < iter; j++ {
					got, e := funcs[arm](cfg, plan, missing)
					if got != 0 || e != nil {
						t.Fatal(n, arm, got, e)
					}
				}
				wall := time.Since(at).Nanoseconds() / int64(iter)
				cpu = (ma323CPU() - cpu) / int64(iter)
				runtime.ReadMemStats(&b)
				fmt.Printf("MA323 %d %d %d %d %d %d\n", n, round, arm, wall, cpu, (b.TotalAlloc-a.TotalAlloc)/uint64(iter))
			}
		}
		cfg.Workers = maxTransferWorkers + 1
		for _, f := range funcs {
			if _, e := f(cfg, plan, missing); e == nil {
				t.Fatal("invalid worker count lost on empty work")
			}
		}
	}
}

func TestMA323SignedSparseTransfers(t *testing.T) {
	root := t.TempDir()
	local := filepath.Join(t.TempDir(), "body")
	data := make([]byte, 2<<20)
	_, _ = rand.New(rand.NewSource(323)).Read(data)
	if e := os.WriteFile(local, data, 0600); e != nil {
		t.Fatal(e)
	}
	st, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	srv := httptest.NewServer(NewServer(st, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, LocalPath: local, Bucket: "b", Key: "o", Creds: creds, Region: "us-east-1", Workers: 2}
	rows, total, e := scanLocalFileForSync(local)
	if e != nil || len(rows) < 3 {
		t.Fatal(e, len(rows))
	}
	plan := buildSyncPlan(rows, total)
	p := bulkPolicyFor(bulkCaps{maxRecords: maxBulkRecords, maxBytes: maxBulkBytes})
	for i := 1; i <= 4 && i < len(rows); i++ {
		row := rows[len(rows)-i]
		if row.Offset < 1 {
			t.Fatal("not exercising a nonzero file offset")
		}
		missing := map[string]bool{row.SHA256: true}
		f := []func(syncClientConfig, syncPlan, map[string]bool) (int64, error){ma323UploadStock, uploadMissingSyncChunks,
			func(c syncClientConfig, pl syncPlan, m map[string]bool) (int64, error) {
				return ma323BulkStock(c, p, pl, m)
			},
			func(c syncClientConfig, pl syncPlan, m map[string]bool) (int64, error) {
				return uploadMissingSyncChunksBulk(c, p, pl, m)
			}}[i-1]
		got, e := f(cfg, plan, missing)
		sum, perr := decodeHexSHA256(row.SHA256)
		payload, rerr := st.casRead(sum)
		if e != nil || perr != nil || rerr != nil || got != row.Length || !bytes.Equal(payload, data[row.Offset:row.Offset+row.Length]) {
			t.Fatal(i, got, e, perr, rerr)
		}
	}
}
