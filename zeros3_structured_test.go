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
	"testing"
)

func TestRepStructuredLabWireFidelity(t *testing.T) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []repLabCodecFixture
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) != 9 {
		t.Fatalf("fixture count %d", len(fixtures))
	}
	for _, f := range fixtures {
		t.Run(f.Name, func(t *testing.T) {
			src := newRepMem()
			for text, data := range f.Objects {
				want, err := decodeHexSHA256(text)
				if err != nil {
					t.Fatal(err)
				}
				if got := src.put(data); got != want {
					t.Fatalf("component digest mismatch: %s", text)
				}
			}
			r, err := unmarshalRep(f.Root, repProdLimits)
			if err != nil || !bytes.Equal(r.Recipe, f.LabRecipe) {
				t.Fatalf("translated lab recipe: %v", err)
			}
			raw, err := r.marshal()
			if err != nil || !bytes.Equal(raw, f.Root) {
				t.Fatalf("production wire roundtrip: %v", err)
			}
			root := src.put(f.Root)
			env := &repEnv{Src: src, Limits: repProdLimits}
			var out bytes.Buffer
			n, sum, err := env.reconstruct(root, &out)
			if err != nil || n != int64(len(f.Input)) || sum != sha256.Sum256(f.Input) || !bytes.Equal(out.Bytes(), f.Input) {
				t.Fatalf("lab-wire decode n=%d err=%v", n, err)
			}
			reach, err := env.reachable(root)
			if err != nil {
				t.Fatal(err)
			}
			for id := range src.seen {
				if _, ok := reach.Role[id]; !ok {
					t.Fatalf("decoder read an unprotected component %x", id)
				}
			}
		})
	}
}

func TestRepStructuredEncoderLabIdentity(t *testing.T) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		t.Run(f.Name, func(t *testing.T) {
			l := newRepLab(t, repModeOff)
			b := l.s.newRepBuilder(int64(len(f.Input)), nil, nil)
			defer b.close()
			want, err := unmarshalRep(f.Root, repProdLimits)
			if err != nil {
				t.Fatal(err)
			}
			r, err := b.encodeKind(want.Kind, bytes.NewReader(f.Input), int64(len(f.Input)))
			if err != nil {
				t.Fatal(err)
			}
			got, err := r.marshal()
			if err != nil || !bytes.Equal(got, f.Root) {
				t.Fatalf("lab root differs: %v", err)
			}
			id, err := b.finishRep(r)
			if err != nil {
				t.Fatal(err)
			}
			if err = b.flush(); err != nil {
				t.Fatal(err)
			}
			if err = b.proof(id, int64(len(f.Input)), sha256.Sum256(f.Input)); err != nil {
				t.Fatal(err)
			}
			reach, err := b.env.reachable(id)
			if err != nil {
				t.Fatal(err)
			}
			for id := range b.written {
				if _, ok := reach.Role[id]; !ok {
					t.Fatalf("hidden component %x", id)
				}
			}
		})
	}
}

// Unsupported producer features must preserve the authoritative CDC path.
func TestRepStructuredFallbackAndLifecycle(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	for _, path := range []string{"testing-harnesses/z3/sstz3/testdata/pebble-v7.sst", "testing-harnesses/z3/parquetz3/testdata/pa_gzip.parquet", "testing-harnesses/z3/parquetz3/testdata/pa_nested.parquet"} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			l := newRepLab(t, repModePrefer)
			l.put("unsupported", data)
			entry, _ := l.manifest("unsupported")
			root, err := l.s.loadRepRoot(entry.manifestUUID)
			if strings.HasSuffix(path, "pa_nested.parquet") {
				if err != nil || root == nil {
					t.Fatalf("mixed opaque fixture lost root: %v", err)
				}
				env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits}
				call, e := env.open(root.Rep)
				if e != nil {
					t.Fatal(e)
				}
				rec, e := repSCparquetRecipe(call)
				if e != nil {
					t.Fatal(e)
				}
				pr, e := repPQParseRecipe(rec, repStructuredParquetLimits())
				if e != nil {
					t.Fatal(e)
				}
				opaque := false
				for _, seg := range pr.Segs {
					if seg.Kind == repPQSegOpaque {
						opaque = true
					}
				}
				// DF113: a list column's levels fit the level stream, so it is logical (the recipe is nested); the
				// opaque fallback for repeated columns is kept for those that do not fit (TestDF113Nested).
				if opaque || pr.Ver&repPQrecipeNest == 0 {
					t.Fatalf("nested payload: opaque %v, recipe version %#x", opaque, pr.Ver)
				}
			} else {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("want absent sidecar: %v", err)
				}
				if root != nil {
					t.Fatal("unsupported input unexpectedly represented")
				}
			}

			l.exact("fallback")
		})
	}
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		t.Fatal(err)
	}
	l := newRepLab(t, repModePrefer)
	for _, f := range fs {
		l.put(f.Name, f.Input)
		entry, _ := l.manifest(f.Name)
		root, err := l.s.loadRepRoot(entry.manifestUUID)
		if err != nil || root == nil {
			t.Fatalf("missing structured root: %v", err)
		}
	}
	l.exact("native kinds")
	l.close()
	l.open()
	l.exact("restart")
}

