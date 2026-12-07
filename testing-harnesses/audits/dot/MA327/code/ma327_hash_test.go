package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma327RT func(*http.Request) (*http.Response, error)

func (f ma327RT) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMA327BodyProofHeader(t *testing.T) {
	b := []byte("a verified local chunk for the request body")
	x := sha256.Sum256(b)
	want := hex.EncodeToString(x[:])
	cfg := syncClientConfig{Endpoint: "http://127.0.0.1", Creds: Credentials{AccessKeyID: "test-key", SecretAccessKey: "test-secret"}, Region: "us-east-1"}
	n := 0
	cfg.HTTPClient = &http.Client{Transport: ma327RT(func(r *http.Request) (*http.Response, error) {
		n++
		got, e := io.ReadAll(r.Body)
		r.Body.Close()
		if e != nil || !bytes.Equal(got, b) || r.Header.Get("X-Amz-Content-Sha256") != want || r.Header.Get("Authorization") == "" {
			t.Fatal(e, n, r.Header)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(nil)), ContentLength: 0, Header: make(http.Header)}, nil
	})}
	if e := putSyncChunk(context.Background(), cfg, want, b); e != nil {
		t.Fatal(e)
	}
	if e := putVerifiedSyncChunk327(context.Background(), cfg, want, b, x); e != nil {
		t.Fatal(e)
	}
	if n != 2 {
		t.Fatal(n)
	}
}

func ma327CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA327SignedLocalUpload(t *testing.T) {
	for _, size := range []int{256 << 10, 4 << 20, 12 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			local := filepath.Join(t.TempDir(), "file")
			data := make([]byte, size)
			_, _ = rand.New(rand.NewSource(int64(size + 327))).Read(data)
			if e := os.WriteFile(local, data, 0600); e != nil {
				t.Fatal(e)
			}
			rows, n, e := scanLocalFileForSync(local)
			if e != nil {
				t.Fatal(e)
			}
			plan := buildSyncPlan(rows, n)
			want := make(map[string]bool, len(rows))
			for _, d := range plan.unique {
				want[d.SHA256] = true
			}
			st, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer st.Close()
			if e = st.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
			net := httptest.NewServer(NewServer(st, creds, "us-east-1"))
			defer net.Close()
			cfg := syncClientConfig{LocalPath: local, Endpoint: net.URL, Creds: creds, Region: "us-east-1", Workers: 2, Bucket: "b", Key: "object"}
			if u, e := ma327StockUpload(cfg, plan, want); e != nil || u != n {
				t.Fatal(u, e)
			}
			arms := []func(syncClientConfig, syncPlan, map[string]bool) (int64, error){ma327StockUpload, uploadMissingSyncChunks, ma327StockUpload}
			for round := 0; round < 5; round++ {
				for j := 0; j < 3; j++ {
					arm := (round + j) % 3
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma327CPU()
					at := time.Now()
					u, e := arms[arm](cfg, plan, want)
					wall := time.Since(at).Nanoseconds()
					cpu = ma327CPU() - cpu
					runtime.ReadMemStats(&b)
					if e != nil || u != n {
						t.Fatal(u, e)
					}
					fmt.Printf("MA327 %d %d %d %d %d %d %d\n", size, round, arm, wall, cpu, b.TotalAlloc-a.TotalAlloc, len(rows))
				}
			}
			for _, row := range rows {
				sum, _ := decodeHexSHA256(row.SHA256)
				got, e := st.casRead(sum)
				if e != nil || !bytes.Equal(got, data[row.Offset:row.Offset+row.Length]) {
					t.Fatal("verified readback", e)
				}
			}
		})
	}
}
