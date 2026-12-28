package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Exact content recipe plus current native verified cache eligibility. Woven
// extents deliberately remain ineligible in this reference.
func recipeGate2840(f *FileTreeFileReader, off, n int64) ([32]byte, bool, error) {
	var result [32]byte
	s := f.r.st.s
	defer s.beginRead()()
	rows, e := f.r.st.view.extents(f.Info.Ino, off, off+n)
	if e != nil {
		return result, false, e
	}
	h := sha256.New()
	h.Write([]byte("ZSAF1"))
	h.Write(binary.AppendUvarint(nil, uint64(n)))
	eligible := true
	prev := off
	seen := map[[32]byte]int64{}
	for _, row := range rows {
		lo, hi := max(off, row.start()), min(off+n, row.end)
		if hi <= lo || lo < prev {
			return result, false, fmt.Errorf("extent geometry")
		}
		h.Write(binary.AppendUvarint(nil, uint64(lo-off)))
		h.Write(binary.AppendUvarint(nil, uint64(hi-off)))
		var b []byte
		if row.flags == ftInline {
			if int64(len(row.data)) != row.n {
				return result, false, fmt.Errorf("inline extent")
			}
			b = append([]byte{ftInline}, row.data[lo-row.start():hi-row.start()]...)
		} else {
			clip := clipExt(row, lo, hi)
			if clip.flags == ftChunkOp {
				clip.flags = ftChunk
			}
			b = clip.encode()
			if clip.flags == ftWoven {
				eligible = false
			} else {
				if old, ok := seen[clip.sum]; ok {
					if old != clip.clen {
						return result, false, fmt.Errorf("conflicting chunk length")
					}
				} else {
					seen[clip.sum] = clip.clen
					data, ok := s.ccache.get(&clip.sum)
					if !ok || int64(len(data)) != clip.clen || s.chunkRetired(clip.sum) {
						eligible = false
					}
				}
			}
		}
		h.Write(binary.AppendUvarint(nil, uint64(len(b))))
		h.Write(b)
		prev = hi
	}
	copy(result[:], h.Sum(nil))
	return result, eligible, nil
}

func mergeFacts2840(a, b *arrayFactsAccum) error {
	x, y := &a.out, &b.out
	if y.Finite > 0 {
		if x.Finite == 0 || b.minOrder < a.minOrder {
			a.minOrder, a.minRaw = b.minOrder, b.minRaw
		}
		if x.Finite == 0 || b.maxOrder > a.maxOrder {
			a.maxOrder, a.maxRaw = b.maxOrder, b.maxRaw
		}
	}
	x.Elements += y.Elements
	x.Finite += y.Finite
	x.NaN += y.NaN
	x.PositiveInf += y.PositiveInf
	x.NegativeInf += y.NegativeInf
	x.PositiveZero += y.PositiveZero
	x.NegativeZero += y.NegativeZero
	for i, w := range b.buckets {
		var c uint64
		for j := range w {
			a.buckets[i][j], c = bits.Add64(a.buckets[i][j], w[j], c)
		}
		if c != 0 {
			return fmt.Errorf("reference coefficient overflow")
		}
	}
	return nil
}

type factsRefStats2840 struct {
	hits, recipeHits, units int
	read, saved, index      int64
}

