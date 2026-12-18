package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestConsolidationDescriptorIdleAccounting(t *testing.T) {
	t.Setenv("ZEROS3_PACK_FDS", "4")
	dir := t.TempDir()
	c := &packFDCache{}
	defer c.close()
	check := func(want int) {
		t.Helper()
		c.mu.Lock()
		defer c.mu.Unlock()
		observed := 0
		for _, d := range c.m {
			if d.dead.Load() || d.refs < 0 {
				t.Fatal("invalid cached descriptor")
			}
			if d.refs == 0 {
				observed++
			}
		}
		if c.idle != observed || observed != want {
			t.Fatalf("idle counter=%d observed=%d want=%d", c.idle, observed, want)
		}
	}
	var held []*packFD
	for i := 0; i < 80; i++ {
		name := filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(name, []byte{byte(i)}, 0o600); err != nil {
			t.Fatal(err)
		}
		h, err := c.get(name)
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, h)
	}
	check(0)
	p := held[0].path
	c.evict(p) // The borrowed handle is detached, not idle.
	c.put(held[0])
	check(0)
	for _, h := range held[1:] {
		c.put(h)
	}
	check(79) // The no-idle guard doesn't change stock release policy.
	h, err := c.get(held[79].path)
	if err != nil {
		t.Fatal(err)
	}
	if h != held[79] {
		t.Fatal("hot idle descriptor was reopened")
	}
	check(78)
	c.evict(held[78].path)
	check(77)
	next, err := c.get(p) // A true miss still trims least-recent idle entries.
	if err != nil {
		t.Fatal(err)
	}
	check(2)
	c.put(h)
	c.put(next)
	check(4)
	c.purge()
	check(0)
	c.close()
	d, err := c.get(p)
	if err != nil {
		t.Fatal(err)
	}
	c.put(d)
	check(0)
}
