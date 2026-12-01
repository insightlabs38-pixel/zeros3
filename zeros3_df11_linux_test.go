//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type df11Unit struct {
	data []byte
	work int64
}
type df11Header struct {
	block, size, avoided int
}
type df11Catalog struct {
	rec     authRecord
	rep     repObject
	recipe  *gzRecipe
	skel    repIRSkeleton
	units   [][]df11Unit
	headers []df11Header
	meta    []repIRBlockMeta
}

func df11Runs(tokens []repDFToken) []repIRRun {
	var out []repIRRun
	var literals uint32
	for _, token := range tokens {
		if token.IsLiteral() {
			literals++
			continue
		}
		out = append(out, repIRRun{Lits: literals, M: token})
		literals = 0
	}
	if literals != 0 {
		out = append(out, repIRRun{Lits: literals})
	}
	return out
}

func df11MakeCatalog(t *testing.T, l *authLab, family string, object df0Object) df11Catalog {
	t.Helper()
	start := fb13CPU()
	rec, err := l.s.authLoad(sha256.Sum256(object.raw))
	mustOK(t, err)
	if rec == nil || rec.Root == nil {
		t.Fatal("archive did not choose a replay candidate")
	}
	src := l.s.newRepSource(rec.Root.Descs, nil)
	defer src.close()
	b := &authRepBody{rec: rec, c: l.s.newAuthCtx(), depth: 1}
	defer b.c.close()
	call, err := b.env(src, nil).open(rec.Root.Rep)
	mustOK(t, err)
	g, err := gzipRecipe(call.Rep)
	mustOK(t, err)
	z, err := newGzSeek(call, g)
	mustOK(t, err)
	if z == nil {
		t.Fatal("expected indexed archive")
	}
	_, parsed, err := splitTranslationGzip(object.raw)
	mustOK(t, err)
	if len(parsed.Blocks) != len(z.sk.Blocks) {
		t.Fatal("archive geometry differs")
	}
	catalog := df11Catalog{rec: *rec, rep: *call.Rep, recipe: g, skel: *z.sk, units: make([][]df11Unit, len(z.units)), meta: slices.Clone(z.sk.Blocks)}
	var tokens []repDFToken
	for i, blk := range parsed.Blocks {
		m := &catalog.meta[i]
		if m.Pred {
			m.Pred = false
			m.HLIT, m.HDIST, m.HCLEN, m.CLLens, m.CLSyms = blk.HLIT, blk.HDIST, blk.HCLEN, blk.CLLens, blk.CLSyms
			last, _ := slices.BinarySearch(z.utok, z.btok[i+1])
			first, hit := slices.BinarySearch(z.utok, z.btok[i])
			if !hit {
				first = max(0, first-1)
			}
			// Approximate excess unit executions times covered output
			// bytes, under output-uniform starting offsets.
			avoided := max(0, last-first-1) * int(blk.EndBit-blk.StartBit) / 8
			catalog.headers = append(catalog.headers, df11Header{i, len(repIRdynHeaderBits(m)), avoided})
		}
		tokens = append(tokens, blk.Tokens...)
	}
	baseBits, cheapBits, noSearchBits := [repIRNumCats]float64{}, [repIRNumCats]float64{}, [repIRNumCats]float64{}
	var profSamples, sampleTokens, originalBytes, cheapBytes, modelFreeBytes int
	var originalWork, cheapWork int64
	for k, u := range z.units {
		mustOK(t, t.Context().Err())
		original, err := u.bytes(call)
		mustOK(t, err)
		start := int(z.upos[k])
		lo := max(0, start-repIRwarmMax)
		plain := parsed.Plain[lo : start+z.sk.Units[k].PlainLen]
		pos := start - lo
		n := z.sk.Units[k].PlainLen
		runs := df11Runs(tokens[z.utok[k] : z.utok[k]+z.sk.Units[k].NTokens])
		prof := original[0] >> 4
		sample := k%max(1, len(z.units)/16) == 0
		var cost *[repIRNumCats]float64
		if sample {
			cost = &baseBits
		}
		p := repIRnewPredictor(plain, prof)
		raw, err := p.encodeUnit(runs, pos, n, cost)
		mustOK(t, err)
		if !bytes.Equal(raw, original) {
			t.Fatal("incumbent arithmetic bytes differ")
		}
		options := []df11Unit{{original, p.Stats.Work}}
		for _, id := range []uint8{8, 10, 12, 4, 5, 6} {
			if id == prof {
				continue
			}
			p := repIRnewPredictor(plain, id)
			data, err := p.encodeUnit(runs, pos, n, nil)
			if err == nil {
				options = append(options, df11Unit{data, p.Stats.Work})
			}
		}
		catalog.units[k] = options
		if sample {
			fast := df11Choose(options, 256)
			p := repIRnewPredictor(plain, fast.data[0]>>4)
			cheap, err := p.encodeUnit(runs, pos, n, &cheapBits)
			mustOK(t, err)
			// A zero-candidate, context-free counterfactual. Keep this
			// experimental payload out of every native authority.
			profile := repIRProfile{HashLen: 3}
			q := repIRpredictor{plain: plain, prof: &profile}
			literal, err := q.encodeUnit(runs, pos, n, &noSearchBits)
			mustOK(t, err)
			profSamples++
			sampleTokens += z.sk.Units[k].NTokens
			originalBytes += len(original)
			cheapBytes += len(cheap)
			modelFreeBytes += len(literal)
			originalWork += options[0].work
			cheapWork += fast.work
		}
	}
	df0Log(t, "DF11_CONDITIONAL", map[string]any{"family": family, "units": len(z.units), "sample_units": profSamples,
		"sample_tokens": sampleTokens, "original_bits_by_category": baseBits, "fast_bits_by_category": cheapBits,
		"zero_candidate_bits_by_category": noSearchBits, "original_serialized": originalBytes, "fast_serialized": cheapBytes,
		"zero_candidate_serialized": modelFreeBytes, "original_work": originalWork, "fast_work": cheapWork, "compile_cpu_ns": (fb13CPU() - start).Nanoseconds()})
	return catalog
}

