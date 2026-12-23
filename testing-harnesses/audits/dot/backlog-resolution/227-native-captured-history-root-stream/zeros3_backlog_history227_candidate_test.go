package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

type hist227Identity struct {
	sha [32]byte
	id  string
}

func TestBacklogHistory227ConcurrentRoots(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	expect := hist224Create(t, s, 128, 8)
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	c := hist224Capture(t, s)
	defer c.release()
	want := map[string][]hist227Identity{}
	for key, rows := range expect {
		for _, r := range rows {
			want[key] = append(want[key], hist227Identity{r.manifestSHA256, r.manifestUUID})
		}
	}
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 256; i++ {
				key := fmt.Sprintf("series/%02d", (i+w)%8)
				var got []hist227Identity
				e := c.historyRootVisit(nsKey("b", key), func(sha [32]byte, id string) { got = append(got, hist227Identity{sha, id}) })
				if e != nil || !reflect.DeepEqual(want[key], got) {
					t.Error("captured root identities changed", key, e)
					return
				}
			}
		}(w)
	}
	for i := 0; i < 64; i++ {
		if _, e = seal199Put(s, "b", fmt.Sprintf("series/%02d", i%8), []byte(fmt.Sprintf("new %d", i)), "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	keep := 64
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHistoryPrune(&pr); e != nil {
		t.Fatal(e)
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	wg.Wait()
	// Current and old captures have distinct immutable row lifetimes.
	now := hist224Capture(t, s)
	defer now.release()
	for key := range want {
		rows, _, e := s.ListVersions("b", key)
		if e != nil {
			t.Fatal(e)
		}
		var expected, got []hist227Identity
		for _, r := range rows {
			expected = append(expected, hist227Identity{r.manifestSHA256, r.manifestUUID})
		}
		e = now.historyRootVisit(nsKey("b", key), func(sha [32]byte, id string) { got = append(got, hist227Identity{sha, id}) })
		if e != nil || !reflect.DeepEqual(expected, got) {
			t.Fatal("current exact roots", key, e)
		}
	}
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
}
