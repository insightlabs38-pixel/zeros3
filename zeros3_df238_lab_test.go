//go:build df238lab

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The held-out lab of DF238 (code/HOLDOUT.md): DF238_DATA has A/ (botocore wheels and sdists) and B/ (cpython tags as .tar and
// .tar.gz); rows go to DF238_OUT as JSON lines. Every output is exported and compared by code/check.py with Python's own extraction.

type df238Row map[string]any

func df238Emit(t *testing.T, row df238Row) {
	b, _ := json.Marshal(row)
	t.Log(string(b))
	if p := os.Getenv("DF238_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		mustOK(t, err)
		f.Write(append(b, '\n'))
		f.Close()
	}
}

// df238Peak samples the heap while fn runs.
func df238Peak(fn func()) (peak uint64, d time.Duration) {
	var stop atomic.Bool
	var p atomic.Uint64
	done := make(chan struct{})
	runtime.GC()
	go func() {
		var m runtime.MemStats
		for !stop.Load() {
			runtime.ReadMemStats(&m)
			if m.HeapInuse > p.Load() {
				p.Store(m.HeapInuse)
			}
			time.Sleep(5 * time.Millisecond)
		}
		close(done)
	}()
	start := time.Now()
	fn()
	d = time.Since(start)
	stop.Store(true)
	<-done
	return p.Load(), d
}

func df238Du(dir string) int64 {
	n := int64(0)
	filepath.Walk(dir, func(_ string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() {
			n += i.Size()
		}
		return nil
	})
	return n
}

func df238Put(t *testing.T, s *Store, bucket, key, file string) {
	b, err := os.ReadFile(file)
	mustOK(t, err)
	_, err = s.PutObject(bucket, key, b, "", nil)
	mustOK(t, err)
}

// df238Export writes an output generation to a host directory and has check.py compare it with Python's extraction of the files.
func df238Export(t *testing.T, s *Store, res *DeriveResult, files map[string]string) {
	dir := filepath.Join(t.TempDir(), "x")
	rd, err := s.FileTreeOpenReader(res.Output.Tree, res.Output.Generation)
	mustOK(t, err)
	_, err = rd.Export("", dir, false)
	rd.Close()
	mustOK(t, err)
	m, _ := json.Marshal(files)
	spec := filepath.Join(t.TempDir(), "spec.json")
	mustOK(t, os.WriteFile(spec, m, 0o644))
	out, err := exec.Command("python3", "-I", os.Getenv("DF238_CHECK"), spec, dir).CombinedOutput()
	if err != nil {
		t.Fatalf("check.py: %v\n%s", err, out)
	}
	df238Emit(t, df238Row{"check": strings.TrimSpace(string(out)), "series": res.Series, "generation": res.Generation})
}

// df238Host is the client's way: read the object, unpack on the host with the standard library.
func df238Host(t *testing.T, s *Store, bucket, key, dir string) int64 {
	x := s.rootSources()
	defer x.held.close()
	in, _, err := x.held.open(&ComposeSource{Bucket: bucket, Key: key})
	mustOK(t, err)
	r := in.open(0, in.size)
	b, err := io.ReadAll(r)
	r.Close()
	mustOK(t, err)
	var n int64
	put := func(name string, mode int64, rd io.Reader) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if strings.HasSuffix(name, "/") {
			os.MkdirAll(p, 0o755)
			return
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(mode&0o777|0o600))
		mustOK(t, err)
		k, _ := io.Copy(f, rd)
		n += k
		f.Close()
	}
	if bytes.HasPrefix(b, []byte("PK")) {
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		mustOK(t, err)
		for _, f := range z.File {
			r, err := f.Open()
			mustOK(t, err)
			put(f.Name, int64(f.Mode().Perm()), r)
			r.Close()
		}
		return n
	}
	var rd io.Reader = bytes.NewReader(b)
	if b[0] == 0x1f {
		z, err := gzip.NewReader(rd)
		mustOK(t, err)
		rd = z
	}
	tr := tar.NewReader(rd)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return n
		}
		mustOK(t, err)
		switch h.Typeflag {
		case tar.TypeDir:
			put(h.Name+"/", h.Mode, nil)
		case tar.TypeReg:
			put(h.Name, h.Mode, tr)
		case tar.TypeSymlink:
			p := filepath.Join(dir, filepath.FromSlash(h.Name))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.Symlink(h.Linkname, p)
		}
	}
}

func df238Derive(t *testing.T, s *Store, req *DeriveRequest) (*DeriveResult, uint64, time.Duration) {
	var res *DeriveResult
	var err error
	peak, d := df238Peak(func() { res, err = s.Derive(context.Background(), req) })
	mustOK(t, err)
	return res, peak, d
}