func df11Choose(options []df11Unit, price int64) df11Unit {
	winner := options[0]
	score := func(u df11Unit) int64 { return repIRProfileScore(len(u.data), u.work, price) }
	best := score(winner)
	for _, c := range options[1:] {
		if v := score(c); v < best {
			winner, best = c, v
		}
	}
	return winner
}

func (c *df11Catalog) candidate(header string, price int64) (authRecord, *compiledAuthCandidate, map[string]any, error) {
	s := c.skel
	s.Blocks = slices.Clone(s.Blocks)
	ranked := slices.Clone(c.headers)
	slices.SortStableFunc(ranked, func(a, b df11Header) int { return b.avoided*a.size - a.avoided*b.size })
	count, added := 0, 0
	limit := 0
	for _, h := range ranked {
		limit += h.size
	}
	if header == "select" {
		limit /= 4
	}
	if header == "predicted" {
		limit = 0
	}
	for _, h := range ranked {
		if added+h.size > limit {
			continue
		}
		s.Blocks[h.block] = c.meta[h.block]
		count++
		added += h.size
	}
	skeleton := s.Marshal()
	table := append(binary.AppendUvarint(nil, uint64(len(skeleton))), skeleton...)
	table = binary.AppendUvarint(table, uint64(len(c.units)))
	records := make(map[[32]byte][]byte)
	unitBytes, changed := 0, 0
	var work, oldWork int64
	for _, options := range c.units {
		u := options[0]
		if price > 0 {
			u = df11Choose(options, price)
		}
		if !bytes.Equal(u.data, options[0].data) {
			changed++
		}
		unitBytes += len(u.data)
		work += u.work
		oldWork += options[0].work
		table = binary.AppendUvarint(table, uint64(len(u.data)))
		if len(u.data) < gzUnitInline {
			table = append(table, u.data...)
			continue
		}
		id := sha256.Sum256(u.data)
		table = append(table, id[:]...)
		records[id] = u.data
	}
	rep := c.rep
	rep.Members = nil
	for off := 0; off < len(table); off += repDirectMax {
		data := table[off:min(len(table), off+repDirectMax)]
		id := sha256.Sum256(data)
		records[id] = data
		rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: int64(len(data))})
	}
	n := len(rep.Members)
	rep.Members = append(rep.Members, c.rep.Members[c.recipe.nTable:]...)
	rep.Recipe = append(binary.AppendUvarint(nil, uint64(len(c.recipe.header))), c.recipe.header...)
	rep.Recipe = append(rep.Recipe, c.recipe.trailer...)
	rep.Recipe = binary.AppendUvarint(rep.Recipe, uint64(n))
	rep.Recipe = repSeekAppend(rep.Recipe, c.recipe.seek)
	root := *c.rec.Root
	raw, err := rep.marshal()
	if err != nil {
		return authRecord{}, nil, nil, err
	}
	root.Rep = sha256.Sum256(raw)
	records[root.Rep] = raw
	rec := c.rec
	rec.Gen++
	rec.Root = &root
	return rec, &compiledAuthCandidate{kind: rep.Kind, root: &root, records: records},
		map[string]any{"headers": count, "skeleton": len(skeleton), "table": len(table), "unit_bytes": unitBytes, "changed_units": changed, "work": work, "old_work": oldWork}, nil
}