type repStructuredNoRead struct{}

func (repStructuredNoRead) ReadAt([]byte, int64) (int, error) { panic("limit must precede input read") }
func TestRepStructuredPreallocationAndRecipeGuards(t *testing.T) {
	e := &repPQencoder{r: repStructuredNoRead{}, opt: &repPQOptions{Limits: repStructuredParquetLimits()}}
	if _, err := e.read(0, 1<<30); !errors.Is(err, repPQErrLimit) {
		t.Fatalf("large framing: %v", err)
	}
	d := &repPQdecoder{lim: repPQLimits{MaxPage: 32}}
	cs := &repPQcolState{spec: repPQcolSpec{Phys: repPQTInt32}, v: &repPQcursor{grp: make([]byte, 36), parse: repPQparseFixed(4), have: true}}
	if _, err := d.readValues(cs, 9); !errors.Is(err, repPQErrLimit) {
		t.Fatalf("canonical expansion: %v", err)
	}
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		r, err := unmarshalRep(f.Root, repProdLimits)
		if err != nil {
			t.Fatal(err)
		}
		r.Size++
		call := &repCall{Rep: r}
		if r.Kind == repKindSST {
			_, err = repSCsstRecipe(call)
		} else {
			_, err = repSCparquetParsed(call) // the size check moved with the parse (DF112+DF113 recipe cache)
		}
		if !errors.Is(err, errRepCorrupt) {
			t.Fatalf("mismatched outer size %s: %v", f.Name, err)
		}
	}
}

func FuzzRepStructuredRecipes(f *testing.F) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		f.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		f.Fatal(err)
	}
	for _, v := range fs {
		f.Add(v.Root)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		r, err := unmarshalRep(data, repProdLimits)
		if err != nil {
			return
		}
		c := &repCall{Rep: r}
		switch r.Kind {
		case repKindSST:
			_, _ = repSCsstRecipe(c)
		case repKindParquet:
			_, _ = repSCparquetParsed(c)
		}
	})
}

func TestRepStructuredPrefixExpansionBudget(t *testing.T) {
	var bw repSSBlockWriter
	key := bytes.Repeat([]byte{'k'}, 1<<20)
	for i := 0; i < 20; i++ {
		key[len(key)-9] = byte(i)
		if err := bw.Add(key, nil, i == 0, -1); err != nil {
			t.Fatal(err)
		}
	}
	block := bw.Finish()
	if len(block) > 2<<20 {
		t.Fatalf("fixture did not share prefixes: %d", len(block))
	}
	var keys []byte
	var err error
	_, err = repSSWalkBlock(block, repStructuredSSTLimits(), func(_ int, key, val []byte) error { keys, err = repStructuredAppendKey(keys, key, 16<<20); return err })
	if !errors.Is(err, repSSErrLimit) {
		t.Fatalf("prefix expansion did not hit byte budget: %v", err)
	}
}

func TestRepStructuredZstdWindowBeforeAllocation(t *testing.T) {
	// A valid frame header declaring a 128 MiB window; no payload is needed to
	// reject it under the embedded page's policy before allocating history.
	payload := []byte{0x28, 0xb5, 0x2f, 0xfd, 0, 0x88}
	c := repPQNewCompressor(repPQCodecZstd, repStructuredParquetLimits())
	_, _, err := c.Analyze(payload, 1)
	if err == nil || !strings.Contains(err.Error(), "window size") {
		t.Fatalf("embedded frame bound: %v", err)
	}
}

