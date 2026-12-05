package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLR37NativePrepare(t *testing.T) {
	set := os.Getenv("LR37_NATIVE_SAVE")
	if set == "" {
		t.Skip("explicit fixture preparation")
	}
	for _, c := range lr37Cases {
		if !lr37NativeCase(c.name) {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			l := lr37Make(t, c)
			l.close()
			d := filepath.Join(set, c.name)
			mustOK(t, os.MkdirAll(d, 0700))
			mustOK(t, os.CopyFS(d, os.DirFS(l.dir)))
		})
	}
}
func lr37NativeCase(name string) bool {
	return name == "text-wide" || name == "binary-wide" || name == "ladder-wide"
}

func lr37NativeRead(t *testing.T, l *authLab) (string, []byte, []byte) {
	t.Helper()
	dir := filepath.Join(l.dir, rgPlanCacheDir)
	ent, err := os.ReadDir(dir)
	mustOK(t, err)
	pc := &rgPlanCache{dir: dir, used: map[string]bool{}}
	var p string
	var frame, raw []byte
	for _, e := range ent {
		if e.IsDir() {
			continue
		}
		file := filepath.Join(dir, e.Name())
		v, err := os.ReadFile(file)
		mustOK(t, err)
		if len(v) < 45 || v[4] != 'R' || string(v[:4]) != rgPlanCacheMagic {
			continue
		}
		k := [32]byte(v[5:37])
		if p != "" || e.Name() != hex.EncodeToString(k[:]) {
			t.Fatal("R file count or filename mismatch")
		}
		if _, ok := rgPlanCacheOpen(v, 'R', k); !ok {
			t.Fatal("invalid outer R CRC/identity")
		}
		p, frame, raw = file, v, pc.get('R', k)
	}
	if p == "" || raw == nil {
		t.Fatal("missing readable R frame")
	}
	return p, frame, raw
}

func TestLR37NativeReuse(t *testing.T) {
	set := os.Getenv("LR37_NATIVE_FIXTURE")
	if set == "" {
		t.Skip("explicit native fixture required")
	}
	mode := os.Getenv("LR37_NATIVE_MODE")
	for _, c := range lr37Cases {
		if !lr37NativeCase(c.name) {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(set, c.name))))
			l.open()
			defer l.close()
			pol := lr37Policy(c)
			plan := func() OptimizeReport { x, e := l.s.AuthorityOptimize(t.Context(), pol); mustOK(t, e); return x }
			norm := func(x OptimizeReport) []byte {
				b, e := json.Marshal([]any{x.Planned, x.Changes})
				mustOK(t, e)
				return b
			}
			p := norm(plan())
			path, frame, raw := lr37NativeRead(t, l)
			rows, ok := lr37Decode(raw)
			if !ok {
				t.Fatal("engine-native exact raw failed to decode")
			}
			old := lr37Old(rows)
			isScale := bytes.HasPrefix(raw, lr37Magic)
			expectScale := mode == "scale" && c.name != "binary-wide"
			if expectScale != isScale {
				t.Fatalf("want actual new format %v, observed %v", expectScale, isScale)
			}
			l.close()
			l.open()
			w := plan()
			if !bytes.Equal(p, norm(w)) || w.Reuse == nil || w.Reuse.ReadHits == 0 {
				t.Fatalf("native warm plan/hits mismatch %+v", w.Reuse)
			}
			t.Logf("LR37NATIVE family=%s rows=%d codec=%t frame=%d raw=%d old=%x changes=%d hits=%d plan=%x", c.name, len(rows), isScale, len(frame), len(raw), sha256.Sum256(old), len(w.Changes), w.Reuse.ReadHits, sha256.Sum256(p))
			if !isScale {
				return
			}
			l.close()
			legacy := lr37PackEntry(t, frame, old, 1)
			mustOK(t, os.WriteFile(path, legacy, 0600))
			l.open()
			z := plan()
			if !bytes.Equal(p, norm(z)) || z.Reuse == nil || z.Reuse.ReadHits != w.Reuse.ReadHits {
				t.Fatalf("the alternative reader did not accept exact legacy R data %+v", z.Reuse)
			}
			t.Logf("LR37LEGACY family=%s rows=%d hits=%d plan=%x", c.name, len(rows), z.Reuse.ReadHits, sha256.Sum256(p))
		})
	}
}

func BenchmarkLR37Load(b *testing.B) {
	for _, n := range []int{1024, 8192, rgReadTabMax} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			fixture := lr37Synthetic(n, "decimal")
			dir := b.TempDir()
			c := &rgPlanCache{dir: dir, start: time.Now(), budget: 1 << 31, used: map[string]bool{}}
			k := c.key('R', fmt.Appendf(nil, "%v|%d", rgModel{}, 0))
			c.put('R', k, fixture.old)
			if _, err := os.Stat(c.path(k)); err != nil {
				b.Fatal(err)
			}
			nodes := []*rgNode{{size: 16 << 10, live: true}}
			dep, ok := []int8{0}, []bool{true}
			sel := []int32{-1}
			b.ReportAllocs()
			for b.Loop() {
				c := &rgPlanCache{dir: dir, used: map[string]bool{}}
				g := &rgGraph{pc: c, nodes: nodes}
				e := &rgEval{g: g, dep: dep, depOK: ok, sel: sel}
				_, _, _, _ = g.readTab(e, 0, false)
				if g.rtab == nil || len(g.rtab.m) != n {
					b.Fatalf("R count did not load: %+v", g.rtab)
				}
			}
		})
	}
}

func TestLR37NativeEnvelope(t *testing.T) {
	for _, kind := range []string{"decimal", "repeat", "edge", "noisy"} {
		t.Run(kind, func(t *testing.T) {
			x := lr37Synthetic(640, kind)
			c := &rgPlanCache{dir: t.TempDir(), start: time.Now(), budget: 1 << 30, used: map[string]bool{}}
			k := c.key('R', []byte(kind))
			c.put('R', k, x.old)
			raw := c.get('R', k)
			rows, ok := lr37Decode(raw)
			if !ok || !bytes.Equal(lr37Old(rows), x.old) {
				t.Fatal("native wrapper changed an exact source byte")
			}
			frame, e := os.ReadFile(c.path(k))
			mustOK(t, e)
			legacy := lr37PackEntry(t, frame, x.old, 1)
			if len(frame) > len(legacy) {
				t.Fatal("native fallback increased the complete frame")
			}
			if len(raw) != len(x.old) && !bytes.HasPrefix(raw, lr37Magic) {
				t.Fatal("unrecognized compressed marker")
			}
			c.put('K', k, x.old)
			if b := c.get('K', k); !bytes.Equal(b, x.old) {
				t.Fatal("non-R cache kind changed")
			}
			t.Logf("LR37ENVELOPE family=%s old=%d actual=%d exact=%x", kind, len(legacy), len(frame), sha256.Sum256(x.old))
		})
	}
}
