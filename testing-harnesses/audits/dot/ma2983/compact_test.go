package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2983WholeSchedule(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df92-attribution.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	defer ma2978FastPaths.Store(false)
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
	mutated := func(i int) []byte {
		b := body(i)
		b[99] ^= 0x4d
		b[2077] ^= 0x23
		return b
	}
	fix := filepath.Join(dir, "seed")
	s, e := openStoreWith(fix, true, true, true)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	bodies := make([]df92Obj, 0, n)
	for i := range n {
		text := body(i)
		_, e = s.PutObject("b", key(i), text, "application/octet-stream", nil)
		mustOK(t, e)
		bodies = append(bodies, df92Obj{i % groups, text})
	}
	df92BodiesSeed(t, s, bodies, groups, seed)
	_, e = s.maintainOnline(t.Context(), defaultMaintOptions())
	mustOK(t, e)
	mustOK(t, s.Close())
	type exact struct {
		graph, inv                      string
		bytes                           int64
		chunks, manifests, bodies, dirs int
	}
	var expected [5]exact
	var signed int
	for pair := range 4 {
		for order := range 3 {
			mode := (pair + order) % 3
			ma2978FastPaths.Store(mode == 1)
			work := filepath.Join(dir, "run")
			mustOK(t, os.Mkdir(work, 0755))
			mustOK(t, exec.Command("cp", "-a", fix+"/.", work).Run())
			s, e := openStoreWith(work, true, true, true)
			mustOK(t, e)
			options := defaultMaintOptions()
			options.reuse = true
			pass := func(label string, i int) {
				runtime.GC()
				var b, a runtime.MemStats
				runtime.ReadMemStats(&b)
				for z := range ma2983Stats {
					ma2983Stats[z].calls.Store(0)
					ma2983Stats[z].cpu.Store(0)
					ma2983Stats[z].wall.Store(0)
				}
				ma2983Eligible.Store(0)
				ma2983Measure.Store(true)
				c, w := df92CPU(), time.Now()
				r, e := s.maintainOnline(t.Context(), options)
				cpu, wall := df92CPU()-c, time.Since(w)
				ma2983Measure.Store(false)
				runtime.ReadMemStats(&a)
				mustOK(t, e)
				x := exact{r.GraphMark, r.InventoryMode, r.BytesReclaimed, r.ChunksDeleted, r.ManifestsDeleted, r.AuthBodiesDeleted, r.InventoryDirs}
				if pair == 0 && order == 0 {
					expected[i] = x
				} else if !reflect.DeepEqual(x, expected[i]) {
					t.Fatalf("maint outcome differs %s arm %d: %+v vs %+v", label, mode, x, expected[i])
				}
				t.Logf("MA2983 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d deleted=%d reclaimed=%d gc=%d list_cpu=%d list_wall=%d list_calls=%d loose_cpu=%d loose_wall=%d loose_calls=%d check_cpu=%d check_wall=%d check_calls=%d graph_cpu=%d graph_wall=%d graph_calls=%d eligible=%d",
					label, pair, mode, cpu.Nanoseconds(), wall.Nanoseconds(), a.TotalAlloc-b.TotalAlloc, r.ChunksDeleted, r.BytesReclaimed, a.NumGC-b.NumGC,
					ma2983Stats[0].cpu.Load(), ma2983Stats[0].wall.Load(), ma2983Stats[0].calls.Load(),
					ma2983Stats[1].cpu.Load(), ma2983Stats[1].wall.Load(), ma2983Stats[1].calls.Load(),
					ma2983Stats[2].cpu.Load(), ma2983Stats[2].wall.Load(), ma2983Stats[2].calls.Load(), ma2983Stats[3].cpu.Load(), ma2983Stats[3].wall.Load(), ma2983Stats[3].calls.Load(), ma2983Eligible.Load())
			}
			pass("warm", 0)
			for i := 1; i <= 3; i++ {
				pass(fmt.Sprintf("quiet%d", i), i)
			}
			d := make([]df92Obj, 0, 32)
			for i := range 32 {
				text := mutated(i)
				_, e = s.PutObject("b", key(i), text, "application/octet-stream", nil)
				mustOK(t, e)
				d = append(d, df92Obj{i % groups, text})
			}
			df92BodiesSeed(t, s, d, groups, seed)
			last := 1
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &last})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&pr))
			var orphans [][32]byte
			for i := 0; i < 96; i++ {
				sum, e := s.casWrite(b4Body(2938000+i, 1024+i))
				mustOK(t, e)
				date := time.Now().Add(-time.Hour)
				mustOK(t, os.Chtimes(s.chunkPath(sum), date, date))
				orphans = append(orphans, sum)
			}
			pass("reclaim", 4)
			if expected[4].chunks < len(orphans) || expected[4].bytes <= 0 {
				t.Fatal("no real reclamation", expected[4])
			}
			for _, sum := range orphans {
				if fileExists(s.chunkPath(sum)) {
					t.Fatal("tracked orphan not reclaimed")
				}
			}
			svr, signer := newTestServerAndSignerFor(t, s)
			for j := range 12 {
				i := j*337 + 7
				want := body(i)
				if i < 32 {
					want = mutated(i)
				}
				q, path, args := mustAuthTestRequest("GET", "/b/"+key(i), nil)
				q.Header.Set("Range", "bytes=5-134")
				signTestRequest(t, q, signer, path, args, nil, time.Now(), nil)
				dst := httptest.NewRecorder()
				svr.ServeHTTP(dst, q)
				if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), want[5:135]) {
					t.Fatal("changed retained bytes", i, mode, dst.Code)
				}
				signed++
			}
			mustOK(t, s.Close())
			mustOK(t, os.RemoveAll(work))
		}
	}
	t.Logf("MA2983 complete signed=%d", signed)
}
