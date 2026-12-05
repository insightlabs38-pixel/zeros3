package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

func TestLR40Capture(t *testing.T) {
	root, fam, out := os.Getenv("LR40_FIXTURES"), os.Getenv("LR40_FAMILY"), os.Getenv("LR40_OUTPUT")
	if out == "" || fam == "" {
		t.Skip("explicit scratch capture inputs needed")
	}
	var l *authLab
	if fam == "df32" {
		l = df32Lab(t)
	} else {
		if root == "" {
			t.Fatal("native fixture root is required")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	dst := filepath.Join(out, fam)
	mustOK(t, os.MkdirAll(dst, 0700))
	phase := "cold"
	log, err := os.Create(filepath.Join(dst, "trace.tsv"))
	mustOK(t, err)
	w := bufio.NewWriterSize(log, 256<<10)
	fmt.Fprintln(w, "phase\top\tkind\tkey\tframe_bytes")
	var mu sync.Mutex
	lr40CacheTrace = func(o string, k byte, key [32]byte, len int64) {
		mu.Lock()
		fmt.Fprintf(w, "%s\t%s\t%d\t%x\t%d\n", phase, o, k, key, len)
		mu.Unlock()
	}
	defer func() { lr40CacheTrace = nil; mustOK(t, w.Flush()); mustOK(t, log.Close()) }()
	cache := filepath.Join(l.dir, rgPlanCacheDir)
	var before [32]byte
	for _, ph := range []string{"cold", "warm", "bounded"} {
		mu.Lock()
		phase = ph
		mu.Unlock()
		p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
		if ph == "bounded" {
			p.MaxTargets = 16
		}
		r, err := l.s.AuthorityOptimize(t.Context(), p)
		mustOK(t, err)
		if r.Reuse == nil || r.Failed != 0 {
			t.Fatal("plan-cache capture did not run", r.Reuse, r.Failed)
		}
		raw, err := json.Marshal([]any{r.Planned, r.Current, r.Local, r.Changes, r.Failed})
		mustOK(t, err)
		sig := sha256.Sum256(raw)
		if ph == "cold" {
			before = sig
		}
		if ph == "warm" && sig != before {
			t.Fatal("warm native plan didn't match", sig, before)
		}
		t.Logf("LR40PHASE family=%s phase=%s entries=%d bytes=%d written=%d written_bytes=%d skipped=%d plan=%x", fam, phase, r.Reuse.Files, r.Reuse.Bytes, r.Reuse.Written, r.Reuse.WrittenBytes, r.Reuse.Skipped, sig)
		if ph != "cold" {
			continue
		}
		if r.Reuse.Files == 0 {
			t.Fatal("native cache didn't emit entries")
		}
		files, err := os.ReadDir(cache)
		mustOK(t, err)
		catalog, err := os.Create(filepath.Join(dst, "cold.tsv"))
		mustOK(t, err)
		b := bufio.NewWriter(catalog)
		fmt.Fprintln(b, "kind\tkey\tframe_bytes\talloc_bytes\tframe_sha")
		var count int
		for _, item := range files {
			name := item.Name()
			if item.IsDir() || len(name) != 64 {
				continue
			}
			key, err := decodeHexSHA256(name)
			mustOK(t, err)
			buf, err := os.ReadFile(filepath.Join(cache, name))
			mustOK(t, err)
			if len(buf) < 45 {
				t.Fatal("short cache frame")
			}
			kind := buf[4]
			if _, ok := rgPlanCacheOpen(buf, kind, key); !ok {
				t.Fatal("invalid native frame")
			}
			fi, err := item.Info()
			mustOK(t, err)
			alloc := max(fi.Size(), fi.Sys().(*syscall.Stat_t).Blocks*512)
			fmt.Fprintf(b, "%d\t%x\t%d\t%d\t%x\n", kind, key, len(buf), alloc, sha256.Sum256(buf))
			count++
		}
		mustOK(t, b.Flush())
		mustOK(t, catalog.Close())
		if count != r.Reuse.Files {
			t.Fatal("native footprint receipt differs", count, r.Reuse.Files)
		}
		frames := filepath.Join(dst, "frames")
		mustOK(t, os.Mkdir(frames, 0700))
		mustOK(t, os.CopyFS(frames, os.DirFS(cache)))
	}
}
