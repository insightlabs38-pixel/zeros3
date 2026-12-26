package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogOCIFrameHistory1664(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZEROS3_1664_FIXTURES")
	allocated := func(root string) int64 {
		var n int64
		ok(filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			i, e := d.Info()
			if e != nil {
				return e
			}
			if st, yes := i.Sys().(*syscall.Stat_t); yes {
				n += st.Blocks * 512
			}
			return nil
		}))
		return n
	}
	for _, stock := range []bool{true, false} {
		root := t.TempDir()
		s, e := OpenStore(root)
		ok(e)
		tree, e := s.FileTreeCreate()
		ok(e)
		baseline := allocated(root)
		set := ociSet{gen: tree.Gen, commit: tree.commit}
		seen := map[[32]byte]int64{}
		originals := map[string][]byte{}
		for _, name := range []string{"base", "variant", "changed"} {
			path := filepath.Join(dir, name+".zst")
			raw, e := os.ReadFile(path)
			ok(e)
			f, e := os.Open(path)
			ok(e)
			sum := sha256.Sum256(raw)
			var file ociFile
			var src map[[32]byte]ociSrc
			blob := ociBlobDir + fmt.Sprintf("%x", sum)
			if stock {
				file, src, e = ociCutStock1654(f, int64(len(raw)), sum, blob)
			} else {
				if len(ociZstdFrames(f, int64(len(raw)))) < 8 {
					t.Fatal("controlled frame shape")
				}
				file, src, e = ociCut(f, int64(len(raw)), sum, blob)
			}
			ok(e)
			var fresh int64
			newN := 0
			for id, v := range src {
				b, e := v.read(f)
				ok(e)
				if sha256.Sum256(b) != id {
					t.Fatal("native chunk proof")
				}
				if _, yes := seen[id]; !yes {
					seen[id] = int64(len(b))
					fresh += int64(len(b))
					newN++
					_, e = s.casWriteSum(id, b)
					ok(e)
				}
			}
			ok(f.Close())
			set.files = append(set.files, file)
			originals[blob] = raw
			t.Logf("history1664 stock=%v variant=%s chunks=%d new_chunks=%d new_logical_bytes=%d raw=%d", stock, name, len(file.chunks), newN, fresh, len(raw))
		}
		rep, e := s.ociCommit(tree.Tree, &set, 0)
		ok(e)
		if rep.Status != "committed" {
			t.Fatal(rep.Status)
		}
		rr, e := s.reachabilityScan(false, nil)
		ok(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		co := defaultCompactOptions()
		co.TargetBytes = 1 << 20
		co.MinBytes = 1 << 16
		co.PackSmall = true
		_, e = s.compactLive(rr.liveSet(), co)
		ok(e)
		ok(s.Close())
		saved := allocated(root) - baseline
		s, e = OpenStore(root)
		ok(e)
		rd, e := s.FileTreeOpenReader(tree.Tree, 0)
		ok(e)
		for path, want := range originals {
			f, e := rd.Open(path)
			ok(e)
			got, e := io.ReadAll(io.NewSectionReader(f, 0, int64(len(want))))
			ok(e)
			if !bytes.Equal(got, want) {
				t.Fatal("native original history proof")
			}
			cmd := exec.Command("zstd", "-q", "-d", "-c")
			cmd.Stdin = bytes.NewReader(got)
			plain, e := cmd.Output()
			ok(e)
			t.Logf("history1664 stock=%v original=%x tar=%x", stock, sha256.Sum256(got), sha256.Sum256(plain))
		}
		ok(rd.Close())
		deep, e := s.Verify(true)
		ok(e)
		if !deep.OK() {
			t.Fatal(deep.Issues)
		}
		ok(s.Close())
		var logical int64
		for _, n := range seen {
			logical += n
		}
		t.Logf("history1664 stock=%v unique_chunks=%d logical=%d settled_alloc=%d", stock, len(seen), logical, saved)
	}
}
