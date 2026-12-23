package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func stream172Read(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	o, e := s.lookupObject("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.servedManifest(o.manifestUUID, o.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	h := sha256.New()
	n := 0
	for {
		b, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		n += len(b)
		h.Write(b)
	}
	sum := sha256.Sum256(want)
	if n != len(want) || !bytes.Equal(h.Sum(nil), sum[:]) {
		t.Fatal("object bytes differ")
	}
}
func TestBacklogStream172(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	creds := Credentials{AccessKeyID: "LOCALSTREAM172TEST", SecretAccessKey: "OwnedLoopbackOnly172Fixture"}
	src, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	if e = src.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var objects []struct {
		key string
		raw []byte
		m   manifestV1
	}
	for _, f := range []struct{ key, path string }{{"elf", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"}, {"json", "ingest84/corpus/real-cldr-crd-concat"}} {
		b, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil {
			t.Fatal(e)
		}
		b = b[:16<<20]
		done := src.beginOp()
		ing, e := src.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = src.commitIngested("b", f.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		_, m, e := src.HeadObject("b", f.key)
		if e != nil {
			t.Fatal(e)
		}
		objects = append(objects, struct {
			key string
			raw []byte
			m   manifestV1
		}{f.key, b, m})
	}
	var want []syncChunkDescriptor
	seen := map[string]bool{}
	var logical int64
	for _, o := range objects {
		for _, r := range o.m.Chunks {
			if !seen[r.SHA256] {
				seen[r.SHA256] = true
				want = append(want, syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length})
				logical += r.Length
			}
		}
	}
	if logical < 24<<20 {
		t.Fatalf("expected several actual transport windows, got %d", logical)
	}
	ss := httptest.NewServer(NewServer(src, creds, "us-east-1"))
	defer ss.Close()
	source := syncClientConfig{Endpoint: ss.URL, Region: "us-east-1", Creds: creds}
	discovery, e := discoverZeroS3Sync(source)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual native logical=%d distinct_chunks=%d bulk_protocol=%d native=%t", logical, len(want), discovery.BulkProtocol, discovery.NativeStream)
	prior := nativeStreamRetry
	defer func() { nativeStreamRetry = prior }()
	for _, mode := range []string{"baseline-gateway", "retry-gateway", "retry-short-reply", "ordinary", "retry-slow-gateway", "ordinary-slow"} {
		t.Run(mode, func(t *testing.T) {
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			if e = dst.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			real := NewServer(dst, creds, "us-east-1")
			var attempts, declared, accepted, faults atomic.Int64
			var once atomic.Bool
			ds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != nativeBatchStream {
					real.ServeHTTP(w, r)
					return
				}
				attempts.Add(1)
				declared.Add(r.ContentLength)
				if mode != "ordinary" && mode != "ordinary-slow" && once.CompareAndSwap(false, true) {
					// Receive normally to the owned native destination, then simulate a lost
					// acknowledgement at the local transport. No invalid content is introduced.
					rr := httptest.NewRecorder()
					real.ServeHTTP(rr, r)
					if rr.Code != http.StatusOK {
						t.Errorf("native fixture transfer status=%d", rr.Code)
						w.WriteHeader(rr.Code)
						return
					}
					accepted.Add(1)
					faults.Add(1)
					if mode == "retry-short-reply" {
						for k, v := range rr.Header() {
							w.Header()[k] = v
						}
						w.Header().Set("Content-Length", strconv.Itoa(rr.Body.Len()+5))
						w.WriteHeader(http.StatusOK)
						w.Write(rr.Body.Bytes())
					} else {
						http.Error(w, "controlled local lost acknowledgement", http.StatusServiceUnavailable)
					}
					return
				}
				real.ServeHTTP(w, r)
			}))
			defer ds.Close()
			dest := syncClientConfig{Endpoint: ds.URL, Region: "us-east-1", Creds: creds}
			nativeStreamRetry = mode != "baseline-gateway"
			start, cpu := time.Now(), heat93CPU()
			link := 0
			if mode == "retry-slow-gateway" || mode == "ordinary-slow" {
				link = 100
			}
			wire, e := relayNativeStreams(2, source, dest, discovery, want, link)
			wall, used := time.Since(start), heat93CPU()-cpu
			t.Logf("mode=%s error=%v elapsed=%s CPU=%s attempts=%d declared_request_bytes=%d acked_bytes=%d injected_after_native_accept=%d faults=%d", mode, e, wall, used, attempts.Load(), declared.Load(), wire, accepted.Load(), faults.Load())
			if mode == "baseline-gateway" {
				if e == nil || faults.Load() != 1 {
					t.Fatal("stock failure premise", e)
				}
				heat93Verify(t, dst)
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if mode != "ordinary" && mode != "ordinary-slow" && faults.Load() != 1 {
				t.Fatal("missing local fault")
			}
			for _, r := range want {
				h, _, e := normalizedSyncDigest(r.SHA256, r.Length)
				if e != nil {
					t.Fatal(e)
				}
				b, e := dst.casRead(h)
				if e != nil || int64(len(b)) != r.Length || sha256.Sum256(b) != h {
					t.Fatal("exact native chunk", e)
				}
			}
			for _, o := range objects {
				ing := ingestResult{chunks: o.m.Chunks, size: int64(len(o.raw)), objSHA256: sha256.Sum256(o.raw), etagMD5: md5.Sum(o.raw)}
				done := dst.beginOp()
				_, e = dst.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
				done()
				if e != nil {
					t.Fatal(e)
				}
				stream172Read(t, dst, o.key, o.raw)
			}
			heat93Verify(t, dst)
			if _, _, e = dst.HeadObject("b", "elf"); e != nil {
				t.Fatal(e)
			}
			t.Logf("exact objects and chunk digests, no replay of namespace commits")
		})
	}
}

func TestBacklogStream172Limits(t *testing.T) {
	prior := nativeStreamRetry
	defer func() { nativeStreamRetry = prior }()
	nativeStreamRetry = true
	b := []byte("ordinary immutable test chunk")
	h := sha256.Sum256(b)
	rec := nativeStreamRecord{sum: h, logical: uint32(len(b)), wire: uint32(len(b)), codec: packCodecRaw}
	produce := func(_ context.Context, emit func(int, []byte) error) error { return emit(0, b) }
	creds := Credentials{AccessKeyID: "LOCALSTREAM172TEST", SecretAccessKey: "OwnedLoopbackOnly172Fixture"}
	for _, status := range []int{http.StatusBadRequest, http.StatusServiceUnavailable} {
		var attempts atomic.Int64
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			http.Error(w, "controlled local transport", status)
		}))
		cfg := syncClientConfig{Endpoint: srv.URL, Region: "us-east-1", Creds: creds}
		e := postNativeStream(t.Context(), cfg, []nativeStreamRecord{rec}, produce)
		if e == nil {
			t.Fatal("expected final transport error")
		}
		want := int64(1)
		if status == http.StatusServiceUnavailable {
			want = peerAttempts
		}
		if attempts.Load() != want {
			t.Fatalf("bounded retries status=%d got=%d expected=%d", status, attempts.Load(), want)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		before := attempts.Load()
		if e = postNativeStream(ctx, cfg, []nativeStreamRecord{rec}, produce); e == nil || attempts.Load() != before {
			t.Fatal("canceled context accepted an attempt", e)
		}
		srv.Close()
	}
}
