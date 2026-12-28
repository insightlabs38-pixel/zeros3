package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogIncumbentParquetBoundedIndexWindows3285(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(base, "zs-pq-indexwindows3285")
	must(os.MkdirAll(out, 0700))
	cases := []struct{ dir, file, sha string }{{"zs-pq-bloom3254", "airport-zstd.parquet", "a4098b0f2415b6c7a23b781fa6941b6e206a62547d74ad13fdca26877afed8a5"}, {"zs-pq-offsetspread3283", "spread.parquet", "30172b78899ac3a7d16ab9c1abbf9f8d21197448f25ee3c02786e575d9f4c931"}}
	for _, x := range cases {
		f, e := os.Open(filepath.Join(base, x.dir, x.file))
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		must(f.Close())
		if fmt.Sprintf("%x", h.Sum(nil)) != x.sha {
			t.Fatal("actual source")
		}
	}
	for i, sel := range [][]int{{0, 3}, {3, 0}, {0, 1, 2, 3}, {0}, {3}} {
		var baseline []byte
		for j, x := range cases {
			f, e := os.Open(filepath.Join(base, x.dir, x.file))
			must(e)
			st, e := f.Stat()
			must(e)
			var metadata, maxRead int64
			calls := 0
			read := func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > st.Size() || n > st.Size()-off {
					return nil, fmt.Errorf("range")
				}
				b := make([]byte, n)
				calls++
				metadata += n
				maxRead = max(maxRead, n)
				_, e := f.ReadAt(b, off)
				return b, e
			}
			rs, n, e := pqProject(st.Size(), read, nil, sel)
			must(e)
			if maxRead > 1<<20 || metadata > 1<<20 {
				t.Fatal("actual sparse metadata overfetch", metadata, maxRead)
			}
			var v []byte
			for _, q := range rs {
				if q.Source == nil {
					v = append(v, q.Data...)
				} else {
					b := make([]byte, *q.Length)
					_, e = f.ReadAt(b, q.Offset)
					must(e)
					v = append(v, b...)
				}
			}
			must(f.Close())
			if int64(len(v)) != n {
				t.Fatal("actual result length")
			}
			ff, e := repPQOpen(bytes.NewReader(v), n, repPQLimits{})
			must(e)
			if len(ff.RowGroups) != len(sel) {
				t.Fatal("actual selected groups")
			}
			if j == 0 {
				baseline = v
			} else if !bytes.Equal(baseline, v) {
				t.Fatal("ordinary/spread exact projection differs", sel, fmt.Sprintf("%x", sha256.Sum256(baseline)), fmt.Sprintf("%x", sha256.Sum256(v)))
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d.parquet", i, j)), v, 0600))
			t.Logf("actual %s groups=%v metadata calls=%d logical bytes=%d max read=%d output=%d", x.file, sel, calls, metadata, maxRead, n)
		}
	}
}