func df238Series(t *testing.T, s *Store, series string) int64 {
	rd, err := s.FileTreeOpenReader(series, 0)
	mustOK(t, err)
	defer rd.Close()
	n := int64(0)
	rd.Walk("", func(i FileTreeInfo) error { n += i.Size; return nil })
	return n
}

func TestDF238Lab(t *testing.T) {
	data := os.Getenv("DF238_DATA")
	if data == "" {
		t.Skip("DF238_DATA")
	}
	list := func(dir, suffix string) []string {
		var out []string
		es, _ := os.ReadDir(filepath.Join(data, dir))
		for _, e := range es {
			if strings.HasSuffix(e.Name(), suffix) {
				out = append(out, e.Name())
			}
		}
		sort.Strings(out)
		return out
	}
	whls, sdists := list("A", ".whl"), list("A", ".tar.gz")
	recipeA := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "pypi", Bucket: "pypi", Prefix: "botocore"}},
		Steps: []DeriveStep{{Input: "pypi", Op: "unpack", Include: []string{"*.whl", "*.tar.gz"}, To: "out"}}}
	rounds := 3
	fmt.Sscan(os.Getenv("DF238_ROUNDS"), &rounds)

	for round := range rounds {
		// 1. cold, A: all releases at once
		dir := t.TempDir()
		s := df163Open(t, dir)
		mustOK(t, s.CreateBucket("pypi"))
		files := map[string]string{}
		var in int64
		for _, f := range append(append([]string{}, whls...), sdists...) {
			df238Put(t, s, "pypi", "botocore/"+f, filepath.Join(data, "A", f))
			files["out/"+deriveStem(f)] = filepath.Join(data, "A", f)
			st, _ := os.Stat(filepath.Join(data, "A", f))
			in += st.Size()
		}
		before := df238Du(dir)
		res, peak, d := df238Derive(t, s, &DeriveRequest{Version: 1, New: true, Recipe: recipeA, Operation: newUUIDv7()})
		var v *DeriveVerified
		_, vd := df238Peak(func() { var err error; v, err = s.DeriveVerify(res.Series, res.Generation); mustOK(t, err) })
		if !v.OK {
			t.Fatalf("verify: %+v", v)
		}
		df238Emit(t, df238Row{"row": "A cold", "round": round, "ms": d.Milliseconds(), "verify_ms": vd.Milliseconds(), "peak_heap_mb": peak >> 20, "input_mb": in >> 20,
			"work": res.Work, "out_bytes": res.Output.Bytes, "out_files": res.Output.Files, "store_grew": df238Du(dir) - before, "record_bytes": df238Series(t, s, res.Series)})
		if round == 0 {
			df238Export(t, s, res, files)
		}
		s.Close()

		// 2. warm, A: a release at a time, latest overwritten
		dir = t.TempDir()
		s = df163Open(t, dir)
		mustOK(t, s.CreateBucket("pypi"))
		recipeW := &DeriveRecipe{Version: 1, Inputs: recipeA.Inputs, Steps: []DeriveStep{{Input: "pypi", Op: "unpack", Include: []string{"*.whl", "*.tar.gz"}, To: "out"}}}
		series := ""
		files = map[string]string{}
		for i := range whls {
			for _, f := range []string{whls[i], sdists[i]} {
				df238Put(t, s, "pypi", "botocore/"+f, filepath.Join(data, "A", f))
				files["out/"+deriveStem(f)] = filepath.Join(data, "A", f)
			}
			df238Put(t, s, "pypi", "botocore/latest/botocore.whl", filepath.Join(data, "A", whls[i]))
			files["out/latest/botocore"] = filepath.Join(data, "A", whls[i])
			before := df238Du(dir)
			req := &DeriveRequest{Version: 1, Series: series, New: series == "", Recipe: recipeW, Operation: newUUIDv7(), Keep: 2}
			res, peak, d := df238Derive(t, s, req)
			series = res.Series
			df238Emit(t, df238Row{"row": "A warm", "round": round, "release": i, "ms": d.Milliseconds(), "peak_heap_mb": peak >> 20, "work": res.Work,
				"store_grew": df238Du(dir) - before, "record_bytes": df238Series(t, s, res.Series), "out_bytes": res.Output.Bytes})
			if round == 0 && i == len(whls)-1 {
				df238Export(t, s, res, files)
			}
		}
		// 3. shared: the same wheel under a second name
		df238Put(t, s, "pypi", "botocore/mirror/botocore-copy.whl", filepath.Join(data, "A", whls[0]))
		res, _, d = df238Derive(t, s, &DeriveRequest{Version: 1, Series: series, Operation: newUUIDv7()})
		df238Emit(t, df238Row{"row": "A shared copy", "round": round, "ms": d.Milliseconds(), "work": res.Work})
		s.Close()

		// 4. incumbent, A: read, unpack on the host, sync into a tree; then one release more, synced again
		dir = t.TempDir()
		s = df163Open(t, dir)
		mustOK(t, s.CreateBucket("pypi"))
		for _, f := range append(append([]string{}, whls...), sdists...) {
			df238Put(t, s, "pypi", "botocore/"+f, filepath.Join(data, "A", f))
		}
		host := filepath.Join(t.TempDir(), "host")
		peak, d = df238Peak(func() {
			for _, f := range append(append([]string{}, whls...), sdists...) {
				df238Host(t, s, "pypi", "botocore/"+f, filepath.Join(host, "out", deriveStem(f)))
			}
			w, err := s.fileTreeNew()
			mustOK(t, err)
			_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
			mustOK(t, err)
			_, err = w.Commit()
			mustOK(t, err)
			w.Close()
		})
		df238Emit(t, df238Row{"row": "A incumbent cold", "round": round, "ms": d.Milliseconds(), "peak_heap_mb": peak >> 20})
		s.Close()
	}

	// B: cpython tags, deep, as tar (named) and as tar.gz (decoded); incumbent for the tars
	tars, tgzs := list("B", ".tar"), list("B", ".tar.gz")
	for round := range rounds {
		for _, set := range []struct {
			name  string
			files []string
		}{{"tar", tars}, {"tgz", tgzs}} {
			dir := t.TempDir()
			s := df163Open(t, dir)
			mustOK(t, s.CreateBucket("src"))
			files := map[string]string{}
			for _, f := range set.files {
				df238Put(t, s, "src", "cpython/"+f, filepath.Join(data, "B", f))
				files["out/"+deriveStem(f)] = filepath.Join(data, "B", f)
			}
			recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "src", Bucket: "src", Prefix: "cpython"}}, Steps: []DeriveStep{{Input: "src", Op: "unpack", To: "out"}}}
			before := df238Du(dir)
			res, peak, d := df238Derive(t, s, &DeriveRequest{Version: 1, New: true, Recipe: recipe, Operation: newUUIDv7()})
			grew := df238Du(dir) - before
			var v *DeriveVerified
			_, vd := df238Peak(func() { var err error; v, err = s.DeriveVerify(res.Series, res.Generation); mustOK(t, err) })
			if !v.OK {
				t.Fatalf("verify: %+v", v)
			}
			df238Emit(t, df238Row{"row": "B cold " + set.name, "round": round, "ms": d.Milliseconds(), "verify_ms": vd.Milliseconds(), "peak_heap_mb": peak >> 20,
				"work": res.Work, "out_bytes": res.Output.Bytes, "out_files": res.Output.Files, "store_grew": grew, "record_bytes": df238Series(t, s, res.Series)})
			if round == 0 {
				df238Export(t, s, res, files)
			}
			if round == 0 && set.name == "tar" {
				// 5. closure: the series' newest record, its inputs and output, as one archive, into an empty store, verified there
				c, err := s.CaptureAt(res.Series, 0, true)
				mustOK(t, err)
				var roots []archiveRoot
				for i := range c.Members {
					roots = append(roots, c.Members[i].root())
				}
				roots = append(roots, archiveRoot{Kind: "tree", ID: c.Series, Generation: c.Generation})
				mustOK(t, s.Close())
				arch := filepath.Join(t.TempDir(), "closure.zs3a")
				start := time.Now()
				st, err := createArchive(dir, nil, nil, false, roots, nil, arch, archLZMA)
				mustOK(t, err)
				ad := time.Since(start)
				other := t.TempDir()
				o := df163Open(t, other)
				o.Close()
				start = time.Now()
				_, err = importArchiveFiles(other, []string{arch}, nil)
				mustOK(t, err)
				id := time.Since(start)
				o = df163Open(t, other)
				v, err := o.DeriveVerify(res.Series, 0)
				mustOK(t, err)
				ai, _ := os.Stat(arch)
				df238Emit(t, df238Row{"row": "B closure", "archive_mb": ai.Size() >> 20, "archive_ms": ad.Milliseconds(), "import_ms": id.Milliseconds(), "verified": v.OK, "stats": st})
				if !v.OK {
					t.Fatalf("restored: %+v", v)
				}
				o.Close()
				s = df163Open(t, dir)
			}
			s.Close()
			// warm: the first two tags, then the third comes
			dir = t.TempDir()
			s = df163Open(t, dir)
			mustOK(t, s.CreateBucket("src"))
			for _, f := range set.files[:2] {
				df238Put(t, s, "src", "cpython/"+f, filepath.Join(data, "B", f))
			}
			res, _, _ = df238Derive(t, s, &DeriveRequest{Version: 1, New: true, Recipe: recipe, Operation: newUUIDv7()})
			df238Put(t, s, "src", "cpython/"+set.files[2], filepath.Join(data, "B", set.files[2]))
			before = df238Du(dir)
			res, peak, d = df238Derive(t, s, &DeriveRequest{Version: 1, Series: res.Series, Operation: newUUIDv7(), Keep: 1})
			df238Emit(t, df238Row{"row": "B warm " + set.name, "round": round, "ms": d.Milliseconds(), "peak_heap_mb": peak >> 20, "work": res.Work, "store_grew": df238Du(dir) - before})
			s.Close()
		}
		dir := t.TempDir()
		s := df163Open(t, dir)
		mustOK(t, s.CreateBucket("src"))
		for _, f := range tars {
			df238Put(t, s, "src", "cpython/"+f, filepath.Join(data, "B", f))
		}
		host := filepath.Join(t.TempDir(), "host")
		peak, d := df238Peak(func() {
			for _, f := range tars {
				df238Host(t, s, "src", "cpython/"+f, filepath.Join(host, "out", deriveStem(f)))
			}
			w, err := s.fileTreeNew()
			mustOK(t, err)
			_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
			mustOK(t, err)
			_, err = w.Commit()
			mustOK(t, err)
			w.Close()
		})
		df238Emit(t, df238Row{"row": "B incumbent tar", "round": round, "ms": d.Milliseconds(), "peak_heap_mb": peak >> 20})
		s.Close()
	}
}

