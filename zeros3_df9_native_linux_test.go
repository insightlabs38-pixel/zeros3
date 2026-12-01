//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func df9FixtureObjects(t *testing.T, root, split string) map[string][]df0Object {
	t.Helper()
	data, err := os.ReadFile("testing-harnesses/deep-frontier/DF9/fixtures.tsv")
	mustOK(t, err)
	families := make(map[string][]df0Object)
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 0 || fields[0] != split {
			continue
		}
		family := fields[1]
		wire, err := os.ReadFile(filepath.Join(root, fields[2]))
		mustOK(t, err)
		id := sha256.Sum256(wire)
		if hex.EncodeToString(id[:]) != fields[4] {
			t.Fatalf("fixture %s wire digest mismatch", fields[2])
		}
		families[family] = append(families[family], df0Object{key: fmt.Sprintf("version/%02d", len(families[family])), raw: wire})
	}
	return families
}

func df9Input(object df0Object) detachedDeflateInput {
	id := sha256.Sum256(object.raw)
	return detachedDeflateInput{wire: object.raw, manifest: manifestV1{
		ObjectSHA256: hex.EncodeToString(id[:]), TotalLength: int64(len(object.raw))}}
}

func df9Refusal(err error) bool {
	return errors.Is(err, errRepLimit) || errors.Is(err, repDFErrLimit) ||
		errors.Is(err, errRepUnsupported) || errors.Is(err, errDeflateTranslate)
}

// Keep the chronological anchor. Eligible targets can compile even
// when another target refuses. The existing production entry point
// keeps its original all-or-nothing policy.
func df9Prepare(t *testing.T, family string, objects []df0Object) ([]detachedDeflateInput, []detachedDeflatePlan, []int) {
	t.Helper()
	var inputs []detachedDeflateInput
	var plans []detachedDeflatePlan
	var roots []int
	for i, object := range objects {
		input := df9Input(object)
		plan, _, err := parseDetachedDeflateInput(input)
		if df9Refusal(err) {
			df0Log(t, "DF9_REFUSAL", map[string]any{"family": family, "key": object.key, "phase": "parse", "error": err.Error()})
			if i == 0 {
				return nil, nil, nil
			}
			continue
		}
		mustOK(t, err)
		inputs, plans, roots = append(inputs, input), append(plans, plan), append(roots, i)
	}
	return inputs, plans, roots
}

func df9BuildFrames(t *testing.T, plans []detachedDeflatePlan, pages [][]byte, price *packCompressor) ([]df9Frame, []df9Record) {
	t.Helper()
	pageRecords := make([]df9Record, len(pages))
	rawIDs := make(map[[32]byte]bool)
	for i, page := range pages {
		pageRecords[i] = df9RecordOf(price, page)
	}
	var frames []df9Frame
	for i, p := range plans {
		all := make(map[int]bool)
		for _, b := range p.blocks {
			for _, u := range b.uses {
				if u.cell != nil {
					all[u.cell.page] = true
				}
			}
		}
		trial := detachedDeflateOffsets(pages, all)
		for j, b := range p.blocks {
			f := df9Frame{root: i, block: j, raw: df9RecordOf(price, b.raw)}
			rawIDs[f.raw.id] = true
			if !b.frame.Raw {
				packet := detachedDeflatePacket(b, trial)
				f.detached = df9RecordOf(price, packet)
				f.eligible = len(packet) <= translateMaxFramePacket
				for _, u := range b.uses {
					if u.cell != nil {
						f.pages = append(f.pages, u.cell.page)
					}
				}
				slices.Sort(f.pages)
				f.pages = slices.Compact(f.pages)
			}
			frames = append(frames, f)
		}
	}
	for _, p := range pageRecords {
		if rawIDs[p.id] {
			t.Fatal("cross-sign record alias requires a different model")
		}
	}
	for _, f := range frames {
		if f.eligible && rawIDs[f.detached.id] {
			t.Fatal("cross-sign packet alias requires a different model")
		}
	}
	return frames, pageRecords
}

