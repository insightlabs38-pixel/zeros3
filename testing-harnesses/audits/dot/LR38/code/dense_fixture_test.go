package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Explicit base-major positive control. Different keys within a family let region
// discovery return more than the ordinary four encodes; this exercises DF28 verification.
func TestLR38DensePrepare(t *testing.T) {
	dir := os.Getenv("LR38_DENSE_OUT")
	if dir == "" {
		t.Skip("explicit output root required")
	}
	l := newAuthLab(t)
	for f := 0; f < 24; f++ {
		v := b5Text(uint64(38001+f), 96<<10)
		for i := 0; i < 9; i++ {
			l.put(fmt.Sprintf("g%03d/version-%03d", f, i), v)
			v = b5Mutate(v, uint64(38200+f*20+i), 6)
		}
	}
	l.reclaim()
	l.close()
	dest := filepath.Join(dir, "dense-9")
	mustOK(t, os.MkdirAll(dest, 0700))
	mustOK(t, os.CopyFS(dest, os.DirFS(l.dir)))
}
