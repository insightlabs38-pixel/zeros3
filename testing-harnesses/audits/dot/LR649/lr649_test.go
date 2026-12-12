package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lr649Shaper struct {
	mu   sync.Mutex
	next time.Time
	rate atomic.Int64
	sent atomic.Int64
}
type lr649Writer struct {
	http.ResponseWriter
	s *lr649Shaper
}

func (w *lr649Writer) Write(p []byte) (int, error) {
	rate := w.s.rate.Load()
	if rate <= 0 {
		n, e := w.ResponseWriter.Write(p)
		w.s.sent.Add(int64(n))
		return n, e
	}
	n := 0
	for len(p) > 0 {
		k := min(32<<10, len(p))
		now := time.Now()
		w.s.mu.Lock()
		if now.After(w.s.next) {
			w.s.next = now
		}
		finish := w.s.next.Add(time.Duration(int64(k) * int64(time.Second) / rate))
		w.s.next = finish
		w.s.mu.Unlock()
		if delay := time.Until(finish); delay > 0 {
			time.Sleep(delay)
		}
		done, e := w.ResponseWriter.Write(p[:k])
		n += done
		w.s.sent.Add(int64(done))
		if e != nil {
			return n, e
		}
		if done != k {
			return n, io.ErrShortWrite
		}
		p = p[k:]
	}
	return n, nil
}
func TestLR649ReleaseHistoryRestores(t *testing.T) {
	r := newDF22Remote(t)
	for _, shape := range []struct {
		name  string
		below int64
	}{{"curl", 2 << 20}, {"zstd", 768 << 10}} {
		t.Run(shape.name, func(t *testing.T) {
			dir, want, _ := lr642Seed(t, shape.name)
			if _, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 512 << 10}); e != nil {
				t.Fatal(e)
			}
			df22Init(t, dir, r, "holdout-restore-"+shape.name)
			var sh lr649Shaper
			var wait, count atomic.Int64
			p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if q.Method == http.MethodGet && q.Header.Get("Range") != "" {
					count.Add(1)
					if ms := wait.Load(); ms > 0 {
						time.Sleep(time.Duration(ms) * time.Millisecond)
					}
					w = &lr649Writer{w, &sh}
				}
				df38Forward(w, q, r.url)
			}))
			defer p.Close()
			df38Repoint(t, dir, p.URL)
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply, opt.BundleBelow, opt.ignoreCohorts = true, shape.below, true
			off, e := s.remoteOffload(opt)
			if e != nil || off.Packs < 2 {
				t.Fatalf("actual offload %v %+v", e, off)
			}
			byObject := map[string]int{}
			for _, pack := range s.packSnap().packs {
				body := remoteBodyAt(pack.path)
				if body == nil || body.side.IndexOffset <= packHeaderSize {
					continue
				}
				side := body.side
				id, ok := byObject[side.Key]
				if !ok {
					id = len(byObject)
					byObject[side.Key] = id
				}
				t.Logf("LR649 span family=%s object=%d bundle=%t lo=%d hi=%d", shape.name, id, strings.HasPrefix(side.Key, "bundles/"), side.Offset+packHeaderSize, side.Offset+side.IndexOffset)
			}

			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			base, e := os.MkdirTemp(os.Getenv("LR642_EXT4"), "lr649-backup-")
			if e != nil {
				t.Fatal(e)
			}
			defer os.RemoveAll(base)
			art := filepath.Join(base, "artifact")
			df38Backup(t, dir, art)
			for _, lane := range []struct{ ms, mib int64 }{{0, 0}, {80, 0}, {80, 20}} {
				for rep := range 2 {
					var stockPacks int
					var stockBytes int64
					for _, candidate := range []bool{rep%2 != 0, rep%2 == 0} {
						name := fmt.Sprintf("%d-%d-%d-%t", lane.ms, lane.mib, rep, candidate)
						out := filepath.Join(base, name)
						wait.Store(lane.ms)
						sh.rate.Store(lane.mib << 20)
						sh.mu.Lock()
						sh.next = time.Time{}
						sh.mu.Unlock()
						a, b := count.Load(), sh.sent.Load()
						ma2017RestoreHook = nil
						if candidate {
							ma2017RestoreHook = ma2017Grouped
						}
						start := time.Now()
						report, e := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: out, Mode: "local"})
						took := time.Since(start)
						ma2017RestoreHook = nil
						if e != nil || report.RecalledPacks != off.Packs {
							t.Fatalf("real history restore %+v offloaded %+v: %v", report, off, e)
						}
						if stockPacks == 0 {
							stockPacks, stockBytes = report.RecalledPacks, report.RecalledBytes
						}
						if stockPacks != report.RecalledPacks || stockBytes != report.RecalledBytes {
							t.Fatal("recall report changed")
						}
						gets, payload := count.Load()-a, sh.sent.Load()-b
						if _, e = os.Stat(filepath.Join(out, remoteConfigName)); !os.IsNotExist(e) {
							t.Fatalf("local restore depends on remote: %v", e)
						}
						df38Read(t, out, want)
						restored, e := OpenStore(out)
						if e != nil {
							t.Fatal(e)
						}
						vr, e := restored.Verify(true)
						restored.Close()
						if e != nil || !vr.OK() || vr.HistoricalRootCount == 0 {
							t.Fatalf("historical verify %v roots=%d issues=%v", e, vr.HistoricalRootCount, vr.Issues)
						}
						if e = os.RemoveAll(out); e != nil {
							t.Fatal(e)
						}
						t.Logf("LR649 row family=%s delay_ms=%d aggregate_mib_s=%d rep=%d candidate=%t packs=%d historical=%d gets=%d payload=%d ms=%.2f", shape.name, lane.ms, lane.mib, rep, candidate, report.RecalledPacks, vr.HistoricalRootCount, gets, payload, float64(took)/float64(time.Millisecond))
					}
				}
			}
		})
	}
}