func df9Selections(frames []df9Frame, pages []df9Record, last int) (map[string][]bool, map[string]int64) {
	selected := make(map[string][]bool)
	prices := make(map[string]int64)
	local := make([]bool, len(frames))
	for i, f := range frames {
		local[i] = f.eligible && f.detached.bytes < f.raw.bytes
	}
	selected["local"] = local
	_, prices["page_free"], prices["raw_private"] = df9Closure(frames, pages, df9Prices{})
	selected["page"], prices["page"], _ = df9Closure(frames, pages, df9Prices{pages: true})
	// 36 bytes for a binary member and roughly 48 bytes for the compressed
	// JSON hash, size and punctuation. Charge translated frame headers
	// separately. These are declared surrogates rather than FS block prices.
	policy := df9Prices{pages: true, rootPage: 84, translatedHeader: 96}
	selected["visible"], prices["visible"], _ = df9Closure(frames, pages, policy)
	selected["snapshot"], prices["snapshot"], _ = df9Closure(frames, pages, policy)
	survivor := slices.DeleteFunc(slices.Clone(frames), func(f df9Frame) bool { return f.root != last })
	selected["survivor"], prices["survivor"], prices["survivor_raw_private"] = df9Closure(survivor, pages, policy)
	full := slices.Clone(selected["visible"])
	for i, f := range frames {
		if f.root == last {
			full[i], selected["survivor"] = selected["survivor"][0], selected["survivor"][1:]
		}
	}
	selected["survivor"] = full
	selected["raw"] = make([]bool, len(frames))
	return selected, prices
}

func df9Coverage(plans []detachedDeflatePlan, catalog detachedDeflateCatalog, pages [][]byte, table translateSourceBlock, pageRecords []df9Record, frames []df9Frame, selected []bool) map[string]any {
	var eligible, active, matched, potential, tokens, rawSaving, shared, private int
	used := make(map[*detachedDeflateCell]bool)
	largestPage, packedPageBytes := 0, 0
	pageSet := make(map[int]bool)
	rootPages := make(map[[2]int]bool)
	for _, cell := range catalog.cells {
		if cell.versions&(cell.versions-1) != 0 {
			shared++
		}
	}
	for i, f := range frames {
		b := plans[f.root].blocks[f.block]
		tokens += len(plans[f.root].stream.Blocks[f.block].Tokens)
		if f.eligible {
			eligible++
			rawSaving += int(max(0, f.raw.bytes-f.detached.bytes))
		}
		if selected[i] {
			active++
			private += int(f.detached.bytes) - packRecordBytes
		}
		for _, u := range b.uses {
			if u.cell == nil {
				continue
			}
			if f.eligible {
				potential += len(u.target)
			}
			if selected[i] {
				matched += len(u.target)
				used[u.cell] = true
				pageSet[u.cell.page] = true
				rootPages[[2]int{f.root, u.cell.page}] = true
			}
		}
	}
	useful, pageBytes := 0, 0
	for cell := range used {
		useful += (cell.positions[len(cell.tokens)] + int(table.Lit[256]) + 7) / 8
	}
	for i := range pageSet {
		pageBytes += len(pages[i])
		packedPageBytes += int(pageRecords[i].bytes)
		largestPage = max(largestPage, len(pages[i]))
	}
	return map[string]any{"frames": len(frames), "eligible_frames": eligible, "selected_frames": active,
		"decisions": tokens, "potential_matched_decisions": potential, "selected_matched_decisions": matched,
		"cells": len(catalog.cells), "shared_cells": shared, "used_cells": len(used), "potential_private_savings": rawSaving,
		"trial_translated_private_bytes": private, "pages": len(pageSet), "root_page_refs": len(rootPages),
		"useful_definition_bytes": useful, "activated_page_logical_bytes": pageBytes, "activated_pages_with_pack_entries": packedPageBytes, "max_activated_page_bytes": largestPage}
}

type df9StageMetrics struct {
	StageCPU, ProofCPU time.Duration
	StageIO, ProofIO   map[string]int64
}

func df9StageProve(ctx context.Context, l *authLab, candidates []*compiledAuthCandidate) ([]*authRecord, df9StageMetrics, error) {
	var result df9StageMetrics
	startCPU, startIO := fb13CPU(), satCounterFile("/proc/self/io")
	var records []*authRecord
	for _, c := range candidates {
		if c == nil {
			continue
		}
		if err := l.s.stageCompiledAuthority(ctx, c, 0); err != nil {
			return nil, result, err
		}
		records = append(records, &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root})
	}
	result.StageCPU = fb13CPU() - startCPU
	ioAfterStage := satCounterFile("/proc/self/io")
	result.StageIO = satDiff(startIO, ioAfterStage)
	startCPU = fb13CPU()
	for _, rec := range records {
		if _, err := l.s.repClosureOf(rec.Root); err != nil {
			return nil, result, err
		}
		if _, _, err := l.s.authProveContext(ctx, rec, nil, 0); err != nil {
			return nil, result, err
		}
	}
	result.ProofCPU = fb13CPU() - startCPU
	result.ProofIO = satDiff(ioAfterStage, satCounterFile("/proc/self/io"))
	return records, result, nil
}

