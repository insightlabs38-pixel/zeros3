package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR38HeteroPrepare(t *testing.T) {
	dir := os.Getenv("LR38_DENSE_OUT")
	if dir == "" {
		t.Skip("explicit output root required")
	}
	l := newAuthLab(t)
	for f := 0; f < 18; f++ {
		shape := (f * 37) % 9
		n := (72 + shape*shape*7) << 10
		v := b5Text(uint64(38501+f), n)
		for i := 0; i < 9+(f%3); i++ {
			l.put(fmt.Sprintf("h%03d/version-%03d", f, i), v)
			v = b5Mutate(v, uint64(38600+f*20+i), 10+f)
			if i%3 == 0 {
				v = append(v, b5Text(uint64(39001+i+f*29), 1<<10)...)
			}
		}
	}
	l.reclaim()
	l.close()
	dest := filepath.Join(dir, "hetero-9")
	mustOK(t, os.MkdirAll(dest, 0700))
	mustOK(t, os.CopyFS(dest, os.DirFS(l.dir)))
}
