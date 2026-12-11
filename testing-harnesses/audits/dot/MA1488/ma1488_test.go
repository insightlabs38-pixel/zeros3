package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1488LocalPrefixReads(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "0")
	objs := make(map[string][]byte)
	inputs, _ := filepath.Glob(filepath.Join(os.Getenv("MA1488_CORPUS"), "*.txt"))
	for i, p := range inputs {
		if filepath.Base(p) == "compressed-control.txt" {
			continue
		}
		b, e := os.ReadFile(p)
		mustOK(t, e)
		objs[fmt.Sprintf("release-%02d", i)] = bytes.Repeat(b, 3)
	}
	if len(objs) != 3 {
		t.Fatal("three natural sources required")
	}
	objs["repeat-control"] = bytes.Repeat([]byte("restart positive control prefix 04\n"), 26000)
	keys := make([]string, 0, len(objs))
	for k := range objs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, codec := range []byte{packCodecBlocked, packCodecNative} {
		var dir string
		if codec == packCodecNative {
			dir = df23Native(t, objs)
		} else {
			dir = t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			mustOK(t, s.Close())
			b5Repack(t, dir, repackOptions{BlockLog: 16})
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		if df23Codecs(s)[codec] == 0 {
			t.Fatal("target codec not present", codec)
		}
		srv, signer := newTestServerAndSignerFor(t, s)
		for _, mode := range []string{"start", "uniform", "wide", "repeat"} {
			const count = 240
			rng := rand.New(rand.NewPCG(8501, 1027))
			reqs := make([]*http.Request, count)
			want := make([][]byte, count)
			for i := range count {
				w := 4096
				if mode == "wide" {
					w = 64 << 10
				}
				k := keys[(i/3)%3]
				if mode == "repeat" {
					k = "repeat-control"
				}
				data := objs[k]
				start := rng.IntN(len(data) - w + 1)
				if mode == "start" {
					start = rng.IntN(4096)
				}
				uri := "/b/" + k
				req := httptest.NewRequest("GET", uri, nil)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, start+w-1))
				signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
				reqs[i], want[i] = req, data[start:start+w]
			}
			arms := []int{0, 1, 512}
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 3; j++ {
					guard := arms[(pair+j)%3]
					ma1488MinReuse = guard
					var calls, files, failed atomic.Int64
					ma1488Read = func(n int, e error) {
						calls.Add(1)
						files.Add(int64(n))
						if e != nil {
							failed.Add(1)
						}
					}
					st := time.Now()
					for i, req := range reqs {
						got := httptest.NewRecorder()
						srv.ServeHTTP(got, req.Clone(req.Context()))
						if got.Code != http.StatusPartialContent || !bytes.Equal(got.Body.Bytes(), want[i]) {
							t.Fatalf("range differs %d %s #%d status %d", codec, mode, i, got.Code)
						}
					}
					elapsed := time.Since(st)
					ma1488Read = nil
					if calls.Load() == 0 || failed.Load() != 0 {
						t.Fatal("no verified blocked reads", codec, mode, calls.Load(), failed.Load())
					}
					t.Logf("MA1488 exact codec=%d mode=%s pair=%d guard=%d served=%d calls=%d filebytes=%d ns=%d", codec, mode, pair, guard, count, calls.Load(), files.Load(), elapsed.Nanoseconds())
				}
			}
		}
		ma1488MinReuse = 0
		mustOK(t, s.Close())
	}
}
