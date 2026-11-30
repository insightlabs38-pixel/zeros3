//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func df13Policy() OptimizePolicy {
	p := df3Policy("archive-joint-read")
	p.AuthPolicy = AuthPolicy{Order: "oldest", Apply: true, AllowDelta: true, Bucket: "b",
		MinObject: 4096, MaxDepth: 3, MaxBases: 2, Candidates: 4, PriceCurrentStorage: true}
	p.ReadWeight, p.WholeWeight, p.MigrationWeight, p.MinGain = 0, 0, 1e-9, 1e-9
	p.Canonical, p.Executables, p.Splice, p.SparseFiles = false, false, false, false
	p.Locality, p.Oracle, p.RetainDeltaPlans = []int{0}, true, true
	return p
}

func df13Eligible(g *rgGraph, v int32) []int32 {
	nd := g.nodes[v]
	var bases []int32
	for i, base := range g.nodes {
		u := int32(i)
		if u != v && base.live && base.obj != nil && base.obj.bucket == nd.obj.bucket &&
			base.sk != nil && base.size <= xdMaxObject && g.canonOrderOK(v, u) {
			bases = append(bases, u)
		}
	}
	slices.SortFunc(bases, func(a, b int32) int { return bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]) })
	return bases
}

func df13Exhaustive(g *rgGraph, v int32) rgCandSet {
	bases := df13Eligible(g, v)
	multi := make([][]int32, 0)
	for i, base := range bases {
		for _, other := range bases[i+1:] {
			multi = append(multi, []int32{base, other})
		}
	}
	return rgCandSet{singles: bases, multi: multi}
}

func df13Chronological(g *rgGraph, v int32) rgCandSet {
	target := g.nodes[v]
	bases := slices.DeleteFunc(df13Eligible(g, v), func(u int32) bool {
		return g.nodes[u].obj.key != target.obj.key || !g.nodes[u].obj.t.Before(target.obj.t)
	})
	slices.SortStableFunc(bases, func(a, b int32) int { return g.nodes[b].obj.t.Compare(g.nodes[a].obj.t) })
	return rgCandSet{singles: bases[:min(len(bases), g.pol.Candidates)]}
}

// Price a candidate by replacing only its target while keeping every other
// visible node and its selected CDC bytes. This includes dependency pins and
// shared record counts. It is a modeled marginal, separate from native packing.
func df13AuditOptions(t *testing.T, family, lane string, g *rgGraph) {
	t.Helper()
	if g == nil {
		return
	}
	cdc := g.currentSel()
	for i, node := range g.nodes {
		for k, o := range node.opts {
			if o.kind == rgCDC {
				cdc[i] = int32(k)
			}
		}
	}
	original := newRGEval(g, cdc).bytes
	for i, node := range g.nodes {
		if !node.live {
			continue
		}
		var singles, pairs int
		bestSingle, bestPair := int64(0), int64(0)
		var best string
		for k, opt := range node.opts {
			if opt.kind != rgDelta {
				continue
			}
			sel := slices.Clone(cdc)
			sel[i] = int32(k)
			gain := original - newRGEval(g, sel).bytes
			if len(opt.bases) == 1 {
				singles++
				if gain > bestSingle {
					bestSingle, best = gain, g.nodes[opt.bases[0]].obj.key
				}
			} else {
				pairs++
				bestPair = max(bestPair, gain)
			}
			names := make([]string, 0, len(opt.bases))
			for _, base := range opt.bases {
				names = append(names, g.nodes[base].obj.key)
			}
			df0Log(t, "DF13_OPTION", map[string]any{"family": family, "lane": lane, "target": node.obj.key,
				"bases": names, "marginal": gain, "option": fmt.Sprintf("%x", opt.sum)})
		}
		df0Log(t, "DF13_TARGET", map[string]any{"family": family, "lane": lane, "target": node.obj.key,
			"valid_single": singles, "valid_pair": pairs, "best_single_gain": bestSingle, "best_pair_gain": bestPair, "best_single": best})
	}
}

