package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"syscall"
	"testing"
)

type lr220Packed struct {
	pack, alloc, rootStored int64
	records                 int
	get                     func([32]byte) ([]byte, error)
	id                      [32]byte
}

func lr220Store(t *testing.T, members []repMember, fetch func([32]byte) ([]byte, error), meta []byte, hot bool) lr220Packed {
	t.Helper()
	l := newAuthLab(t)
	b, e := l.s.newPackBuilder(tierHot, newCompressor(hot), len(members)+1)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	seen := map[[32]byte]bool{}
	id := gf2AddPackRecord(b, seen, meta)
	for _, m := range members {
		buf, e := fetch(m.SHA)
		if e != nil || int64(len(buf)) != m.Size || sha256.Sum256(buf) != m.SHA {
			t.Fatal("native component", e)
		}
		gf2AddPackRecord(b, seen, buf)
	}
	path, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("no physical filesystem allocation")
	}
	pub, e := l.s.publishPack(tierHot, path, entries)
	if e != nil {
		t.Fatal(e)
	}
	if e = checkPackRecords(pub.path); e != nil {
		t.Fatal("published pack check", e)
	}
	looked, e := l.s.casRead(id)
	if e != nil || !bytes.Equal(looked, meta) {
		t.Fatal("packed root not exact", e)
	}
	return lr220Packed{info.Size(), st.Blocks * 512, int64(entries[0].stored), len(entries), l.s.casRead, id}
}
func lr220Direct(t *testing.T, data []byte, compress bool) lr220Packed {
	t.Helper()
	var members []repMember
	meta := binary.AppendUvarint(nil, uint64(len(data)))
	objects := map[[32]byte][]byte{}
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
	out := lr220Store(t, members, func(h [32]byte) ([]byte, error) { return objects[h], nil }, meta, compress)
	var check bytes.Buffer
	for _, m := range members {
		p, e := out.get(m.SHA)
		if e != nil {
			t.Fatal(e)
		}
		check.Write(p)
	}
	if !bytes.Equal(check.Bytes(), data) {
		t.Fatal("native CDC body mismatch")
	}
	return out
}

func TestLR220PhysicalTranslationRecipeEconomics(t *testing.T) {
	p, raw, _, fetch := ma428Fixture(t, true)
	measure := func(t *testing.T, p *deflateTranslatePlan, data []byte, fetch func([32]byte) ([]byte, error)) {
		t.Helper()
		var members []repMember
		for i, h := range p.index.Sources {
			members = append(members, repMember{Role: repStored, SHA: h, Size: int64(p.index.SourceSizes[i])})
		}
		translated := 0
		for _, f := range p.index.Frames {
			b, e := fetch(f.Program)
			if e != nil {
				t.Fatal(e)
			}
			members = append(members, repMember{Role: repStored, SHA: f.Program, Size: int64(len(b))})
			if !f.Raw {
				translated++
			}
		}
		plain, e := json.Marshal(p.index)
		if e != nil {
			t.Fatal(e)
		}
		original := append(binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset)), p.mode)
		original = append(original, xdDeflate(plain, packPriceLevel)...)
		candidate := append(binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset)), p.mode)
		candidate = append(candidate, xdDeflate(lr214Encode(t, p, lr214Layout{true, true}), packPriceLevel)...)
		rawMeta := func(recipe []byte) []byte {
			r := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(data)), Members: members, Recipe: recipe}
			b, e := r.marshal()
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
		for _, compress := range []bool{false, true} {
			direct := lr220Direct(t, data, compress)
			a := lr220Store(t, members, fetch, rawMeta(original), compress)
			z := lr220Store(t, members, fetch, rawMeta(candidate), compress)
			for j, s := range []lr220Packed{a, z} {
				bound, e := s.get(s.id)
				if e != nil {
					t.Fatal(e)
				}
				obj, e := unmarshalRep(bound, repProdLimits)
				if e != nil {
					t.Fatal(e)
				}
				w := obj.Recipe
				if j == 1 {
					idx, e := xdInflate(w[5:], 4<<20)
					if e != nil {
						t.Fatal(e)
					}
					m, e := lr214Decode(idx, obj.Members)
					if e != nil {
						t.Fatal(e)
					}
					b, e := json.Marshal(m)
					if e != nil || !bytes.Equal(b, plain) {
						t.Fatal("compact reconstruction", e)
					}
					w = append(bytes.Clone(w[:5]), xdDeflate(b, packPriceLevel)...)
				}
				v, e := parseDeflateTranslate(w)
				if e != nil {
					t.Fatal(e)
				}
				for i := 0; i < 22; i++ {
					off, n := 0, len(data)
					if i > 0 {
						off = i * 7937 % len(data)
						n = min(4096, len(data)-off)
					}
					got, _, e := v.read(off, n, len(w), s.get)
					if e != nil || !bytes.Equal(got, data[off:off+n]) {
						t.Fatal(j, i, e)
					}
				}
			}
			if a.records != z.records {
				t.Fatal("different pack records", a.records, z.records)
			}
			t.Logf("LR220 compress=%t frames=%d translated=%d exact_records=%d recipe_bytes=%d/%d root_stored=%d/%d pack=%d/%d allocated=%d/%d target_only_pack=%d target_only_allocated=%d",
				compress, len(p.index.Frames), translated, a.records, len(original), len(candidate), a.rootStored, z.rootStored, a.pack, z.pack, a.alloc, z.alloc, direct.pack, direct.alloc)
		}
	}
	t.Run("flush-random", func(t *testing.T) { measure(t, p, raw, fetch) })
	seed := gf2TarFixture(t, false)
	for _, lane := range []string{"direct", "token-copy", "relative"} {
		t.Run(lane, func(t *testing.T) {
			edited := bytes.Clone(seed)
			edited[len(seed)/2] ^= 1
			source := gf2GzipFixture(t, seed, 6, 16<<10, "base")
			target := gf2GzipFixture(t, edited, 6, 16<<10, "target")
			objs := map[[32]byte][]byte{}
			emit := func(b []byte) [32]byte { h := sha256.Sum256(b); objs[h] = bytes.Clone(b); return h }
			w, _, _, e := compileDeflateTranslation(context.Background(), source, target, lane, []repMember{{Role: repStored, SHA: emit(source), Size: int64(len(source))}}, emit)
			if e != nil {
				t.Fatal(e)
			}
			p, e := parseDeflateTranslate(w)
			if e != nil {
				t.Fatal(e)
			}
			measure(t, p, target, func(h [32]byte) ([]byte, error) {
				b, ok := objs[h]
				if !ok {
					return nil, fmt.Errorf("missing component")
				}
				return b, nil
			})
		})
	}
}
