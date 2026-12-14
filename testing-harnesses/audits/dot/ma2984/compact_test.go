package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2984Crossover(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df92-crossover.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	const n = 6000
	const seed = 900000
	const groups = 64
	key := func(i int) string { return fmt.Sprintf("k%07d", i) }
	body := func(i int) []byte {
		b := append([]byte(nil), b4Body(seed+i%groups, 6000)...)
		b[i%5000] ^= byte(i)
		b[(i*7)%5900+50] ^= byte(i>>8) | 1
		return b
	}
	s, e := openStoreWith(dir, true, true, true)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	bodies := make([]df92Obj, 0, n)
	for i := range n {
		x := body(i)
		_, e = s.PutObject("b", key(i), x, "application/octet-stream", nil)
		mustOK(t, e)
		bodies = append(bodies, df92Obj{i % groups, x})
	}
	df92BodiesSeed(t, s, bodies, groups, seed)
	_, e = s.maintainOnline(t.Context(), defaultMaintOptions())
	mustOK(t, e)
	mustOK(t, s.Close())
	s, e = openStoreWith(dir, true, true, true)
	mustOK(t, e)
	defer s.Close()
	opt := defaultMaintOptions()
	opt.reuse = true
	for i := 0; i < 3; i++ {
		_, e = s.maintainOnline(t.Context(), opt)
		mustOK(t, e)
	}
	orders := [6][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}}
	ma2984Switch.Store(true)
	defer ma2984Switch.Store(false)
	defer ma2978FastPaths.Store(false)
	type observed struct {
		mode, graph                      string
		dirs, deleted, bodies, manifests int
		bytes                            int64
	}
	for pair := 0; pair < 12; pair++ {
		var ref observed
		for order, arm := range orders[pair%len(orders)] {
			ma2984Arm.Store(int64(arm))
			s.linv.pass = uint64(pair % 8)
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			for i := range ma2983Stats {
				ma2983Stats[i].cpu.Store(0)
				ma2983Stats[i].wall.Store(0)
				ma2983Stats[i].calls.Store(0)
			}
			ma2983Eligible.Store(0)
			ma2983Measure.Store(true)
			c, w := df92CPU(), time.Now()
			rep, e := s.maintainOnline(t.Context(), opt)
			cpu, wall := df92CPU()-c, time.Since(w)
			ma2983Measure.Store(false)
			runtime.ReadMemStats(&after)
			mustOK(t, e)
			result := observed{rep.InventoryMode, rep.GraphMark, rep.InventoryDirs, rep.ChunksDeleted, rep.AuthBodiesDeleted, rep.ManifestsDeleted, rep.BytesReclaimed}
			// GraphMark is an independently timed phase. Its mode can vary during
			// warm-up, but this measured sequence must stay on scheduled delta.
			if result.mode != "delta" || result.deleted != 0 || result.bytes != 0 {
				t.Fatalf("not a quiet scheduled pass: %+v", result)
			}
			if order == 0 {
				ref = result
			} else if !reflect.DeepEqual(ref, result) {
				t.Fatalf("maint outcomes differ: %+v vs %+v", ref, result)
			}
			eligible := ma2983Eligible.Load()
			if (arm == 1) != (eligible == 1) || ma2983Stats[0].calls.Load() != 1 {
				t.Fatal("wrong treatment eligibility", arm, eligible)
			}
			t.Logf("MA2984 pair=%d arm=%d cpu=%d wall=%d alloc=%d list_cpu=%d list_wall=%d graph_cpu=%d graph_wall=%d check_cpu=%d",
				pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc,
				ma2983Stats[0].cpu.Load(), ma2983Stats[0].wall.Load(), ma2983Stats[3].cpu.Load(), ma2983Stats[3].wall.Load(), ma2983Stats[2].cpu.Load())
		}
	}
	svr, signer := newTestServerAndSignerFor(t, s)
	for j := range 48 {
		i := j*113 + 88
		q, path, args := mustAuthTestRequest("GET", "/b/"+key(i), nil)
		q.Header.Set("Range", "bytes=5-134")
		signTestRequest(t, q, signer, path, args, nil, time.Now(), nil)
		dst := httptest.NewRecorder()
		svr.ServeHTTP(dst, q)
		if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), body(i)[5:135]) {
			t.Fatal("changed signed payload", i, dst.Code)
		}
	}
	t.Log("MA2984 complete signed=48")
}