func scanFacts2840(s *Store, tree string, gen uint64, cache map[[32]byte]*arrayFactsAccum) (ArrayNumericFacts, factsRefStats2840, error) {
	var stats factsRefStats2840
	f, e := s.arrayOpen(tree, gen)
	if e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	defer f.close()
	a, e := f.array("")
	if e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	acc, e := newArrayFactsAccum(a.dtype)
	if e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	cells, e := f.cells(a)
	if e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	var covered uint64
	for _, c := range cells {
		p, e := f.open(a.fileOf(c))
		if e != nil {
			return ArrayNumericFacts{}, stats, e
		}
		src, ok := p.(arrayTreeFile)
		if !ok {
			return ArrayNumericFacts{}, stats, fmt.Errorf("native file source")
		}
		origin := arrayOrigin(c, a.chunk)
		unit := func(ch *arrayChain, cs, origin []int64, off, n int64) error {
			valid := make([]int64, len(cs))
			for i := range cs {
				valid[i] = min(cs[i], a.shape[i]-origin[i])
				if valid[i] <= 0 {
					return nil
				}
			}
			keyMeta, e := json.Marshal(struct {
				Type         string
				Chunk, Valid []int64
				Codecs       []any
				Fill         []byte
			}{a.dtype.name, cs, valid, ch.jsonOf(), a.fill})
			if e != nil {
				return e
			}
			recipe, eligible, e := recipeGate2840(src.f, off, n)
			if e != nil {
				return e
			}
			h := sha256.New()
			h.Write(binary.AppendUvarint(nil, uint64(len(keyMeta))))
			h.Write(keyMeta)
			h.Write(recipe[:])
			key := [32]byte(h.Sum(nil))
			x := cache[key]
			if x != nil {
				stats.recipeHits++
			}
			if x != nil && eligible {
				stats.hits++
				stats.saved += n
			} else {
				raw, e := src.readAt(off, n)
				if e != nil {
					return e
				}
				stats.read += n
				values, e := ch.decode(raw, cs, a.dtype)
				if e != nil {
					return e
				}
				x, e = newArrayFactsAccum(a.dtype)
				if e != nil {
					return e
				}
				e = arrayEach(valid, func(_ int64, q []int64) error {
					pos := int64(0)
					for i := range q {
						pos = pos*cs[i] + q[i]
					}
					b := values[pos*int64(a.dtype.size) : (pos+1)*int64(a.dtype.size)]
					return x.add(arrayFactsBits(b), 1)
				})
				if e != nil {
					return e
				}
				cache[key] = x
			}
			stats.units++
			covered += uint64(arrayProd(valid))
			return mergeFacts2840(acc, x)
		}
		if a.chain.ab.shard == nil {
			if e = unit(a.chain, a.chunk, origin, 0, src.size()); e != nil {
				return ArrayNumericFacts{}, stats, e
			}
			continue
		}
		sh := a.chain.ab.shard
		per := make([]int64, len(a.chunk))
		for i := range per {
			per[i] = a.chunk[i] / sh.inner[i]
		}
		var st arrayReadStats
		ix, e := a.readShardIndex(src, sh, per, &st)
		if e != nil {
			return ArrayNumericFacts{}, stats, e
		}
		stats.index += st.Bytes
		e = arrayEach(per, func(j int64, ic []int64) error {
			if ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
				return nil
			}
			if ix[2*j] > uint64(src.size()) || ix[2*j+1] > uint64(src.size())-ix[2*j] {
				return fmt.Errorf("shard range")
			}
			at := make([]int64, len(ic))
			for i := range ic {
				at[i] = origin[i] + ic[i]*sh.inner[i]
			}
			return unit(sh.chain, sh.inner, at, int64(ix[2*j]), int64(ix[2*j+1]))
		})
		if e != nil {
			return ArrayNumericFacts{}, stats, e
		}
	}
	total, e := arrayFactsCount(a.shape)
	if e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	if covered > total {
		return ArrayNumericFacts{}, stats, fmt.Errorf("logical coverage")
	}
	if e = acc.add(arrayFactsBits(a.fill), total-covered); e != nil {
		return ArrayNumericFacts{}, stats, e
	}
	return acc.finish(), stats, nil
}

func TestBacklogVerifiedWarmArrayFacts2840(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type root struct {
		tree string
		gen  uint64
		want ArrayNumericFacts
	}
	roots := map[string]root{}
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit", "t5-shard-edit"} {
		r, e := s.ArrayImportDir(t.Context(), filepath.Join("/tmp/zs-resume/studies/1937/data", name), "", "")
		must(e)
		want, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", "")
		must(e)
		roots[name] = root{r.Tree, r.Generation, want.ArrayNumericFacts}
	}
	s.purgeServingCaches()
	cache := map[[32]byte]*arrayFactsAccum{}
	for _, p := range []struct {
		phase, name string
		purge       bool
	}{{"cold", "t5-zstd-base", false}, {"repeat", "t5-zstd-base", false}, {"warm", "t5-zstd-base", false}, {"edit", "t5-zstd-edit", false}, {"edit-repeat", "t5-zstd-edit", false}, {"shard", "t5-shard-edit", false}, {"purge-shard", "t5-shard-edit", true}} {
		if p.purge {
			s.purgeServingCaches()
		}
		r := roots[p.name]
		at := time.Now()
		got, st, e := scanFacts2840(s, r.tree, r.gen, cache)
		must(e)
		if !reflect.DeepEqual(got, r.want) {
			t.Fatalf("exact native facts %s got=%+v want=%+v", p.phase, got, r.want)
		}
		if p.phase == "cold" && st.hits != 0 {
			t.Fatal("cold fact hit")
		}
		t.Logf("actual %s units=%d recipe candidates=%d verified warm hits=%d raw logical read=%d avoided=%d index=%d wall=%s bounded proof via current native cache", p.phase, st.units, st.recipeHits, st.hits, st.read, st.saved, st.index, time.Since(at))
		if p.phase == "purge-shard" && st.hits == st.units {
			t.Fatal("native purge did not invalidate fact eligibility")
		}
	}
}
