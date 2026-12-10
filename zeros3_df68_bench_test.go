package main

// DF68 LIST and error response benchmarks. They use only APIs present before
// DF68, so the same file builds against the baseline engine for A/B:
//
//	go test -run '^$' -bench 'DF68' -benchmem .

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

var df68Queries = []struct{ name, q string }{
	{"1000", "list-type=2"},
	{"1000-url", "list-type=2&encoding-type=url"},
	{"100", "list-type=2&max-keys=100"},
	{"grouped", "list-type=2&delimiter=/"},
	{"empty", "list-type=2&prefix=zz"},
}

// BenchmarkDF68 runs handleListObjectsV2 (query, store page, manifest
// created-at reads, encoding) and writeS3Error with no signing or transport
// (handler/*), and signed LIST over loopback HTTP/1.1 with the body read by a
// real client (wire/*).
func BenchmarkDF68(b *testing.B) {
	srv := df68BenchServer(b, 1000)
	for _, c := range df68Queries {
		b.Run("handler/"+c.name, func(b *testing.B) {
			d := &df68Counter{df57Discard: df57Discard{h: http.Header{}}}
			b.ReportAllocs()
			for b.Loop() {
				clear(d.h)
				d.n, d.writes = 0, 0
				srv.handleListObjectsV2(d, "bkt", c.q)
			}
			b.ReportMetric(float64(d.n), "resp-bytes")
			b.ReportMetric(float64(d.writes), "writes")
		})
	}
	b.Run("handler/error", func(b *testing.B) {
		d := &df57Discard{h: http.Header{}}
		b.ReportAllocs()
		for b.Loop() {
			clear(d.h)
			writeS3Error(d, "NoSuchKey", "the specified key does not exist", "/bkt/some/key")
		}
	})
	ts := httptest.NewServer(srv)
	b.Cleanup(ts.Close)
	creds := srv.creds
	now := time.Now()
	sum := sha256.Sum256(nil)
	for _, c := range df68Queries {
		b.Run("wire/"+c.name, func(b *testing.B) {
			q, err := http.NewRequest(http.MethodGet, ts.URL+"/bkt?"+c.q, nil)
			if err != nil {
				b.Fatal(err)
			}
			if err := signSigV4Request(q, creds, "us-east-1", hex.EncodeToString(sum[:]), now); err != nil {
				b.Fatal(err)
			}
			client := ts.Client()
			b.ReportAllocs()
			for b.Loop() {
				resp, err := client.Do(q.Clone(q.Context()))
				if err != nil {
					b.Fatal(err)
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					b.Fatal(resp.Status)
				}
			}
		})
	}
}

// df68Counter counts the Write calls a response makes.
type df68Counter struct {
	df57Discard
	writes int
}

func (d *df68Counter) Write(p []byte) (int, error) { d.writes++; return d.df57Discard.Write(p) }

func df68BenchServer(b *testing.B, n int) *Server {
	store, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("bkt"); err != nil {
		b.Fatal(err)
	}
	for i := range n {
		key := fmt.Sprintf("d%02d/sub-%d/object-key-%05d.dat", i%10, i%3, i)
		if i%7 == 0 {
			key = fmt.Sprintf("d%02d/naïve & <odd> 'key' %05d", i%10, i)
		}
		if _, err := store.PutObject("bkt", key, []byte(strconv.Itoa(i)), "application/octet-stream", nil); err != nil {
			b.Fatal(err)
		}
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	return NewServer(store, creds, "us-east-1")
}
