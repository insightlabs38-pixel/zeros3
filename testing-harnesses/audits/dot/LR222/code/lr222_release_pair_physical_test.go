package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func lr222Read(t *testing.T, root, file, want string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(root, file))
	if e != nil {
		t.Fatal(e)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != want {
		t.Fatal("wrong release artifact", file, got, want)
	}
	return b
}
func lr222Recode(t *testing.T, b []byte, name string) []byte {
	t.Helper()
	r, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	base, e := io.ReadAll(io.LimitReader(r, 12<<20))
	if e != nil || len(base) == 12<<20 {
		t.Fatal("recode source bound", e)
	}
	return gf2GzipFixture(t, base, 6, 64<<10, name)
}
func TestLR222NaturalReleasePairs(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT to verified release archives")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		originalA := lr222Read(t, root, row.a, row.ha)
		originalB := lr222Read(t, root, row.b, row.hb)
		for _, recode := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/recode%t", row.name, recode), func(t *testing.T) {
				base, target := originalA, originalB
				if recode {
					base = lr222Recode(t, base, row.a)
					target = lr222Recode(t, target, row.b)
				}
				control := lr221DirectPair(t, base, target)
				components := map[[32]byte][]byte{}
				emit := func(b []byte) [32]byte { h := sha256.Sum256(b); components[h] = bytes.Clone(b); return h }
				fetch := func(h [32]byte) ([]byte, error) {
					if p, ok := components[h]; ok {
						return p, nil
					}
					return nil, fmt.Errorf("unlisted record")
				}
				var src []repMember
				for i := 0; i < len(base); {
					n := min(16<<10, len(base)-i)
					p := base[i : i+n]
					i += n
					src = append(src, repMember{Role: repStored, SHA: emit(p), Size: int64(len(p))})
				}
				recipe, members, stats, e := compileDeflateTranslation(context.Background(), base, target, "relative", src, emit)
				if e != nil {
					t.Fatalf("native compiler refused %s: %v", row.name, e)
				}
				plan, e := parseDeflateTranslate(recipe)
				if e != nil {
					t.Fatal(e)
				}
				preview := append(bytes.Clone(recipe[:5]), xdDeflate(lr214Encode(t, plan, lr214Layout{true, true}), packPriceLevel)...)
				pair := make([]lr220Packed, 2)
				for i, raw := range [][]byte{recipe, preview} {
					obj := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: members, Recipe: raw}
					encoded, e := obj.marshal()
					if e != nil {
						t.Fatal(e)
					}
					a := lr220Store(t, members, fetch, encoded, true)
					pair[i] = a
					record, e := a.get(a.id)
					if e != nil {
						t.Fatal(e)
					}
					rep, e := unmarshalRep(record, repProdLimits)
					if e != nil {
						t.Fatal(e)
					}
					repwire := rep.Recipe
					if i == 1 {
						src, e := xdInflate(repwire[5:], 4<<20)
						if e != nil {
							t.Fatal(e)
						}
						p, e := lr214Decode(src, rep.Members)
						if e != nil {
							t.Fatal(e)
						}
						j, e := json.Marshal(p)
						if e != nil {
							t.Fatal(e)
						}
						repwire = append(bytes.Clone(repwire[:5]), xdDeflate(j, packPriceLevel)...)
					}
					p, e := parseDeflateTranslate(repwire)
					if e != nil {
						t.Fatal(e)
					}
					for j := 0; j < 27; j++ {
						off, n := 0, len(target)
						if j != 0 {
							off = j * 6949 % len(target)
							n = min(4096, len(target)-off)
						}
						data, _, e := p.read(off, n, len(repwire), a.get)
						if e != nil || !bytes.Equal(data, target[off:off+n]) {
							t.Fatal("exact release read", j, e)
						}
					}
				}
				a, z := pair[0], pair[1]
				t.Logf("LR222 name=%s recode=%t base=%d target=%d frames=%d translated=%d directory=%d/%d pack=%d/%d allocated=%d/%d paired_cdc_pack=%d paired_cdc_allocated=%d",
					row.name, recode, len(base), len(target), len(plan.index.Frames), stats.PlannedBlocks, len(recipe), len(preview), a.pack, z.pack, a.alloc, z.alloc, control.pack, control.alloc)
			})
		}
	}
}