func df9Install(t *testing.T, ctx context.Context, l *authLab, family, lane string, objects []df0Object, roots []int, rawOnCDC bool,
	plans []detachedDeflatePlan, pages [][]byte, table translateSourceBlock, frames []df9Frame, active []bool) {
	t.Helper()
	start := fb13CPU()
	selections := make([][]bool, len(plans))
	for i, f := range frames {
		selections[f.root] = append(selections[f.root], active[i])
	}
	var candidates []*compiledAuthCandidate
	unique := make(map[[32]byte][]byte)
	recipeBytes, sources, indexBytes := 0, 0, 0
	for i, p := range plans {
		o := objects[roots[i]]
		if rawOnCDC && !slices.Contains(selections[i], true) {
			df0Log(t, "DF9_FALLBACK", map[string]any{"family": family, "lane": lane, "key": o.key, "reason": "no selected detachable frames"})
			continue
		}
		c, err := materializeDetachedDeflate(ctx, detachedDeflateInput{manifest: l.man(o.key), wire: o.raw}, p, pages, table, selections[i])
		if df9Refusal(err) {
			df0Log(t, "DF9_REFUSAL", map[string]any{"family": family, "lane": lane, "key": o.key, "phase": "materialize", "error": err.Error()})
			continue
		}
		mustOK(t, err)
		df8AssertDetached(t, l, objects, c)
		rep, err := unmarshalRep(c.records[c.root.Rep], repProdLimits)
		mustOK(t, err)
		idx, err := parseDeflateTranslate(rep.Recipe)
		mustOK(t, err)
		recipeBytes += len(rep.Recipe)
		indexBytes += len(c.records[c.root.Rep]) - len(rep.Recipe)
		sources += len(idx.index.Sources)
		for id, data := range c.records {
			unique[id] = data
		}
		candidates = append(candidates, c)
	}
	cpu := fb13CPU() - start
	records, phase, err := df9StageProve(ctx, l, candidates)
	mustOK(t, err)
	for _, rec := range records {
		mustOK(t, l.s.authPublish(rec))
	}
	price := newCompressor(true)
	var logical, payload int
	for _, data := range unique {
		logical += len(data)
		payload += detachedDeflatePackedPrice(price, data)
	}
	df0Log(t, "DF9_MATERIALIZED", map[string]any{"family": family, "lane": lane, "targets": len(records), "unique_records": len(unique),
		"logical_bytes": logical, "independent_packed_payload_bytes": payload, "pack_record_overhead_bytes": len(unique) * packRecordBytes,
		"root_recipe_bytes": recipeBytes, "root_member_metadata_bytes": indexBytes, "root_source_count": sources,
		"encode_cpu_ns": cpu.Nanoseconds(), "proof_cpu_ns": phase.ProofCPU.Nanoseconds(), "stage_cpu_ns": phase.StageCPU.Nanoseconds(), "stage_io": phase.StageIO, "proof_io": phase.ProofIO})
}

// A CDC fallback changes bytes only for a root with no chosen frame.
// Identical masks and identical fallback behavior generate the same
// authenticated components. Time their native store once per cell size.
func df9SelectionKey(frames []df9Frame, active []bool, rawOnCDC bool) string {
	var any [8]bool
	key := make([]byte, len(active)+len(any))
	for i, b := range active {
		if b {
			key[i] = 1
			any[frames[i].root] = true
		}
	}
	if rawOnCDC {
		for _, f := range frames {
			if !any[f.root] {
				key[len(active)+f.root] = 1
			}
		}
	}
	return string(key)
}

