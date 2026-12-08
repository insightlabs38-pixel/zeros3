package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA667RankPressureExact(t *testing.T) {
	if rgPlanCacheRefuse {
		t.Fatal("native ranked admission disabled")
	}
	root := t.TempDir()
	dir := filepath.Join(root, rgPlanCacheDir)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	old := start.Add(-time.Hour)
	used := map[string]bool{}
	names := make([]string, 4096)
	// Four interleaved stable ranks, plus protected touched and recent entries.
	// Equal-time ties must retain the incumbent filename ordering.
	for i := range names {
		name := fmt.Sprintf("%c%064x", "DRPS"[i%4], i)
		names[i] = name
		path := filepath.Join(dir, name)
		if e := os.WriteFile(path, []byte{1}, 0600); e != nil {
			t.Fatal(e)
		}
		ts := old.Add(time.Duration(i/4) * time.Second)
		if i%61 == 0 {
			ts = start.Add(time.Duration(i) * time.Second)
		}
		if e := os.Chtimes(path, ts, ts); e != nil {
			t.Fatal(e)
		}
		if i%11 == 0 {
			used[name] = true
		}
	}
	c := &rgPlanCache{dir: dir, budget: 4096 * 4096, start: start, used: used}
	c.scan()
	if c.total != c.budget {
		t.Fatalf("expected owned ext4 block allocation got %d", c.total)
	}
	t0 := time.Now()
	var admitted int
	for i := range 1500 {
		kind := "FSRL"[i%4]
		if c.room(kind, 1) {
			admitted++
		}
		if i%31 == 0 {
			c.use(filepath.Join(dir, names[(i*171)%len(names)]))
		}
	}
	elapsed := time.Since(t0)
	entries, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.New()
	for _, ent := range entries {
		fmt.Fprintln(sum, ent.Name())
	}
	if admitted < 900 || c.st.Evicted != admitted || len(entries) != len(names)-admitted {
		t.Fatalf("unexpected admission or removal %d %d %d", admitted, c.st.Evicted, len(entries))
	}
	t.Logf("MA667 admitted=%d skipped=%d evicted=%d left=%d charge=%d cutoff_digest=%x ns=%d", admitted, c.st.Skipped, c.st.Evicted, len(entries), c.total, sum.Sum(nil), elapsed.Nanoseconds())
}
