//go:build linux

package main

import (
	"bytes"
	"io"
	"testing"
)

func TestLR30MixedConstruction(t *testing.T) {
	for _, name := range []string{"lua", "nginx", "zstd-src-fragment"} {
		t.Run(name, func(t *testing.T) {
			raw := lr29Load(t, name+".tar.zst")
			l := newAuthLab(t)
			l.put(name, raw)
			root, n, s := l.s.repConstructOptZstd(l.man(name), bytes.NewReader(raw), nil, 0, true, nil, nil, false, func(fi, bi int) bool { return (fi+bi)%7 == 0 })
			if s != nil {
				t.Fatal(s)
			}
			z, ok := seekOf(t, l.s, root).(*zsSeek)
			if !ok {
				t.Fatal("not native seek")
			}
			var m, e, r int
			for _, f := range z.s.Frames {
				for _, b := range f.Blocks {
					if b.Type == repZSBlockCompressed {
						if b.Model {
							m++
						} else {
							e++
						}
					}
				}
			}
			if m == 0 || e == 0 {
				t.Fatalf("not mixed: %d modeled, %d explicit", m, e)
			}
			for i := 1; i < len(z.segs)-1; i++ {
				seg := z.segs[i]
				if seg.block < 0 {
					continue
				}
				width := min(int64(4096), int64(len(raw))-seg.off)
				got, err := seekRead(t, l.s, root, seg.off, width)
				if err != nil || !bytes.Equal(got, raw[seg.off:seg.off+width]) {
					t.Fatalf("mixed range %d/%d: %v", seg.off, width, err)
				}
				r++
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			var out bytes.Buffer
			k, _, err := (&repEnv{Src: src, Limits: repProdLimits}).reconstruct(root.Rep, io.Writer(&out))
			if err != nil || k != int64(len(raw)) || !bytes.Equal(out.Bytes(), raw) {
				t.Fatalf("mixed whole: %v", err)
			}
			t.Logf("LR30MIX %s modeled=%d explicit=%d ranges=%d components=%d", name, m, e, r, n)
		})
	}
}
