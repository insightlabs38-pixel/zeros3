package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sync"
	"testing"
)

func TestBacklogStageProjectionConcurrent1716(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "value", []byte("base"), "", nil)
	ok(e)
	_, e = s.PutObject("fixture", "keep", []byte("untouched"), "", nil)
	ok(e)
	id := newStageID()
	c, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
	ok(e)
	body := func(i int) []byte { return bytes.Repeat([]byte(fmt.Sprintf("content-%04d/", i)), 4096) }
	_, e = s.PutObject(c.Bucket, "fixture/value", body(0), "", nil)
	ok(e)
	names := make([]StagePreviewName, 129)
	for i := range 128 {
		names[i] = StagePreviewName{"fixture", "value"}
	}
	names[128] = StagePreviewName{"fixture", "keep"}
	var wg sync.WaitGroup
	ready := make(chan struct{})
	errs := make(chan error, 1)
	wg.Go(func() {
		close(ready)
		for i := 1; i <= 96; i++ {
			if _, e := s.PutObject(c.Bucket, "fixture/value", body(i), "", nil); e != nil {
				errs <- e
				return
			}
		}
		errs <- nil
	})
	<-ready
	for range 96 {
		rows, e := s.StagePreviewObjects(t.Context(), id, names)
		ok(e)
		if len(rows) != len(names) || rows[0].Change != "write" {
			t.Fatal("projection")
		}
		for _, x := range rows[:128] {
			if x.Projected == nil || *x.Projected != *rows[0].Projected || x.Conflict {
				t.Fatal("split stage cut")
			}
		}
		if x := rows[128]; x.Change != "keep" || x.Base == nil || *x.Base != *x.Current || *x.Base != *x.Projected {
			t.Fatal("unchanged base")
		}
	}
	wg.Wait()
	ok(<-errs)
	checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
	ok(e)
	if !checked.Ready {
		t.Fatal(checked.Refused)
	}
	_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
	ok(e)
	_, got, e := s.GetObject("fixture", "value")
	ok(e)
	if sha256.Sum256(got) != sha256.Sum256(body(96)) {
		t.Fatal("last acknowledged write")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("stage1716 96 acknowledged staged writes, 96 projections of 128 duplicate values, exact final commit and deep")
}
