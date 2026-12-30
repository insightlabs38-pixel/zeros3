package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogManifestDigestWhole4954(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src/cmd/compile/internal/ssa/*.go"))
	must(e)
	var source []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		source = append(source, b...)
		if len(source) >= 4<<20 {
			break
		}
	}
	if len(source) < 4<<20 {
		t.Fatal("actual source too small")
	}
	source = source[:4<<20]
	t.Logf("actual compiler source SHA=%x", sha256.Sum256(source))
	sizes := []int{1024, 2048, 4096, 8192, 16384, 32768, 65536, 1024, 2048, 4096, 8192, 16384, 32768, 65536, 1024, 2048, 4096, 8192, 16384, 32768, 65536, 4096, 8192, 16384, 262144, 524288, 262144, 524288, 262144, 524288, 2 << 20, 2 << 20}
	bodies := make([][]byte, len(sizes))
	for i, n := range sizes {
		off := (i * 7919) % (len(source) - n)
		bodies[i] = source[off : off+n]
	}
	creds := Credentials{AccessKeyID: "localmanifest4954", SecretAccessKey: "fixture-only"}
	compare := func(m manifestV1) {
		t.Helper()
		old, oe := encodeCompactManifestStock4954(m)
		new, ne := encodeCompactManifestCandidate4954(m)
		if fmt.Sprint(oe) != fmt.Sprint(ne) || !bytes.Equal(old, new) {
			t.Fatal("same-wire/error", oe, ne)
		}
	}
	run := func(rep int, stock bool) {
		s, e := OpenStore(t.TempDir())
		must(e)
		defer s.Close()
		must(s.CreateBucket("b4954"))
		s.writeBinaryManifests, s.writeCompactManifests, s.writeManifestPages = true, true, false
		srv := NewServer(s, creds, "us-east-1")
		manifest4954Stock = stock
		for _, q := range []*atomic.Uint64{&manifest4954Calls, &manifest4954Single, &manifest4954Multi, &manifest4954NS} {
			q.Store(0)
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var samples []time.Duration
		for i, data := range bodies {
			key := fmt.Sprintf("key-%03d", i)
			req := httptest.NewRequest("PUT", "http://localhost/b4954/"+key, bytes.NewReader(data))
			h := sha256.Sum256(data)
			must(signSigV4Request(req, creds, "us-east-1", hex.EncodeToString(h[:]), time.Now()))
			w := httptest.NewRecorder()
			st := time.Now()
			srv.ServeHTTP(w, req)
			samples = append(samples, time.Since(st))
			if w.Code != 200 {
				t.Fatal("signed put", i, w.Code, w.Body.String())
			}
			req = httptest.NewRequest("GET", "http://localhost/b4954/"+key, nil)
			empty := sha256.Sum256(nil)
			must(signSigV4Request(req, creds, "us-east-1", hex.EncodeToString(empty[:]), time.Now()))
			w = httptest.NewRecorder()
			srv.ServeHTTP(w, req)
			if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data) {
				t.Fatal("signed get", i, w.Code)
			}
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
		t.Logf("pair%d stock=%t manifest calls=%d single=%d multi=%d encode ns=%d whole=%v alloc=%d put p95=%v", rep, stock, manifest4954Calls.Load(), manifest4954Single.Load(), manifest4954Multi.Load(), manifest4954NS.Load(), elapsed, after.TotalAlloc-before.TotalAlloc, samples[(len(samples)-1)*95/100])
		if manifest4954Single.Load() == 0 || manifest4954Multi.Load() == 0 {
			t.Fatal("native manifest mixture absent")
		}
		for i := range bodies {
			_, m, e := s.HeadObject("b4954", fmt.Sprintf("key-%03d", i))
			must(e)
			compare(m)
			if len(m.Chunks) == 1 {
				q := m
				q.Chunks = append([]chunkRef(nil), m.Chunks...)
				q.Chunks[0].SHA256 = strings.ToUpper(q.Chunks[0].SHA256)
				compare(q)
				q.Chunks[0].SHA256 = "bad"
				compare(q)
				q = m
				q.ObjectSHA256 = "bad"
				compare(q)
				q = m
				q.Chunks = append([]chunkRef(nil), m.Chunks...)
				q.Chunks[0].Length = 0
				compare(q)
			}
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v)
		}
	}
	for rep := 0; rep < 3; rep++ {
		if rep%2 == 0 {
			run(rep, true)
			run(rep, false)
		} else {
			run(rep, false)
			run(rep, true)
		}
	}
}
