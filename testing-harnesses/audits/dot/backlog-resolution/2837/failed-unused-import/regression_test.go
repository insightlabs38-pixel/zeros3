package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type unitIdentity2837 struct {
	raw, recipe [32]byte
	n           int64
}

func recipe2837(f *FileTreeFileReader, off, n int64) ([32]byte, error) {
	var result [32]byte
	if off < 0 || n < 0 || off > f.Info.Size || n > f.Info.Size-off {
		return result, fmt.Errorf("range")
	}
	s := f.r.st.s
	defer s.beginRead()()
	rows, e := f.r.st.view.extents(f.Info.Ino, off, off+n)
	if e != nil {
		return result, e
	}
	h := sha256.New()
	h.Write([]byte("ZSRCP1"))
	h.Write(binary.AppendUvarint(nil, uint64(n)))
	prev := off
	for _, row := range rows {
		lo, hi := max(off, row.start()), min(off+n, row.end)
		if hi <= lo || lo < prev {
			return result, fmt.Errorf("extent geometry")
		}
		h.Write(binary.AppendUvarint(nil, uint64(lo-off)))
		h.Write(binary.AppendUvarint(nil, uint64(hi-off)))
		var b []byte
		if row.flags == ftInline {
			if int64(len(row.data)) != row.n {
				return result, fmt.Errorf("inline extent")
			}
			b = append([]byte{ftInline}, row.data[lo-row.start():hi-row.start()]...)
		} else {
			clip := clipExt(row, lo, hi)
			if clip.flags == ftChunkOp {
				clip.flags = ftChunk
			}
			b = clip.encode()
		}
		h.Write(binary.AppendUvarint(nil, uint64(len(b))))
		h.Write(b)
		prev = hi
	}
	copy(result[:], h.Sum(nil))
	return result, nil
}
func TestBacklogNativeArrayRecipeFacts2837(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base := "/tmp/zs-resume/studies/1937/data"
	var previous map[string]unitIdentity2837
	known := map[[32]byte][32]byte{}
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit", "t5-shard-edit", "bert-gzip-big", "bert-shard-control", "llama-raw"} {
		r, e := s.ArrayImportDir(t.Context(), filepath.Join(base, name), "", "")
		must(e)
		check, e := s.ArrayCheck(r.Tree, r.Generation, "", false)
		must(e)
		if check.Damaged != 0 {
			t.Fatal("actual native data damage", name)
		}
		f, e := s.arrayOpen(r.Tree, r.Generation)
		must(e)
		a, e := f.array("")
		must(e)
		cells, e := f.cells(a)
		must(e)
		now := map[string]unitIdentity2837{}
		rawHit, recipeHit, overlapping := 0, 0, 0
		var rawRead, indexRead int64
		var recipeTime, rawTime time.Duration
		for _, c := range cells {
			x, e := f.open(a.fileOf(c))
			must(e)
			src, ok := x.(arrayTreeFile)
			if !ok {
				t.Fatal("native array source")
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
				meta, e := json.Marshal(struct {
					Type         string
					Chunk, Valid []int64
					Codecs       []any
					Fill         []byte
				}{a.dtype.name, cs, valid, ch.jsonOf(), a.fill})
				if e != nil {
					return e
				}
				at := time.Now()
				recipe, e := recipe2837(src.f, off, n)
				recipeTime += time.Since(at)
				if e != nil {
					return e
				}
				at = time.Now()
				b, e := src.readAt(off, n)
				if e != nil {
					return e
				}
				raw := sha256.Sum256(b)
				rawTime += time.Since(at)
				rawRead += n
				// Composite interpretation identity includes exact codec, dtype and valid edge.
				composite := func(v [32]byte) [32]byte {
					h := sha256.New()
					h.Write(binary.AppendUvarint(nil, uint64(len(meta))))
					h.Write(meta)
					h.Write(v[:])
					return [32]byte(h.Sum(nil))
				}
				x := unitIdentity2837{composite(raw), composite(recipe), n}
				if v, ok := known[x.recipe]; ok && v != x.raw {
					t.Fatal("false native recipe equality")
				}
				known[x.recipe] = x.raw
				coord := fmt.Sprint(origin)
				if _, ok := now[coord]; ok {
					t.Fatal("duplicate logical unit")
				}
				now[coord] = x
				if old, ok := previous[coord]; ok {
					overlapping++
					if old.raw == x.raw {
						rawHit++
					}
					if old.recipe == x.recipe {
						recipeHit++
						if old.raw != x.raw {
							t.Fatal("false same coordinate identity")
						}
					}
				}
				return nil
			}
			if a.chain.ab.shard == nil {
				must(unit(a.chain, a.chunk, origin, 0, src.size()))
				continue
			}
			sh := a.chain.ab.shard
			per := make([]int64, len(a.chunk))
			for i := range per {
				per[i] = a.chunk[i] / sh.inner[i]
			}
			var st arrayReadStats
			ix, e := a.readShardIndex(src, sh, per, &st)
			must(e)
			indexRead += st.Bytes
			must(arrayEach(per, func(j int64, ic []int64) error {
				if ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
					return nil
				}
				at := make([]int64, len(ic))
				for i := range ic {
					at[i] = origin[i] + ic[i]*sh.inner[i]
				}
				if ix[2*j] > uint64(src.size()) || ix[2*j+1] > uint64(src.size())-ix[2*j] {
					return fmt.Errorf("shard range")
				}
				return unit(sh.chain, sh.inner, at, int64(ix[2*j]), int64(ix[2*j+1]))
			}))
		}
		t.Logf("actual %s units=%d overlapping prior=%d raw identity hits=%d native extent recipe hits=%d proven raw logical bytes=%d shard index bytes=%d recipe=%s raw-read+SHA=%s", name, len(now), overlapping, rawHit, recipeHit, rawRead, indexRead, recipeTime, rawTime)
		if name == "t5-zstd-edit" && rawHit != 123 {
			t.Fatal("actual edit raw identity expectation", rawHit)
		}
		if name == "t5-shard-edit" && rawHit != 126 {
			t.Fatal("actual shard raw identity expectation", rawHit)
		}
		if name == "t5-shard-edit" {
			for k, v := range now {
				if prior := previous[k]; prior.raw != v.raw {
					t.Fatal("shard inner interpretation", k)
				}
			}
		}
		previous = now
		f.close()
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	// Canonical recipe describes encoded identity only, not present payload proof.
	if len(known) == 0 {
		t.Fatal("reference")
	}
}
