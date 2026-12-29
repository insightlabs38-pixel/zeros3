package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestBacklogNativeWorksetPossession3768(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		Path, SHA string
		Size      int64
	}
	var tasks struct {
		Tasks []struct {
			Task  string
			Paths []file
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3716/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &tasks))
	if len(tasks.Tasks) != 18 {
		t.Fatal("actual task trace count")
	}
	base := "/workspace/scratch/59970b1bf780/zs-workset3718"
	var sourceFiles []file
	b, e := os.ReadFile(filepath.Join(base, "manifest.json"))
	must(e)
	must(json.Unmarshal(b, &sourceFiles))
	if len(sourceFiles) != 1050 {
		t.Fatal("source file count")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(filepath.Join(base, "source"), "/", FileTreeSyncOptions{Checksum: true})
	must(e)
	full, e := w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(full.Tree, full.Gen)
	must(e)
	var all []FileTreeInfo
	must(r.Walk("/", func(x FileTreeInfo) error { all = append(all, x); return nil }))
	must(r.Close())
	sort.Slice(all, func(i, j int) bool { return strings.Count(all[i].Path, "/") > strings.Count(all[j].Path, "/") })
	whole, e := s.FileTreeBundleExport(full.Tree, full.Gen, 0, io.Discard)
	must(e)
	type saved struct {
		task           string
		root           *FileTreeRoot
		digest         [32]byte
		bundle         string
		files          []file
		excluded       string
		bytes, logical int64
	}
	var outputs []saved
	for _, task := range tasks.Tasks {
		if task.Task != "gzip" && task.Task != "sqlite" && task.Task != "asyncio" && task.Task != "stats" {
			continue
		}
		keep := map[string]bool{"/": true}
		var logical int64
		for _, x := range task.Paths {
			p := "/" + x.Path
			keep[p] = true
			logical += x.Size
			for p = path.Dir(p); p != "/"; p = path.Dir(p) {
				keep[p] = true
			}
		}
		fork, e := s.FileTreeFork(full.Tree, full.Gen)
		must(e)
		w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
		must(e)
		var excluded string
		for _, x := range all {
			if x.Path == "/" || keep[x.Path] {
				continue
			}
			if x.Type == 0 && excluded == "" {
				excluded = x.Path
			}
			must(w.Remove(x.Path))
		}
		projected, e := w.Commit()
		must(e)
		must(w.Close())
		if projected.Counts.Files != int64(len(task.Paths)) {
			t.Fatal("exact selected count", projected.Counts.Files, len(task.Paths))
		}
		q, e := s.FileTreeOpenReader(projected.Tree, projected.Gen)
		must(e)
		digest, e := q.Digest()
		must(e)
		must(q.Close())
		file := filepath.Join(t.TempDir(), "selected.zstree")
		f, e := os.Create(file)
		must(e)
		z, e := s.FileTreeBundleExport(projected.Tree, projected.Gen, 0, f)
		must(e)
		must(f.Sync())
		must(f.Close())
		info, e := os.Stat(file)
		must(e)
		if info.Size() != z.BundleBytes {
			t.Fatal("actual complete wire size")
		}
		outputs = append(outputs, saved{task.Task, projected, digest, file, task.Paths, excluded, z.BundleBytes, logical})
		t.Logf("actual %s paths=%d logical=%d complete projected bundle=%d records=%d logical chunk bytes=%d full bundle=%d", task.Task, len(task.Paths), logical, z.BundleBytes, z.Chunks, z.ChunkBytes, whole.BundleBytes)
	}
	if len(outputs) != 4 {
		t.Fatal("actual selected task count", len(outputs))
	}
	// Fork/prune never changed original tree. Retire only the private test store,
	// leaving independent physical bundles, not the host producer files.
	r, e = s.FileTreeOpenReader(full.Tree, full.Gen)
	must(e)
	if r.Root().Counts.Files != 1050 {
		t.Fatal("original source root changed")
	}
	must(r.Close())
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	s = nil
	must(os.RemoveAll(dir))
	for _, out := range outputs {
		target, e := OpenStore(t.TempDir())
		must(e)
		f, e := os.Open(out.bundle)
		must(e)
		receipt, e := target.FileTreeBundleImport(f, false)
		must(e)
		must(f.Close())
		if receipt.Root.Tree != out.root.Tree || receipt.Root.Gen != out.root.Gen || receipt.Root.commit != out.root.commit || receipt.BundleBytes != out.bytes {
			t.Fatal("native root receipt", out.task)
		}
		q, e := target.FileTreeOpenReader(receipt.Root.Tree, receipt.Root.Gen)
		must(e)
		h, e := q.Digest()
		must(e)
		if h != out.digest {
			t.Fatal("native projected root contents")
		}
		actual := map[string]bool{}
		must(q.Walk("/", func(x FileTreeInfo) error {
			if x.Type == 0 {
				actual[x.Path] = true
			}
			return nil
		}))
		if len(actual) != len(out.files) {
			t.Fatal("recipient file count")
		}
		for _, x := range out.files {
			if !actual["/"+x.Path] {
				t.Fatal("recipient selected membership", x.Path)
			}
			f, e := q.Open("/" + x.Path)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != x.Size || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
				t.Fatal("recipient selected body exact", out.task, x.Path)
			}
		}
		if _, e = q.Stat(out.excluded); !os.IsNotExist(e) && !errors.Is(e, fs.ErrNotExist) {
			t.Fatal("excluded path unexpectedly visible", out.excluded, e)
		}
		must(q.Close())
		z, e := target.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		p := target.root
		must(target.Close())
		target, e = OpenStore(p)
		must(e)
		q, e = target.FileTreeOpenReader(out.root.Tree, out.root.Gen)
		must(e)
		h, e = q.Digest()
		must(e)
		if h != out.digest {
			t.Fatal("recipient reopen exact")
		}
		must(q.Close())
		must(target.Close())
		t.Logf("actual %s independently verified source retired, exact selected scope and native recipient reopened", out.task)
	}
}
