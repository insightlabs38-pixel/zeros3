package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func rawPack789(t *testing.T, s *Store, data []byte) ([]byte, string) {
	t.Helper()
	b, e := s.newPackBuilder(tierCold, nil, len(data)/(64<<10)+1)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	for at := 0; at < len(data); at += 64 << 10 {
		v := data[at:min(len(data), at+64<<10)]
		id := sha256.Sum256(v)
		if seen[id] {
			continue
		}
		seen[id] = true
		b.addEncoded(id, len(v), v, packCodecRaw)
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	_, sum, e := readPackLayout(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	id := hex.EncodeToString(sum[:])
	proof, _, e := newPackStreamProof(bytes.NewReader(raw), int64(len(raw)), id)
	if e != nil {
		t.Fatal(e)
	}
	proof.Write(raw)
	if !proof.ok() {
		t.Fatal("source pack proof")
	}
	_, _, e = verifyPackFileWhile(path, func(ent packEntry, data, stored []byte) bool { return sha256.Sum256(data) == ent.sha })
	if e != nil {
		t.Fatal(e)
	}
	return raw, id
}
func seed789(r *remoteStore, key string, raw []byte, pattern string) int64 {
	var cached int64
	size := int64(len(raw))
	for i := int64(0); i*remotePageBytes < size; i++ {
		keep := false
		switch pattern {
		case "none":
		case "middle":
			keep = i >= size/remotePageBytes/4 && i < size/remotePageBytes*3/4
		case "islands":
			keep = i%40 >= 8
		case "fine":
			keep = i%8 >= 2
		}
		if !keep {
			continue
		}
		off := i * remotePageBytes
		end := min(size, off+remotePageBytes)
		r.seed(key, size, off, raw[off:end])
		cached += end - off
	}
	return cached
}
func TestBacklogNativeRecallGaps789(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_789_ROOT")
	oldMem, oldDisk, oldAdapt := remoteCacheBytes, remoteDiskCacheBytes, remoteAdaptive
	remoteCacheBytes = 32 << 20
	remoteDiskCacheBytes = 0
	remoteAdaptive = true
	defer func() { remoteCacheBytes, remoteDiskCacheBytes, remoteAdaptive = oldMem, oldDisk, oldAdapt }()
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	if e = dst.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIAZEROLOCAL789TEST", SecretAccessKey: "ZeroS3LocalOnly789FixtureTesting"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	var delay, inFlight, peak atomic.Int64
	h := NewServer(dst, creds, "us-east-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			n := inFlight.Add(1)
			defer inFlight.Add(-1)
			for {
				old := peak.Load()
				if n <= old || peak.CompareAndSwap(old, n) {
					break
				}
			}
			select {
			case <-time.After(time.Duration(delay.Load())):
			case <-r.Context().Done():
				return
			}
		}
		h.ServeHTTP(w, r)
	}))
	defer server.Close()
	cfg := remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Region: "us-east-1", StoreID: "local-reference"}
	for _, family := range []string{"go", "elf"} {
		t.Run(family, func(t *testing.T) {
			file := filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
			if family == "elf" {
				file = filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3")
			}
			src, e := os.ReadFile(file)
			if e != nil || len(src) < 4<<20 {
				t.Fatal(e)
			}
			raw, packID := rawPack789(t, dst, src[:4<<20])
			key := "reference/" + family + "/" + packID
			uploader := newRemoteStore(cfg)
			if _, e = uploader.put(t.Context(), key, "", raw); e != nil {
				uploader.close()
				t.Fatal(e)
			}
			uploader.close()
			type wireKey struct {
				rtt     time.Duration
				pattern string
			}
			expected := map[wireKey][2]int64{}
			for _, rtt := range []time.Duration{2 * time.Millisecond, 20 * time.Millisecond} {
				delay.Store(int64(rtt))
				for _, pattern := range []string{"none", "middle", "islands", "fine"} {
					reps := 5
					if os.Getenv("ZEROS3_789_RACE_SMALL") == "1" {
						reps = 1
					}
					for rep := 0; rep < reps; rep++ {
						for j := 0; j < 2; j++ {
							workers := (j+rep)%2 + 1
							client := newRemoteStore(cfg)
							client.link.mu.Lock()
							client.link.rtt = rtt.Seconds()
							client.link.bw = 50e6
							client.link.mu.Unlock()
							seeded := seed789(client, key, raw, pattern)
							before := client.snapshot()
							buf := make([]byte, len(raw))
							peak.Store(0)
							now := time.Now()
							if workers == 1 {
								runs := client.fromCache(key, int64(len(raw)), buf, 0)
								for _, g := range runs {
									if e = client.getInto(t.Context(), key, int64(len(raw)), g[0], [][]byte{buf[g[0]:g[1]]}, nil); e != nil {
										break
									}
								}
							} else {
								ctx := context.WithValue(t.Context(), remoteHaveKey{}, new(atomic.Bool))
								e = client.readAtCtx(ctx, key, int64(len(raw)), buf, 0, false)
							}
							wall := time.Since(now)
							after := client.snapshot()
							client.close()
							wire := [2]int64{after.Gets - before.Gets, after.GetBytes - before.GetBytes}
							wk := wireKey{rtt, pattern}
							if old, ok := expected[wk]; ok && old != wire {
								t.Fatal("wire differs", wk, old, wire)
							} else {
								expected[wk] = wire
							}
							if e != nil || !bytes.Equal(raw, buf) {
								t.Fatal("exact remote scan", e)
							}
							proof, _, e := newPackStreamProof(bytes.NewReader(raw), int64(len(raw)), packID)
							if e != nil {
								t.Fatal(e)
							}
							proof.Write(buf)
							if !proof.ok() {
								t.Fatal("actual native complete pack proof")
							}
							t.Logf("native789 family=%s rtt=%s pattern=%s workers=%d rep=%d bytes=%d seeded=%d get_requests=%d get_bytes=%d peak=%d wall=%s", family, rtt, pattern, workers, rep, len(raw), seeded, after.Gets-before.Gets, after.GetBytes-before.GetBytes, peak.Load(), wall)
						}
					}
				}
			}
			delay.Store(int64(100 * time.Millisecond))
			cl := newRemoteStore(cfg)
			cl.link.mu.Lock()
			cl.link.rtt = .002
			cl.link.bw = 50e6
			cl.link.mu.Unlock()
			seed789(cl, key, raw, "islands")
			buf := make([]byte, len(raw))
			runs := cl.fromCache(key, int64(len(raw)), buf, 0)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Millisecond)
			e = cl.readCacheGaps(ctx, key, int64(len(raw)), buf, 0, runs)
			cancel()
			cl.close()
			if e == nil {
				t.Fatal("expected cancelled owned fixture")
			}
		})
	}
}
