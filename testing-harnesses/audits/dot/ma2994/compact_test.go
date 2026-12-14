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

func TestMA2994MixedServing(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-overlap.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("needs native ext4")
	}
	defer ma2990Order.Store(0)
	defer ma2994Wave.Store(nil)
	const n = 8192
	const perArm = 48
	key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
	shared := genRandomBytes(993994001, 480)
	body := func(i int) []byte {
		if i%31 == 0 {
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
			df89Snap(t, s, "b", "")
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			f := df93Server(t, s)
			cfg := f("b", key(0))
			ma2990Order.Store(0)
			want, e := fetchReachability(cfg)
			mustOK(t, e)
			if len(want.Chunks) == 0 || want.Chunks[0].RootCount < 100 {
				t.Fatal("bad sharing fixture")
			}
			for pair := range 6 {
				for o := range 3 {
					m := (pair + o) % 3
					which := int32(0)
					if m == 1 {
						which = 3
					}
					ma2990Order.Store(which)
					ma2991Choices.Store(0)
					runtime.GC()
					b := &ma2994Barrier{entered: make(chan struct{}, 2), start: make(chan struct{})}
					ma2994Wave.Store(b)
					res := make(chan error, 2)
					var done atomic.Int32
					for i := 0; i < 2; i++ {
						go func() {
							x, e := fetchReachability(cfg)
							if e == nil && !reflect.DeepEqual(x, want) {
								e = fmt.Errorf("query rows changed")
							}
							done.Add(1)
							res <- e
						}()
					}
					for i := 0; i < 2; i++ {
						select {
						case <-b.entered:
						case <-time.After(5 * time.Second):
							close(b.start)
							t.Fatal("queries did not reach the barrier")
						}
					}
					c, w := df72CPU(), time.Now()
					close(b.start)
					ranges := make([]int64, 0, perArm)
					overlap := 0
					for j := range perArm {
						i := (j*131 + 137) % n
						path := "/b/" + key(i)
						if done.Load() < 2 {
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
					for i := 0; i < 2; i++ {
						mustOK(t, <-res)
						queryCount++
					}
					ma2994Wave.Store(nil)
					choices := ma2991Choices.Load()
					wantChoice := int64(0)
					if lane == "interleaved" && m == 1 {
						wantChoice = 2
					}
					if choices != wantChoice {
						t.Fatal("unexpected mixed-wave routing", lane, m, choices, wantChoice)
					}
					dw, dc := time.Since(w), df72CPU()-c
					slices.Sort(ranges)
					q95 := ranges[(95*len(ranges)+99)/100-1]
					t.Logf("MA2994 lane=%s pair=%d arm=%d batchcpu=%d batchwall=%d getp50=%d getp95=%d overlap=%d choices=%d",
						lane, pair, m, dc.Nanoseconds(), dw.Nanoseconds(), ranges[len(ranges)/2], q95, overlap, choices)
				}
			}
		})
	}
	t.Logf("MA2994 complete get=%d queries=%d", getCount, queryCount)
}
