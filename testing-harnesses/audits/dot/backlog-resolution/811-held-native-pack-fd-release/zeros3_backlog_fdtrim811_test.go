package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type fdRow811 struct {
	path  string
	entry packEntry
}

func read811(t *testing.T, d *packFD, r fdRow811) {
	t.Helper()
	b := make([]byte, r.entry.stored)
	if _, e := d.f.ReadAt(b, int64(r.entry.off)); e != nil || sha256.Sum256(b) != r.entry.sha {
		t.Fatal("exact raw native pack descriptor", e, r.path)
	}
}
func release811(c *packFDCache, d *packFD, mode int, visits *int) {
	c.put(d)
	if mode == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) <= c.max || c.idle == 0 {
		return
	}
	if mode == 2 && c.idle != len(c.m) && c.idle <= 2*c.max {
		return
	}
	if mode == 3 && c.idle != len(c.m) {
		return
	}
	for e := c.lru.prev; e != &c.lru; {
		if mode == 1 {
			if len(c.m) <= c.max || c.idle == 0 {
				break
			}
		} else if c.idle <= c.max {
			break
		}
		prev := e.prev
		*visits++
		if e.refs == 0 {
			c.dropLocked(e)
		}
		e = prev
	}
}
func TestBacklogFDTrim811(t *testing.T) {
	t.Setenv("ZEROS3_PACK_FDS", "256")
	root := os.Getenv("ZEROS3_BACKLOG_811_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rows := make([]fdRow811, 0, 4096)
	seen := map[[32]byte]bool{}
	for at := 0; at+1024 <= len(src) && len(rows) < 4096; at += 1024 {
		data := src[at : at+1024]
		sum := sha256.Sum256(data)
		if seen[sum] {
			continue
		}
		seen[sum] = true
		b, e := s.newPackBuilder(tierHot, nil, 1)
		if e != nil {
			t.Fatal(e)
		}
		b.Add(sum, data)
		stage, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.publishPack(tierHot, stage, entries)
		if e != nil || len(entries) != 1 || entries[0].codec != packCodecRaw {
			t.Fatal("native raw pack", e)
		}
		rows = append(rows, fdRow811{p.path, entries[0]})
	}
	if len(rows) != 4096 {
		t.Fatal("real distinct input", len(rows))
	}
	for _, n := range []int{1024, 4096} {
		for _, reverse := range []bool{false, true} {
			for _, hot := range []string{"recent", "old", "mixed"} {
				for mode := 0; mode < 4; mode++ {
					t.Run(fmt.Sprintf("%d/%t/%s/%d", n, reverse, hot, mode), func(t *testing.T) {
						var c packFDCache
						defer c.close()
						d := make([]*packFD, n)
						visits := 0
						for i := range d {
							var e error
							d[i], e = c.get(rows[i].path)
							if e != nil {
								t.Fatal(e)
							}
							read811(t, d[i], rows[i])
						}
						order := make([]int, n)
						for i := range order {
							order[i] = i
						}
						if reverse {
							slices.Reverse(order)
						}
						initial := c.size()
						at := time.Now()
						for _, i := range order[:3*n/4] {
							release811(&c, d[i], mode, &visits)
						}
						midSize := c.size()
						// A still-borrowed descriptor expressly evicted remains readable under its old lease.
						old := order[n-1]
						c.evict(rows[old].path)
						read811(t, d[old], rows[old])
						replacement, e := c.get(rows[old].path)
						if e != nil || replacement == d[old] {
							t.Fatal("fresh descriptor after native eviction", e)
						}
						read811(t, replacement, rows[old])
						release811(&c, replacement, mode, &visits)
						for _, i := range order[3*n/4:] {
							release811(&c, d[i], mode, &visits)
						}
						releaseWall := time.Since(at)
						final := c.size()
						openBefore := c.opens.Load()
						at = time.Now()
						for i := 0; i < 512; i++ {
							var k int
							switch hot {
							case "recent":
								k = n - 1 - i%256
							case "old":
								k = i % 256
							default:
								k = (i*193 + 27) % n
							}
							fd, e := c.get(rows[k].path)
							if e != nil {
								t.Fatal(e)
							}
							read811(t, fd, rows[k])
							release811(&c, fd, mode, &visits)
						}
						readWall := time.Since(at)
						if mode != 0 && final > 256 {
							t.Fatal("idle cap after full drain", final)
						}
						t.Logf("fdtrim811 n=%d reverse=%t hot=%s mode=%d initial=%d mid=%d idle_final=%d after_next=%d next_opens=%d policy_visits=%d release_wall=%s next_wall=%s", n, reverse, hot, mode, initial, midSize, final, c.size(), c.opens.Load()-openBefore, visits, releaseWall, readWall)
					})
				}
			}
		}
	}
}