func df11Fixtures(t *testing.T) map[string][]df0Object {
	t.Helper()
	root := os.Getenv("ZEROS3_DF11_CONFIRM")
	if root == "" {
		t.Skip("provide verified DF11 files")
	}
	pin, err := os.ReadFile("testing-harnesses/deep-frontier/DF11/fixtures.tsv")
	mustOK(t, err)
	out := make(map[string][]df0Object)
	for line := range strings.SplitSeq(string(pin), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 7 || f[0] != "confirmation" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, f[2]))
		mustOK(t, err)
		id := sha256.Sum256(data)
		if hex.EncodeToString(id[:]) != f[4] {
			t.Fatal("wire fixture digest differs")
		}
		z, err := gzip.NewReader(bytes.NewReader(data))
		mustOK(t, err)
		h := sha256.New()
		_, err = io.Copy(h, z)
		mustOK(t, err)
		mustOK(t, z.Close())
		if hex.EncodeToString(h.Sum(nil)) != f[5] {
			t.Fatal("inflated fixture digest differs")
		}
		out[f[1]] = append(out[f[1]], df0Object{key: fmt.Sprintf("version/%02d", len(out[f[1]])), raw: data})
	}
	return out
}

func df11Read(t *testing.T, l *authLab, family, lane string, objs []df0Object, cold bool) {
	for _, cl := range []string{"range4", "range64", "whole"} {
		if cl == "whole" {
			df10Schedule(t, "optimized-sequential")
		} else {
			df10Schedule(t, "optimized")
		}
		n := 14
		if cl == "whole" {
			n = 3
		}
		df10WarmFiles(t, l.dir)
		runtime.GC()
		row := df10Signed(t, l, objs, df10ClassTrace(objs, cl, n, false), 1, true)
		row["family"], row["lane"], row["class"], row["temp"] = family, lane, cl, "warm"
		df0Log(t, "DF11_READ", row)
		if !cold {
			continue
		}
		for _, q := range df10ClassTrace(objs, cl, 3, false) {
			l.close()
			ev := df0DropPages(t, l.dir)
			l.open()
			row = df10Signed(t, l, objs, []df10Query{q}, 1, true)
			row["family"], row["lane"], row["class"], row["temp"], row["evict"] = family, lane, cl, "cold", ev
			df0Log(t, "DF11_READ", row)
		}
	}
	if cold {
		q := df10ClassTrace(objs, "range4", 12, true)
		q = append(q, df10ClassTrace(objs, "whole", 4, true)...)
		df10Schedule(t, "optimized")
		row := df10Signed(t, l, objs, q, 4, true)
		row["family"], row["lane"], row["class"], row["temp"] = family, lane, "mixed", "warm"
		df0Log(t, "DF11_READ", row)
	}
}

