package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func ma4842CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA4842SignedCanonicalRows(t *testing.T) {
	var corpus []string
	src := filepath.Join(runtime.GOROOT(), "src")
	mustOK(t, filepath.WalkDir(src, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		corpus = append(corpus, filepath.ToSlash(rel))
		return nil
	}))
	slices.Sort(corpus)
	if len(corpus) < 8000 || len(corpus) > 16000 {
		t.Fatalf("unexpected pinned corpus geometry: %d", len(corpus))
	}
	sum := sha256.Sum256([]byte(strings.Join(corpus, "\n") + "\n"))
	t.Logf("MA4842 go=%s files=%d manifest=%x", runtime.Version(), len(corpus), sum)
	old := serveCanonicalRowsMA4842.Load()
	defer serveCanonicalRowsMA4842.Store(old)
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	mustOK(t, s.enableSnapshotPages())
	for i := range 12 {
		_, err := s.PutObject("b", fmt.Sprintf("seed/%02d", i), []byte(strings.Repeat("sample", i+1)),
			[]string{"application/json", "text/plain; charset=utf-8", "application/octet-stream"}[i%3], nil)
		mustOK(t, err)
	}
	seeds, err := s.captureSnapshotEntries("b", "seed/")
	mustOK(t, err)
	if len(seeds) != 12 {
		t.Fatalf("unexpected seed count %d", len(seeds))
	}
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint = tls.URL
	cfg.HTTPClient = tls.Client()
	for _, shape := range []string{"small", "source", "escaped"} {
		t.Run(shape, func(t *testing.T) {
			keys := slices.Clone(corpus)
			if shape == "small" {
				keys = keys[:128]
			}
			if shape == "escaped" {
				for i := range keys {
					if i%3 == 0 {
						keys[i] += "-é界<&\\\""
					}
				}
				slices.Sort(keys)
			}
			rows := make([]snapshotEntryV1, len(keys))
			for i, k := range keys {
				rows[i] = seeds[i%len(seeds)]
				rows[i].Key = k
			}
			id := newUUIDv7()
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
				CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: rows}
			mustOK(t, s.publishSnapshot(d))
			frame, err := os.ReadFile(s.snapshotPath(id))
			mustOK(t, err)
			if !strings.HasPrefix(string(frame[:4]), snapshotPagesMagic) {
				t.Fatal("fixture did not use paged format")
			}
			ref, err := json.Marshal(snapshotShowResponse{snapshotSummary: summarizeSnapshot(d), Entries: d.Entries})
			mustOK(t, err)
			want := sha256.Sum256(ref)
			path := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
			for _, clients := range []int{1, 4} {
				if shape == "small" && clients == 4 {
					continue
				}
				for round := range 3 {
					for j := range 3 {
						arm := (round + j) % 3
						serveCanonicalRowsMA4842.Store(arm == 1)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu, start := ma4842CPU(t), time.Now()
						var wg sync.WaitGroup
						errs := make([]error, clients)
						bodies := make([][]byte, clients)
						for i := range clients {
							wg.Add(1)
							go func(i int) {
								defer wg.Done()
								r, body, e := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
								if e != nil {
									errs[i] = e
									return
								}
								if r.StatusCode != http.StatusOK || r.ProtoMajor != 2 || len(body) != len(ref) {
									errs[i] = fmt.Errorf("http=%d protocol=%s got=%d want=%d", r.StatusCode, r.Proto, len(body), len(ref))
									return
								}
								if shape != "small" {
									size := int64(-1)
									if arm == 1 {
										size = int64(len(ref))
									}
									if r.ContentLength != size {
										errs[i] = fmt.Errorf("declared=%d want=%d", r.ContentLength, size)
										return
									}
								}
								bodies[i] = body
							}(i)
						}
						wg.Wait()
						ns := time.Since(start).Nanoseconds()
						cpu = ma4842CPU(t) - cpu
						runtime.ReadMemStats(&b)
						for i, e := range errs {
							mustOK(t, e)
							if sha256.Sum256(bodies[i]) != want {
								t.Fatal("independent canonical body mismatch")
							}
						}
						t.Logf("MA4842 shape=%s n=%d clients=%d round=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d sha=%x",
							shape, len(rows), clients, round, arm, len(ref), b.TotalAlloc-a.TotalAlloc, cpu, ns, want)
					}
				}
			}
		})
	}
}
