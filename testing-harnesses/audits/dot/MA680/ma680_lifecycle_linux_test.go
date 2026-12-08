package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMA680ObservedPlanKeyLifetime(t *testing.T) {
	in, out := os.Getenv("MA680_MANIFEST"), os.Getenv("MA680_CAPTURE")
	if in == "" || out == "" {
		t.Skip("supply owned fixtures")
	}
	raw, e := os.ReadFile(in)
	mustOK(t, e)
	type row struct {
		key, path string
		seq       int
	}
	var rows []row
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, row{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return a.seq - b.seq })
	l := newAuthLab(t)
	versions := 0
	last := map[string][]byte{}
	for _, r := range rows {
		b, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(last[r.key], b) {
			continue
		}
		l.put(r.key, b)
		last[r.key] = b
		versions++
	}
	l.reclaim()
	s := l.s
	root := s.root
	pol := df24Policy(OptimizePolicy{Profile: "archive", MaxDepth: 4})
	i, e := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, e)
	cacheRoot := filepath.Join(root, rgPlanCacheDir)
	write := filepath.Join(out, "before")
	mustOK(t, os.MkdirAll(write, 0700))
	before, e := os.ReadDir(cacheRoot)
	mustOK(t, e)
	var beforeKeys []string
	var captured int
	for _, f := range before {
		n := f.Name()
		if !f.Type().IsRegular() || len(n) != 65 {
			continue
		}
		key, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		var k [32]byte
		copy(k[:], key)
		d, e := os.ReadFile(filepath.Join(cacheRoot, n))
		mustOK(t, e)
		if _, ok := rgPlanCacheOpen(d, n[0], k); !ok {
			t.Fatal("invalid native cache frame")
		}
		captured += len(d)
		if captured > 64<<20 {
			t.Fatal("owned capture exceeds byte bound")
		}
		mustOK(t, os.WriteFile(filepath.Join(write, n), d, 0600))
		beforeKeys = append(beforeKeys, n)
	}
	if len(beforeKeys) == 0 {
		t.Fatal("optimizer did not persist cache entries")
	}
	mustOK(t, s.Close())
	l.s = nil
	var none int
	pr, e := pruneHistoryStore(root, historyPruneOptions{Bucket: "b", KeepLast: &none}, true)
	mustOK(t, e)
	if pr.VersionsPruned != versions-len(last) {
		t.Fatalf("pruned %d expected %d", pr.VersionsPruned, versions-len(last))
	}
	s, e = OpenStore(root)
	mustOK(t, e)
	l.s = s
	nc := pol
	nc.noPlanCache = true
	control, e := s.AuthorityOptimize(t.Context(), nc)
	mustOK(t, e)
	newPlan, e := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, e)
	a, e := json.Marshal(control.Planned)
	mustOK(t, e)
	b, e := json.Marshal(newPlan.Planned)
	mustOK(t, e)
	if !bytes.Equal(a, b) {
		t.Fatal("post-prune optimization differs with cache")
	}
	for k, w := range last {
		_, v, e := s.GetObject("b", k)
		mustOK(t, e)
		if !bytes.Equal(v, w) {
			t.Fatal("current payload differs")
		}
	}
	verify, e := s.Verify(true)
	mustOK(t, e)
	if !verify.OK() {
		t.Fatalf("post-prune %+v", verify.Issues)
	}
	after, e := os.ReadDir(cacheRoot)
	mustOK(t, e)
	have := map[string]bool{}
	for _, f := range after {
		if f.Type().IsRegular() && len(f.Name()) == 65 {
			have[f.Name()] = true
		}
	}
	var retained []string
	by := map[byte][2]int{}
	for _, k := range beforeKeys {
		p := by[k[0]]
		p[0]++
		if have[k] {
			p[1]++
			retained = append(retained, k)
		}
		by[k[0]] = p
	}
	mustOK(t, os.WriteFile(filepath.Join(out, "retained.txt"), []byte(strings.Join(retained, "\n")+"\n"), 0600))
	fmt.Printf("MA680 keys=%d versions=%d pruned=%d cold_written=%v final_written=%v prior_entries=%d reused_entries=%d final_entries=%d lifetime=%v exact=true\n", len(last), versions, pr.VersionsPruned, i.Reuse, newPlan.Reuse, len(beforeKeys), len(retained), len(have), by)
}
