//go:build df234lab

package main

// DF234 lab (go test -tags df234lab -run TestDF234Lab -v): an archive of native histories of three root kinds made from
// real commits of this repository, its 4+2 media, and what getting one root back costs: from the archive file, from the
// media (all, one data medium missing), by a recall, and by rebuilding the whole file first. DF234_LAB_OUT keeps the files.

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type df234Count struct {
	r io.ReaderAt
	n atomic.Int64
}

func (c *df234Count) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.r.ReadAt(p, off)
	c.n.Add(int64(n))
	return n, err
}

func df234Git(t *testing.T, args ...string) []byte {
	t.Helper()
	b, err := exec.Command("git", args...).Output()
	mustOK(t, err)
	return b
}

func TestDF234Lab(t *testing.T) {
	out := os.Getenv("DF234_LAB_OUT")
	if out == "" {
		out = t.TempDir()
	}
	all := strings.Fields(string(df234Git(t, "log", "--format=%h", "-n", "33", "--", "zeros3.go")))
	var commits []string
	for i := len(all) - 1; i >= 0; i -= 8 { // oldest first: five generations, about a group of four batches apart
		commits = append(commits, all[i])
	}
	s, err := OpenStore(filepath.Join(out, "store"))
	mustOK(t, err)
	mustOK(t, s.CreateBucket("repo"))
	w, err := s.volumeCreateWriter(64<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	ft, err := s.fileTreeNew()
	mustOK(t, err)
	var snaps []string
	var vol, tree string
	gens := map[uint64][32]byte{}
	for i, c := range commits {
		src := df234Git(t, "show", c+":zeros3.go")
		_, err := s.PutObject("repo", "zeros3.go", src, "text/x-go", nil)
		mustOK(t, err)
		for _, p := range []string{"docs/OPERATIONS.md", "docs/ARCHITECTURE.md", "docs/ZEROS3_PROTOCOL.md", "README.md"} {
			b := df234Git(t, "show", c+":"+p)
			_, err := s.PutObject("repo", p, b, "text/markdown", nil)
			mustOK(t, err)
			df150Put(t, ft, strings.ReplaceAll(p, "/", "_"), b)
		}
		snaps = append(snaps, df140Snap(t, s, "repo"))
		_, err = w.WriteAt(src, int64(i%3)<<20) // overlapping writes: shared and unique extents across generations
		mustOK(t, err)
		r, err := w.Commit()
		mustOK(t, err)
		vol = r.Volume
		sum, _, err := s.VolumeDigest(vol, r.Gen)
		mustOK(t, err)
		gens[r.Gen] = sum
		tree = df150Commit(t, ft).Tree
	}
	mustOK(t, w.Close())
	mustOK(t, ft.Close())
	roots, err := s.archiveRoots()
	mustOK(t, err)
	af, err := os.Create(filepath.Join(out, "repo.tar"))
	mustOK(t, err)
	t0 := time.Now()
	ast, err := writeArchive(s, nil, roots, af, archiveOptions{codec: archGzip})
	mustOK(t, err)
	mustOK(t, af.Close())
	t.Logf("store: %d commits, %d snapshots, volume %s %d generations, tree %s; archive %d roots, %d bytes (content %d stored %d), written in %v",
		len(commits), len(snaps), vol, len(gens), tree, len(ast.Roots), ast.ArchiveBytes, ast.ContentBytes, ast.StoredContent, time.Since(t0).Round(time.Millisecond))
	// A bucket with versions and rules, archived by scope: the file for the old-reader check (raw/cli.txt).
	mustOK(t, s.KeepVersions("repo"))
	_, err = s.PutObject("repo", "README.md", []byte("a newer version"), "", nil)
	mustOK(t, err)
	rules, err := parseLifecycleJSON([]byte(`{"Rules":[{"ID":"a","Status":"Enabled","Prefix":"docs/","NoncurrentVersionExpiration":{"NoncurrentDays":30}}]}`))
	mustOK(t, err)
	mustOK(t, s.SetLifecycle("repo", rules))
	sr, err := s.scopeRoots("s3://repo", nil)
	mustOK(t, err)
	sf, err := os.Create(filepath.Join(out, "settings.tar"))
	mustOK(t, err)
	_, err = writeArchive(s, nil, sr, sf, archiveOptions{codec: archGzip})
	mustOK(t, err)
	mustOK(t, sf.Close())
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(out, "store"))) // the source is gone from here on

	name := filepath.Join(out, "repo.tar")
	var dirs []string
	for i := range 6 {
		d := filepath.Join(out, fmt.Sprintf("m%d", i))
		mustOK(t, os.MkdirAll(d, 0o755))
		dirs = append(dirs, d)
	}
	t0 = time.Now()
	mst, err := writeMedia(name, 4, 2, dirs, "lab")
	mustOK(t, err)
	var total int64
	for _, n := range mst.MediumBytes {
		total += n
	}
	t.Logf("media 4+2 written in %v: %d bytes in all (%.3fx the archive), bootstrap %d bytes on each (%.2f%% of the archive), %v",
		time.Since(t0).Round(time.Millisecond), total, float64(total)/float64(mst.ArchiveBytes), mst.Bootstrap, 100*float64(mst.Bootstrap)/float64(mst.ArchiveBytes), mst.MediumBytes)
	for _, r := range mst.Roots {
		if r.Kind != "snapshot" || r.ID == snaps[len(snaps)-1] {
			t.Logf("root %s %s %d: content %d stored bytes on data media %v", r.Kind, r.ID[:8], r.Generation, r.Bytes, r.Media)
		}
	}

	last := uint64(len(gens))
	want := gens[last]
	restore := func(what string, open func() (*Store, func() int64)) {
		t.Helper()
		t0 := time.Now()
		v, read := open()
		first := time.Since(t0)
		sum, _, err := v.VolumeDigest(vol, last)
		all := time.Since(t0)
		if err != nil || sum != want {
			t.Fatalf("%s: %v", what, err)
		}
		t.Logf("%-34s first result (catalog open) %8v, volume generation %d verified %8v, %10d bytes read", what, first.Round(time.Microsecond), last, all.Round(time.Millisecond), read())
		closeBundles(v)
	}
	for round := range 3 {
		restore(fmt.Sprintf("round %d: archive file", round), func() (*Store, func() int64) {
			f, err := os.Open(name)
			mustOK(t, err)
			c := &df234Count{r: f}
			v, err := openBundles([]string{name}, false)
			mustOK(t, err)
			v.bundles.files[0].f = struct {
				io.ReaderAt
				io.Closer
				statter
			}{c, f, f}
			for _, a := range v.bundles.archives {
				a.f = c
			}
			return v, func() int64 { return c.n.Load() }
		})
		restore(fmt.Sprintf("round %d: media, all six", round), func() (*Store, func() int64) {
			v, err := openBundles(mst.Media, false)
			mustOK(t, err)
			m := v.bundles.files[0].f.(*mediaSet)
			return v, func() int64 { return m.read }
		})
		restore(fmt.Sprintf("round %d: media, without medium 1", round), func() (*Store, func() int64) {
			v, err := openBundles([]string{mst.Media[0], mst.Media[2], mst.Media[3], mst.Media[4], mst.Media[5]}, false)
			mustOK(t, err)
			m := v.bundles.files[0].f.(*mediaSet)
			return v, func() int64 { return m.read }
		})
	}
	t0 = time.Now()
	rst, err := repairFromMedia([]string{mst.Media[0], mst.Media[2], mst.Media[3], mst.Media[4]}, filepath.Join(out, "whole.tar"))
	mustOK(t, err)
	t.Logf("whole file rebuilt first from media 0, 2, 3, 4: %v, %d slices decoded, %d bytes read, then the root from it", time.Since(t0).Round(time.Millisecond), rst.Rebuilt, mst.ArchiveBytes)

	for _, g := range []string{"tape", "disk"} {
		geo := mediaGeometries[g]
		root := archiveRoot{Kind: "volume", ID: vol, Generation: last}
		plan, err := runRecall("", []archiveRoot{root}, nil, nil, mst.Media[:1], geo, true)
		mustOK(t, err)
		var whole float64
		for j := range 4 {
			_, span, sec := geo.extents(recoveryGeom(mst.ArchiveBytes, 4, 2), j, func() (l []int) {
				for s := range recoveryGeom(mst.ArchiveBytes, 4, 2).slices(j) {
					l = append(l, s)
				}
				return
			}())
			whole += sec
			_ = span
		}
		t.Logf("model %s: recall of the last generation needs %d bytes; plan %.1f s over media %v; the whole archive from 4 media %.1f s", g, plan.Needed, plan.ModelSec, func() (l []string) {
			for _, m := range plan.Media {
				if m.Want > 0 {
					l = append(l, fmt.Sprintf("%d: %d extents %d bytes", m.Medium, m.Extents, m.ReadSpan))
				}
			}
			return
		}(), whole)
	}
	job := filepath.Join(out, "job")
	t0 = time.Now()
	var rs RecallStatus
	for j := range 6 {
		rs, err = runRecall(job, map[bool][]archiveRoot{true: {{Kind: "volume", ID: vol, Generation: last}}}[j == 0], nil, nil, mst.Media[j:j+1], mediaGeometries["tape"], false)
		mustOK(t, err)
		if rs.Status == "complete" {
			break
		}
	}
	t.Logf("recall, media given one by one: %s after %v, %d bytes staged of %d needed", rs.Status, time.Since(t0).Round(time.Millisecond), rs.Staged, rs.Needed)
	restore("recall job alone", func() (*Store, func() int64) {
		v, err := openBundles([]string{job}, false)
		mustOK(t, err)
		m := v.bundles.files[0].f.(*mediaSet)
		return v, func() int64 { return m.read }
	})
	_ = sha256.Sum256
}

type statter interface {
	Stat() (os.FileInfo, error)
}
