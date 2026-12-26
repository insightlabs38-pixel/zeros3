package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeStageExactCutScale1766(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, count := range []int{512, 4096} {
		s, e := OpenStore(t.TempDir())
		ok(e)
		s.writeSnapCatalogs = true
		ok(s.CreateBucket("fixture"))
		ok(s.CreateBucket("background"))
		for i := range count / 8 {
			_, e = s.PutObject("fixture", fmt.Sprintf("key/%06d", i), src[:4096], "", nil)
			ok(e)
		}
		id := newStageID()
		r, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
		ok(e)
		for i := range count {
			off := (i % 256) * 4096
			_, e = s.PutObject(r.Bucket, fmt.Sprintf("fixture/key/%06d", i), src[off:off+4096], "", nil)
			ok(e)
		}
		rec, e := s.stageLoad(id)
		ok(e)
		for trial := range 2 {
			for _, capture := range []bool{trial%2 == 0, trial%2 != 0} {
				bases, done, e := s.stageBases(rec)
				ok(e)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				x, p, e := s.stageTryMode(rec, bases, capture)
				ok(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				done()
				if x.rows != count || p.Written != int64(count) {
					t.Fatal("plan", x.rows, p)
				}
				t.Logf("stageScale1766 plan count=%d capture=%t trial=%d ns=%d alloc=%d", count, capture, trial, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
		var prepared string
		var verified int64
		for trial := range 2 {
			for _, candidate := range []bool{trial%2 == 0, trial%2 != 0} {
				var stop atomic.Bool
				done := make(chan struct{})
				var lat []int64
				var writeErr error
				go func() {
					defer close(done)
					for i := 0; !stop.Load(); i++ {
						started := time.Now()
						_, e := s.PutObject("background", fmt.Sprintf("key/%03d", i%64), []byte(fmt.Sprint(i)), "", nil)
						if e != nil {
							writeErr = e
							return
						}
						lat = append(lat, time.Since(started).Nanoseconds())
						time.Sleep(250 * time.Microsecond)
					}
				}()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				unlock := s.stageLock(id)
				var out *StageReport
				if candidate {
					out, e = s.stageCheck(t.Context(), rec)
				} else {
					out, e = s.stageCheckStock1766(t.Context(), rec)
				}
				unlock()
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				stop.Store(true)
				<-done
				ok(writeErr)
				ok(e)
				if !out.Ready || out.Objects != int64(count) {
					t.Fatal(out)
				}
				if prepared == "" {
					prepared = out.Prepared
					verified = out.Verified
				} else if prepared != out.Prepared || verified != out.Verified {
					t.Fatal("cut receipt", out.Prepared, out.Verified)
				}
				slices.Sort(lat)
				var p95, max int64
				if len(lat) > 0 {
					p95 = lat[(len(lat)-1)*95/100]
					max = lat[len(lat)-1]
				}
				t.Logf("stageScale1766 check count=%d candidate=%t trial=%d ns=%d alloc=%d writes=%d write_p95_ns=%d write_max_ns=%d verified=%d", count, candidate, trial, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, len(lat), p95, max, out.Verified)
			}
		}
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: prepared})
		ok(e)
		_, body, e := s.GetObject("fixture", fmt.Sprintf("key/%06d", count-1))
		ok(e)
		off := ((count - 1) % 256) * 4096
		if string(body) != string(src[off:off+4096]) {
			t.Fatal("commit body")
		}
		if _, e = s.readSnapshot(stageCheckID(id)); !errors.Is(e, errNoSuchSnapshot) {
			t.Fatal(e)
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		ok(s.Close())
	}
}
func (s *Store) stageCheckStock1766(ctx context.Context, r *StageRecord) (*StageReport, error) {
	if err := s.stagePrune(r.ID); err != nil {
		return nil, err
	}
	bases, done, err := s.stageBases(r)
	if err != nil {
		return nil, err
	}
	x, plan, err := s.stageTry(r, bases)
	done()
	res, serr := s.stageShow(r)
	if serr != nil {
		return nil, serr
	}
	res.Conflicts, res.Refused = x.conflicts, x.refused
	if err != nil && len(x.refused) == 0 {
		res.Refused = append(res.Refused, err.Error())
	}
	var read atomic.Int64
	root := func(a archiveRoot) error {
		c, err := s.CheckRoot(ctx, a, archiveRoot{}, &read)
		if err == nil && (c.Damage > 0 || len(c.Manifests) > 0) {
			res.Refused = append(res.Refused, fmt.Sprintf("%d chunks and manifests of the staged %s are missing or damaged", max(c.Damage, 1), a.Kind))
		}
		return err
	}
	if res.Objects > 0 {
		id := stageCheckID(r.ID)
		if err := s.stageDropSnapshots([]string{id}, nil); err != nil { // of a check that was cut off
			return nil, err
		}
		if err := s.publishSnapshotOf(id, res.Bucket); err != nil {
			return nil, err
		}
		err := root(archiveRoot{Kind: "snapshot", ID: id})
		if err := errors.Join(err, s.dropSnapshot(id)); err != nil {
			return nil, err
		}
	}
	for i := range r.Roots {
		y := &r.Roots[i]
		if err := root(archiveRoot{Kind: y.Kind, ID: y.Staged}); err != nil {
			res.Refused = append(res.Refused, fmt.Sprintf("the staged %s %s: %v", y.Kind, y.Staged, err))
			continue
		}
		if head, err := s.typedRoot(ownRootKind(y.Kind), y.Target, 0); err != nil {
			res.Refused = append(res.Refused, fmt.Sprintf("the target %s: %v", y.Target, err))
		} else if head.gen != y.Generation || hex.EncodeToString(head.commit[:]) != y.Commitment {
			res.Conflicts = append(res.Conflicts, y.Kind+":"+y.Target)
			res.Refused = append(res.Refused, fmt.Sprintf("the head of %s is %d, expected %d", y.Target, head.gen, y.Generation))
		}
	}
	if res.Objects+res.Deletions == 0 && len(r.Roots) == 0 {
		res.Refused = append(res.Refused, errStageEmpty.Error())
	}
	res.Verified = read.Load()
	if res.Ready = len(res.Refused) == 0; res.Ready {
		res.Plan = &StageCommit{Written: plan.Written, Removed: plan.Removed, Unchanged: plan.Unchanged, Bytes: plan.Bytes}
		if res.Prepared, _, err = s.stagePrepared(r, &x); err != nil {
			return nil, err
		}
	}
	return res, nil
}
