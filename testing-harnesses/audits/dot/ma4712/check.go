package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA4712WholeOffloadLocatorUsage(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 12, 1200000)
	df22Init(t, dir, r, "ma4712/whole-cohort")
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
		closeRemoteStore(dir)
	}()
	opt := DefaultRemoteOffloadOptions()
	opt.BundleBelow, opt.BundleTarget = 2<<20, 5<<20
	type item struct {
		ID, Cohort   string
		Offset, Size int64
	}
	type fn func(RemoteOffloadOptions, func([][]offloadMember)) (RemoteOffloadReport, error)
	arms := []fn{s.remoteOffloadStockMA4712, s.remoteOffloadDirectMA4712, s.remoteOffloadStockMA4712}
	groups := func(f fn, o RemoteOffloadOptions) (res RemoteOffloadReport, out [][]item) {
		res, err = f(o, func(spans [][]offloadMember) {
			for _, span := range spans {
				var row []item
				var off int64
				for _, m := range span {
					row = append(row, item{m.info.id, m.cohort, off, m.info.size})
					off += m.info.size
				}
				out = append(out, row)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, hot := range []int{0, 1024} {
		for k := range hot {
			if _, err := s.PutObject("b", fmt.Sprintf("hot/%05d", k), []byte(fmt.Sprintf("tiny distinct root %05d", k)), "text/plain", nil); err != nil {
				t.Fatal(err)
			}
		}
		for _, ignore := range []bool{false, true} {
			o := opt
			o.ignoreCohorts = ignore
			actual, e := s.remoteOffload(o)
			if e != nil {
				t.Fatal(e)
			}
			stock, want := groups(arms[0], o)
			if !reflect.DeepEqual(stock, actual) || len(want) == 0 || stock.Packs < 4 {
				t.Fatalf("invalid stock plan: %+v %+v", stock, actual)
			}
			for round := range 3 {
				for offset := range 3 {
					arm := (offset + round) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for pass := range 3 {
						got, set := groups(arms[arm], o)
						if !reflect.DeepEqual(got, stock) || !reflect.DeepEqual(set, want) {
							t.Fatalf("different group or plan: arm %d pass %d", arm, pass)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					fmt.Printf("MA4712 hot=%d ignore=%t round=%d arm=%d packs=%d groups=%d allocated=%d ns=%d\n", hot, ignore, round, arm, stock.Packs, len(want), b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
				}
			}
		}
	}
	final, plan := groups(arms[0], opt)
	opt.Apply = true
	applied, observed := groups(arms[1], opt)
	if !reflect.DeepEqual(observed, plan) || applied.Packs != final.Packs || applied.VerifyBytes <= 0 || applied.VerifyBytes != applied.ObjectBytes {
		t.Fatalf("offload not fully verified: %+v", applied)
	}
	s.Close()
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	df22ReadAll(t, s, bodies)
	for _, k := range []int{0, 511, 1023} {
		_, b, e := s.GetObject("b", fmt.Sprintf("hot/%05d", k))
		if e != nil || string(b) != fmt.Sprintf("tiny distinct root %05d", k) {
			t.Fatal("hot read differs", k, e)
		}
	}
	if result, e := s.Verify(true); e != nil || !result.OK() {
		t.Fatalf("verify-deep %+v %v", result, e)
	}
}
