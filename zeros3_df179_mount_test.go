package main

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

// A writable mount removes the generations it made itself, and only those: not the one it began with, also after a
// commit that had nothing to do, not one that a capture names, and not the head.
func TestDF179MountKeeps(t *testing.T) {
	s := df163Open(t, t.TempDir())
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("before"))
	tree := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	m := df161Mount(t, s, "tree:"+tree, MountOptions{Writable: true}).m
	put := func(x string) {
		t.Helper()
		df150Put(t, m.w, "f", []byte(x))
		mustOK(t, m.commit())
	}
	have := func(want ...uint64) {
		t.Helper()
		mustOK(t, m.prune())
		if got, err := s.FileTreeGenerations(tree); err != nil || !slices.Equal(got, want) {
			t.Fatalf("generations %v, want %v (%v)", got, want, err)
		}
	}
	mustOK(t, m.commit()) // every few seconds
	have(1)
	put("two")
	have(1, 2)
	put("three")
	have(1, 3)
	member := CaptureMember{Name: "f", Kind: "tree", ID: tree}
	c := df179Take(t, s, "", member)
	if g := c.Members[0]; g.Generation != 3 || !g.Made {
		t.Fatalf("%+v", g)
	}
	put("four")
	rd, err := s.FileTreeOpenReader(tree, 4)
	mustOK(t, err)
	put("five")
	have(1, 3, 4, 5)
	mustOK(t, rd.Close())
	have(1, 3, 5)
	put("six")
	df179Take(t, s, c.Series)
	res, err := s.CapturePrune(c.Series, 1) // what the first one kept from the mount goes with it
	mustOK(t, err)
	if have(1, 6); res.Generations != 1 {
		t.Fatalf("%+v", res)
	}

	// The head survives removals that run beside commits.
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				if err := m.prune(); err != nil {
					t.Error(err)
					return
				}
			}
		}
	})
	for i := range 300 {
		put(string(rune('a' + i%26)))
		if _, err := s.FileTreeRootAt(tree, m.w.Head().Gen); err != nil {
			t.Errorf("the head: %v", err)
			break
		}
	}
	close(stop)
	wg.Wait()
	mustOK(t, errors.Join(m.commit(), m.prune(), m.fs.close()))
}
