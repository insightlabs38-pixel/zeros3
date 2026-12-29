package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeNARRepackBaseline3609(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var panel struct {
		Rows []struct {
			Name, Source  string
			Wire, Logical int64
			WireSHA       string `json:"wire_sha"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	type ident struct {
		Tree, Name, SHA string
		Gen             uint64
		Wire, Logical   int64
	}
	var ids []ident
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	for _, x := range panel.Rows {
		if x.Name != "original" && x.Name != "holdout" {
			continue
		}
		w, e := s.fileTreeNew()
		must(e)
		_, e = w.SyncDir(x.Source, "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		r, e := w.Commit()
		must(e)
		must(w.Close())
		ids = append(ids, ident{r.Tree, x.Name, x.WireSHA, r.Gen, x.Wire, x.Logical})
	}
	must(s.Close())
	type disk struct {
		Files, Bytes, Allocated int64
		Top                     map[string]int64
	}
	measure := func(dir string) disk {
		z := disk{Top: map[string]int64{}}
		must(filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.Type().IsRegular() {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			z.Files++
			z.Bytes += st.Size()
			if a, ok := st.Sys().(*syscall.Stat_t); ok {
				z.Allocated += a.Blocks * 512
			}
			rp, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			top := rp
			for i, c := range rp {
				if c == os.PathSeparator {
					top = rp[:i]
					break
				}
			}
			z.Top[top] += st.Size()
			return nil
		}))
		return z
	}
	clone := func(src, dst string) {
		must(filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			r, e := filepath.Rel(src, p)
			if e != nil {
				return e
			}
			q := filepath.Join(dst, r)
			if d.IsDir() {
				return os.MkdirAll(q, 0o700)
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("unexpected fixture file type %s", p)
			}
			x, e := os.Open(p)
			if e != nil {
				return e
			}
			y, e := os.Create(q)
			if e != nil {
				x.Close()
				return e
			}
			_, e = io.Copy(y, x)
			x.Close()
			if e != nil {
				y.Close()
				return e
			}
			return y.Close()
		}))
	}
	verify := func(dir string) time.Duration {
		s, e := OpenStore(dir)
		must(e)
		beg := time.Now()
		for _, x := range ids {
			r, e := s.FileTreeOpenReader(x.Tree, x.Gen)
			must(e)
			q, e := r.WriteNAR("/", io.Discard)
			must(e)
			must(r.Close())
			if q.Wire != x.Wire || q.Logical != x.Logical || fmt.Sprintf("%x", q.SHA256) != x.SHA {
				t.Fatal("exact retained NAR", x.Name, q)
			}
		}
		d := time.Since(beg)
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(s.Close())
		return d
	}
	initial := measure(dir)
	baseDur := verify(dir)
	t.Logf("actual shared native baseline disk=%+v deep exact NAR replay=%s", initial, baseDur)
	for _, block := range []uint8{0, 14, 16} {
		dst := t.TempDir()
		clone(dir, dst)
		before := measure(dst)
		opt := repackOptions{TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true, BlockLog: block}
		start := time.Now()
		res, e := repackStore(dst, opt)
		must(e)
		dur := time.Since(start)
		after := measure(dst)
		replay := verify(dst)
		j, e := json.Marshal(res)
		must(e)
		t.Logf("actual shared native repack blocklog=%d before=%+v after=%+v rewrite=%s replay=%s result=%s", block, before, after, dur, replay, j)
	}
}
