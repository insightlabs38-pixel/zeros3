package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var incidence573Enabled atomic.Bool
var incidence573Calls, incidence573Bytes, incidence573Direct, incidence573Small, incidence573First, incidence573Hit, incidence573Miss, incidence573Large atomic.Int64

func cpu569() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogZN7Incidence573(t *testing.T) {
	defer incidence573Enabled.Store(false)
	src := os.Getenv("ZEROS3_BACKLOG_556_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	type obj struct {
		raw []byte
		sha [32]byte
		man manifestV1
	}
	var fs []obj
	for _, name := range []string{"base-subset.safetensors", "instruct-subset.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(src, name))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", "series", ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", "series")
		if e != nil {
			t.Fatal(e)
		}
		man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		fs = append(fs, obj{raw, sha256.Sum256(raw), man})
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{32}}
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal(e, r.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, f := range fs {
		rec,e:=s.authLoad(f.sha);if e!=nil{t.Fatal(e)}
		if rec==nil||rec.Form!=authFormDelta{continue}
		c:=s.newAuthCtx();selected:=authZN7IsContainer(c,rec);c.close()
		if selected {count++}
	}
	t.Logf("selected_ZN7=%d",count)
	// Measure actual native caller traces; do not force a direct read or change policy.
	snap:=func(name string, run func()){
		for _,x:=range []*atomic.Int64{&incidence573Calls,&incidence573Bytes,&incidence573Direct,&incidence573Small,&incidence573First,&incidence573Hit,&incidence573Miss,&incidence573Large}{x.Store(0)}
		incidence573Enabled.Store(true);at,cpu:=time.Now(),cpu569();run();incidence573Enabled.Store(false)
		t.Logf("workflow=%s calls=%d logical_bytes=%d direct=%d small_retained=%d first=%d span_hit=%d span_miss=%d large=%d cpu=%s wall=%s",name,incidence573Calls.Load(),incidence573Bytes.Load(),incidence573Direct.Load(),incidence573Small.Load(),incidence573First.Load(),incidence573Hit.Load(),incidence573Miss.Load(),incidence573Large.Load(),cpu569()-cpu,time.Since(at))
	}
	snap("native-model-layout",func(){for _,f:=range fs{if s.authZN7InfoFor(f.man)==nil{t.Fatal("layout")}}})
	snap("native-optimizer-plan",func(){pol.Apply=false;res,e:=s.AuthorityOptimize(t.Context(),pol);if e!=nil||res.Failed!=0{t.Fatal(e,res.Failed)}})
	snap("native-deep",func(){v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal(e,v.Issues)}})
	snap("native-served-whole",func(){for _,f:=range fs{ar:=s.newAuthObjAt(f.man);buf:=make([]byte,len(f.raw));n,e:=ar.ReadAt(buf,0);ar.close();if e!=nil||n!=len(buf)||!bytes.Equal(buf,f.raw){t.Fatal("original whole",n,e)}}})

	if count == 0 {
		t.Log("Actual native plan did not select ZN7; no path claim")
	}
	for i, f := range fs {
		if i == 1 {
			ent, m, e := s.headServed("b", "series")
			if e != nil || ent.size != int64(len(f.raw)) {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(got, f.raw) {
				t.Fatal("exact current", e)
			}
		} else {
			hs, _, e := s.ListVersions("b", "series")
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, h := range hs {
				m, e := s.servedManifest(h.manifestUUID, h.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, m.man.TotalLength)
				if e != nil {
					t.Fatal(e)
				}
				if bytes.Equal(got, f.raw) {
					found = true
				}
			}
			if !found {
				t.Fatal(fmt.Sprintf("exact original history %x", f.sha))
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
