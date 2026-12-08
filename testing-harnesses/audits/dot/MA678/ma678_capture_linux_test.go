package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestMA678CaptureNativePlanEntries(t *testing.T) {
	manifest, out := os.Getenv("MA678_MANIFEST"), os.Getenv("MA678_CAPTURE")
	if manifest == "" || out == "" {
		t.Skip("supply owned manifest and new capture directory")
	}
	raw, e := os.ReadFile(manifest)
	mustOK(t, e)
	type row struct {
		key, path string
		version   int
	}
	var rows []row
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, row{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return a.version - b.version })
	l := newAuthLab(t)
	last := map[string][]byte{}
	for _, r := range rows {
		p, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(p, last[r.key]) {
			continue
		}
		l.put(r.key, p)
		last[r.key] = p
	}
	l.reclaim()
	pol := OptimizePolicy{Profile: "archive", MaxDepth: 4}
	g := df24Graph(t, l.s, pol)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(pol)))
	if g.pc == nil || g.pc.st.Written == 0 || df24Sig(g) != want {
		t.Fatal("native plan cache not exact")
	}
	mustOK(t, os.Mkdir(out, 0700))
	entries, e := os.ReadDir(g.pc.dir)
	mustOK(t, e)
	var wire, physical int64
	count := 0
	for _, p := range entries {
		n := p.Name()
		if len(n) != 65 || p.IsDir() {
			continue
		}
		key, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		var k [32]byte
		copy(k[:], key)
		path := filepath.Join(g.pc.dir, n)
		b, e := os.ReadFile(path)
		mustOK(t, e)
		if _, ok := rgPlanCacheOpen(b, n[0], k); !ok {
			t.Fatal("native CRC/identity receipt failed")
		}
		if wire+int64(len(b)) > 64<<20 {
			t.Fatal("capture cap")
		}
		f, e := os.OpenFile(filepath.Join(out, n), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		mustOK(t, e)
		w, e := f.Write(b)
		mustOK(t, e)
		if w != len(b) {
			t.Fatal("short test capture write")
		}
		mustOK(t, f.Sync())
		mustOK(t, f.Close())
		st, e := os.Stat(path)
		mustOK(t, e)
		physical += st.Sys().(*syscall.Stat_t).Blocks * 512
		wire += int64(w)
		count++
	}
	if count == 0 {
		t.Fatal("no plan entries")
	}
	fmt.Printf("MA678 capture records=%d native_st_blocks=%d encoded=%d graph=%x exact=true\n", count, physical, wire, want)
}
