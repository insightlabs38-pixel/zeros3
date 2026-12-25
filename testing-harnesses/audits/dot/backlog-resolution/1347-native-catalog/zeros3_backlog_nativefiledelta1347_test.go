package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func archivePython1347(path, out string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	r := tar.NewReader(f)
	for {
		h, e := r.Next()
		if e != nil {
			return e
		}
		if h.Name == archivePrefix+"zs3archive.py" {
			b, e := io.ReadAll(r)
			if e != nil {
				return e
			}
			return os.WriteFile(out, b, 0600)
		}
	}
}
func TestBacklogNativeFileDelta1347(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF187_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 2048
	put := func(i, v int) {
		size := 256 + i%128
		if i%257 == 0 {
			size = 512 << 10
		}
		off := (i*307 + v*17393) % (len(raw) - size)
		body := raw[off : off+size]
		end := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size)})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("scope/k%05d", i), ing, "application/octet-stream", map[string]string{"group": fmt.Sprintf("g%d", i%7)}, putCondition{})
		}
		end()
		if e != nil {
			t.Fatal(e)
		}
	}
	for v := 0; v < 3; v++ {
		for i := 0; i < n; i++ {
			put(i, v)
		}
	}
	dir := t.TempDir()
	selectRoots := func() ([]archiveRoot, *scopeState) {
		roots, e := s.archiveSelect(false, nil, []string{"s3://b/scope"})
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range roots {
			if r.Kind == "history" {
				return roots, r.scope
			}
		}
		t.Fatal("native history missing")
		return nil, nil
	}
	write := func(path string, bases *Store, roots []archiveRoot, refs bool) (ArchiveStats, time.Duration) {
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		at := time.Now()
		st, e := writeArchive(s, bases, roots, f, archiveOptions{codec: archGzip, workers: 2, fileCatalogRefs: refs})
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		return st, time.Since(at)
	}
	basePath := filepath.Join(dir, "base.zarc")
	roots, baseState := selectRoots()
	baseStats, _ := write(basePath, nil, roots, false)
	if _, e = verifyArchives([]string{basePath}); e != nil {
		t.Fatal(e)
	}
	python, e := exec.LookPath("python3")
	if e != nil {
		t.Fatal(e)
	}
	oldReader := filepath.Join(dir, "old.py")
	src := string(raw)
	a := strings.Index(src, "const archiveReader = `")
	if a < 0 {
		t.Fatal("owner Python reader")
	}
	a += len("const archiveReader = `")
	z := strings.Index(src[a:], "\n`")
	if z < 0 {
		t.Fatal("owner Python reader end")
	}
	if e = os.WriteFile(oldReader, []byte(src[a:a+z]), 0600); e != nil {
		t.Fatal(e)
	}
	oldPy := func(args ...string) ([]byte, error) {
		return exec.Command(python, append([]string{oldReader}, args...)...).CombinedOutput()
	}
	if b, e := oldPy("list", basePath); e != nil {
		t.Fatal("old reader baseline", e, string(b))
	}
	baseNames := []string{basePath}
	t.Logf("nativefiledelta1347 base archive=%d rows=%d", baseStats.ArchiveBytes, len(baseState.rows))
	for round, edits := range []int{21, 205, 819} {
		for i := 0; i < edits; i++ {
			put((i*97+round*17)%n, round+3)
		}
		if round > 0 {
			for i := 0; i < 8; i++ {
				if e = s.DeleteObject("b", fmt.Sprintf("scope/k%05d", (i*79+round*17)%n)); e != nil {
					t.Fatal(e)
				}
			}
		}
		bases, e := openBundles(baseNames, true)
		if e != nil {
			t.Fatal(e)
		}
		roots, x := selectRoots()
		control, candidate := filepath.Join(dir, fmt.Sprintf("stock%d.zarc", round)), filepath.Join(dir, fmt.Sprintf("candidate%d.zarc", round))
		old, oldTime := write(control, bases, roots, false)
		now, nowTime := write(candidate, bases, roots, true)
		closeBundles(bases)
		oldNames := append(slices.Clone(baseNames), control)
		newNames := append(slices.Clone(baseNames), candidate)
		for _, names := range [][]string{oldNames, newNames} {
			if _, e = verifyArchives(names); e != nil {
				t.Fatal("native verify", names, e)
			}
		}
		// Exact complete state from both actual independently verified native files.
		b0, e := openBundles(oldNames, true)
		if e != nil {
			t.Fatal(e)
		}
		b1, e := openBundles(newNames, true)
		if e != nil {
			t.Fatal(e)
		}
		y0, e := b0.bundles.scope(x.id)
		if e != nil {
			t.Fatal(e)
		}
		y1, e := b1.bundles.scope(x.id)
		if e != nil {
			t.Fatal(e)
		}
		if y0.state != x.state || y1.state != x.state || !slices.Equal(y0.rows, y1.rows) || !slices.Equal(y0.d.Entries, y1.d.Entries) {
			t.Fatal("actual exact native scope")
		}
		ac := b1.bundles.scopes[x.id].a
		if !slices.Contains(ac.hdr.Features, archiveFileCatalogRefs) {
			t.Fatal("expected new feature")
		}
		count, refs := 0, 0
		for i := uint64(0); i < b1.bundles.scopes[x.id].root.Line; i++ {
			raw, e := ac.line(i)
			if e != nil {
				t.Fatal(e)
			}
			var l struct {
				T    string `json:"t"`
				Base uint8  `json:"file_base"`
			}
			if e = json.Unmarshal(raw, &l); e != nil || l.T != "file" {
				t.Fatal(e, l)
			}
			count++
			if l.Base > 0 {
				refs++
			}
		}
		if refs == 0 {
			t.Fatal("no refs")
		}
		t.Logf("nativefiledelta1347 round=%d edits=%d actual_stock=%d actual_candidate=%d files=%d refs=%d write_stock_ms=%.3f write_candidate_ms=%.3f bases=%d", round, edits, old.ArchiveBytes, now.ArchiveBytes, count, refs, float64(oldTime)/float64(time.Millisecond), float64(nowTime)/float64(time.Millisecond), len(baseNames))
		reader := filepath.Join(dir, fmt.Sprintf("reader%d.py", round))
		if e = archivePython1347(candidate, reader); e != nil {
			t.Fatal(e)
		}
		py := func(args ...string) ([]byte, error) {
			return exec.Command(python, append([]string{reader}, args...)...).CombinedOutput()
		}
		if b, e := py(append([]string{"verify"}, newNames...)...); e != nil {
			t.Fatal("actual embedded Python verify", e, string(b))
		}
		if b, e := oldPy(append([]string{"list"}, newNames...)...); e == nil || !bytes.Contains(b, []byte("newer reader")) {
			t.Fatal("old reader feature refusal", e, string(b))
		}
		for _, index := range []int{0, len(y1.rows) / 2, len(y1.rows) - 1} {
			r := y1.rows[index]
			f, e := b1.openVersion(r.Key, r.VersionID)
			if e != nil {
				t.Fatal(e)
			}
			want := make([]byte, f.Size)
			k, e := f.ReadAt(want, 0)
			if k != len(want) || e != nil {
				t.Fatal(k, e)
			}
			args := append([]string{"cat"}, newNames...)
			args = append(args, "-r", x.id, "-k", r.Key, "-v", r.VersionID)
			got, e := py(args...)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(want) {
				t.Fatal("actual portable version", r.Key, e, len(got), len(want), string(got[:min(len(got), 200)]))
			}
		}
		if e = closeBundles(b0); e != nil {
			t.Fatal(e)
		}
		if e = closeBundles(b1); e != nil {
			t.Fatal(e)
		}
		// Test exact native complete archive import once on a chain successor.
		if round == 2 {
			dstDir := filepath.Join(dir, "import")
			if _, e = importArchiveFiles(dstDir, newNames, nil, "s3://b/scope"); e != nil {
				t.Fatal("native import", e)
			}
			dst, e := OpenStore(dstDir)
			if e != nil {
				t.Fatal(e)
			}
			y, e := dst.scopeNow("b", "scope")
			if e != nil || y.state != x.state {
				t.Fatal("exact imported scope", e)
			}
			if v, e := dst.Verify(true); e != nil || !v.OK() {
				t.Fatal("import deep", e, v.Issues)
			}
			dst.Close()
		}
		// All prior dependencies remain present; new references point only to
		// explicit rows in any earlier base, never to another reference.
		baseNames = newNames
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("source deep", e, v.Issues)
	}
}
