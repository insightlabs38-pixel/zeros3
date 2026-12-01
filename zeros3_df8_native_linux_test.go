//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

func df8NativeControl(t *testing.T, family, lane string, objects []df0Object) {
	t.Helper()
	df8NativeHistory(t, family, lane, objects, nil)
}

func df8NativeHistory(t *testing.T, family, lane string, objects []df0Object, install func(context.Context, *authLab)) {
	t.Helper()
	df8NativeHistoryWithMode(t, family, lane, lane, objects, install)
}

func df8NativeHistoryWithMode(t *testing.T, family, lane, mode string, objects []df0Object, install func(context.Context, *authLab)) {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	limit := 4 * time.Minute
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF8_BUILD_MINUTES")); err == nil && v > 0 {
		limit = time.Duration(v) * time.Minute // DF16: slower opt-in encoders; the default stays 4 minutes
	}
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	var startMem, endMem runtime.MemStats
	runtime.ReadMemStats(&startMem)
	startIO := satCounterFile("/proc/self/io")
	start, startCPU := time.Now(), fb13CPU()
	switch mode {
	case "archive", "archive-read", "mixed":
		p := df3Policy("archive-joint-read")
		if lane == "archive" {
			p.ReadWeight, p.WholeWeight = 0, 0
		} else if lane == "mixed" {
			p = df3Policy("joint-read")
		}
		df3Optimize(t, l, family, lane, "visible", p)
	case "gf2", "dense-adjacent", "relative-adjacent", "relative-oldest":
		for i, target := range objects[1:] {
			mode, at := "distance-corrected", i
			switch lane {
			case "gf2":
				mode = "bitpatch"
			case "relative-adjacent":
				mode = "relative"
			case "relative-oldest":
				mode, at = "relative", 0
			}
			base := objects[at]
			when, cpu := time.Now(), fb13CPU()
			c, err := prepareCompiledAuthority(ctx, l.man(base.key), l.man(target.key), base.raw, target.raw, mode)
			if err != nil {
				df0Log(t, "DF8_CONTROL_REFUSAL", map[string]any{"family": family, "lane": lane, "key": target.key, "error": err.Error()})
				continue
			}
			df0Log(t, "DF8_CONTROL_PHASE", map[string]any{"family": family, "lane": lane, "key": target.key, "phase": "compile",
				"wall_ns": time.Since(when).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
			mustOK(t, l.s.stageCompiledAuthority(ctx, c, 0))
			rec := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
			when, cpu = time.Now(), fb13CPU()
			_, _, err = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, err)
			df0Log(t, "DF8_CONTROL_PHASE", map[string]any{"family": family, "lane": lane, "key": target.key, "phase": "proof",
				"wall_ns": time.Since(when).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
			mustOK(t, l.s.authPublish(rec))
		}
	case "custom-detached", "detached-native", "detached-tape", "detached-tape-anchor-cdc", "detached-incumbent-runs", "detached-incumbent-adjacent", "detached-neighbor-frames", "detached-overlap-runs", "detached-overlap-shared":
		install(ctx, l)
	case "cdc":
	default:
		t.Fatal("unknown DF8 control lane")
	}
	afterStage := satCounterFile("/proc/self/io")
	_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	runtime.ReadMemStats(&endMem)
	df0Log(t, "DF8_CONTROL_BUILD", map[string]any{"family": family, "lane": lane, "versions": len(objects),
		"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - startCPU).Nanoseconds(),
		"allocated_bytes": endMem.TotalAlloc - startMem.TotalAlloc, "heap_bytes_after": endMem.HeapAlloc,
		"stage_io": satDiff(startIO, afterStage), "placement_io": satDiff(afterStage, satCounterFile("/proc/self/io"))})
	l.offline(func() {})
	l.verifyOK("native DF8 control visible and exact")
	last := objects[len(objects)-1]
	df8ControlReceipt(t, l, family, lane, "visible", len(objects), last)
	df8SignedHistoryRead(t, l, family, lane, "visible", len(objects), last)
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	if len(entries) != len(objects) {
		t.Fatal("history snapshot omitted releases")
	}
	id := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
		SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
	retireIO := satCounterFile("/proc/self/io")
	for _, o := range objects[:len(objects)-1] {
		mustOK(t, l.s.DeleteObject("b", o.key))
		delete(l.want, o.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.verifyOK("native DF8 snapshot-pinned history")
	df8ControlReceipt(t, l, family, lane, "snapshot", len(objects), last)
	snapshotIO := satCounterFile("/proc/self/io")
	mustOK(t, l.s.deleteSnapshot(id))
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("native DF8 closure after source retirement")
	l.exact("native DF8 signed survivor exactness")
	df8ControlReceipt(t, l, family, lane, "pruned", len(objects), last)
	if os.Getenv("ZEROS3_DF9_READ_TRACE") == "1" && df9MeasureSurvivorReads(lane) {
		df8SignedHistoryRead(t, l, family, lane, "pruned", len(objects), last)
	}
	df0Log(t, "DF8_RETIRE_IO", map[string]any{"family": family, "lane": lane, "versions": len(objects),
		"prune_under_snapshot": satDiff(retireIO, snapshotIO), "expire_and_gc": satDiff(snapshotIO, satCounterFile("/proc/self/io"))})
}

func df8ControlReceipt(t *testing.T, l *authLab, family, lane, state string, n int, last df0Object) {
	t.Helper()
	total, packs, manifests := fb13Allocation(t, l.dir)
	if os.Getenv("ZEROS3_DF9_READ_TRACE") == "1" {
		df9PackCost(t, l.dir, family, lane, state, packs)
	}
	rec, err := l.s.authLoad(sha256.Sum256(last.raw))
	mustOK(t, err)
	form := "cdc"
	if rec != nil {
		form = authFormName(rec.Form)
	}
	df0Log(t, "DF8_CONTROL_ALLOC", map[string]any{"family": family, "lane": lane, "state": state, "versions": n,
		"alloc": total, "packs": packs, "manifests": manifests, "last_form": form})
}

func df8SignedHistoryRead(t *testing.T, l *authLab, family, lane, state string, n int, last df0Object) {
	t.Helper()
	var lineage *df9ReadLineage
	if os.Getenv("ZEROS3_DF9_READ_TRACE") == "1" {
		lineage = df9ReadMembers(t, l, last)
	}
	if os.Getenv("ZEROS3_DF8_ISOLATE_COLD") == "1" {
		queries := []df0Query{{kind: "whole"}}
		for _, size := range []int{4096, 65536} {
			kind := "range4"
			if size > 4096 {
				kind = "range64"
			}
			width := min(size, len(last.raw))
			queries = append(queries, df0Query{kind: kind, n: width, off: (len(last.raw) - width) / 3})
		}
		for _, first := range queries {
			l.close()
			cold := df0DropPages(t, l.dir)
			l.open()
			row := df8MeasuredSigned(t, l, last, []df0Query{first}, lineage)
			row["family"], row["lane"], row["state"], row["versions"] = family, lane, state, n
			row["cold_class"], row["initial_eviction"] = first.kind, cold
			df0Log(t, "DF8_SIGNED_COLD", row)
		}
	}
	q := df0Queries(len(last.raw), 24, 903881)
	q = slices.DeleteFunc(q, func(q df0Query) bool { return q.kind == "put" })
	l.close()
	eviction := df0DropPages(t, l.dir)
	l.open()
	for round := range 2 {
		if round == 1 {
			slices.Reverse(q)
		}
		row := df8MeasuredSigned(t, l, last, q, lineage)
		row["family"], row["lane"], row["state"], row["versions"], row["round"] = family, lane, state, n, round
		if round == 0 {
			row["initial_eviction"] = eviction
		}
		df0Log(t, "DF8_SIGNED", row)
	}
}

func df8MeasuredSigned(t *testing.T, l *authLab, object df0Object, q []df0Query, lineage *df9ReadLineage) (result map[string]any) {
	t.Helper()
	if lineage != nil {
		defer df9TraceSigned(l, lineage)(&result)
	}
	if os.Getenv("ZEROS3_DF8_HEAP") != "1" {
		return df0SignedRun(t, l, object, q, 1, false)
	}
	var start runtime.MemStats
	runtime.ReadMemStats(&start)
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	defer func() {
		close(done)
		high := <-peak
		if result != nil {
			result["heap_start_bytes"] = start.HeapAlloc
			result["heap_peak_sampled_bytes"] = high
		}
	}()
	return df0SignedRun(t, l, object, q, 1, false)
}

func TestDF8DevelopmentNativeControls(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned curl and Lua archives")
	}
	meta := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(meta)) {
		t.Run(family, func(t *testing.T) {
			var data []df0Object
			for i, f := range meta[family] {
				raw, _, _ := f.read(t, root)
				data = append(data, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
			}
			for _, n := range []int{2, len(data)} {
				t.Run(fmt.Sprintf("n%d", n), func(t *testing.T) {
					for _, lane := range []string{"cdc", "archive", "archive-read", "gf2", "dense-adjacent", "relative-adjacent", "relative-oldest", "mixed"} {
						t.Run(lane, func(t *testing.T) { df8NativeControl(t, family, lane, data[:n]) })
					}
				})
			}
		})
	}
}

func df8PriorBytePhrases(t *testing.T, split, env string) {
	root := os.Getenv(env)
	if root == "" {
		t.Skip("requires pinned DF8 input")
	}
	byFamily := df8Fixtures(t, split)
	for _, family := range slices.Sorted(maps.Keys(byFamily)) {
		t.Run(family, func(t *testing.T) {
			var input [][]byte
			for _, f := range byFamily[family] {
				wire := f.original(t, root)
				input = append(input, wire)
			}
			gf3NativePhraseCase(t, family, input, 384<<10, []string{"phrase-locality"})
		})
	}
}

func TestDF8PriorBytePhrasesDevelopment(t *testing.T) {
	df8PriorBytePhrases(t, "development", "ZEROS3_DF8_DEVELOPMENT")
}