func TestRepStructuredOrdinaryPutCrashFloor(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	useLooseLayout(t, "asserts exact store-format level transitions; the segment policy raises the level to 11 on the first small write (segment level transitions: TestP1C_Format*)")
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []repLabCodecFixture
	if err = json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []repKind{repKindSST, repKindParquet} {
		var data []byte
		for _, f := range fixtures {
			r, e := unmarshalRep(f.Root, repProdLimits)
			if e != nil {
				t.Fatal(e)
			}
			if r.Kind == kind {
				data = f.Input
				break
			}
		}
		if data == nil {
			t.Fatal("missing frozen kind")
		}
		for _, point := range []string{hookRepRootBeforeFormat, hookRepRootAfterFormat, hookRepRootBeforeRename, hookRepRootAfterRename, hookRepBeforeNamespace} {
			t.Run(fmt.Sprintf("kind%d/%s", kind, point), func(t *testing.T) {
				l := newRepLab(t, repModePrefer)
				l.put("old", []byte("prior authoritative bytes"))
				withTestHook(t, func(p string) {
					if p == point {
						panic(simulatedCrash{point: p})
					}
				})
				runExpectingSimulatedCrash(t, func() { _, _ = l.s.PutObject("b", "new", data, "x", nil) })
				testHook = nil
				l.close()
				l.open()
				want := 8
				if point == hookRepRootBeforeFormat {
					want = 1
				}
				if l.s.format.StoreFormatVersion != want {
					t.Fatalf("floor %d, want %d", l.s.format.StoreFormatVersion, want)
				}
				if _, _, e := l.s.GetObject("b", "new"); e == nil {
					t.Fatal("uncommitted structured object visible")
				}
				l.exact("structured PUT crash")
				l.offline(func() {
					if _, e := gcCollect(l.dir, true); e != nil {
						t.Fatal(e)
					}
				})
				if l.s.format.StoreFormatVersion != want {
					t.Fatal("GC downgraded floor")
				}
				l.put("new", data)
				l.exact("structured retry")
			})
		}
	}
}

func TestRepStructuredCumulativeModelCompatibility(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "asserts exact store-format level transitions; the segment policy raises the level to 11 on the first small write (segment level transitions: TestP1C_Format*)")
	l := newRepLab(t, repModePrefer)
	l.put("model", repZ4ModelSafetensors(t, bytes.Repeat([]byte{1, 2, 3, 4}, 16384)))
	if l.s.format.StoreFormatVersion != 7 {
		t.Fatal("Model floor before structured integration")
	}
	raw, e := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if e != nil {
		t.Fatal(e)
	}
	var fs []repLabCodecFixture
	if e = json.Unmarshal(raw, &fs); e != nil {
		t.Fatal(e)
	}
	seen := map[repKind]bool{}
	for _, f := range fs {
		r, e := unmarshalRep(f.Root, repProdLimits)
		if e != nil {
			t.Fatal(e)
		}
		if seen[r.Kind] {
			continue
		}
		seen[r.Kind] = true
		l.put(fmt.Sprintf("kind-%d", r.Kind), f.Input)
	}
	if !seen[repKindSST] || !seen[repKindParquet] || l.s.format.StoreFormatVersion != 8 {
		t.Fatal("missing cumulative structured floor")
	}
	l.exact("Model plus SST plus Parquet")
	l.close()
	l.open()
	l.exact("cumulative decoder restart")
}

func TestRepStructuredNodeItemTotalOverflow(t *testing.T) {
	nodes := make([]repPQnodeMember, 16)
	for i := range nodes {
		nodes[i] = repPQnodeMember{member: 0, items: 1 << 60}
	}
	rec := &repPQRecipe{Cols: []repPQColRec{{Phys: repPQTInt32, HasV: true, Vm: nodes}}, Digests: []repPQID{{}}}
	raw, _ := rec.Marshal()
	if _, err := repPQParseRecipe(raw, repStructuredParquetLimits()); err == nil {
		t.Fatal("wrapped 2^64 stream-item total accepted as zero")
	}
}

