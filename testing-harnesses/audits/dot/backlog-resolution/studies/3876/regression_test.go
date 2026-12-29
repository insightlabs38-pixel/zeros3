package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

func TestBacklogALPActualColumnRanges3876(t *testing.T) {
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
	type selectedRange struct {
		Offset, Length int64
		SHA            string
	}
	type selectedQuery struct {
		Kind   string
		Ranges []selectedRange
	}
	var workload struct {
		Sources []struct {
			File, SHA string
			Bytes     int64
			Queries   []selectedQuery
		}
	}
	trace, e := os.ReadFile("/tmp/zs-resume/studies/3876/out/producer.json")
	must(e)
	must(json.Unmarshal(trace, &workload))
	if len(workload.Sources) != len(src) {
		t.Fatal("actual physical workload")
	}
	for j, x := range src {
		if filepath.Base(x.file) != workload.Sources[j].File || x.sha != workload.Sources[j].SHA {
			t.Fatal("workload source binding")
		}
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
			get := func(id repPQID) ([]byte, error) {
				b, ok := pieces[id]
				if !ok || sha256.Sum256(b) != id {
					return nil, errRepCorrupt
				}
				retained[id] = b
				return b, nil
			}
			var complete bytes.Buffer
			lim := repPQLimits{alpResearch: research}
			must(repPQDecode(&complete, recipe, get, lim))
			if !bytes.Equal(complete.Bytes(), raw) {
				t.Fatal("verified closure full source")
			}
			for _, query := range workload.Sources[i].Queries {
				for _, rg := range query.Ranges {
					var selected bytes.Buffer
					_, e := repPQDecodeRange(&selected, recipe, get, rg.Offset, rg.Length, lim)
					must(e)
					if int64(selected.Len()) != rg.Length || fmt.Sprintf("%x", sha256.Sum256(selected.Bytes())) != rg.SHA || !bytes.Equal(selected.Bytes(), raw[rg.Offset:rg.Offset+rg.Length]) {
						t.Fatal("verified actual range closure")
					}
				}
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
	// Cost each raw component under an independent, explicit restart profile.
	rawCost := map[uint8]map[[32]byte]int64{}
	for _, log := range []uint8{12, 14} {
		rawCost[log] = map[[32]byte]int64{}
		c := newBlockCompressor(true, log)
		for _, g := range choices {
			raw := g[0]
			payload, _ := c.encode(all[raw.id])
			rawCost[log][raw.id] = int64(len(payload)) + packRecHdr(v2) + packIndexEntrySize
		}
	}
	estimate := func(sel, subset []int, log uint8) (int64, map[[32]byte]bool, map[[32]byte]bool) {
		seen, raws := map[[32]byte]bool{}, map[[32]byte]bool{}
		for i, j := range subset {
			c := choices[j][sel[i]]
			if !c.recipe {
				raws[c.id] = true
			}
			for h := range c.pieces {
				seen[h] = true
			}
		}
		total := int64(packHeaderSize + packFooterSize)
		for h := range seen {
			if raws[h] && log != 0 {
				total += rawCost[log][h]
			} else {
				total += costs[h]
			}
		}
		return total, seen, raws
	}
	type result struct {
		lanes                    []string
		stored, allocated, whole int64
		selected                 [3]int64
	}
	actual := func(subset, sel []int, log uint8) result {
		want, seen, raws := estimate(sel, subset, log)
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		builder, e := s.newPackBuilder(tierHot, nil, len(seen))
		must(e)
		defer builder.Abort()
		ids := make([][32]byte, 0, len(seen))
		for id := range seen {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		ordinary := newCompressor(true)
		restart := newBlockCompressor(true, log)
		for _, id := range ids {
			if sha256.Sum256(all[id]) != id {
				t.Fatal("source identity")
			}
			c := ordinary
			if log != 0 && raws[id] {
				c = restart
			}
			enc, codec := c.encode(all[id])
			builder.addEncoded(id, len(all[id]), enc, codec)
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
		var whole int64
		var selected [3]int64
		for i, j := range subset {
			c := choices[j][sel[i]]
			lanes = append(lanes, c.lane)
			read = 0
			v, e := get(c.id)
			must(e)
			lim := repPQLimits{alpResearch: c.research}
			if c.recipe {
				var out bytes.Buffer
				must(repPQDecode(&out, v, get, lim))
				if !bytes.Equal(out.Bytes(), src[j].raw) {
					t.Fatal("exact whole")
				}
			} else if !bytes.Equal(v, src[j].raw) {
				t.Fatal("exact raw whole")
			}
			whole += read
			for _, query := range workload.Sources[j].Queries {
				idx := 0
				switch query.Kind {
				case "footer":
					idx = 0
				case "narrow":
					idx = 1
				case "wide":
					idx = 2
				default:
					t.Fatal("query class")
				}
				for _, rg := range query.Ranges {
					read = 0
					off, n := rg.Offset, rg.Length
					if c.recipe {
						v, e := get(c.id)
						must(e)
						var out bytes.Buffer
						_, e = repPQDecodeRange(&out, v, get, off, n, lim)
						must(e)
						if int64(out.Len()) != n || fmt.Sprintf("%x", sha256.Sum256(out.Bytes())) != rg.SHA || !bytes.Equal(out.Bytes(), src[j].raw[off:off+n]) {
							t.Fatal("actual recipe column")
						}
					} else {
						b, at, full, e := s.casReadSpan(c.id, int64(len(src[j].raw)), off, n, nil)
						must(e)
						if at > off || off-at+n > int64(len(b)) || !bytes.Equal(b[off-at:off-at+n], src[j].raw[off:off+n]) || fmt.Sprintf("%x", sha256.Sum256(b[off-at:off-at+n])) != rg.SHA {
							t.Fatal("actual raw column")
						}
						if full && sha256.Sum256(b) != c.id {
							t.Fatal("raw fallback")
						}
						read += int64(len(b))
					}
					selected[idx] += read
				}
			}
		}
		return result{lanes, physical, allocated, whole, selected}
	}
	for _, subset := range [][]int{{0, 1, 2, 3}, {1, 2, 3}} {
		for _, log := range []uint8{0, 12, 14} {
			sel := make([]int, len(subset))
			var points []result
			var walk func(int)
			walk = func(at int) {
				if at == len(sel) {
					nraw := 0
					for _, v := range sel {
						if v == 0 {
							nraw++
						}
					}
					// Baseline all raw; new profiles need at least one raw component.
					if log != 0 && nraw == 0 {
						return
					}
					points = append(points, actual(subset, sel, log))
					return
				}
				for i := range choices[subset[at]] {
					sel[at] = i
					walk(at + 1)
				}
			}
			walk(0)
			t.Logf("subset=%v restart=%d actual choice preparation=%s price=%s arms=%d", subset, log, prepare, priceTime, len(points))
			for _, p := range points {
				if log == 0 && slices.Equal(p.lanes, makeRawLanes3876(len(p.lanes))) {
					want := int64(268838)
					if len(subset) == 3 {
						want = 105357
					}
					if p.stored != want {
						t.Fatal("old exact automatic baseline", p.stored, want)
					}
				}
				t.Logf("actual lanes=%v restart=%d stored=%d allocated=%d wholeLogical=%d footer=%d narrow=%d wide=%d", p.lanes, log, p.stored, p.allocated, p.whole, p.selected[0], p.selected[1], p.selected[2])
			}
		}
	}
}

func makeRawLanes3876(n int) []string {
	x := make([]string, n)
	for i := range x {
		x[i] = "raw"
	}
	return x
}
