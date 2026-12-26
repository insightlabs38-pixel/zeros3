package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeReplicaLinear1905(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	ok(e)
	id := r.Tree
	series := newUUIDv7()
	n := 256
	for i := 0; i < n; i++ {
		if i%16 == 0 {
			w, e := s.FileTreeOpen(id, 0)
			ok(e)
			f, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR, 0644)
			ok(e)
			_, e = f.WriteAt([]byte(fmt.Sprintf("native capture row %08d", i)), 0)
			ok(e)
			ok(f.Close())
			_, e = w.Commit()
			ok(e)
			ok(w.Close())
		}
		q := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}
		if i == 0 {
			q.New = true
			q.Name = "actual"
			q.Members = []CaptureMember{{Name: "files", Kind: "tree", ID: id}}
		}
		got, e := s.CaptureTake(q, nil)
		ok(e)
		if got.Generation == 0 {
			t.Fatal("native generation")
		}
	}
	h, e := s.CaptureHistory(series)
	ok(e)
	if len(h.Generations) != n {
		t.Fatal("native record count", len(h.Generations))
	}
	for _, g := range h.Generations {
		c, e := s.CaptureAt(series, g.Generation, false)
		ok(e)
		if c.Commitment != g.Commitment || !c.Created.Equal(g.Captured) {
			t.Fatal("actual capture commitment")
		}
	}
	subset := func(mode int) *CaptureHistory {
		x := *h
		x.Generations = nil
		for i, g := range h.Generations {
			if mode == 1 && i%7 == 0 {
				continue
			}
			if mode == 2 && i < 32 {
				continue
			}
			if mode == 3 && i >= 192 {
				continue
			}
			if mode == 4 && i%37 == 0 {
				g.Commitment = fmt.Sprintf("fixture control %d", i)
			}
			x.Generations = append(x.Generations, g)
		}
		return &x
	}
	for a := 0; a < 5; a++ {
		for b := 0; b < 5; b++ {
			x, y := subset(a), subset(b)
			want := stockReplica1905(x, y)
			got := compareReplica(x, y)
			if !reflect.DeepEqual(want, got) {
				t.Fatal("actual native histories", a, b, want, got)
			}
		}
	}
	rng := rand.New(rand.NewPCG(1905, 211))
	for k := 0; k < 1000; k++ {
		a, b := subset(rng.IntN(5)), subset(rng.IntN(5))
		a.Generations = a.Generations[:rng.IntN(len(a.Generations)+1)]
		b.Generations = b.Generations[:rng.IntN(len(b.Generations)+1)]
		if k%5 == 0 && len(a.Generations) > 2 {
			a.Generations[0], a.Generations[1] = a.Generations[1], a.Generations[0]
		}
		if k%7 == 0 && len(b.Generations) > 2 {
			b.Generations[1] = b.Generations[0]
		}
		if !reflect.DeepEqual(stockReplica1905(a, b), compareReplica(a, b)) {
			t.Fatal("exact fallback", k)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	receipt, e := json.Marshal(h)
	ok(e)
	t.Logf("ACTUAL_HISTORY_1905=%s", receipt)
	t.Logf("actual generations=%d, complete native capture commitment/time verified, 25 pairs/1000 fallback controls, deep exact", n)
}