func TestRepStructuredZstdAdmissionBounds(t *testing.T) {
	for _, limit := range []int64{repStructuredSSTZstdBytes, repStructuredParquetZstdBytes} {
		used := int64(0)
		if e := repStructuredZstdInspect(&used, limit-1, limit); e != nil {
			t.Fatal(e)
		}
		if e := repStructuredZstdInspect(&used, 1, limit); e != nil {
			t.Fatal(e)
		}
		if used != limit {
			t.Fatal("exact boundary not admitted")
		}
		if e := repStructuredZstdInspect(&used, 1, limit); !errors.Is(e, errRepLimit) {
			t.Fatalf("over budget: %v", e)
		}
		if used != limit {
			t.Fatal("failed admission advanced counter")
		}
		if e := repStructuredZstdInspect(&used, 1<<63-1, limit); !errors.Is(e, errRepLimit) {
			t.Fatalf("overflow: %v", e)
		}
	}
}

func TestRepStructuredRetainedMetadataBudget(t *testing.T) {
	var used int64
	first := &repSSBlockRec{Cmds: make([]byte, 10<<20)}
	if e := repSSRetainBlock(&used, first, 16<<20); e != nil {
		t.Fatal(e)
	}
	before := used
	second := &repSSBlockRec{Zstd: make([]byte, 8<<20)}
	if e := repSSRetainBlock(&used, second, 16<<20); !errors.Is(e, repSSErrLimit) {
		t.Fatalf("retained command recipes: %v", e)
	}
	if used != before {
		t.Fatal("rejected SST block retained")
	}
	a := &repPQAnalyzer{}
	page := &repPQPageInfo{Lay: repPQlayout{LvlHdrs: make([]uint64, 1<<20)}}
	for i := 0; i < 7; i++ {
		if e := a.retainLayout(page); e != nil {
			t.Fatal(e)
		}
	}
	before = a.retained
	if e := a.retainLayout(page); !errors.Is(e, repPQErrLimit) {
		t.Fatalf("retained page layouts: %v", e)
	}
	if a.retained != before {
		t.Fatal("rejected Parquet layout retained")
	}
}

func TestRepStructuredLayoutDetachesPageBacking(t *testing.T) {
	raw := make([]byte, 16<<20)
	raw[0] = 42
	hdrs := make([]uint64, 1<<20)
	hdrs[0] = 17
	l := repPQlayout{Delta: raw[:1], LvlHdrs: hdrs[:1], ValHdrs: hdrs[:0]}
	got := l.retained()
	raw[0] = 99
	hdrs[0] = 88
	if got.Delta[0] != 42 || got.LvlHdrs[0] != 17 {
		t.Fatal("recipe metadata still aliases page backing")
	}
	if got.ValHdrs != nil {
		t.Fatal("empty metadata retained a backing array")
	}
	if cap(got.Delta) > 64 || cap(got.LvlHdrs) > 8 {
		t.Fatal("short metadata retained whole-page capacity")
	}
}

// FuzzRepHardRecipes mutates Parquet and SST recipes that carry Brotli / LZ4 compression ids (version 2):
// parsing never panics, and whatever parses re-marshals to a recipe that parses to the same table.
func FuzzRepHardRecipes(f *testing.F) {
	for _, name := range []string{"pa_brotli.parquet", "pa_lz4_raw.parquet"} {
		b, err := os.ReadFile(filepath.Join("testdata", "p7", name))
		if err != nil {
			f.Fatal(err)
		}
		lim := repStructuredParquetLimits()
		lim.Hard = true
		raw, _, _, err := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim, Target: 64 << 10}, func(string, repPQID, []byte) error { return nil })
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	for _, name := range []string{"rocksdb_lz4_small.sst", "rocksdb_lz4hc_small.sst"} {
		b, err := os.ReadFile(filepath.Join("testdata", "p7", name))
		if err != nil {
			f.Fatal(err)
		}
		lim := repStructuredSSTLimits()
		lim.Hard = true
		raw, _, _, err := repSSEncode(bytes.NewReader(b), int64(len(b)), repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: 64 << 10, Max: 64 << 10}, Limits: lim}, func(string, repSSID, []byte) error { return nil })
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		if r, err := repPQParseRecipe(data, repStructuredParquetLimits()); err == nil {
			again, _ := r.Marshal()
			if r2, err := repPQParseRecipe(again, repStructuredParquetLimits()); err != nil || len(r2.Segs) != len(r.Segs) {
				t.Fatalf("parquet recipe does not survive a round trip: %v", err)
			}
		}
		if r, err := repSSParseRecipe(data, repStructuredSSTLimits()); err == nil {
			again, _ := r.Marshal()
			if r2, err := repSSParseRecipe(again, repStructuredSSTLimits()); err != nil || len(r2.Blocks) != len(r.Blocks) {
				t.Fatalf("sst recipe does not survive a round trip: %v", err)
			}
		}
	})
}

