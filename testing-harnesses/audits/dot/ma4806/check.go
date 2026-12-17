package main

import (
	"reflect"
	"runtime"
	"testing"
)

func TestMA4806RestoreSlabExact(t *testing.T) {
	old := restoreSlabEnabledMA4806
	defer func() { restoreSlabEnabledMA4806 = old }()
	for _, paged := range []bool{false, true} {
		for _, width := range []int{1, 8, 64} {
			restoreSlabEnabledMA4806 = false
			snap := df89RestoreRun(t, width, paged)
			restoreSlabEnabledMA4806 = true
			got := df89RestoreRun(t, width, paged)
			if !reflect.DeepEqual(snap, got) {
				t.Fatalf("signed restore or failure order differs: width=%d paged=%v", width, paged)
			}
		}
	}
}

var ma4806StepSink *restoreStep

func TestMA4806RestoreSlabPrice(t *testing.T) {
	defer func() { ma4806StepSink = nil }()
	capRows := 8
	for trial := range 4 {
		for k := range 3 {
			arm := (trial + k) % 3
			var records []restoreStep
			if arm == 1 {
				records = make([]restoreStep, capRows)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			for j := range 20000 {
				st := restoreRecordMA4806(records, j%capRows, "fixture-key", j)
				if st.issued != j || st.key != "fixture-key" || st.ready == st.described {
					t.Fatal("bad restore entry", j)
				}
				close(st.described)
				close(st.ready)
				ma4806StepSink = st
				if records != nil {
					*st = restoreStep{}
				}
			}
			runtime.ReadMemStats(&b)
			t.Logf("MA4806 isolated trial=%d arm=%d bytes=%d mallocs=%d", trial, arm, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
}
