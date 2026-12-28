package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogIncumbentParquetIndexSpread3284(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	for _, x := range []struct {
		dir, file, sha string
		spread         bool
	}{{"zs-pq-bloom3254", "airport-zstd.parquet", "a4098b0f2415b6c7a23b781fa6941b6e206a62547d74ad13fdca26877afed8a5", false}, {"zs-pq-offsetspread3283", "spread.parquet", "30172b78899ac3a7d16ab9c1abbf9f8d21197448f25ee3c02786e575d9f4c931", true}} {
		f, e := os.Open(filepath.Join(base, x.dir, x.file))
		must(e)
		st, e := f.Stat()
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != x.sha {
			t.Fatal("actual source")
		}
		var bytes int64
		calls := 0
		read := func(off, n int64) ([]byte, error) {
			if n < 0 || off < 0 || off > st.Size() || n > st.Size()-off {
				return nil, fmt.Errorf("range")
			}
			b := make([]byte, n)
			calls++
			bytes += n
			_, e := f.ReadAt(b, off)
			return b, e
		}
		rs, n, e := pqProject(st.Size(), read, nil, []int{0, 3})
		if x.spread {
			if e == nil || !strings.Contains(e.Error(), "offset indexes spread") {
				t.Fatal("expected actual spread refusal", e)
			}
		} else {
			must(e)
			if len(rs) == 0 || n <= 0 {
				t.Fatal("ordinary projection")
			}
		}
		t.Logf("actual incumbent %s spread=%v planner metadata calls=%d logical bytes=%d result=%d err=%v", x.file, x.spread, calls, bytes, n, e)
		must(f.Close())
	}
}
