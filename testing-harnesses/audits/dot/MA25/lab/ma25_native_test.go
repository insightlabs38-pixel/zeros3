package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
)

type ma25NativeLab struct {
	cfg         namespaceReplicateConfig
	src, dst    syncDiscoveryResponse
	objects     []xmlContent
	expected    map[string][]byte
	commits     int
	commitBytes int64
	commitSHA   [32]byte
	saved       int
}

func ma25NativeFixture(t testing.TB, n, link int, share bool) *ma25NativeLab {
	t.Helper()
	mk := func(bucket string) *Store {
		out, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { out.Close() })
		if e := out.CreateBucket(bucket); e != nil {
			t.Fatal(e)
		}
		return out
	}
	a, z := mk("source"), mk("target")
	creds := Credentials{AccessKeyID: "ma25-fixture", SecretAccessKey: "ma25-local-only"}
	src, dst := NewServer(a, creds, defaultRegion), NewServer(z, creds, defaultRegion)
	lab := &ma25NativeLab{expected: make(map[string][]byte)}
	var mu sync.Mutex
	sa := httptest.NewServer(src)
	t.Cleanup(sa.Close)
	da := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == nativeBatchCommit {
			mu.Lock()
			lab.commits++
			lab.commitBytes += r.ContentLength
			if _, bench := t.(*testing.B); !bench {
				body, err := io.ReadAll(r.Body)
				r.Body.Close()
				if err != nil {
					t.Error(err)
				} else {
					r.Body = io.NopCloser(bytes.NewReader(body))
					lab.commitSHA = sha256.Sum256(body)
				}
			}
			mu.Unlock()
		}
		dst.ServeHTTP(w, r)
	}))
	t.Cleanup(da.Close)
	lab.cfg = namespaceReplicateConfig{
		Source:       syncClientConfig{Endpoint: sa.URL, Bucket: "source", Creds: creds, Region: defaultRegion, HTTPClient: sa.Client()},
		Dest:         syncClientConfig{Endpoint: da.URL, Bucket: "target", Creds: creds, Region: defaultRegion, HTTPClient: da.Client()},
		SourcePrefix: "left", DestPrefix: "right", NativeBatch: true, IfUnchanged: true, NativeWireMbit: link, Workers: 4,
	}
	var e error
	lab.src, e = discoverZeroS3Sync(lab.cfg.Source)
	if e != nil {
		t.Fatal(e)
	}
	lab.dst, e = discoverZeroS3Sync(lab.cfg.Dest)
	if e != nil {
		t.Fatal(e)
	}
	if !lab.dst.NativeStream {
		t.Fatal("not exercising actual native stream")
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("catalog/%05d.bin", i)
		if i%13 == 0 {
			key = fmt.Sprintf("catalog/subject %05d-✓.txt", i)
		}
		id := i
		if share {
			id = i % 7
		}
		b := bytes.Repeat([]byte(fmt.Sprintf("shared healthy namespace fixture %05d-Δ\n", id)), 200)
		meta := map[string]string{"doc-info": fmt.Sprint(i), "group": "ma25 candidate"}
		if _, e := a.PutObject("source", "left/"+key, b, "application/octet-stream", meta); e != nil {
			t.Fatal(e)
		}
		if i%5 == 0 {
			if _, e := z.PutObject("target", "right/"+key, b, "application/octet-stream", meta); e != nil {
				t.Fatal(e)
			}
			lab.saved++
		}
		lab.objects = append(lab.objects, xmlContent{Key: "left/" + key})
		lab.expected["right/"+key] = b
	}
	return lab
}
func ma25CheckNative(t testing.TB, l *ma25NativeLab, res nsReplicateResult) {
	t.Helper()
	if !res.OK() || res.Replicated != len(l.expected) || res.Stats.Unchanged != l.saved || l.commits != 1 || l.commitBytes <= 0 {
		t.Fatalf("native tally %+v commits=%d bytes=%d", res, l.commits, l.commitBytes)
	}
	for key, body := range l.expected {
		c := l.cfg.Dest
		c.Key = key
		exists, _, id, e := describeSyncDestination(c)
		sum := sha256.Sum256(body)
		if e != nil || !exists || !id.known || id.size != int64(len(body)) || id.sha != sum {
			t.Fatalf("exact target %s: %v", key, e)
		}
	}
	t.Logf("NATIVE,%d,%d,%d,%d,%d,%d,%d,%d", len(l.expected), l.saved, l.commits, l.commitBytes, res.NativeWireBytes, res.Stats.UniqueChunksUploaded, res.Stats.UploadedBytes, res.Stats.MissingChunkOccur)
	if _, bench := t.(*testing.B); !bench {
		t.Logf("CONTROL,%d,%x", l.commitBytes, l.commitSHA)
	}
}
func TestMA25NativeWindows(t *testing.T) {
	for _, n := range []int{8, 64, 256} {
		for _, link := range []int{10, 1000} {
			for _, share := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%d/%t", n, link, share), func(t *testing.T) {
					l := ma25NativeFixture(t, n, link, share)
					result := nsReplicateResult{Discovered: n}
					if e := replicateNativeWindow(l.cfg, l.src, l.dst, 4, l.objects, &result); e != nil {
						t.Fatal(e)
					}
					ma25CheckNative(t, l, result)
				})
			}
		}
	}
}
func BenchmarkMA25NativeWindow(b *testing.B) {
	for _, n := range []int{8, 64, 256} {
		for _, share := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%t", n, share), func(b *testing.B) {
				link := 1000
				if os.Getenv("MA25_SLOW") == "1" {
					link = 1
				}
				l := ma25NativeFixture(b, n, link, share)
				var out nsReplicateResult
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					i++
					if i > 1 {
						b.Fatal("this fresh endpoint benchmark requires -benchtime=1x")
					}
					out = nsReplicateResult{Discovered: n}
					if e := replicateNativeWindow(l.cfg, l.src, l.dst, 4, l.objects, &out); e != nil {
						b.Fatal(e)
					}
				}
				ma25CheckNative(b, l, out)
			})
		}
	}
}