func df11Family(t *testing.T, family string, objects []df0Object, confirm, reverse bool) {
	t.Setenv("ZEROS3_ARCHIVE_EXPLICIT_HEADERS", "")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	seed := df10Seed(t, family, "archive", objects)
	c := df11MakeCatalog(t, seed, family, objects[len(objects)-1])
	seed.close()
	policies := []struct {
		name, header string
		work         int64
	}{{"incumbent", "predicted", 0}, {"select", "select", 0}, {"explicit", "all", 0},
		{"cost-4096", "predicted", 4096}, {"cost-1024", "predicted", 1024}, {"cost-256", "predicted", 256},
		{"joint-1024", "all", 1024}, {"joint-256", "all", 256}}
	if reverse {
		slices.Reverse(policies)
	}
	for _, p := range policies {
		t.Run(p.name, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
			l.open()
			t.Cleanup(l.close)
			timing := fb13CPU()
			if p.name != "incumbent" {
				rec, candidate, stats, err := c.candidate(p.header, p.work)
				mustOK(t, err)
				mustOK(t, l.s.stageCompiledAuthority(t.Context(), candidate, 0))
				_, _, err = l.s.authProveContext(t.Context(), &rec, nil, 0)
				mustOK(t, err)
				mustOK(t, l.s.authPublish(&rec))
				_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
				mustOK(t, err)
				l.offline(func() {})
				l.verifyOK("DF11 candidate exact and reachable after native pack")
				stats["family"], stats["lane"], stats["build_cpu_ns"] = family, p.name, (fb13CPU() - timing).Nanoseconds()
				df0Log(t, "DF11_POLICY", stats)
			}
			df8ControlReceipt(t, l, family, p.name, "visible", len(objects), objects[len(objects)-1])
			df11Read(t, l, family, p.name, objects, confirm)
			if confirm && p.name == "joint-1024" {
				df11OldVerify(t, l, family, p.name)
			}
		})
	}
	if confirm {
		t.Run("native-rebuild", func(t *testing.T) {
			t.Setenv("ZEROS3_ARCHIVE_EXPLICIT_HEADERS", "1")
			t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "1024")
			start := fb13CPU()
			l := df10Seed(t, family, "archive", objects)
			df0Log(t, "DF11_NATIVE_BUILD", map[string]any{"family": family, "cpu_ns": (fb13CPU() - start).Nanoseconds()})
			info := df10ArchiveGeometry(t, l, objects[len(objects)-1])
			df0Log(t, "DF11_NATIVE_GEOMETRY", info)
			df8ControlReceipt(t, l, family, "native-rebuild", "visible", len(objects), objects[len(objects)-1])
			df11Read(t, l, family, "native-rebuild", objects, true)
			df11OldVerify(t, l, family, "native-rebuild")
		})
	}

	for _, lane := range []string{"cdc", "relative", "mixed"} {
		t.Run(lane, func(t *testing.T) {
			l := df10Seed(t, family, lane, objects)
			df11Read(t, l, family, lane, objects, false)
		})
	}
}

func TestDF11Development(t *testing.T) {
	df10RequireFixtures(t)
	for _, family := range []string{"lua", "libiconv"} {
		t.Run(family, func(t *testing.T) { df11Family(t, family, df10Inputs(t, family), false, false) })
	}
}
func TestDF11Confirmation(t *testing.T) {
	input := df11Fixtures(t)
	families := []string{"gdbm", "geosphere"}
	reverse := os.Getenv("ZEROS3_DF11_REVERSE") == "1"
	if reverse {
		slices.Reverse(families)
	}
	for _, family := range families {
		t.Run(family, func(t *testing.T) { df11Family(t, family, input[family], true, reverse) })
	}
}

func df11OldVerify(t *testing.T, l *authLab, family, lane string) {
	t.Helper()
	old := os.Getenv("ZEROS3_DF11_OLD")
	if old == "" {
		return
	}
	l.close()
	_, message, exit := runZeros3CLI(t, old, "verify", "-deep", "-store", l.dir)
	if exit != 0 {
		t.Fatalf("previous reader failed %d: %s", exit, message)
	}
	df0Log(t, "DF11_OLD_READER", map[string]any{"family": family, "lane": lane, "exit": exit})
}

func TestDF11NativeConfiguration(t *testing.T) {
	objects := df10Inputs(t, "lua")
	t.Setenv("ZEROS3_ARCHIVE_EXPLICIT_HEADERS", "1")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "1024")
	l := df10Seed(t, "lua", "archive", objects)
	info := df10ArchiveGeometry(t, l, objects[len(objects)-1])
	if info["predicted_blocks"] != 0 || info["kind"] != repKindGzip {
		t.Fatalf("native context option did not produce the existing explicit gzip shape: %v", info)
	}
	df11OldVerify(t, l, "lua", "native-rebuild")
}