func df13Native(t *testing.T, family, lane string, objects []df0Object, hook func(*rgGraph, int32) rgCandSet) {
	t.Helper()
	install := func(ctx context.Context, l *authLab) {
		p := df13Policy()
		p.discover = hook
		switch lane {
		case "sketch", "persistent":
			p.Discovery = "sketch"
		case "oracle":
			p.discover = df13Exhaustive
		case "chronology":
			p.discover = df13Chronological
		}
		var indexBytes int64
		if lane == "persistent" || lane == "region-index" {
			prepare := time.Now()
			stage, err := l.s.buildAuthSimilarityStage()
			mustOK(t, err)
			mustOK(t, l.s.publishAuthSimilarityStage(filepath.Base(stage.Directory)))
			query, err := l.s.openCurrentAuthSimilarityQuery()
			mustOK(t, err)
			defer query.close()
			p.similarity = query
			err = filepath.WalkDir(stage.Directory, func(path string, ent os.DirEntry, err error) error {
				if err != nil || !ent.Type().IsRegular() {
					return err
				}
				info, err := ent.Info()
				if err == nil {
					indexBytes += info.Size()
				}
				return err
			})
			mustOK(t, err)
			df0Log(t, "DF13_PERSISTENT", map[string]any{"family": family, "lane": lane,
				"committed_index_bytes": indexBytes, "build_open_ns": time.Since(prepare).Nanoseconds()})
		}

		var graph *rgGraph
		var exposure int64
		p.observeDiscovery = func(g *rgGraph, v int32, found rgCandSet) {
			graph = g
			var single []string
			var multi [][]string
			for _, u := range found.singles {
				exposure += g.nodes[u].size
				single = append(single, g.nodes[u].obj.key)
			}
			for _, set := range found.multi {
				var names []string
				for _, u := range set {
					exposure += g.nodes[u].size
					names = append(names, g.nodes[u].obj.key)
				}
				multi = append(multi, names)
			}
			df0Log(t, "DF13_NOMINATED", map[string]any{"family": family, "lane": lane,
				"target": g.nodes[v].obj.key, "single": single, "multi": multi})
		}
		start, ioStart := fb13CPU(), satCounterFile("/proc/self/io")
		report, err := l.s.AuthorityOptimize(ctx, p)
		mustOK(t, err)
		if report.Failed != 0 {
			t.Fatalf("native plan publication failed: %+v", report.Changes)
		}
		var sourceBytes, misses int64
		if graph != nil {
			sourceBytes, misses = graph.wc.bytes.Load(), graph.wc.misses.Load()
		}
		df0Log(t, "DF13_GRAPH", map[string]any{"family": family, "lane": lane, "report": report,
			"base_exposure_bytes": exposure, "source_loaded_bytes": sourceBytes, "source_cache_misses": misses,
			"cpu_ns": (fb13CPU() - start).Nanoseconds(), "io": satDiff(ioStart, satCounterFile("/proc/self/io"))})
		df13AuditOptions(t, family, lane, graph)
	}
	if family != "chronology" {
		df8NativeHistoryWithMode(t, family, lane, "custom-detached", objects, install)
		return
	}
	// Repeated writes to one key produce real retained S3 revisions. The
	// generic history helper expects a distinct live name per version.
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, object := range objects {
		l.put(object.key, object.raw)
	}
	install(t.Context(), l)
	_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("DF13 retained same-key revisions")
	df8ControlReceipt(t, l, family, lane, "visible", len(objects), objects[len(objects)-1])
}

func df13Objects(keys []string, bodies ...[]byte) []df0Object {
	objects := make([]df0Object, len(keys))
	for i, key := range keys {
		objects[i] = df0Object{key: "version/" + key, raw: bodies[i]}
	}
	return objects
}

