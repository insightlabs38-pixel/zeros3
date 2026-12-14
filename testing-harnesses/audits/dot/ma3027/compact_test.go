package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestMA3027MixedServing(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-overlap.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("needs native ext4")
	}
	slots := reachQuerySlots
	defer func() { reachQuerySlots = slots }()
	defer ma3027Wave.Store(nil)
	const n = 1536
	const perArm = 48
	key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
	arc, e := os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), "libarchive-3.8.9.tar.gz"))
	mustOK(t, e)
	shared := arc[:3<<20]
	body := func(i int) []byte {
		if i%9 == 0 {
			return shared
		}
		return genRandomBytes(int64(993994002+i), 480)
	}
	var getCount, queryCount int
	for _, lane := range []string{"clustered", "interleaved"} {
		t.Run(lane, func(t *testing.T) {
			root := filepath.Join(dir, lane)
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			order := rand.New(rand.NewPCG(993994003, 993994004)).Perm(n)
			for seq := range n {
				i := seq
				if lane == "interleaved" {
					i = order[seq]
				}
				_, e = s.PutObject("b", key(i), body(i), "application/octet-stream", nil)
				mustOK(t, e)
				if seq%128 == 127 {
					s.sealSegments()
				}
			}
			for range 3 {
				df89Snap(t, s, "b", "")
			}
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			f := df93Server(t, s)
			cfg := f("b", key(0))
			want, e := fetchReachability(cfg)
			mustOK(t, e)
			if len(want.Chunks) == 0 || want.Chunks[0].RootCount < 100 {
				t.Fatal("bad sharing fixture")
			}
			for pair := range 6 {
				for o := range 3 {
					m := (pair + o) % 3
					capSlots := 2
					if m == 1 {
						capSlots = 1
					}
					reachQuerySlots = make(chan struct{}, capSlots)
					runtime.GC()
					b := &ma3027Barrier{entered: make(chan struct{}, 4), start: make(chan struct{})}
					ma3027Wave.Store(b)
					type queryResult struct {
						latency int64
						err     error
					}
					res := make(chan queryResult, 4)
					offered := make(chan struct{})
					var done atomic.Int32
					for i := 0; i < 4; i++ {
						go func() {
							<-offered
							q0 := time.Now()
							x, e := fetchReachability(cfg)
							if e == nil && !reflect.DeepEqual(x, want) {
								e = fmt.Errorf("query rows changed")
							}
							done.Add(1)
							res <- queryResult{time.Since(q0).Nanoseconds(), e}
						}()
					}
					close(offered)
					select {
					case <-b.entered:
					case <-time.After(5 * time.Second):
						close(b.start)
						t.Fatal("queries did not reach first barrier")
					}
					c, w := df72CPU(), time.Now()
					close(b.start)
					ranges := make([]int64, 0, perArm)
					overlap := 0
					for j := range perArm {
						i := (j*131 + 137) % n
						path := "/b/" + key(i)
						if done.Load() < 4 {
							overlap++
						}
						q := time.Now()
						res, b, e := cfg.signAndDo(context.Background(), http.MethodGet, path, nil, map[string]string{"Range": "bytes=9-72"})
						ranges = append(ranges, time.Since(q).Nanoseconds())
						mustOK(t, e)
						if res.StatusCode != http.StatusPartialContent || !bytes.Equal(b, body(i)[9:73]) {
							t.Fatal("signed range content changed", lane, m, i, res.StatusCode)
						}
						getCount++
					}
					qtime := make([]int64, 0, 4)
					for i := 0; i < 4; i++ {
						x := <-res
						mustOK(t, x.err)
						qtime = append(qtime, x.latency)
						queryCount++
					}
					ma3027Wave.Store(nil)
					if len(reachQuerySlots) != 0 {
						t.Fatal("retained query slot")
					}
					slices.Sort(qtime)
					dw, dc := time.Since(w), df72CPU()-c
					slices.Sort(ranges)
					q95 := ranges[(95*len(ranges)+99)/100-1]
					t.Logf("MA3027 lane=%s pair=%d arm=%d batchcpu=%d batchwall=%d getp50=%d getp95=%d overlap=%d queryp95=%d slots=%d",
						lane, pair, m, dc.Nanoseconds(), dw.Nanoseconds(), ranges[len(ranges)/2], q95, overlap, qtime[3], capSlots)
				}
			}
		})
	}
	t.Logf("MA3027 complete get=%d queries=%d", getCount, queryCount)
}
