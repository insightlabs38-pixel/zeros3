package main

// DF57 shared-foundation workloads: signed requests served in process by the
// real handler (no sockets), plus store open. Used for A/B timing, allocation
// and CPU/heap profiles of the common paths every subsystem shares:
//
//	go test -run '^$' -bench 'DF57Engine' -benchmem -count 6 -cpuprofile cpu.out

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

type df57Rig struct {
	srv   *Server
	creds Credentials
	now   time.Time
}

func newDF57Rig(b *testing.B) *df57Rig {
	b.Helper()
	store, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { store.Close() })
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	r := &df57Rig{srv: NewServer(store, creds, "us-east-1"), creds: creds, now: time.Now()}
	r.do(b, r.req(b, http.MethodPut, "/bkt", nil), http.StatusOK)
	return r
}

// req returns a signed request; the payload hash is signed exactly.
func (r *df57Rig) req(b *testing.B, method, target string, body []byte) *http.Request {
	sum := sha256.Sum256(body)
	q := httptest.NewRequest(method, target, bytes.NewReader(body))
	if err := signSigV4Request(q, r.creds, "us-east-1", hex.EncodeToString(sum[:]), r.now); err != nil {
		b.Fatal(err)
	}
	return q
}

func (r *df57Rig) do(b *testing.B, q *http.Request, want int) {
	w := httptest.NewRecorder()
	r.srv.ServeHTTP(w, q)
	if w.Code != want {
		b.Fatalf("%s %s: %d %s", q.Method, q.URL, w.Code, w.Body.String())
	}
}

// discardRecorder serves a GET without buffering the body.
type df57Discard struct {
	h    http.Header
	code int
	n    int
}

func (d *df57Discard) Header() http.Header         { return d.h }
func (d *df57Discard) Write(p []byte) (int, error) { d.n += len(p); return len(p), nil }
func (d *df57Discard) WriteHeader(c int)           { d.code = c }

func df57Body(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 57))
	b := make([]byte, n)
	for i := 0; i < n; i += 8 {
		v := r.Uint64()
		for j := 0; j < 8 && i+j < n; j++ {
			b[i+j] = byte(v >> (8 * j))
		}
	}
	return b
}

// cloneReq rebuilds a pre-signed request with a fresh body reader.
func df57Clone(q *http.Request, body []byte) *http.Request {
	c := q.Clone(q.Context())
	c.Body = io.NopCloser(bytes.NewReader(body))
	c.ContentLength = int64(len(body))
	return c
}

func BenchmarkDF57Engine(b *testing.B) {
	for _, size := range []int{4 << 10, 256 << 10, 4 << 20} {
		b.Run("put/"+strconv.Itoa(size>>10)+"KiB", func(b *testing.B) {
			r := newDF57Rig(b)
			const ring = 64
			bodies := make([][]byte, ring)
			reqs := make([]*http.Request, ring)
			for i := range ring {
				bodies[i] = df57Body(uint64(i), size)
				reqs[i] = r.req(b, http.MethodPut, fmt.Sprintf("/bkt/obj/%04d", i), bodies[i])
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Vary content per iteration so every PUT stores new bytes.
				body := bodies[i%ring]
				body[0], body[1], body[2], body[3] = byte(i), byte(i>>8), byte(i>>16), byte(i>>24)
				q := df57Clone(reqs[i%ring], body)
				sum := sha256.Sum256(body)
				q.Header.Set("X-Amz-Content-Sha256", hex.EncodeToString(sum[:]))
				if err := signSigV4Request(q, r.creds, "us-east-1", hex.EncodeToString(sum[:]), r.now); err != nil {
					b.Fatal(err)
				}
				r.do(b, q, http.StatusOK)
			}
		})
		b.Run("get/"+strconv.Itoa(size>>10)+"KiB", func(b *testing.B) {
			r := newDF57Rig(b)
			const ring = 16
			reqs := make([]*http.Request, ring)
			for i := range ring {
				key := fmt.Sprintf("/bkt/obj/%04d", i)
				body := df57Body(uint64(i), size)
				r.do(b, r.req(b, http.MethodPut, key, body), http.StatusOK)
				reqs[i] = r.req(b, http.MethodGet, key, nil)
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				d := &df57Discard{h: http.Header{}}
				r.srv.ServeHTTP(d, df57Clone(reqs[i%ring], nil))
				if d.code != 0 && d.code != http.StatusOK || d.n != size {
					b.Fatal(d.code, d.n)
				}
			}
		})
	}
	b.Run("head", func(b *testing.B) {
		r := newDF57Rig(b)
		r.do(b, r.req(b, http.MethodPut, "/bkt/k", df57Body(1, 1000)), http.StatusOK)
		q := r.req(b, http.MethodHead, "/bkt/k", nil)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			r.do(b, df57Clone(q, nil), http.StatusOK)
		}
	})
	b.Run("list/1000", func(b *testing.B) {
		r := newDF57Rig(b)
		for i := range 1000 {
			r.do(b, r.req(b, http.MethodPut, fmt.Sprintf("/bkt/d%02d/k%05d", i%10, i), []byte(strconv.Itoa(i))), http.StatusOK)
		}
		q := r.req(b, http.MethodGet, "/bkt?list-type=2&max-keys=1000", nil)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			r.do(b, df57Clone(q, nil), http.StatusOK)
		}
	})
	b.Run("open/2000", func(b *testing.B) {
		dir := b.TempDir()
		s, err := OpenStore(dir)
		if err != nil {
			b.Fatal(err)
		}
		if err := s.CreateBucket("bkt"); err != nil {
			b.Fatal(err)
		}
		for i := range 2000 {
			if _, err := s.PutObject("bkt", fmt.Sprintf("p%02d/k%05d", i%20, i), df57Body(uint64(i), 512+i%2048), "application/octet-stream", nil); err != nil {
				b.Fatal(err)
			}
		}
		s.Close()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			s, err := OpenStore(dir)
			if err != nil {
				b.Fatal(err)
			}
			s.Close()
		}
	})
}
