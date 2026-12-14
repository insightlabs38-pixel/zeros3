package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ma2918Object struct {
	key  string
	body []byte
}

func TestMA2918MixedSignedRefresh(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "signed-refresh-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	old, explicit := agWanted, agExplicit
	agWanted, agExplicit = true, true
	defer func() { agWanted, agExplicit = old, explicit; ma2914Mode.Store(0) }()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	lanes := []struct {
		name    string
		n, size int
		pinned  bool
	}{
		{"one", 128, 8192, true}, {"wide", 5, 4 << 20, true}, {"control", 32, 8192, false},
	}
	league := make([][]ma2918Object, len(lanes))
	for i, l := range lanes {
		for j := range l.n {
			key := fmt.Sprintf("%s-%03d", l.name, j)
			body := genRandomBytes(int64(2918000+i*100+j), l.size)
			league[i] = append(league[i], ma2918Object{key, body})
			_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
			mustOK(t, e)
			if !l.pinned {
				continue
			}
			cur, _, e := s.HeadObject("audit", key)
			mustOK(t, e)
			m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
			mustOK(t, e)
			chunks, e := chunkPieces(m)
			mustOK(t, e)
			if (i == 0 && len(chunks) != 1) || (i == 1 && len(chunks) < 8) {
				t.Fatal("wrong natural pin width", key, len(chunks))
			}
			if i == 1 {
				t.Logf("MA2918 fixture key=%s natural-pieces=%d", key, len(chunks))
			}
			mustOK(t, s.authPublish(&authRecord{SHA: sha256.Sum256(body), Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: chunks}))
		}
	}
	mustOK(t, s.Close())
	s, e = openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.agRefresh())
	if !s.agHasGroups() {
		t.Fatal("missing native grouped records")
	}
	s.auth.ag.mu.RLock()
	g := s.auth.ag.groups[s.auth.ag.last]
	active := g != nil && !g.sealed
	s.auth.ag.mu.RUnlock()
	if !active {
		t.Fatal("active grouped file required")
	}
	svr, signer := newTestServerAndSignerFor(t, s)
	const n = 640
	type request struct {
		req  *http.Request
		want []byte
		peer bool
	}
	for _, caseName := range []string{"small-heavy", "balanced"} {
		requests := make([]request, n)
		for i := range n {
			j := 0
			if caseName == "small-heavy" {
				if i%10 == 8 {
					j = 1
				}
				if i%10 == 9 {
					j = 2
				}
			} else {
				j = i % 3
			}
			x := league[j][(i*31+3)%len(league[j])]
			at := (i*3037 + 719) % (len(x.body) - 4096)
			r, p, q := mustAuthTestRequest("GET", "/audit/"+x.key, nil)
			r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+4095))
			signTestRequest(t, r, signer, p, q, nil, time.Now(), nil)
			requests[i] = request{r, x.body[at : at+4096], j == 2}
		}
		for _, clients := range []int{1, 8} {
			var observed int
			for pair := range 7 {
				for order := range 2 {
					mode := uint32((pair + order) % 2)
					arm := "stock"
					if mode == 1 {
						arm = "controlconn"
					}
					ma2914Mode.Store(mode)
					runtime.GC()
					ma2914Stats.Store(0)
					durations := make([]time.Duration, n)
					wrong := make([]bool, n)
					var wg sync.WaitGroup
					var start, end runtime.MemStats
					runtime.ReadMemStats(&start)
					wall, cpu := time.Now(), df72CPU()
					for id := range clients {
						wg.Go(func() {
							for j := id; j < n; j += clients {
								r := requests[j]
								w := httptest.NewRecorder()
								at := time.Now()
								svr.ServeHTTP(w, r.req)
								durations[j] = time.Since(at)
								wrong[j] = w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), r.want)
							}
						})
					}
					wg.Wait()
					w, c := time.Since(wall), df72CPU()-cpu
					runtime.ReadMemStats(&end)
					picks := make([]time.Duration, 0, n)
					for i := range wrong {
						if wrong[i] {
							t.Fatal("wrong signed mixed bytes", caseName, clients, i)
						}
						if requests[i].peer {
							picks = append(picks, durations[i])
						}
					}
					slices.Sort(picks)
					if got := ma2914Stats.Load(); got != uint64(n+len(picks)) {
						t.Fatal("stat count drift", caseName, clients, got)
					}
					observed += n
					t.Logf("MA2918 lane=%s-c%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d peerp95=%d fstats=%d", caseName, clients, pair, arm, c.Nanoseconds(), w.Nanoseconds(), end.TotalAlloc-start.TotalAlloc, end.Mallocs-start.Mallocs, picks[(len(picks)-1)*95/100].Nanoseconds(), ma2914Stats.Load())
				}
			}
			t.Logf("MA2918 exact trace=%s clients=%d signed=%d", caseName, clients, observed)
		}
	}
}
