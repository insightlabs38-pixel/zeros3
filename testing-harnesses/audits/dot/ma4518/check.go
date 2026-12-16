package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type metric4518 struct {
	ma4494Raw
	meta                                           map[[32]byte]bool
	recipeBytes, recipeCalls, dataBytes, dataCalls int64
}

func (s *metric4518) ReadAt(i [32]byte, b []byte, o int64) (int, error) {
	n, e := s.ma4494Raw.ReadAt(i, b, o)
	if s.meta[i] {
		s.recipeBytes += int64(n)
		s.recipeCalls++
	} else {
		s.dataBytes += int64(n)
		s.dataCalls++
	}
	return n, e
}
func (s *metric4518) reset() { s.recipeBytes = 0; s.recipeCalls = 0; s.dataBytes = 0; s.dataCalls = 0 }

func TestMA4518BoundedRecipeTree(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4518_FIXTURE"), "append-tail.vortex"))
	ok4494(t, e)
	seg, e := vx4514Locator(bytes.NewReader(raw), int64(len(raw)))
	ok4494(t, e)
	type leaf struct {
		b []byte
		m repMember
	}
	var leaves []leaf
	add := func(a, z int64) {
		if z > a {
			b := raw[a:z]
			leaves = append(leaves, leaf{b, repMember{Role: repStored, SHA: sha256.Sum256(b), Size: z - a}})
		}
	}
	var last int64
	for _, x := range seg {
		add(last, x.Lo)
		for i := x.Lo; i < x.Hi; i += 1024 {
			add(i, min(i+1024, x.Hi))
		}
		last = x.Hi
	}
	add(last, int64(len(raw)))
	if len(leaves) < 7000 {
		t.Fatal("expected dense roster", len(leaves))
	}
	for _, g := range []int{0, 256, 1024} {
		t.Run(fmt.Sprint(g), func(t *testing.T) {
			src := &metric4518{ma4494Raw: ma4494Raw{bodies: map[[32]byte][]byte{}}, meta: map[[32]byte]bool{}}
			save := func(p *repObject) [32]byte {
				w, e := p.marshal()
				ok4494(t, e)
				h := sha256.Sum256(w)
				src.meta[h] = true
				src.bodies[h] = w
				return h
			}
			for _, p := range leaves {
				src.bodies[p.m.SHA] = p.b
			}
			root := &repObject{Kind: repKindConcat, Size: int64(len(raw))}
			if g == 0 {
				for _, l := range leaves {
					root.Members = append(root.Members, l.m)
				}
			} else {
				off := int64(0)
				for i := 0; i < len(leaves); i += g {
					child := &repObject{Kind: repKindConcat}
					for _, l := range leaves[i:min(i+g, len(leaves))] {
						child.Members = append(child.Members, l.m)
						child.Size += l.m.Size
					}
					if off+child.Size > int64(len(raw)) {
						t.Fatal("child extent")
					}
					childID := save(child)
					h := sha256.Sum256(raw[off : off+child.Size])
					off += child.Size
					root.Members = append(root.Members, repMember{Role: repDerived, SHA: h, Size: child.Size, Child: childID})
				}
				if off != int64(len(raw)) {
					t.Fatal("tree coverage")
				}
			}
			rootID := save(root)
			var wire int
			for h := range src.meta {
				wire += len(src.bodies[h])
			}
			for _, cacheSize := range []int64{0, 1 << 20, 16 << 20} {
				e := &repEnv{Src: src, Limits: repProdLimits}
				if cacheSize != 0 {
					e.Cache = newRepReadCache(cacheSize)
				}
				for pass := 0; pass < 2; pass++ {
					src.reset()
					for i := 0; i < 16; i++ {
						x := seg[i*len(seg)/16]
						a, n := x.Lo, min(int64(64), x.Hi-x.Lo)
						c, err := e.open(rootID)
						ok4494(t, err)
						produce, err := repRangeReader(c, a, n)
						ok4494(t, err)
						if produce == nil {
							t.Fatal("tree range had no native route", g, a, n)
						}
						var out bytes.Buffer
						ok4494(t, produce(&out))
						if !bytes.Equal(out.Bytes(), raw[a:a+n]) {
							t.Fatal("range bytes differ", g, a, n)
						}
					}
					t.Logf("MA4518 group=%d cache=%d pass=%d wire=%d recipe=%d/%d data=%d/%d", g, cacheSize, pass, wire, src.recipeBytes, src.recipeCalls, src.dataBytes, src.dataCalls)
				}
				var out bytes.Buffer
				n, h, err := e.reconstruct(rootID, &out)
				ok4494(t, err)
				if n != int64(len(raw)) || h != sha256.Sum256(raw) || !bytes.Equal(out.Bytes(), raw) {
					t.Fatal("whole bytes differ", g)
				}
			}
		})
	}
}
