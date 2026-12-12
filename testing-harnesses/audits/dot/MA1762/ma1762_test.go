package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma1762StockStatus(s *Store) (AuthStatus, error) {
	st := AuthStatus{ByForm: map[string]int{}, AdmissionTiers: make(map[string]authorityAdmissionTier, len(authTierLimits))}
	for name, limit := range authTierLimits {
		st.AdmissionTiers[name] = authorityAdmissionTier{limit.Replay, limit.Amp, limit.Depth, limit.Mem, limit.Hard}
	}
	s.formatMu.Lock()
	st.FormatVersion = s.format.StoreFormatVersion
	s.formatMu.Unlock()
	files, e := s.authFiles()
	if e != nil {
		return st, e
	}
	for _, d := range files {
		st.RecordBytes += s.authRecordBytes(d)
		rec, e := s.authLoad(d)
		if e != nil {
			return st, e
		}
		if rec == nil {
			return st, fmt.Errorf("healthy fixture unexpectedly lost its record")
		}
		st.Records++
		st.ByForm[[...]string{"", "pin", "rep", "delta"}[rec.Form]]++
		st.MaxDepth = max(st.MaxDepth, int(rec.Depth))
	}
	return st, nil
}

func TestMA1762GroupStatusBoundedFallback(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT := agWanted, agTargetBytes
	defer func() { agWanted, agTargetBytes = old, oldT }()
	for _, fixture := range []string{"dense", "mixed", "many-groups", "small"} {
		t.Run(fixture, func(t *testing.T) {
			agWanted, agTargetBytes = fixture != "mixed", 8<<10
			n := 640
			if fixture == "many-groups" {
				agTargetBytes = 512
			}
			if fixture == "small" {
				n = 50
			}
			l := newAuthLab(t)
			defer l.close()
			s := l.s
			for i := range n {
				if fixture == "mixed" && i == 192 {
					agWanted = true
				}
				k := fmt.Sprintf("status/%04d", i)
				l.put(k, b5Text(uint64(47000+i), 16<<10+(i%5)*1024))
				m := l.man(k)
				d, e := decodeHexSHA256(m.ObjectSHA256)
				mustOK(t, e)
				mustOK(t, s.authEnsurePin(&authObj{sha: d, man: m, bucket: "b", key: k}))
			}
			files, e := s.authFiles()
			mustOK(t, e)
			_, hit := s.agGroupedStatus(files)
			if hit != (fixture == "dense") {
				t.Fatalf("incorrect native fallback selection: %v", hit)
			}
			want, e := ma1762StockStatus(s)
			mustOK(t, e)
			for pair := range 7 {
				for step := range 2 {
					arm := (pair + step) % 2
					var a, b runtime.MemStats
					var got AuthStatus
					runtime.ReadMemStats(&a)
					ts := time.Now()
					if arm == 0 {
						got, e = ma1762StockStatus(s)
					} else {
						got, e = s.AuthorityStatus()
					}
					ns := time.Since(ts).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if !reflect.DeepEqual(want, got) {
						t.Fatal("exact native authority status changed")
					}
					t.Logf("MA1762 row fixture=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d records=%d grouped=%v", fixture, pair, arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got.Records, hit)
				}
			}
		})
	}
}

func TestMA1762StatusDuringHealthyAppends(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT := agWanted, agTargetBytes
	agWanted, agTargetBytes = true, 8<<10
	defer func() { agWanted, agTargetBytes = old, oldT }()
	l := newAuthLab(t)
	defer l.close()
	s := l.s
	put := func(i int) error {
		k := fmt.Sprintf("append/%04d", i)
		_, e := s.PutObject("b", k, b5Text(uint64(48000+i), 16<<10), "application/octet-stream", nil)
		if e != nil {
			return e
		}
		_, m, e := s.HeadObject("b", k)
		if e != nil {
			return e
		}
		d, e := decodeHexSHA256(m.ObjectSHA256)
		if e != nil {
			return e
		}
		return s.authEnsurePin(&authObj{sha: d, man: m, bucket: "b", key: k})
	}
	for i := range 208 {
		mustOK(t, put(i))
	}
	done := make(chan error, 1)
	go func() {
		for i := 208; i < 272; i++ {
			if e := put(i); e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	var problem error
	for range 40 {
		st, e := s.AuthorityStatus()
		if e != nil {
			problem = e
			break
		}
		if st.Records < 208 || st.Records > 272 || st.ByForm["pin"] != st.Records {
			problem = fmt.Errorf("inconsistent healthy grouped status: %+v", st)
			break
		}
	}
	mustOK(t, <-done)
	mustOK(t, problem)
	final, e := s.AuthorityStatus()
	mustOK(t, e)
	if final.Records != 272 {
		t.Fatal("completed appends absent from fresh report")
	}
}
