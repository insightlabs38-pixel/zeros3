package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMA3854ExceptionWindow(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "compile"))
	mustOK(t, e)
	pe := b9GoBinaries(t)["windows"][0]
	for _, f := range []struct {
		name string
		raw  []byte
	}{{"compiler", raw}, {"windows", pe}} {
		t.Run(f.name, func(t *testing.T) {
			im, e := exeParse(f.raw)
			mustOK(t, e)
			data := bytes.Clone(f.raw)
			t0, e := exeNormalize(data, im)
			mustOK(t, e)
			wire := t0.marshal()
			tab, e := exeParseTables(wire, int64(len(data)))
			mustOK(t, e)
			tab.hashes, tab.units, e = exeParseUnits(exeUnitTable(im.units))
			mustOK(t, e)
			hint := tab.exceptionOffsets
			if len(tab.except) == 0 || len(hint) != len(tab.except) || cap(hint) > 16 {
				t.Fatal("native tiny exception map missing")
			}
			for _, p := range hint {
				if !tab.except[p] {
					t.Fatal("hint differs from old map")
				}
			}
			if !bytes.Equal(tab.marshal(), wire) {
				t.Fatal("serving-only hint changed persisted table")
			}
			coverage := 0
			for k, q := range tab.regions {
				if !q.code || q.size < 8192 {
					continue
				}
				coverage++
				checks := [][2]int64{{0, q.size}}
				for j := range 32 {
					p := (int64(j) * 191483) % (q.size - 4096)
					checks = append(checks, [2]int64{p, p + 4096})
				}
				for _, active := range []bool{true, false} {
					tab.exceptionOffsets = hint
					if !active {
						tab.exceptionOffsets = nil
					}
					for _, r := range checks {
						var out bytes.Buffer
						mustOK(t, tab.readRegion(k, bytes.NewReader(data), r[0], r[1], &out))
						if !bytes.Equal(out.Bytes(), f.raw[q.off+r[0]:q.off+r[1]]) {
							t.Fatal("valid hinted/fallback replay differs")
						}
					}
				}
			}
			if coverage == 0 {
				t.Fatal("no qualifying native code region")
			}
			t.Logf("MA3854 exact: %s native code and persisted bytes with active and unavailable window hint", f.name)
		})
	}
}