// Parallel page replay: a read with 1, 2, 4 or 8 workers produces the same bytes as the serial loop, a damaged
// component ends the output exactly at the page that needs it (everything before it is already correct), and
// ranges cut anywhere read the same bytes.
func TestRepParquetParallelReplayIsExact(t *testing.T) {
	for _, name := range []string{"pa_brotli.parquet", "pa_brotli_q6.parquet", "pa_lz4_raw.parquet"} {
		b, err := os.ReadFile(filepath.Join("testdata", "p7", name))
		if err != nil {
			t.Fatal(err)
		}
		lim := repStructuredParquetLimits()
		lim.Hard = true
		comps := map[repPQID][]byte{}
		raw, _, st, err := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, data []byte) error {
			comps[id] = append([]byte(nil), data...)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		get := func(id repPQID) ([]byte, error) {
			if c, ok := comps[id]; ok {
				return c, nil
			}
			return nil, fmt.Errorf("component %x missing", id[:6])
		}
		for _, w := range []string{"1", "2", "4", "8"} {
			t.Setenv("ZEROS3_PQ_WORKERS", w)
			var out bytes.Buffer
			if err := repPQDecode(&out, raw, get, lim); err != nil || !bytes.Equal(out.Bytes(), b) {
				t.Fatalf("%s workers=%s: %v", name, w, err)
			}
			for _, r := range [][2]int64{{0, 1}, {17, 5000}, {int64(len(b)) / 3, int64(len(b)) / 2}, {int64(len(b)) - 100, 100}} {
				var part bytes.Buffer
				if _, err := repPQDecodeRange(&part, raw, get, r[0], r[1], lim); err != nil || !bytes.Equal(part.Bytes(), b[r[0]:r[0]+r[1]]) {
					t.Fatalf("%s workers=%s range %v: %v", name, w, r, err)
				}
			}
		}
		// every component is damaged in turn: the output is an exact prefix and the error is reported, with any worker count
		hard := st.CompPages["brotli-q8"] + st.CompPages["brotli-q6"] + st.CompPages["lz4-default"] + st.CompPages["lz4-recipe"] + st.CompPages["brotli-q5"]
		if hard == 0 {
			t.Fatalf("%s: no hard-codec page in the recipe (%v)", name, st.CompPages)
		}
		keys := make([]repPQID, 0, len(comps))
		for id := range comps {
			keys = append(keys, id)
		}
		sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
		for ki := 0; ki < len(keys); ki += max(1, len(keys)/12) {
			bad := keys[ki]
			badGet := func(id repPQID) ([]byte, error) { // the store verifies every component against its digest
				if id == bad {
					return nil, fmt.Errorf("component %x fails its digest", id[:6])
				}
				return get(id)
			}
			for _, w := range []string{"1", "4"} {
				t.Setenv("ZEROS3_PQ_WORKERS", w)
				var out bytes.Buffer
				err := repPQDecode(&out, raw, badGet, lim)
				if err == nil && !bytes.Equal(out.Bytes(), b) {
					t.Fatalf("%s workers=%s: damaged component %x gave wrong bytes without an error", name, w, bad[:4])
				}
				if err == nil {
					continue // the component is not needed by any page (a recipe-only member)
				}
				if !bytes.Equal(out.Bytes(), b[:out.Len()]) {
					t.Fatalf("%s workers=%s: output before the error is not an exact prefix", name, w)
				}
			}
		}
	}
}
