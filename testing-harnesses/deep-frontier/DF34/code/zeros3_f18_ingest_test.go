//go:build f18

package main

// F18 ingest harness (research, not a regression test): PUTs a fetched F18 workload into a fresh engine store
// through the in-process PutObject path the HTTP handlers use, in manifest order (versions of one key in
// version order). Receipt: one JSON line with objects, logical bytes, CPU and allocation.
//
//	F18_CORPUS   corpus directory (code/fetch_f18.py OUT)
//	F18_SPLIT    dev | holdout
//	F18_FAMILIES comma list of families (empty: all)
//	F18_STORE    store directory (removed first)
//	F18_OUT      JSONL receipt file (appended)
//
// go test -tags f18 -run TestF18Ingest -count=1 -timeout 0

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f18Obj struct {
	family, kind, name, key, file string
}

func f18Manifest(t testing.TB) []f18Obj {
	c, split := os.Getenv("F18_CORPUS"), os.Getenv("F18_SPLIT")
	want := map[string]bool{}
	for _, f := range strings.Split(os.Getenv("F18_FAMILIES"), ",") {
		if f != "" {
			want[f] = true
		}
	}
	f, err := os.Open(filepath.Join(c, "manifest-"+split+".tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []f18Obj
	sc := bufio.NewScanner(f)
	sc.Scan()
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		if len(want) > 0 && !want[r[0]] {
			continue
		}
		key := r[0] + "/" + r[3]
		if r[2] == "V" {
			n, _, _ := strings.Cut(r[3], "@")
			key = r[0] + "/" + n
		}
		out = append(out, f18Obj{family: r[0], kind: r[2], name: r[3], key: key, file: filepath.Join(c, split, r[0], r[3])})
	}
	return out
}

func f18CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

func f18Alloc(root string, skip ...string) int64 {
	var n int64
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		for _, s := range skip {
			if fi.IsDir() && fi.Name() == s {
				return filepath.SkipDir
			}
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && !fi.IsDir() {
			n += st.Blocks * 512
		}
		return nil
	})
	return n
}

func f18Emit(t testing.TB, rec map[string]any) {
	b, _ := json.Marshal(rec)
	t.Log(string(b))
	if p := os.Getenv("F18_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		f.Write(append(b, '\n'))
		f.Close()
	}
}

func TestF18Ingest(t *testing.T) {
	root := os.Getenv("F18_STORE")
	if root == "" {
		t.Skip("F18_STORE unset")
	}
	os.RemoveAll(root)
	objs := f18Manifest(t)
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	c0, w0 := f18CPU(), time.Now()
	var logical int64
	for _, o := range objs {
		data, err := os.ReadFile(o.file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.PutObject("b", o.key, data, "application/octet-stream", nil); err != nil {
			t.Fatalf("%s: %v", o.key, err)
		}
		logical += int64(len(data))
	}
	cpu, wall := f18CPU()-c0, time.Since(w0).Seconds()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	f18Emit(t, map[string]any{"kind": "F18_INGEST", "split": os.Getenv("F18_SPLIT"), "families": os.Getenv("F18_FAMILIES"),
		"objects": len(objs), "logical": logical, "cpu_s": cpu, "wall_s": wall, "alloc": f18Alloc(root)})
}
