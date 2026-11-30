//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"slices"
	"testing"
)

type df9Interval struct{ start, end int }

// Sum the covered coded intervals of each immutable definition once.
func df9CoveredBits(intervals []df9Interval) int {
	slices.SortFunc(intervals, func(a, b df9Interval) int { return a.start - b.start })
	covered, end := 0, 0
	for _, span := range intervals {
		covered += max(0, span.end-max(end, span.start))
		end = max(end, span.end)
	}
	return covered
}

func TestDF9CatalogPageDiagnostics(t *testing.T) {
	for _, input := range []struct{ env, split string }{
		{"ZEROS3_DF9_DEVELOPMENT", "development"},
		{"ZEROS3_DF9_CONFIRMATION", "confirmation"},
	} {
		root := os.Getenv(input.env)
		if root == "" {
			continue
		}
		for family, objects := range df9FixtureObjects(t, root, input.split) {
			inputs, parsed, roots := df9Prepare(t, family, objects)
			if len(inputs) == 0 {
				continue
			}
			for _, size := range []int{256, 512, 1024, 2048, 4096} {
				plans := slices.Clone(parsed)
				price := newCompressor(true)
				catalog, err := buildDetachedDeflateCatalog(t.Context(), inputs, plans, size, price)
				mustOK(t, err)
				original, _, err := detachedDeflateMakePages(t.Context(), catalog.cells)
				mustOK(t, err)
				pages, table, err := detachedDeflateMakePagesBounded(t.Context(), catalog.cells, 32<<10)
				mustOK(t, err)
				changed := !slices.EqualFunc(original, pages, bytes.Equal)
				if input.split == "confirmation" && changed {
					t.Fatalf("%s %d changed the frozen confirmation payload", family, size)
				}
				df0Log(t, "DF9_PAGE_LIMIT_AUDIT", map[string]any{"family": family, "cell": size,
					"prior_pages": len(original), "bounded_pages": len(pages), "layout_changed": changed})
				for _, page := range pages {
					if len(page) > 32<<10 {
						t.Fatalf("%s %d emitted a %d-byte page", family, size, len(page))
					}
				}
				frames, priced := df9BuildFrames(t, plans, pages, price)
				last := slices.Index(roots, len(objects)-1)
				selections, _ := df9Selections(frames, priced, last)
				freePackets := slices.Clone(frames)
				for j := range freePackets {
					freePackets[j].detached.bytes = 0
				}
				_, independentFloor, _ := df9Closure(freePackets, priced, df9Prices{pages: true})
				df0Log(t, "DF9_FREE_PACKET_FLOOR", map[string]any{
					"family": family, "cell": size, "fixed_raw_and_page_record_bytes": independentFloor,
				})
				for _, policy := range []string{"visible", "survivor"} {
					intervals := make(map[*detachedDeflateCell][]df9Interval)
					pageIDs := make(map[int]bool)
					for i, f := range frames {
						if !selections[policy][i] || (policy == "survivor" && f.root != last) {
							continue
						}
						for _, use := range plans[f.root].blocks[f.block].uses {
							c := use.cell
							if c == nil {
								continue
							}
							pageIDs[c.page] = true
							intervals[c] = append(intervals[c], df9Interval{c.positions[use.begin], c.positions[use.begin+len(use.target)]})
						}
					}
					var pagesBits, usefulBits, definitionsBytes int
					for id := range pageIDs {
						pagesBits += len(pages[id]) * 8
					}
					for c, spans := range intervals {
						usefulBits += df9CoveredBits(spans)
						definitionsBytes += (c.positions[len(c.tokens)] + int(table.Lit[256]) + 7) / 8
					}
					df0Log(t, "DF9_EXACT_PAGE_USE", map[string]any{"family": family, "cell": size, "objective": policy,
						"pages": len(pageIDs), "page_bits": pagesBits, "referenced_definition_bytes": definitionsBytes, "decision_bits_used": usefulBits})
					if last >= 0 {
						var mask []bool
						for i, f := range frames {
							if f.root == last {
								mask = append(mask, selections[policy][i])
							}
						}
						c, err := materializeDetachedDeflate(t.Context(), inputs[last], plans[last], pages, table, mask)
						if df9Refusal(err) {
							df0Log(t, "DF9_REFUSAL", map[string]any{"family": family, "cell": size, "phase": "read-work", "error": err.Error()})
							continue
						}
						mustOK(t, err)
						df9ExactReadWork(t, family, size, policy, len(inputs[last].wire), c)
					}
				}
			}
		}
	}
}

func TestDF9PerTargetParseFallback(t *testing.T) {
	root, m4 := os.Getenv("ZEROS3_DF9_DEVELOPMENT"), os.Getenv("ZEROS3_DF8_CONFIRMATION")
	if root == "" || m4 == "" {
		t.Skip("requires pinned tzdata and M4 bounds fixture")
	}
	objects := df9FixtureObjects(t, root, "development")["tzdata"]
	objects[1].raw = df8Fixtures(t, "confirmation")["m4"][2].original(t, m4)
	inputs, plans, roots := df9Prepare(t, "tzdata-m4-refusal-control", objects)
	if !slices.Equal(roots, []int{0, 2}) {
		t.Fatalf("unexpected eligible cohort roots: %v", roots)
	}
	price := newCompressor(true)
	catalog, err := buildDetachedDeflateCatalog(t.Context(), inputs, plans, 1024, price)
	mustOK(t, err)
	pages, table, err := detachedDeflateMakePagesBounded(t.Context(), catalog.cells, 32<<10)
	mustOK(t, err)
	frames, priced := df9BuildFrames(t, plans, pages, price)
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	active, _ := df9Selections(frames, priced, 1)
	df9Install(t, t.Context(), l, "tzdata-m4-refusal-control", "page", objects, roots, true, plans, pages, table, frames, active["visible"])
	absent, err := l.s.authLoad(sha256.Sum256(objects[1].raw))
	mustOK(t, err)
	if absent != nil {
		t.Fatal("per-target refusal changed the ineligible object's authority")
	}
	compiled, err := l.s.authLoad(sha256.Sum256(objects[2].raw))
	mustOK(t, err)
	if compiled == nil || compiled.Form != authFormRep {
		t.Fatal("the eligible target after the refusal was not published")
	}
	l.offline(func() {})
	l.verifyOK("eligible DF9 candidates coexist with refused target")
	l.exact("signed CDC fallback and eligible targets")
}

