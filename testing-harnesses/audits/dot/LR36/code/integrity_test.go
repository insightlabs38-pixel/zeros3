package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLR36OrdinaryFileFailureKeepsPriorRuns(t *testing.T) {
	for _, kind := range []string{"crc", "short"} {
		t.Run(kind, func(t *testing.T) {
			stage := t.TempDir()
			r, _ := lr36Files(t, stage, []int{16, 17, 18, 19, 20, 21, 22, 2400}, false)
			before := slices.Clone(r.Runs)
			path := filepath.Join(stage, r.Runs[len(r.Runs)-1].Name)
			f, e := os.OpenFile(path, os.O_RDWR, 0)
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil {
				f.Close()
				t.Fatal(e)
			}
			if kind == "crc" {
				var trailer [4]byte
				_, e = f.ReadAt(trailer[:], st.Size()-4)
				if e != nil {
					f.Close()
					t.Fatal(e)
				}
				trailer[0] ^= 1
				_, e = f.WriteAt(trailer[:], st.Size()-4)
			} else {
				e = f.Truncate(st.Size() - 1)
			}
			mustOK(t, e)
			mustOK(t, f.Close())
			e = compactAuthSimilarityTail(stage, &r, authSimilarityPostingBatch)
			if e == nil || !slices.Equal(r.Runs, before) {
				t.Fatalf("%s published after failed input: %v", kind, e)
			}
			want := "checksum"
			if kind == "short" {
				want = "generation, count, or file size"
			}
			if !strings.Contains(e.Error(), want) {
				t.Fatalf("reported %v want %s", e, want)
			}
			items, e := os.ReadDir(stage)
			if e != nil || len(items) != len(before) {
				t.Fatalf("original stage contents not preserved: %v %v", items, e)
			}
			t.Logf("LR36INTEGRITY %s properly refused, prior run set intact", kind)
		})
	}
}
