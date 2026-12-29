package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type alpChoice3739 struct {
	lane             string
	id               [32]byte
	recipe, research bool
	pieces           map[[32]byte][]byte
}
type alpSource3739 struct {
	file, sha string
	raw       []byte
}

func TestBacklogALPMarginalPack3739(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3188/out/result.json")
	must(e)
	var manifest struct{ Sources []struct{ File, SHA string } }
	must(json.Unmarshal(b, &manifest))
	src := []alpSource3739{{file: "/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet", sha: "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0"}}
	for _, x := range manifest.Sources {
		src = append(src, alpSource3739{file: filepath.Join("/workspace/scratch/59970b1bf780/zs-alp-holdout3188", x.File), sha: x.SHA})
	}
	if len(src) != 4 {
		t.Fatal("actual four sources")
	}
	choices := make([][]alpChoice3739, len(src))
	start := time.Now()
	for i, x := range src {
		raw, e := os.ReadFile(x.file)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != x.sha {
			t.Fatal("source SHA")
		}
		src[i].raw = raw
		id := sha256.Sum256(raw)
		choices[i] = append(choices[i], alpChoice3739{lane: "raw", id: id, pieces: map[[32]byte][]byte{id: raw}})
		for _, research := range []bool{false, true} {
			pieces := map[[32]byte][]byte{}
			recipe, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: repPQLimits{alpResearch: research}}, func(_ string, id repPQID, p []byte) error {
				if sha256.Sum256(p) != id {
					return errRepCorrupt
				}
				if v, ok := pieces[id]; ok && !bytes.Equal(v, p) {
					return errRepCorrupt
				}
				pieces[id] = bytes.Clone(p)
				return nil
			})
			if errors.Is(e, repPQErrUnsupported) && !research {
				continue
			}
			must(e)
			// Only records named by the exact parsed recipe are charged
			// to the retained union; provisional emission is reported separately.
			parsed, e := repPQParseRecipe(recipe, repPQLimits{alpResearch: research})
			must(e)
			staged := len(pieces)
			var stagedBytes int64
			for _, b := range pieces {
				stagedBytes += int64(len(b))
			}
			retained := map[[32]byte][]byte{}
			for _, id := range parsed.Digests {
				b, ok := pieces[id]
				if !ok {
					t.Fatal("missing exact referenced component")
				}
				retained[id] = b
			}
			// The top-level parsed digest list is not a transitive closure of
            // research page recipes. Observe exact verified full and selected
            // replay against staged immutable records before pricing anything.
            // Preserve explicit top-level references and add every actual
            // decoder dependency; any missing staged dependency is refusal.
            get := func(id repPQID)([]byte,error){
                b,ok:=pieces[id];if !ok||sha256.Sum256(b)!=id{return nil,errRepCorrupt}
                retained[id]=b;return b,nil
            }
            var complete bytes.Buffer
            lim:=repPQLimits{alpResearch:research}
            must(repPQDecode(&complete,recipe,get,lim))
            if !bytes.Equal(complete.Bytes(),raw){t.Fatal("verified closure full source")}
            for _,off:=range []int64{0,int64(len(raw)/2),int64(len(raw)-97)}{
                var selected bytes.Buffer
                _,e:=repPQDecodeRange(&selected,recipe,get,off,97,lim);must(e)
                if !bytes.Equal(selected.Bytes(),raw[off:off+97]){t.Fatal("verified closure selected source")}
            }
            id := sha256.Sum256(recipe)
			retained[id] = bytes.Clone(recipe)
			var retainedBytes int64
			for _, b := range retained {
				retainedBytes += int64(len(b))
			}
			t.Logf("actual %s research=%v staged=%d/%d retained including recipe=%d/%d", filepath.Base(x.file), research, staged, stagedBytes, len(retained), retainedBytes)
			lane := "incumbent"
			if research {
				lane = "research"
			}
			choices[i] = append(choices[i], alpChoice3739{lane: lane, id: id, recipe: true, research: research, pieces: retained})
		}
	}
	prepare := time.Since(start)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	v2 := s.packFormatV2()
	must(s.Close())
	// Same native compressor and format as3674. Price all unique immutable components
	// including record and index overhead; fixed header/footer are charged once.
	comp := newCompressor(true)
	costs := map[[32]byte]int64{}
	all := map[[32]byte][]byte{}
	timePrice := time.Now()
	for _, group := range choices {
		for _, c := range group {
			for id, p := range c.pieces {
				if old, ok := all[id]; ok {
					if !bytes.Equal(old, p) {
						t.Fatal("identity mismatch")
					}
					continue
				}
				all[id] = p
				enc, _ := comp.encode(p)
				costs[id] = int64(len(enc)) + packRecHdr(v2) + packIndexEntrySize
			}
		}
	}
	priceTime := time.Since(timePrice)
	estimate := func(sel []int, subset []int) (int64, map[[32]byte]bool) {
		seen := map[[32]byte]bool{}
		total := int64(packHeaderSize + packFooterSize)
		for i, j := range subset {
			for h := range choices[j][sel[i]].pieces {
				if !seen[h] {
					seen[h] = true
					total += costs[h]
				}
			}
		}
		return total, seen
	}
	opt := func(subset []int) ([]int, int64) {
		best := int64(1 << 62)
		var bestSel []int
		sel := make([]int, len(subset))
		var walk func(int)
		walk = func(at int) {
			if at == len(sel) {
				n, _ := estimate(sel, subset)
				if n < best {
					best = n
					bestSel = append([]int(nil), sel...)
				}
				return
			}
			for j := range choices[subset[at]] {
				sel[at] = j
				walk(at + 1)
			}
		}
		walk(0)
		return bestSel, best
	}
	greedy := func(subset []int, order []int) []int {
		sel := make([]int, len(subset))
		seen := map[[32]byte]bool{}
		for _, at := range order {
			best := int64(1 << 62)
			which := 0
			for j, c := range choices[subset[at]] {
				var v int64
				for id := range c.pieces {
					if !seen[id] {
						v += costs[id]
					}
				}
				if v < best {
					best = v
					which = j
				}
			}
			sel[at] = which
			for id := range choices[subset[at]][which].pieces {
				seen[id] = true
			}
		}
		return sel
	}
	actual := func(subset, sel []int, tag string) {
		want, seen := estimate(sel, subset)
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		builder, e := s.newPackBuilder(tierHot, newCompressor(true), len(seen))
		must(e)
		defer builder.Abort()
		ids := make([][32]byte, 0, len(seen))
		for id := range seen {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		for _, id := range ids {
			builder.Add(id, all[id])
		}
		path, entries, e := builder.Finish()
		must(e)
		_, e = s.publishPack(tierHot, path, entries)
		must(e)
		must(s.Close())
		s, e = OpenStore(dir)
		must(e)
		defer s.Close()
		var physical, allocated, read int64
		must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(p, packFileSuffix) {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			physical += st.Size()
			if x, ok := st.Sys().(*syscall.Stat_t); ok {
				allocated += x.Blocks * 512
			}
			return nil
		}))
		if physical != want {
			t.Fatal("exact predicted physical pack bytes", physical, want)
		}
		get := func(id repPQID) ([]byte, error) {
			b, e := s.casRead(id)
			if e == nil {
				if sha256.Sum256(b) != id {
					return nil, errRepCorrupt
				}
				read += int64(len(b))
			}
			return b, e
		}
		lanes := []string{}
		for i, j := range subset {
			c := choices[j][sel[i]]
			lanes = append(lanes, c.lane)
			v, e := get(c.id)
			must(e)
			if c.recipe {
				var out bytes.Buffer
				lim := repPQLimits{alpResearch: c.research}
				must(repPQDecode(&out, v, get, lim))
				if !bytes.Equal(out.Bytes(), src[j].raw) {
					t.Fatal("exact whole replay")
				}
				for _, off := range []int64{0, int64(len(src[j].raw) / 2), int64(len(src[j].raw) - 97)} {
					var out bytes.Buffer
					_, e = repPQDecodeRange(&out, v, get, off, 97, lim)
					must(e)
					if !bytes.Equal(out.Bytes(), src[j].raw[off:off+97]) {
						t.Fatal("selected replay")
					}
				}
			} else if !bytes.Equal(v, src[j].raw) {
				t.Fatal("exact raw replay")
			}
		}
		t.Logf("%s lanes=%v predicted=actual=%d allocated=%d records=%d exact verified reads=%d", tag, lanes, physical, allocated, len(ids), read)
	}
	for _, subset := range [][]int{{0, 1, 2, 3}, {1, 2, 3}} {
		exact, best := opt(subset)
		raw := make([]int, len(subset))
		rawPrice, _ := estimate(raw, subset)
		order := make([]int, len(subset))
		for i := range order {
			order[i] = i
		}
		g := greedy(subset, order)
		gp, _ := estimate(g, subset)
		minP, maxP := int64(1<<62), int64(0)
		var perms int
		var permute func(int)
		permute = func(at int) {
			if at == len(order) {
				sel := greedy(subset, order)
				p, _ := estimate(sel, subset)
				minP = min(minP, p)
				maxP = max(maxP, p)
				perms++
				return
			}
			for j := at; j < len(order); j++ {
				order[at], order[j] = order[j], order[at]
				permute(at + 1)
				order[at], order[j] = order[j], order[at]
			}
		}
		permute(0)
		t.Logf("subset=%v actual choice preparation=%s exact independent record pricing=%s allRaw=%d optimal=%d greedy=%d order permutations=%d min/max=%d/%d", subset, prepare, priceTime, rawPrice, best, gp, perms, minP, maxP)
		actual(subset, exact, fmt.Sprintf("exact-optimum-%d", len(subset)))
		if gp != best {
			actual(subset, g, fmt.Sprintf("greedy-%d", len(subset)))
		}
	}
}
