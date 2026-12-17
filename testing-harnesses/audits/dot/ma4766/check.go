package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Test-only candidate: release enough temporary capacity without closing
// a referenced file, and do not wait for a subsequent miss.
func putTrimMA4766(c *packFDCache, d *packFD) {
	c.mu.Lock()
	d.refs--
	if !d.dead.Load() && d.refs == 0 && len(c.m) > c.max {
		delete(c.m, d.path)
		c.unlink(d)
		d.dead.Store(true)
	}
	closeIt := d.dead.Load() && d.refs == 0
	c.mu.Unlock()
	if closeIt {
		d.f.Close()
	}
}

func TestMA4766QuietOvercommit(t *testing.T) {
	dir := t.TempDir()
	paths := make([]string, 80)
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprint(i))
		if e := os.WriteFile(paths[i], []byte{byte(i)}, 0600); e != nil {
			t.Fatal(e)
		}
	}
	read := func(d *packFD, i int) {
		var b [1]byte
		if _, e := d.f.ReadAt(b[:], 0); e != nil || b[0] != byte(i) {
			t.Errorf("descriptor read %d: %v got %d", i, e, b[0])
		}
	}
	for _, limit := range []int{0, 1, 4, 16} {
		t.Setenv("ZEROS3_PACK_FDS", fmt.Sprint(limit))
		for _, trim := range []bool{false, true} {
			t.Run(fmt.Sprintf("limit%d/trim%t", limit, trim), func(t *testing.T) {
				for _, order := range []string{"forward", "backward", "parallel"} {
					c := &packFDCache{}
					put := func(d *packFD) {
						if trim {
							putTrimMA4766(c, d)
						} else {
							c.put(d)
						}
					}
					held := make([]*packFD, len(paths))
					for i, p := range paths {
						d, e := c.get(p)
						if e != nil {
							t.Fatal(e)
						}
						held[i] = d
					}
					peak := c.size()
					if limit > 0 && peak != len(paths) {
						t.Fatalf("did not reproduce busy overcommit: %d", peak)
					}
					release := func(i int) { read(held[i], i); put(held[i]) }
					if order == "parallel" {
						var group sync.WaitGroup
						for i := range held {
							group.Add(1)
							go func() { defer group.Done(); release(i) }()
						}
						group.Wait()
					} else {
						for i := range held {
							if order == "forward" {
								release(i)
							} else {
								release(len(held) - 1 - i)
							}
						}
					}
					quiet := c.size()
					want := len(paths)
					if trim || limit == 0 {
						want = limit
					}
					if quiet != want {
						t.Errorf("idle occupancy=%d want %d", quiet, want)
					}
					alive := 0
					for _, d := range held {
						var b [1]byte
						if _, e := d.f.ReadAt(b[:], 0); e == nil {
							alive++
						}
					}
					if alive != want {
						t.Errorf("actual alive handles=%d wanted %d", alive, want)
					}
					start := c.opens.Load()
					// Hot data from the front of the previous working set, plus
					// all currently idle readers. No fresh miss occurs before quiet count.
					for i := range min(4, len(paths)) {
						d, e := c.get(paths[i])
						if e != nil {
							t.Fatal(e)
						}
						read(d, i)
						put(d)
					}
					after := c.opens.Load()
					c.close()
					if c.size() != 0 {
						t.Fatal("nonempty closed cache")
					}
					t.Logf("MA4766 limit=%d trim=%t order=%s busy_cached=%d quiet_cached=%d quiet_live=%d next_hot_opens=%d", limit, trim, order, peak, quiet, alive, after-start)
				}
			})
		}
	}
}

func TestMA4766ReferenceAndEviction(t *testing.T) {
	t.Setenv("ZEROS3_PACK_FDS", "1")
	dir := t.TempDir()
	c := &packFDCache{}
	defer c.close()
	acquire := func(i int) *packFD {
		t.Helper()
		p := filepath.Join(dir, fmt.Sprint(i))
		if _, e := os.Stat(p); os.IsNotExist(e) {
			if e = os.WriteFile(p, []byte{byte(i)}, 0600); e != nil {
				t.Fatal(e)
			}
		}
		d, e := c.get(p)
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	a, b, c2 := acquire(0), acquire(1), acquire(2)
	a2 := acquire(0)
	if a != a2 {
		t.Fatal("fixture requires a reused reference")
	}
	putTrimMA4766(c, a)
	c.evict(a2.path)
	var v [1]byte
	if _, e := a2.f.ReadAt(v[:], 0); e != nil || v[0] != 0 {
		t.Fatal("eviction closed active reader", e)
	}
	putTrimMA4766(c, a2)
	if _, e := a2.f.ReadAt(v[:], 0); e == nil {
		t.Fatal("dead descriptor remained open")
	}
	putTrimMA4766(c, b)
	putTrimMA4766(c, c2)
	if c.size() != 1 {
		t.Fatal("release failed to trim")
	}
}
