package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func lr221DirectPair(t *testing.T, versions ...[]byte) lr220Packed {
	t.Helper()
	var members []repMember
	objects := map[[32]byte][]byte{}
	var meta []byte
	for _, data := range versions {
		meta = binary.AppendUvarint(meta, uint64(len(data)))
		for i := 0; i < len(data); {
			n := findCDCBoundary(data[i:], true)
			p := data[i : i+n]
			i += n
			id := sha256.Sum256(p)
			objects[id] = p
			members = append(members, repMember{Role: repStored, SHA: id, Size: int64(n)})
			meta = append(meta, id[:]...)
			meta = binary.AppendUvarint(meta, uint64(n))
		}
	}
	out := lr220Store(t, members, func(h [32]byte) ([]byte, error) { return objects[h], nil }, meta, true)
	var i int
	for _, data := range versions {
		var b bytes.Buffer
		for b.Len() < len(data) {
			p, e := out.get(members[i].SHA)
			if e != nil {
				t.Fatal(e)
			}
			i++
			b.Write(p)
		}
		if !bytes.Equal(b.Bytes(), data) {
			t.Fatal("paired baseline differs")
		}
	}
	return out
}
func TestLR221ArchivePairedPhysicalRecipe(t *testing.T) {
	for _, file := range []string{
		"testing-harnesses/deep-frontier/DF20/raw/logs.tar.gz",
		"testing-harnesses/deep-frontier/DF21/raw/life/lanes.tar.gz",
	} {
		t.Run(file, func(t *testing.T) {
			original, e := os.ReadFile(file)
			if e != nil {
				t.Fatal(e)
			}
			g, e := gzip.NewReader(bytes.NewReader(original))
			if e != nil {
				t.Fatal(e)
			}
			plain, e := io.ReadAll(io.LimitReader(g, 6<<20))
			if e != nil {
				t.Fatal(e)
			}
			if len(plain) < 32 || len(plain) == 6<<20 {
				t.Fatal("unexpected source size")
			}
			if e := g.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("LR221 authentic archive sha256=%x bytes=%d inflated=%d", sha256.Sum256(original), len(original), len(plain))
			tweaked := bytes.Clone(plain)
			for _, off := range []int{len(plain) / 7, len(plain) / 3, len(plain) * 5 / 7} {
				tweaked[off] ^= 1
			}
			for _, matched := range []bool{false, true} {
				base := original
				if matched {
					base = gf2GzipFixture(t, plain, 6, 64<<10, "base")
				}
				target := gf2GzipFixture(t, tweaked, 6, 64<<10, "target")
				control := lr221DirectPair(t, base, target)
				cache := map[[32]byte][]byte{}
				emit := func(b []byte) [32]byte { h := sha256.Sum256(b); cache[h] = bytes.Clone(b); return h }
				stored := func(h [32]byte) ([]byte, error) {
					if b, ok := cache[h]; ok {
						return b, nil
					}
					return nil, fmt.Errorf("unknown fixture")
				}
				var source []repMember
				for i := 0; i < len(base); {
					n := min(16<<10, len(base)-i)
					p := base[i : i+n]
					i += n
					source = append(source, repMember{Role: repStored, SHA: emit(p), Size: int64(len(p))})
				}
				rec, mem, stats, e := compileDeflateTranslation(context.Background(), base, target, "relative", source, emit)
				if e != nil {
					t.Fatal(e)
				}
				p, e := parseDeflateTranslate(rec)
				if e != nil {
					t.Fatal(e)
				}
				preview := append(bytes.Clone(rec[:5]), xdDeflate(lr214Encode(t, p, lr214Layout{true, true}), packPriceLevel)...)
				oldJSON, e := json.Marshal(p.index)
				if e != nil {
					t.Fatal(e)
				}
				compare := func(recipe []byte, compact bool) lr220Packed {
					rep := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: mem, Recipe: recipe}
					wire, e := rep.marshal()
					if e != nil {
						t.Fatal(e)
					}
					pack := lr220Store(t, mem, stored, wire, true)
					got, e := pack.get(pack.id)
					if e != nil {
						t.Fatal(e)
					}
					obj, e := unmarshalRep(got, repProdLimits)
					if e != nil {
						t.Fatal(e)
					}
					input := obj.Recipe
					if compact {
						plain, e := xdInflate(input[5:], 4<<20)
						if e != nil {
							t.Fatal(e)
						}
						decoded, e := lr214Decode(plain, obj.Members)
						if e != nil {
							t.Fatal(e)
						}
						json, e := json.Marshal(decoded)
						if e != nil || !bytes.Equal(json, oldJSON) {
							t.Fatal("native fields", e)
						}
						input = append(bytes.Clone(input[:5]), xdDeflate(json, packPriceLevel)...)
					}
					plan, e := parseDeflateTranslate(input)
					if e != nil {
						t.Fatal(e)
					}
					for i := 0; i < 21; i++ {
						off, n := 0, len(target)
						if i > 0 {
							off = i * 8927 % len(target)
							n = min(4096, len(target)-off)
						}
						data, _, e := plan.read(off, n, len(input), pack.get)
						if e != nil || !bytes.Equal(data, target[off:off+n]) {
							t.Fatal("pack reconstruction", i, e)
						}
					}
					return pack
				}
				before, after := compare(rec, false), compare(preview, true)
				t.Logf("LR221 matched=%t base=%d target=%d frames=%d translated=%d directory=%d/%d pack_bytes=%d/%d allocated=%d/%d paired_cdc_pack=%d paired_cdc_allocated=%d",
					matched, len(base), len(target), len(p.index.Frames), stats.PlannedBlocks, len(rec), len(preview), before.pack, after.pack, before.alloc, after.alloc, control.pack, control.alloc)
			}
		})
	}
}