func df9Compare(t *testing.T, root, split string, reverse bool) {
	t.Helper()
	t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
	t.Setenv("ZEROS3_DF8_HEAP", "1")
	t.Setenv("ZEROS3_DF9_READ_TRACE", "1")
	filter := os.Getenv("ZEROS3_DF9_LANES")
	includes := func(lane string) bool { return filter == "" || slices.Contains(strings.Split(filter, ","), lane) }
	families := df9FixtureObjects(t, root, split)
	for _, family := range slices.Sorted(maps.Keys(families)) {
		objects := families[family]
		t.Run(family, func(t *testing.T) {
			baselines := []string{"cdc", "archive", "archive-read", "gf2", "dense-adjacent", "relative-adjacent", "relative-oldest", "mixed", "detached-native"}
			sizes := []int{256, 512, 1024, 2048, 4096}
			if reverse {
				slices.Reverse(baselines)
				slices.Reverse(sizes)
			}
			runBaselines := func() {
				for _, lane := range baselines {
					if !includes(lane) {
						continue
					}
					t.Run(lane, func(t *testing.T) {
						if lane != "detached-native" {
							df8NativeControl(t, family, lane, objects)
							return
						}
						df8NativeHistory(t, family, lane, objects, func(ctx context.Context, l *authLab) {
							start := fb13CPU()
							c, err := prepareDetachedDeflate(ctx, df8DetachedInputs(l, objects))
							if df9Refusal(err) {
								df0Log(t, "DF9_REFUSAL", map[string]any{"family": family, "lane": lane, "phase": "cohort", "error": err.Error()})
								return
							}
							mustOK(t, err)
							compile := fb13CPU() - start
							records, phase, err := df9StageProve(ctx, l, c)
							mustOK(t, err)
							for _, r := range records {
								mustOK(t, l.s.authPublish(r))
							}
							df0Log(t, "DF9_INCUMBENT", map[string]any{"family": family, "compile_cpu_ns": compile.Nanoseconds(), "proof_cpu_ns": phase.ProofCPU.Nanoseconds(), "stage_cpu_ns": phase.StageCPU.Nanoseconds(), "stage_io": phase.StageIO})
						})
					})
				}
			}
			if !reverse {
				runBaselines()
			}
			inputs, parsed, roots := df9Prepare(t, family, objects)
			if len(inputs) > 0 {
				for _, size := range sizes {
					t.Run(fmt.Sprint(size), func(t *testing.T) {
						ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
						defer cancel()
						plans := slices.Clone(parsed)
						done, peak := make(chan struct{}), make(chan uint64, 1)
						go df4HeapPeak(done, peak)
						start := fb13CPU()
						price := newCompressor(true)
						catalog, err := buildDetachedDeflateCatalog(ctx, inputs, plans, size, price)
						mustOK(t, err)
						pages, table, err := detachedDeflateMakePagesBounded(ctx, catalog.cells, 32<<10)
						mustOK(t, err)
						frames, priced := df9BuildFrames(t, plans, pages, price)
						last := slices.Index(roots, len(objects)-1)
						selected, bounds := df9Selections(frames, priced, last)
						close(done)
						df0Log(t, "DF9_CATALOG", map[string]any{"family": family, "cell": size, "bounds": bounds,
							"compile_and_model_cpu_ns": (fb13CPU() - start).Nanoseconds(), "heap_peak_sampled_bytes": <-peak})
						policies := []string{"local", "page", "visible", "survivor", "visible-cdc", "survivor-cdc", "snapshot", "raw"}
						selected["visible-cdc"], selected["survivor-cdc"] = selected["visible"], selected["survivor"]
						run := make(map[string]string)
						if reverse {
							slices.Reverse(policies)
						}
						for _, policy := range policies {
							stats := df9Coverage(plans, catalog, pages, table, priced, frames, selected[policy])
							stats["family"], stats["cell"], stats["policy"] = family, size, policy
							df0Log(t, "DF9_COVERAGE", stats)
							if policy == "snapshot" || policy == "raw" && size != 1024 {
								continue
							}
							lane := fmt.Sprintf("cell%d-%s", size, policy)
							if !includes(lane) {
								continue
							}
							rawOnCDC := strings.HasSuffix(policy, "-cdc")
							key := df9SelectionKey(frames, selected[policy], rawOnCDC)
							if alias, ok := run[key]; ok {
								df0Log(t, "DF9_NATIVE_ALIAS", map[string]any{"family": family, "lane": lane, "same_selection_as": alias})
								continue
							}
							run[key] = lane
							t.Run(policy, func(t *testing.T) {
								df8NativeHistoryWithMode(t, family, lane, "custom-detached", objects, func(ctx context.Context, l *authLab) {
									df9Install(t, ctx, l, family, lane, objects, roots, rawOnCDC, plans, pages, table, frames, selected[policy])
								})
							})
						}
					})
				}
			}
			if reverse {
				runBaselines()
			}
		})
	}
}

