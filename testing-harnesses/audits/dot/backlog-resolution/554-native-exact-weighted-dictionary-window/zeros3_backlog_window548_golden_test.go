package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogWindow548Golden(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, f := range []struct {
		name  string
		paths []string
	}{{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}}, {"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}}, {"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}}} {
		t.Run(f.name, func(t *testing.T) {
			a, b, c := read(f.paths[0]), read(f.paths[1]), read(f.paths[2])
			x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			p := x.Match(c)
			y, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			q := y.Match(c)
			for _, reuse := range []bool{false, true} {
				ops := p
				if reuse {
					ops = compose536Refine(p, q, c, 1)
				} else {
					ops, _ = authRefine(p, y, 1)
				}
				srcs := []xdSrc{{sha256.Sum256(a), a}, {sha256.Sum256(b), b}}
				cfg := xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: true}
				at, cpu := time.Now(), compose536CPU()
				blob, _, _, e := xdEncodeFramed(srcs, xdFromDw(ops), c, sha256.Sum256(c), cfg.span, cfg.program, cfg)
				if e != nil {
					t.Fatal(e)
				}
				wall, spent := time.Since(at), compose536CPU()-cpu
				compose536Verify(t, blob, c, srcs)
				t.Logf("GOLDEN family=%s reused_pair_program=%v envelope=%d sha=%x total_cpu=%s total_wall=%s", f.name, reuse, len(blob), sha256.Sum256(blob), spent, wall)
			}
		})
	}
}
