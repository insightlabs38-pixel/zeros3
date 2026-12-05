package main

import (
	"os"
	"testing"
)

func TestMA37GroupingPlan(t *testing.T) {
	cases := []struct {
		name                                        string
		files, chunk, live, wantAdaptive, wantFixed int
	}{
		{"typical", 128, 1152, 512, 32768, 32768},
		{"finer", 64, 128, 256, 2048, 32768},
		{"small", 12, 128, 512, 512, 512},
		{"default", 256, 16384, 1 << 20, 1 << 20, 1 << 20},
		{"disabled", 128, 1152, 0, 0, 0},
		{"large-pack", 80, 47000, 2048, 32768, 32768},
	}
	for _, x := range cases {
		fs := make([]packInventoryFile, x.files)
		for i := range fs {
			fs[i].hint = x.chunk
		}
		want := x.wantAdaptive
		if os.Getenv("MA37_LANE") == "fixed" {
			want = x.wantFixed
		}
		got := locInitialBuildTarget(fs, x.live)
		if got != want {
			t.Fatalf("%s target=%d want=%d", x.name, got, want)
		}
		n, groups := 0, 0
		for a := 0; a < len(fs); {
			end, k := locBuildGroup(fs, a, max(1, got))
			if end <= a || end > len(fs) || k != (end-a)*x.chunk || k > max(got, fs[a].hint) {
				t.Fatalf("bad indivisible grouping: %v", x)
			}
			n += k
			groups++
			a = end
		}
		if n != x.files*x.chunk {
			t.Fatal("file coverage changed")
		}
		t.Logf("MA37PLAN %s cap=%d target=%d groups=%d rows=%d", x.name, x.live, got, groups, n)
	}
	zeros := []packInventoryFile{{hint: 0}, {hint: 0}, {hint: 0}}
	if end, n := locBuildGroup(zeros, 0, 512); end != 3 || n != 0 {
		t.Fatal("empty hints failed to make one progressing batch")
	}
}
