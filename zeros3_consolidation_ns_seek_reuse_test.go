package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestConsolidationNamespaceSeekReusesIterator(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	for g := 0; g < 4; g++ {
		for i := 0; i < 9; i++ {
			key := fmt.Sprintf("dir/%02d/%02d", g, i)
			_, err = s.PutObject("audit", key, []byte("x"), "text/plain", nil)
			mustOK(t, err)
		}
	}
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	s.mu.Lock()
	view, release, err := s.nsObjectView(nsKey("audit", "dir/"))
	s.mu.Unlock()
	mustOK(t, err)
	defer release()
	if !view.next() {
		t.Fatalf("initial view: %v", view.err)
	}
	base := view.base
	if base.t == nil {
		t.Fatal("test requires a persisted namespace")
	}
	before := string(view.key)
	prefix := nsKey("audit", "dir/02/")
	view.seek(prefix)
	if view.base != base || !view.next() {
		t.Fatalf("seek replaced iterator or lost target: %v", view.err)
	}
	if string(view.key) <= before || !strings.HasPrefix(string(view.key), prefix) {
		t.Fatalf("wrong seek row %q", view.key)
	}
}