// TestDF238Profile runs the cold derivation of A once, for a CPU profile (-cpuprofile).
func TestDF238Profile(t *testing.T) {
	data := os.Getenv("DF238_DATA")
	if data == "" {
		t.Skip("DF238_DATA")
	}
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("pypi"))
	es, _ := os.ReadDir(filepath.Join(data, "A"))
	for _, e := range es {
		df238Put(t, s, "pypi", "botocore/"+e.Name(), filepath.Join(data, "A", e.Name()))
	}
	recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "pypi", Bucket: "pypi", Prefix: "botocore"}}, Steps: []DeriveStep{{Input: "pypi", Op: "unpack", To: "out"}}}
	res, _, d := df238Derive(t, s, &DeriveRequest{Version: 1, New: true, Recipe: recipe, Operation: newUUIDv7()})
	df238Emit(t, df238Row{"row": "profile", "ms": d.Milliseconds(), "work": res.Work})
}

// TestDF238LabMem is B cold tar alone in its process: the lab's peak column also holds what earlier rows of the same process left.
func TestDF238LabMem(t *testing.T) {
	data := os.Getenv("DF238_DATA")
	if data == "" {
		t.Skip("DF238_DATA")
	}
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("src"))
	for _, v := range []string{"3.12.6", "3.12.7", "3.12.8"} {
		df238Put(t, s, "src", "cpython/cpython-"+v+".tar", filepath.Join(data, "B", "cpython-"+v+".tar"))
	}
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("before: inuse %d MB", m.HeapInuse>>20)
	recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "src", Bucket: "src", Prefix: "cpython"}}, Steps: []DeriveStep{{Input: "src", Op: "unpack", To: "out"}}}
	res, peak, d := df238Derive(t, s, &DeriveRequest{Version: 1, New: true, Recipe: recipe, Operation: newUUIDv7()})
	t.Logf("derive %v peak %d MB made %d", d, peak>>20, res.Work.Made)
	runtime.GC()
	runtime.ReadMemStats(&m)
	t.Logf("after: inuse %d MB", m.HeapInuse>>20)
	if p := os.Getenv("MEMPROF"); p != "" {
		f, _ := os.Create(p)
		pprof.Lookup("heap").WriteTo(f, 0)
		f.Close()
	}
}

// TestDF238LabRetain is the price of keeping branch bases: retention of one tree reads the head of every tree to find its relatives.
func TestDF238LabRetain(t *testing.T) {
	for _, n := range []int{10, 300, 2000} {
		s := df163Open(t, t.TempDir())
		main := must2(s.FileTreeCreate()).Tree
		for i := range 5 {
			df208Put(t, s, main, fmt.Sprint("f", i), "x")
		}
		fork := df208Branch(t, s, main, 0)
		df208Put(t, s, fork, "g", "y")
		for range n {
			must2(s.FileTreeCreate())
		}
		var times []time.Duration
		for range 5 {
			df208Put(t, s, main, "h", fmt.Sprint(time.Now().UnixNano()))
			start := time.Now()
			must2(s.FileTreeRetain(main, 1))
			times = append(times, time.Since(start))
		}
		start := time.Now()
		holds, err := s.ftHolds(main)
		mustOK(t, err)
		hd := time.Since(start)
		slices.Sort(times)
		df238Emit(t, df238Row{"row": "retain with branch bases", "trees": n + 2, "retain_median_us": times[2].Microseconds(), "holds_us": hd.Microseconds(), "holds": len(holds)})
		s.Close()
	}
}