func TestDF9SharedPageRebate(t *testing.T) {
	record := func(i byte, price int64) df9Record { return df9Record{[32]byte{i}, price} }
	pages := []df9Record{record(8, 16), record(9, 2)}
	frames := []df9Frame{
		{root: 0, raw: record(1, 20), detached: record(4, 3), pages: []int{0, 1}, eligible: true},
		{root: 1, raw: record(2, 20), detached: record(4, 3), pages: []int{0}, eligible: true},
		{root: 2, raw: record(3, 8), detached: record(5, 1), pages: []int{1}, eligible: true},
		{root: 1, raw: record(3, 8), detached: record(6, 1), eligible: false},
	}
	got, cost, raw := df9Closure(frames, pages, df9Prices{pages: true, rootPage: 1})
	if want := []bool{true, true, false, false}; !slices.Equal(want, got) || cost != 32 || raw != 48 {
		t.Fatalf("selection %v, cost %d, raw %d", got, cost, raw)
	}
}

// profileCompiledAuthority verified each exact frame using the unchanged
// native replay, including every source-record span it requested. Use
// those frame descriptors to measure the logical work of the same
// signed request geometry. Bulk pack prefetch is reported separately.
func df9ExactReadWork(t *testing.T, family string, size int, policy string, n int, c *compiledAuthCandidate) {
	type work struct{ Frames, UniquePages int }
	measure := func(off, width int) work {
		var out work
		pages := make(map[[32]byte]bool)
		for _, f := range c.frames {
			if int(f.start) >= off+width || int(f.end) <= off {
				continue
			}
			out.Frames++
			for _, id := range f.components[1:] {
				pages[id] = true
			}
		}
		out.UniquePages = len(pages)
		return out
	}
	first := make(map[string]work)
	first["whole"] = measure(0, n)
	for _, q := range []struct {
		key string
		n   int
	}{{"range4", 4 << 10}, {"range64", 64 << 10}} {
		width := min(n, q.n)
		first[q.key] = measure((n-width)/3, width)
	}
	warm := make(map[string][]work)
	for _, q := range df0Queries(n, 24, 903881) {
		switch q.kind {
		case "whole":
			warm[q.kind] = append(warm[q.kind], measure(0, n))
		case "range4", "range64":
			warm[q.kind] = append(warm[q.kind], measure(q.off, q.n))
		}
	}
	df0Log(t, "DF9_EXACT_READ_WORK", map[string]any{"family": family, "cell": size, "objective": policy, "isolated": first, "round": warm})
}

// The full catalog sweep retains compiler scratch while benchmarking
// several masks. In this control each store releases that scratch
// before the first request and starts from a fresh garbage collection.
func TestDF9IsolatedReadHeap(t *testing.T) {
	root := os.Getenv("ZEROS3_DF9_CONFIRMATION")
	if root == "" {
		t.Skip("requires pinned GNU libiconv history")
	}
	t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
	t.Setenv("ZEROS3_DF8_HEAP", "1")
	for _, lane := range []string{"detached-native", "cell1024-visible"} {
		t.Run(lane, func(t *testing.T) {
			objects := df9FixtureObjects(t, root, "confirmation")["libiconv"]
			l := newAuthLab(t)
			mustOK(t, l.s.ensureFeature(agFeature))
			for _, o := range objects {
				l.put(o.key, o.raw)
			}
			df9InstallHeapControl(t, l, objects, lane)
			_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, err)
			l.offline(func() {})
			l.verifyOK("heap control reopened exact")
			runtime.GC()
			df8SignedHistoryRead(t, l, "libiconv", lane, "isolated-heap", len(objects), objects[len(objects)-1])
		})
	}
}

func df9InstallHeapControl(t *testing.T, l *authLab, objects []df0Object, lane string) {
	t.Helper()
	ctx := t.Context()
	inputs := df8DetachedInputs(l, objects)
	if lane == "detached-native" {
		candidates, err := prepareDetachedDeflate(ctx, inputs)
		mustOK(t, err)
		records, _, err := df9StageProve(ctx, l, candidates)
		mustOK(t, err)
		for _, rec := range records {
			mustOK(t, l.s.authPublish(rec))
		}
		return
	}
	plans, err := parseDetachedDeflate(ctx, inputs)
	mustOK(t, err)
	price := newCompressor(true)
	catalog, err := buildDetachedDeflateCatalog(ctx, inputs, plans, 1024, price)
	mustOK(t, err)
	pages, table, err := detachedDeflateMakePagesBounded(ctx, catalog.cells, 32<<10)
	mustOK(t, err)
	frames, priced := df9BuildFrames(t, plans, pages, price)
	active, _ := df9Selections(frames, priced, 2)
	df9Install(t, ctx, l, "libiconv", lane, objects, []int{0, 1, 2}, false, plans, pages, table, frames, active["visible"])
}