func TestDF9PageAwareDevelopment(t *testing.T) {
	root := os.Getenv("ZEROS3_DF9_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned DF9 development inputs")
	}
	df9Compare(t, root, "development", false)
}

func TestDF9PageAwareConfirmation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF9_CONFIRMATION")
	if root == "" {
		t.Skip("requires pinned DF9 confirmation inputs")
	}
	df9Compare(t, root, "confirmation", os.Getenv("ZEROS3_DF9_REVERSE") == "1")
}

// Observe actual native pack reads. Membership is loaded before timing.
// Classification is coarse for non-translator roots, which still report
// their pack record and native pack-window work.
type df9ReadLineage struct{ frames, pages map[[32]byte]bool }

func df9ReadMembers(t *testing.T, l *authLab, object df0Object) *df9ReadLineage {
	t.Helper()
	var out df9ReadLineage
	auth, err := l.s.authLoad(sha256.Sum256(object.raw))
	mustOK(t, err)
	if auth != nil && auth.Form == authFormRep {
		raw, err := l.s.casRead(auth.Root.Rep)
		mustOK(t, err)
		r, err := unmarshalRep(raw, repProdLimits)
		mustOK(t, err)
		if r.Kind == repKindDeflateTranslate {
			parsed, err := parseDeflateTranslate(r.Recipe)
			mustOK(t, err)
			out.pages, out.frames = make(map[[32]byte]bool), make(map[[32]byte]bool)
			for _, id := range parsed.index.Sources {
				out.pages[id] = true
			}
			for _, f := range parsed.index.Frames {
				out.frames[f.Program] = true
			}
		}
	}
	return &out
}

func df9TraceSigned(l *authLab, lineage *df9ReadLineage) func(*map[string]any) {
	var mu sync.Mutex
	seenFrames, seenPages := make(map[[32]byte]bool), make(map[[32]byte]bool)
	var reads, frameReads, pageReads, physical int64
	prior := l.s.packTrace
	trace := &packTrace{OnRecord: func(id *[32]byte, _ int32, _ int64, stored, _ uint32, _ byte, _, _ int64) {
		mu.Lock()
		defer mu.Unlock()
		reads++
		physical += int64(stored)
		if lineage.pages[*id] {
			pageReads++
			seenPages[*id] = true
		}
		if lineage.frames[*id] {
			frameReads++
			seenFrames[*id] = true
		}
	}}
	l.s.packTrace = trace
	return func(result *map[string]any) {
		l.s.packTrace = prior
		if *result == nil {
			return
		}
		(*result)["signed_pack_reads"] = reads
		(*result)["signed_packed_payload_bytes"] = physical
		(*result)["signed_pack_window_reads"] = trace.WinReads.Load()
		(*result)["signed_frame_packet_reads"] = frameReads
		(*result)["signed_unique_frame_packets"] = len(seenFrames)
		(*result)["signed_source_page_reads"] = pageReads
		(*result)["signed_unique_source_pages"] = len(seenPages)
	}
}

func df9MeasureSurvivorReads(lane string) bool {
	if os.Getenv("ZEROS3_DF9_SURVIVOR_READS") == "1" { // DF17: every lane
		return true
	}
	switch lane {
	case "cdc", "archive", "relative-oldest", "detached-native":
		return true
	}
	return strings.HasSuffix(lane, "-survivor") || strings.HasSuffix(lane, "-survivor-cdc")
}

func df9PackCost(t *testing.T, root, family, lane, state string, allocated int64) {
	t.Helper()
	var extent, indexes, headers, records int64
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || filepath.Ext(path) != ".pack" {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		layout, err := readPackIndexIdentity(f, info.Size())
		if err != nil {
			return err
		}
		extent += info.Size()
		indexes += int64(layout.length)
		headers += packHeaderSize + packFooterSize
		records += int64(layout.count)
		return nil
	})
	mustOK(t, err)
	df0Log(t, "DF9_PACK", map[string]any{"family": family, "lane": lane, "state": state,
		"pack_extent": extent, "pack_block_rounding": allocated - extent,
		"pack_records": records, "pack_index_bytes": indexes, "pack_record_headers": records * packRecordHeaderSize,
		"pack_envelope_bytes": headers, "pack_payload_bytes": extent - indexes - headers - records*packRecordHeaderSize})
}
