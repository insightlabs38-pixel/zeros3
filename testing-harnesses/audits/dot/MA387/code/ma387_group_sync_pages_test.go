package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ma387Stage struct{ tmp, dest string }

func ma387Root(t *testing.T, rows []lr202Row, top string, workers int) (root metadataPageNode, e error, created int) {
	t.Helper()
	tmp, dst := filepath.Join(top, "tmp"), filepath.Join(top, "pages")
	for _, d := range []string{tmp, dst} {
		if e = os.MkdirAll(d, 0700); e != nil {
			return
		}
	}
	var list []ma387Stage
	defer func() {
		for _, x := range list {
			_ = os.Remove(x.tmp)
		}
	}()
	compare := bytes.Buffer{}
	key := sha256.Sum256([]byte("paired group sync native page builder"))
	b := newMetadataTreeBorrowed382(key, func(h [32]byte, body []byte) error {
		dest := filepath.Join(dst, hex.EncodeToString(h[:]))
		prior, err := readSnapshotOwned113(dest, metaPageLimit, &compare)
		if err == nil {
			if !bytes.Equal(prior, body) {
				return fmt.Errorf("existing page differs")
			}
			return nil
		}
		if !os.IsNotExist(err) {
			return err
		}
		created++
		if workers == 0 {
			return writeFileDurable(tmp, dest, body)
		}
		f, err := os.CreateTemp(tmp, "page-*.tmp")
		if err != nil {
			return err
		}
		list = append(list, ma387Stage{f.Name(), dest})
		_, err = f.Write(body)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		return closeErr
	})
	for _, r := range rows {
		if e = b.add([]byte(r.key), &r.value); e != nil {
			return
		}
	}
	root, e = b.finish()
	if e != nil {
		return
	}
	if len(list) != 0 {
		if e = forEachBounded(len(list), workers, func(i int) error { return fsyncPath(list[i].tmp) }); e != nil {
			return
		}
		for _, stage := range list {
			if e = os.Link(stage.tmp, stage.dest); e == nil {
				continue
			}
			if !os.IsExist(e) {
				return
			}
			prior, err := readBoundedFile(stage.dest, metaPageLimit)
			if err != nil {
				e = err
				return
			}
			next, err := readBoundedFile(stage.tmp, metaPageLimit)
			if err != nil {
				e = err
				return
			}
			if !bytes.Equal(prior, next) {
				e = fmt.Errorf("racing exact page publication produced a mismatch")
				return
			}
			e = nil
		}
	}
	// A caller could only publish a root after this directory fence.
	e = syncDir(dst)
	return
}

func TestMA387GroupPageSync(t *testing.T) {
	for _, shape := range []int{0, 1} {
		base := lr202Rows(shape)
		edit := slices.Clone(base)
		for n := 11; n < len(edit); n += 257 {
			edit[n].value.size++
		}
		want := map[bool][32]byte{}
		for i, w := range []int{0, 4, 2, 8, 8, 2, 0, 4, 2, 4, 8, 0} {
			dir := t.TempDir()
			for _, changed := range []bool{false, true} {
				rows := base
				if changed {
					rows = edit
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				root, e, created := ma387Root(t, rows, dir, w)
				wall := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				if e != nil || root.rows != uint64(len(rows)) {
					t.Fatal(e, root.rows)
				}
				if i == 0 {
					want[changed] = root.sum
				}
				if root.sum != want[changed] {
					t.Fatal("root bytes changed by sync mode")
				}
				j := 0
				n, _, e := walkMetadataTree(root.sum, func(h [32]byte) ([]byte, error) {
					return readBoundedFile(filepath.Join(dir, "pages", hex.EncodeToString(h[:])), metaPageLimit)
				}, func(k []byte, v *objectEntry) error {
					if j >= len(rows) || string(k) != rows[j].key || *v != rows[j].value {
						return fmt.Errorf("wrong row %d", j)
					}
					j++
					return nil
				})
				if e != nil || n != uint64(len(rows)) || j != len(rows) {
					t.Fatal(e, n, j)
				}
				tmp, e := os.ReadDir(filepath.Join(dir, "tmp"))
				if e != nil || len(tmp) != 0 {
					t.Fatal("staging debris", tmp, e)
				}
				t.Logf("MA387 shape %d changed %t workers %d sample %d rows %d new_pages %d elapsed_us %d alloc_B %d", shape, changed, w, i, n, created, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
