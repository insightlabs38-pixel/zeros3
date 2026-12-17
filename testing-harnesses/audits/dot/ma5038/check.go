package main

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA5038RealUnlinkFailurePrefix(t *testing.T) {
	d := t.TempDir()
	var cache packFDCache
	r := retireSet{m: map[[2]string]*retireEnt{}}
	entry := func(group, id string, size int64, ready bool) string {
		path := filepath.Join(d, group+"-"+id)
		r.m[[2]string{group, id}] = &retireEnt{path: path, size: size, swapped: ready}
		return path
	}
	defer cache.close()
	// Deliberately create records in a different order from the original
	// concatenation order. Use a nonempty temporary directory as the
	// second ready path so the real remove fails on any supported host.
	last := entry("warm", "pack", 13, true)
	earliest := entry("cold", "pack", 7, true)
	nonready := entry("cold", "after", 9, false)
	fault := entry("hot", "pack", 11, true)
	for _, x := range []string{last, earliest, nonready} {
		mustOK(t, os.WriteFile(x, []byte(x), 0600))
	}
	mustOK(t, os.Mkdir(fault, 0700))
	mustOK(t, os.WriteFile(filepath.Join(fault, "witness"), []byte("failure fixture"), 0600))
	var one MaintReport
	err := r.unlinkSwapped(&one, &cache)
	if err == nil || !strings.Contains(err.Error(), "removing pack pack") {
		t.Fatalf("first real unlink failure was not reported: %v", err)
	}
	if one.PacksRetired != 1 || one.BytesReclaimed != 7 || one.PackBytesReclaimed != 7 || len(r.m) != 3 {
		t.Fatalf("first-error accounting changed: %+v, pending=%v", one, r.m)
	}
	if _, e := os.Stat(earliest); !os.IsNotExist(e) {
		t.Fatalf("first sorted file still present: %v", e)
	}
	for _, x := range []string{last, nonready, fault} {
		if _, e := os.Stat(x); e != nil {
			t.Fatalf("later or unswapped path lost: %v", e)
		}
	}
	mustOK(t, os.Rename(fault, filepath.Join(d, "original-failure-witness")))
	mustOK(t, os.WriteFile(fault, []byte("ready"), 0600))
	var two MaintReport
	mustOK(t, r.unlinkSwapped(&two, &cache))
	if two.PacksRetired != 2 || two.BytesReclaimed != 24 || two.PackBytesReclaimed != 24 || len(r.m) != 1 {
		t.Fatalf("retry accounting changed: %+v, pending=%v", two, r.m)
	}
	for _, x := range []string{last, fault} {
		if _, e := os.Stat(x); !os.IsNotExist(e) {
			t.Fatalf("retry left a ready path: %v", e)
		}
	}
	if _, e := os.Stat(nonready); e != nil {
		t.Fatalf("unswapped path should remain: %v", e)
	}
	// These names need not exist as tiers today. Preserve generic exactness
	// for prefix-related pairs as well as the normal prefix-free names.
	keys := [][2]string{
		{"", "a"}, {"c", "z"}, {"co", "ld"}, {"cold", ""}, {"cold", "α"}, {"h", "z"}, {"hot", "a"},
		{"hot", "z"}, {"hot", "A"}, {"warm", ""}, {strings.Repeat("c", 75), "later"},
	}
	for _, x := range keys {
		for _, y := range keys {
			if got, want := compareRetirePathKeys(x, y), cmp.Compare(x[0]+x[1], y[0]+y[1]); got != want {
				t.Fatalf("generic key comparison changed for %v and %v: %d != %d", x, y, got, want)
			}
		}
	}
	t.Logf("MA5038 ordered real failure 1 unlink/7 bytes; retry 2/24; nonready untouched; %d exact generic key pairs", len(keys)*len(keys))
}
