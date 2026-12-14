package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA2998DupeIdentity(t *testing.T) {
	groups := [][]int32{{0, 2, 4}, {1, 2, 4}, {1, 3}, {0, 3}, {0, 1, 4}}
	source := func(i int) []int32 {
		if i < 0 {
			return groups[4]
		}
		return groups[i]
	}
	refs := []rootRef{{"historical", "b/k@v"}, {"historical", "b/k@v"}, {"historical", "b/k@v"}, {"current", "b/k"}, {"multipart", "u/part1"}, {"multipart", "u/part1"}, {"historical", "b/k@v"}}
	indices := []int{0, 1, 2, 3, -1, -1, 0}
	for _, own := range refs {
		wantC := make([]int, 5)
		wantE := make([]bool, 5)
		truth := map[rootRef]map[int32]bool{}
		c := reachabilityRootCounter{own: own, counts: make([]int, 5), elsewhere: make([]bool, 5), first: make(map[rootRef]int)}
		for a, r := range refs {
			h := source(indices[a])
			if truth[r] == nil {
				truth[r] = map[int32]bool{}
			}
			for _, j := range h {
				truth[r][j] = true
			}
			c.add(r, indices[a], h, source)
		}
		for ref, group := range truth {
			for q := range group {
				wantC[q]++
				wantE[q] = wantE[q] || own != ref
			}
		}
		if !slices.Equal(wantC, c.counts) || !slices.Equal(wantE, c.elsewhere) {
			t.Fatal(own, c.counts, c.elsewhere, wantC, wantE)
		}
	}
	t.Log("MA2998 repeated identities exact")
}

func TestMA2998OfficialArchive(t *testing.T) {
	dir := os.Getenv("MA2777_ARCHIVES")
	if dir == "" {
		t.Fatal("provide pinned MA2777_ARCHIVES")
	}
	body := make([][]byte, 3)
	for i := range body {
		var e error
		body[i], e = os.ReadFile(filepath.Join(dir, fmt.Sprintf("libarchive-3.8.%d.tar.gz", i+7)))
		mustOK(t, e)
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	k := func(i int) string { return fmt.Sprintf("b/%03d", i) }
	for i := range 64 {
		_, e := s.PutObject("b", k(i), body[(i*7)%3], "application/gzip", nil)
		mustOK(t, e)
		if i%8 == 7 {
			s.sealSegments()
		}
	}
	df89Snap(t, s, "b", "")
	for i := range 12 {
		_, e := s.PutObject("b", k(i), body[(i*7+1)%3], "application/gzip", nil)
		mustOK(t, e)
	}
	df89Snap(t, s, "b", "")
	s.sealSegments()
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	f := df93Server(t, s)
	for i := range 36 {
		j := (i * 17) % 64
		cfg := f("b", k(j))
		want := df93OracleRows(t, s, "b", k(j))
		x, e := fetchReachability(cfg)
		mustOK(t, e)
		if len(want) < 30 || !slices.Equal(x.Chunks, want) || want[0].RootCount < 15 {
			t.Fatal("unexpected sharing or changed signed rows", i, len(want))
		}
		idx := (j * 7) % 3
		if j < 12 {
			idx = (j*7 + 1) % 3
		}
		status, got, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b/"+k(j), nil, map[string]string{"Range": "bytes=1024-2047"})
		mustOK(t, e)
		if status.StatusCode != http.StatusPartialContent || !bytes.Equal(got, body[idx][1024:2048]) {
			t.Fatal("signed archived data changed", i, status.StatusCode)
		}
	}
	t.Log("MA2998 official archive signed=36; exact ranges=36")
}