func df13Generated() map[string][]df0Object {
	random := rand.New(rand.NewPCG(1303721, 18161))
	body := func(n int) []byte {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(random.Uint32())
		}
		return p
	}
	mutated := func(b []byte, n int) []byte {
		out := slices.Clone(b)
		for range n {
			pos := random.IntN(len(out))
			out[pos] ^= 1 + byte(random.IntN(255))
		}
		return out
	}
	motif := body(138 << 10)
	embedded := slices.Concat(body(280<<10), motif, body(335<<10))
	target := slices.Concat(motif[:43<<10], body(1303), motif[43<<10:])
	containment := df13Objects([]string{"archive", "t0", "t1", "t2", "t3", "component"}, embedded,
		slices.Concat(motif[:21<<10], body(110<<10)), slices.Concat(body(60<<10), motif[:22<<10], body(50<<10)),
		slices.Concat(body(60<<10), motif[:23<<10], body(50<<10)), slices.Concat(motif[:24<<10], body(110<<10)), target)

	common, different := body(80<<10), body(63<<10)
	tail := body(31 << 10)
	complement := df13Objects([]string{"repeat-a", "repeat-b", "repeat-c", "repeat-d", "secondary", "combined"},
		slices.Concat(common, body(77<<10)), slices.Concat(mutated(common, 16), body(71<<10)),
		slices.Concat(mutated(common, 23), body(78<<10)), slices.Concat(mutated(common, 31), body(80<<10)),
		slices.Concat(body(32<<10), different, body(45<<10)), slices.Concat(different, tail, common))

	cheap := bytes.Repeat([]byte("fixed textual boilerplate and revision metadata\n"), 2300)
	valuable := body(80 << 10)
	economic := df13Objects([]string{"boiler-a", "boiler-b", "boiler-c", "boiler-d", "rare", "value"},
		slices.Concat(cheap, body(59<<10)), slices.Concat(body(60<<10), cheap), slices.Concat(cheap, body(70<<10)),
		slices.Concat(body(52<<10), cheap), slices.Concat(body(5211), valuable, body(65<<10)),
		slices.Concat(cheap, valuable, body(5221)))

	unrelated := df13Objects([]string{"random-a", "random-b", "random-c", "random-d"},
		body(120<<10), body(133<<10), body(161<<10), body(202<<10))
	base := body(118 << 10)
	chronology := df13Objects([]string{"same", "same", "same", "cross-key"}, base,
		mutated(base, 32), mutated(base, 80), mutated(base, 114))
	return map[string][]df0Object{"containment": containment, "complement": complement, "economic": economic,
		"unrelated": unrelated, "chronology": chronology}
}

func df13TarMembers(t *testing.T, raw []byte, requested []string) map[string][]byte {
	t.Helper()
	out := make(map[string][]byte)
	reader := tar.NewReader(bytes.NewReader(raw))
	for {
		h, err := reader.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		_, name, _ := strings.Cut(h.Name, "/")
		if slices.Contains(requested, name) {
			data, err := io.ReadAll(reader)
			mustOK(t, err)
			out[name] = data
		}
	}
	if len(out) != len(requested) {
		t.Fatalf("missing archive members: got %v, want %v", slices.Sorted(maps.Keys(out)), requested)
	}
	return out
}

func df13Lua(t *testing.T, dir string) []df0Object {
	t.Helper()
	var keys []string
	var bodies [][]byte
	for _, release := range []string{"5.4.6", "5.4.7", "5.4.8"} {
		raw, err := os.ReadFile(filepath.Join(dir, "lua-"+release+".tar"))
		mustOK(t, err)
		names := []string{"src/lparser.c", "src/lvm.c"}
		members := df13TarMembers(t, raw, names)
		for _, name := range names {
			keys, bodies = append(keys, release+"/"+name), append(bodies, members[name])
		}
	}
	return df13Objects(keys, bodies...)
}

func TestDF13Audit(t *testing.T) {
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	families := df13Generated()
	if root := os.Getenv("ZEROS3_DF13_LUA"); root != "" {
		families["lua-members"] = df13Lua(t, root)
	}
	for _, family := range slices.Sorted(maps.Keys(families)) {
		t.Run(family, func(t *testing.T) {
			for _, lane := range []string{"sketch", "region", "persistent", "region-index", "chronology", "oracle"} {
				t.Run(lane, func(t *testing.T) { df13Native(t, family, lane, families[family], nil) })
			}
		})
	}
}
