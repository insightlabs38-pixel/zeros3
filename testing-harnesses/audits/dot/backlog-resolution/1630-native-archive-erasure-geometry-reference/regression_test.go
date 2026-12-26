package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogArchiveGeometry1630(t *testing.T) {
	dir := t.TempDir()
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	input := src[:1<<20]
	p := filepath.Join(dir, "source.bin")
	if e = os.WriteFile(p, input, 0600); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	st, e := protectFile(p, 16, 2, filepath.Join(dir, "recovery.zps"), nil, false)
	if e != nil {
		t.Fatal(e)
	}
	g := recoveryGeom(int64(len(input)), 16, 2)
	if g.slice != 4096 || g.colLen() != 64<<10 || len(st.Files) != 1 {
		t.Fatal("actual archive geometry", g, st)
	}
	t.Logf("archive1630 bytes=%d parity_payload=%d actual_recovery_wire=%d slice=%d encode_ns=%d sha=%x", len(input), g.payload(g.k, g.m), st.Written, g.slice, time.Since(start).Nanoseconds(), sha256.Sum256(input))
	casesRaw, e := os.ReadFile("/tmp/zs-resume/studies/1630/data-loss.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases map[string][]int
	if e = json.Unmarshal(casesRaw, &cases); e != nil {
		t.Fatal(e)
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		lost := cases[name]
		b := bytes.Clone(input)
		counts := map[int]int{}
		can := true
		for _, page := range lost {
			if page < 0 || page >= 256 {
				t.Fatal("fixture geometry")
			}
			counts[page%16]++
			if counts[page%16] > 2 {
				can = false
			}
			// Direct modification of disposable owned copy only.
			for i := page * 4096; i < (page+1)*4096; i++ {
				b[i] ^= 0xff
			}
		}
		damaged := filepath.Join(dir, name+".bin")
		if e = os.WriteFile(damaged, b, 0600); e != nil {
			t.Fatal(e)
		}
		out := filepath.Join(dir, name+".out")
		t0 := time.Now()
		r, e := recoverFile([]string{damaged}, st.Files, out)
		if (e == nil) != can {
			t.Fatal("native row-model mismatch", name, can, e)
		}
		if can {
			q, e := os.ReadFile(out)
			if e != nil || !bytes.Equal(q, input) {
				t.Fatal("exact original", name, e)
			}
		} else if _, e = os.Stat(out); !os.IsNotExist(e) {
			t.Fatal("failure installed output", name, e)
		}
		t.Logf("archive1630 %s erasures=%d native_exact=%t recovered_slices=%d damaged=%d elapsed_ns=%d", name, len(lost), can, r.Rebuilt, r.Damaged, time.Since(t0).Nanoseconds())
	}
	if st.SHA256 != fmt.Sprintf("%x", sha256.Sum256(input)) {
		t.Fatal("original identity")
	}
}
