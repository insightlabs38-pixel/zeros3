package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func stockRelayCopies329(rows []syncChunkDescriptor) ([]syncChunkDescriptor, []syncChunkDescriptor) {
	locals := make([]syncLocalChunk, len(rows))
	for i, r := range rows {
		locals[i] = syncLocalChunk{SHA256: r.SHA256, Length: r.Length}
	}
	first := make(map[string]int64, len(rows))
	var unique []syncChunkDescriptor
	for _, r := range locals {
		if _, ok := first[r.SHA256]; ok {
			continue
		}
		first[r.SHA256] = r.Offset
		unique = append(unique, syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length})
	}
	commit := make([]syncChunkDescriptor, len(locals))
	for i, r := range locals {
		commit[i] = syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length}
	}
	return unique, commit
}

func TestMA329SignedOrderedCommit(t *testing.T) {
	st, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err = st.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	impl := NewServer(st, creds, "us-east-1")
	captures := make(chan []byte, 6)
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == zeros3SyncCommitPath {
			raw, e := io.ReadAll(r.Body)
			_ = r.Body.Close()
			if e != nil {
				http.Error(w, "read", 500)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			captures <- raw
		}
		impl.ServeHTTP(w, r)
	}))
	defer host.Close()
	cfg := syncClientConfig{Endpoint: host.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Metadata: map[string]string{"x": "y"}}
	var rows []syncChunkDescriptor
	for _, body := range [][]byte{[]byte("abc"), []byte("defghi")} {
		h := sha256.Sum256(body)
		name := hex.EncodeToString(h[:])
		if err := putSyncChunk(context.Background(), cfg, name, body); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, syncChunkDescriptor{SHA256: name, Length: int64(len(body))})
	}
	for i, ds := range [][]syncChunkDescriptor{nil, {}, {rows[1], rows[0], rows[1], rows[0]}} {
		cfg.Key = fmt.Sprintf("ordered-%d", i)
		unique, committed := stockRelayCopies329(ds)
		if got := uniqueRelayChunks329(ds); !reflect.DeepEqual(got, unique) {
			t.Fatal(i, got, unique)
		}
		pre := syncPrecondition{expectAbsent: true, ifUnchanged: true}
		locals := make([]syncLocalChunk, len(committed))
		for j, r := range committed {
			locals[j] = syncLocalChunk{SHA256: r.SHA256, Length: r.Length}
		}
		first, err := commitSyncObject(cfg, syncPlan{ordered: locals}, pre)
		if err != nil {
			t.Fatal(i, err)
		}
		second, err := commitSyncDescriptors329(cfg, ds, pre)
		if err != nil || !second.Unchanged || first.ETag != second.ETag {
			t.Fatal(i, first, second, err)
		}
		a, b := <-captures, <-captures
		if !bytes.Equal(a, b) || (len(ds) == 0 && !bytes.Contains(a, []byte("\"chunks\":[]"))) {
			t.Fatalf("%d: %s != %s", i, a, b)
		}
	}
}

var ma329Sink, ma329Ordered []syncChunkDescriptor

func BenchmarkMA329Relay(b *testing.B) {
	for _, n := range []int{0, 256, 16384, 131072} {
		for _, div := range []int{1, 16} {
			if n == 0 && div > 1 {
				continue
			}
			rows := make([]syncChunkDescriptor, n)
			pool := make([]string, max(1, n/div))
			for i := range pool {
				pool[i] = fmt.Sprintf("%064x", i)
			}
			for i := range rows {
				rows[i] = syncChunkDescriptor{SHA256: pool[i%len(pool)], Length: 8192}
			}
			want, ordered := stockRelayCopies329(rows)
			if !reflect.DeepEqual(want, uniqueRelayChunks329(rows)) || !reflect.DeepEqual(ordered, rows) {
				b.Fatal(n, div)
			}
			for _, arm := range []string{"stock", "selected", "stock-repeat"} {
				b.Run(fmt.Sprintf("rows=%d/div=%d/%s", n, div, arm), func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						if arm == "selected" {
							ma329Sink = uniqueRelayChunks329(rows)
							ma329Ordered = rows
						} else {
							ma329Sink, ma329Ordered = stockRelayCopies329(rows)
						}
					}
				})
			}
		}
	}
}
