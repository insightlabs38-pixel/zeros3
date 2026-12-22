//go:build backloglab && linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func backlogBudgetText(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 0xb5))
	vocab := make([]string, 4096)
	for i := range vocab {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		vocab[i] = string(w)
	}
	var b bytes.Buffer
	for b.Len() < n {
		for k := r.IntN(10) + 2; k > 0; k-- {
			b.WriteString(vocab[int(r.ExpFloat64()*300)%len(vocab)])
			b.WriteByte(' ')
		}
		b.WriteString("= ")
		b.WriteString(vocab[r.IntN(len(vocab))])
		b.WriteString(";\n")
	}
	return b.Bytes()[:n]
}
func backlogBudgetMutate(base []byte, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, 0x5b))
	out := slices.Clone(base)
	for range 10 {
		at := r.IntN(len(out))
		switch r.IntN(3) {
		case 0:
			out = slices.Insert(out, at, backlogBudgetText(r.Uint64(), 200+r.IntN(2000))...)
		case 1:
			out = slices.Delete(out, at, min(len(out), at+100+r.IntN(1500)))
		default:
			copy(out[at:], backlogBudgetText(r.Uint64(), min(len(out)-at, 300)))
		}
	}
	return out
}
func backlogBudgetDisk(root string) (data, cache int64, e error) {
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("stat blocks unavailable")
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == rgPlanCacheDir || len(rel) > len(rgPlanCacheDir) && rel[:len(rgPlanCacheDir)+1] == rgPlanCacheDir+string(filepath.Separator) {
			cache += st.Blocks * 512
		} else {
			data += st.Blocks * 512
		}
		return nil
	})
	return
}
func TestBacklogPlanBudgetEconomics(t *testing.T) {
	// Each invocation creates a clean owned store. The existing environment
	// setting selects cache size; no engine policy is changed.
	old := rgPlanSmallEntry
	if n, err := strconv.Atoi(os.Getenv("ZEROS3_BACKLOG_GROUP_THRESHOLD")); err == nil && n > 0 && n <= 64<<10 {
		rgPlanSmallEntry = n
	}
	defer func() { rgPlanSmallEntry = old }()
	t.Logf("threshold=%d", rgPlanSmallEntry)
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	want := map[string][]byte{}
	put := func(f, v int, body []byte) {
		key := fmt.Sprintf("f%03d/v%d", f, v)
		if _, e := backlogLabPut(s, "b", key, body, "text/plain"); e != nil {
			t.Fatal(e)
		}
		want[key] = body
	}
	fams := 6
	if n, err := strconv.Atoi(os.Getenv("ZEROS3_BACKLOG_BUDGET_FAMILIES")); err == nil && n > 0 && n <= 40 {
		fams = n
	}
	for f := range fams {
		body := backlogBudgetText(uint64(9000+f), 192<<10)
		for v := range 3 {
			put(f, v, body)
			body = backlogBudgetMutate(body, uint64(f*100+v))
		}
	}
	check := func(phase string, pol OptimizePolicy) OptimizeReport {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		r, e := s.AuthorityOptimize(context.Background(), pol)
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		if e != nil || r.Failed != 0 {
			t.Fatalf("%s optimize failed %d: %v", phase, r.Failed, e)
		}
		data, cache, e := backlogBudgetDisk(root)
		if e != nil {
			t.Fatal(e)
		}
		changes := slices.Clone(r.Changes)
		slices.SortFunc(changes, func(a, b OptimizeChange) int { return bytes.Compare([]byte(a.SHA), []byte(b.SHA)) })
		blob, e := json.Marshal(changes)
		if e != nil {
			t.Fatal(e)
		}
		files, e := os.ReadDir(filepath.Join(root, rgPlanCacheDir))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("phase=%s allocation-bytes=%d mallocs=%d heap-end=%d cache-files=%d", phase, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, after.HeapAlloc, len(files))
		t.Logf("phase=%s elapsed=%s data-blocks=%d cache-blocks=%d work=%d deferred=%d applied=%d plan=%x reuse=%+v", phase, elapsed, data, cache, r.WorkBytes, r.Deferred, r.Applied, sha256.Sum256(blob), r.Reuse)
		return r
	}
	reclaim := func() {
		if os.Getenv("ZEROS3_BACKLOG_BUDGET_RECLAIM") != "1" {
			return
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e = gcCollect(root, true); e != nil {
			t.Fatal(e)
		}
		if _, e = repackStore(root, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}); e != nil {
			t.Fatal(e)
		}
		o := defaultCompactOptions()
		o.MinBytes = 1
		if _, e = compactStore(root, o); e != nil {
			t.Fatal(e)
		}
		if _, e = gcCollect(root, true); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZEROS3_BACKLOG_BUDGET_SLICES") == "1" {
		passes := 60
		if n, err := strconv.Atoi(os.Getenv("ZEROS3_BACKLOG_BUDGET_PASSES")); err == nil && n > 0 && n <= 60 {
			passes = n
		}
		for i := range passes {
			work, analyze := int64(2<<20), true
			if os.Getenv("ZEROS3_BACKLOG_ADAPTIVE") == "1" {
				work <<= min(i, 3)
				analyze = i < optAnalyzeSlices
			}
			r := check(fmt.Sprintf("slice-%02d", i), OptimizePolicy{WorkBudget: work, analyze: analyze, lean: true, AuthPolicy: AuthPolicy{Apply: true}})
			if r.Deferred == 0 {
				t.Logf("converged-at=%d", i+1)
				break
			}
			if analyze && r.Reuse != nil && r.Reuse.Written > 0 && r.Reuse.Skipped == 0 && r.Applied != 0 {
				t.Fatal("completed-cache deferred analysis published")
			}
			if analyze && r.Applied != 0 {
				t.Logf("partial publication under incumbent cache-admission fallback: %d", r.Applied)
			}
			if i == passes-1 {
				t.Logf("not converged within %d passes", passes)
			}
		}
	} else {
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}}
		check("initial", pol)
		reclaim()
		check("warm", pol)
		for f := range 2 {
			body := backlogBudgetMutate(want[fmt.Sprintf("f%03d/v2", f)], uint64(991+f))
			put(f, 3, body)
		}
		check("append", pol)
		reclaim()
		check("quiet", pol)
	}
	for key, expected := range want {
		_, got, e := backlogLabGet(s, "b", key)
		if e != nil || !bytes.Equal(got, expected) {
			t.Fatalf("body %s: %v", key, e)
		}
	}
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatalf("verify: %v", e)
	}

}
