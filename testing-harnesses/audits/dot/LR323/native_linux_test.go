package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLR323TwoLevelLZRC(t *testing.T) {
	dir := os.Getenv("LR323_INPUT")
	if dir == "" {
		t.Skip("bounded source families only")
	}
	type group struct {
		Component string
		Roots     []int
	}
	type choice struct {
		Name, Common string
		Groups       []group
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	src := strings.TrimSpace(string(read(filepath.Join(dir, "source.txt"))))
	var lanes []choice
	must(json.Unmarshal(read(filepath.Join(dir, "manifest.json")), &lanes))
	code := func(b, dict []byte) int {
		if len(b) == 0 {
			return 0
		}
		z := xdLZRCPayload(b, dict, 1<<30)
		if z == nil || len(z) >= len(b)+4 {
			return len(b) + 4
		}
		x, e := xdLZRCDecode(z, dict, int64(len(b)))
		must(e)
		if !bytes.Equal(x, b) {
			t.Fatal("candidate text differs")
		}
		return len(z)
	}
	for _, l := range lanes {
		core := read(filepath.Join(dir, l.Common))
		cc := code(core, nil)
		var full, survivor, n, deps, maxRaw, cold, components, survivorComponents int
		coreUse, coreKeep := false, false
		for _, g := range l.Groups {
			tail := read(filepath.Join(dir, g.Component))
			both := append(bytes.Clone(core), tail...)
			if len(both) > 16384 {
				t.Fatal("per-read shared-state ceiling")
			}
			tc := code(tail, nil)
			tailUse, tailKeep := false, false
			for _, i := range g.Roots {
				d := read(filepath.Join(src, "roots", strconv.Itoa(i)))
				out, which := code(d, nil), 0
				if len(core) > 0 {
					if x := code(d, core) + 12; x < out {
						out, which = x, 1
					}
				}
				if len(tail) > 0 {
					if x := code(d, tail) + 12; x < out {
						out, which = x, 2
					}
				}
				if len(core) > 0 && len(tail) > 0 {
					if x := code(d, both) + 20; x < out {
						out, which = x, 3
					}
				}
				n++
				if which != 0 {
					deps++
				}
				needed, readCost := 0, out
				if which&1 != 0 {
					coreUse = true
					coreKeep = coreKeep || i%3 != 0
					needed += len(core)
					readCost += cc
				}
				if which&2 != 0 {
					tailUse = true
					tailKeep = tailKeep || i%3 != 0
					needed += len(tail)
					readCost += tc
				}
				maxRaw = max(maxRaw, needed)
				cold = max(cold, readCost)
				full += out
				if i%3 != 0 {
					survivor += out
				}
			}
			if tailUse {
				components += tc + 64
			}
			if tailKeep {
				survivorComponents += tc + 64
			}
		}
		if coreUse {
			components += cc + 64
		}
		if coreKeep {
			survivorComponents += cc + 64
		}
		t.Logf("LR323 lane=%s roots=%d dependent=%d full=%d component=%d maxRaw=%d cold=%d survivor=%d pinned=%d exact=true", l.Name, n, deps, full+components, components, maxRaw, cold, survivor+survivorComponents, survivorComponents)
	}
}
