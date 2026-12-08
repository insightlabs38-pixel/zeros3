package main

import (
	"bytes"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMA681SeedOwnedUpgradeStore(t *testing.T) {
	manifest, root := os.Getenv("MA681_MANIFEST"), os.Getenv("MA681_STORE")
	if manifest == "" || root == "" {
		t.Skip("set owned fixture input and output")
	}
	dat, e := os.ReadFile(manifest)
	mustOK(t, e)
	type row struct {
		key, path string
		seq       int
	}
	var rows []row
	for _, line := range strings.Split(strings.TrimSpace(string(dat)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, row{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return a.seq - b.seq })
	mustOK(t, os.Mkdir(root, 0700))
	s, e := openStoreWith(root, true, true, true)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	count := 0
	last := map[string][]byte{}
	for _, r := range rows {
		b, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(last[r.key], b) {
			continue
		}
		_, e = s.PutObject("b", r.key, b, "application/octet-stream", nil)
		mustOK(t, e)
		last[r.key] = b
		count++
	}
	for k, w := range last {
		_, b, e := s.GetObject("b", k)
		mustOK(t, e)
		if !bytes.Equal(b, w) {
			t.Fatal("seed differs")
		}
	}
	v, e := s.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatalf("seed verify %+v", v.Issues)
	}
	t.Logf("MA681 seed keys=%d versions=%d exact=true", len(last), count)
}
