//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func df3Policy(lane string) OptimizePolicy {
	p := OptimizePolicy{
		AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
		Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true,
	}
	p.CompiledTransforms = lane != "archive" && lane != "archive-packed" && lane != "archive-read" && lane != "archive-joint-read"
	p.PackSmall = lane == "sequential-read" || lane == "joint-read-no-cohort" || lane == "archive-packed" || lane == "archive-joint-read" || lane == "joint" || lane == "sequential" || lane == "joint-read" || lane == "joint-no-cohort"
	p.JointPlacement = lane == "joint-read-no-cohort" || lane == "archive-joint-read" || lane == "joint" || lane == "joint-stock" || lane == "joint-read" || lane == "joint-no-cohort"
	p.CohortExchange = p.JointPlacement && lane != "joint-no-cohort" && lane != "joint-read-no-cohort"
	if lane == "sequential-read" || lane == "joint-read-no-cohort" || lane == "joint-read" || lane == "archive-read" || lane == "archive-joint-read" {
		p.ReadWeight, p.WholeWeight = 2, 3
	}
	p.Oracle = p.JointPlacement && lane != "archive-joint-read" && lane != "joint-read-no-cohort"
	return p
}

func df3Optimize(t *testing.T, l *authLab, family, lane, state string, p OptimizePolicy) {
	t.Helper()
	df3OptimizeWithin(t, l, family, lane, state, p, 75*time.Second)
}

func df3OptimizeWithin(t *testing.T, l *authLab, family, lane, state string, p OptimizePolicy, limit time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	before := gf8WriteAccounting(t)
	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	start, cpu := time.Now(), fb13CPU()
	report, err := l.s.AuthorityOptimize(ctx, p)
	mustOK(t, err)
	runtime.ReadMemStats(&memAfter)
	if report.Failed != 0 {
		t.Fatalf("failed optimizer publication: %+v", report.Changes)
	}
	finish, err := l.s.finishAuthorityArchivePlacement(ctx, p.ReserveFreeBytes, p.PackSmall, p.MigrationWeight)
	mustOK(t, err)
	after := gf8WriteAccounting(t)
	for k := range after {
		after[k] -= before[k]
	}
	df0Log(t, "DF3OPT", map[string]any{"family": family, "lane": lane, "state": state, "wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": int64(fb13CPU() - cpu), "io": after,
		"planning_allocated_bytes": memAfter.TotalAlloc - memBefore.TotalAlloc, "planning_live_heap_bytes": memAfter.HeapAlloc, "planning_gc_cycles": memAfter.NumGC - memBefore.NumGC, "heap_mib": report.HeapMiB, "oracle_partitions": report.OracleParts, "options": report.Options, "components": report.Components, "evals": report.Evals, "plannable": report.Planned, "oracle": report.Oracle, "local": report.Local,
		"changes": report.Changes, "applied": report.Applied, "candidate_seconds": report.CandidateSeconds, "search_seconds": report.SearchSeconds,
		"record_repack_read": finish.Repack.BytesRead, "record_repack_written": finish.Repack.BytesWritten, "compaction": finish.Compact})
}

func df3Read(t *testing.T, l *authLab, family, lane, state string, target df0Object) {
	t.Helper()
	queries := df0Queries(len(target.raw), 48, 49333)
	queries = slices.DeleteFunc(queries, func(q df0Query) bool { return q.kind == "put" })
	for round := range 2 {
		if round == 1 {
			slices.Reverse(queries)
		}
		row := df0SignedRun(t, l, target, queries, 1, false)
		row["family"], row["lane"], row["state"], row["round"] = family, lane, state, round
		df0Log(t, "DF3READ", row)
	}
	l.close()
	t.Run("cold", func(t *testing.T) { df0Trial(t, l, target, lane, 0, 1, 1, true, false) })
	l.open()
}

func df3History(t *testing.T, family, lane string, objs []df0Object) {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	for _, o := range objs {
		l.put(o.key, o.raw)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	p := df3Policy(lane)
	df3Optimize(t, l, family, lane, "visible", p)
	df2Allocation(t, l, family, lane, "visible", objs)
	last := objs[len(objs)-1]
	df3Read(t, l, family, lane, "visible", last)
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
	for _, o := range objs[:len(objs)-1] {
		mustOK(t, l.s.DeleteObject("b", o.key))
		delete(l.want, o.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, p.PackSmall, 0)
	mustOK(t, err)
	df2Allocation(t, l, family, lane, "snapshot-retained", objs[len(objs)-1:])
	mustOK(t, l.s.deleteSnapshot(id))
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, p.PackSmall, 0)
	mustOK(t, err)
	df2Allocation(t, l, family, lane, "pruned-keep", objs[len(objs)-1:])
	// Price re-encoding and staging the chosen closure before replacing the
	// survivor's body. Existing authority and CDC candidates remain eligible.
	p.MigrationWeight = 0.20
	df3Optimize(t, l, family, lane, "pruned-reoptimized", p)
	df2Allocation(t, l, family, lane, "pruned-reoptimized", objs[len(objs)-1:])
	l.exact("DF3 after native survivor reoptimization")
}

func TestDF3NativePanel(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" {
		t.Skip("requires pinned fixtures")
	}
	rows := df3FixtureRows()
	for _, r := range rows {
		t.Run(r.family, func(t *testing.T) {
			if strings.TrimSpace(os.Getenv("ZEROS3_DF3_CONFIRM")) == "" && (r.family == "jq" || r.family == "libevent") {
				t.Skip("confirmation unopened")
			}
			objs := df2Inputs(t, r.family, root+"/"+r.family, r.files...)
			for _, n := range []int{2, len(objs)} {
				t.Run(fmt.Sprintf("n%d", n), func(t *testing.T) {
					lanes := []string{"archive", "archive-packed", "candidate-stock", "sequential", "joint-stock", "joint", "joint-no-cohort", "joint-read"}
					if os.Getenv("ZEROS3_DF3_REVERSE") == "1" {
						slices.Reverse(lanes)
					}
					for _, lane := range lanes {
						t.Run(lane, func(t *testing.T) { df3History(t, r.family, lane, objs[:n]) })
					}
				})
			}
		})
	}
}

func TestDF3CmarkLoosePlacement(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" {
		t.Skip("requires known cmark fixtures")
	}
	objs := df2Inputs(t, "cmark", root+"/cmark", "cmark-0.30.2.tar.gz", "cmark-0.30.3.tar.gz")
	for _, candidate := range []string{"dense", "relative"} {
		t.Run(candidate, func(t *testing.T) {
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			a, b := objs[0], objs[1]
			l.put(a.key, a.raw)
			l.put(b.key, b.raw)
			mustOK(t, l.s.ensureFeature(agFeature))
			if candidate == "relative" {
				df2PublishVariant(t, l, a, b, "cmark", false, true)
			} else {
				gf7Publish(t, l, a.raw, b.raw, l.man(a.key), l.man(b.key))
			}
			_, err := l.s.finishAuthorityArchive(t.Context(), 0)
			mustOK(t, err)
			df2Allocation(t, l, "cmark", candidate, "stock", objs)
			l.close()
			before, _, _ := fb13Allocation(t, l.dir)
			l.open()
			reach, err := l.s.reachabilityScan(false, nil)
			mustOK(t, err)
			stage, err := l.s.compactLive(reach.liveSet(), compactOptions{
				TargetBytes: 1 << 20, MinBytes: 1 << 20 / packMinFraction, Compress: true, Layout: layoutLocality, PackSmall: true})
			mustOK(t, err)
			df2Allocation(t, l, "cmark", candidate, "priced-small-pack", objs)
			l.close()
			after, _, _ := fb13Allocation(t, l.dir)
			l.open()
			if candidate == "relative" && (after >= before || stage.PacksWritten == 0) {
				t.Fatal("expected eligible loose relative cohort to reduce allocation")
			}
			l.exact("after small-cohort placement")
			df0Log(t, "DF3PACK", map[string]any{"candidate": candidate, "before": before, "after": after, "pack_bytes": stage.PackBytes, "pack_files": stage.PacksWritten})
		})
	}
}

func TestDF3RetentionSequence(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" {
		t.Skip("requires known curl fixtures")
	}
	objs := df2Inputs(t, "curl", root+"/curl", "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz")
	for _, lane := range []string{"keep", "reactive", "rewrite-priced", "defer"} {
		t.Run(lane, func(t *testing.T) {
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			for _, o := range objs {
				l.put(o.key, o.raw)
			}
			mustOK(t, l.s.ensureFeature(agFeature))
			first := objs[0]
			for _, o := range objs[1:] {
				df2PublishVariant(t, l, first, o, "curl", false, true)
			}
			_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, err)
			df2Allocation(t, l, "curl", lane, "start", objs)
			p := df3Policy("joint")
			p.WholeWeight = 3
			p.ReadWeight = 0.5
			p.MigrationWeight = 0
			if lane == "rewrite-priced" {
				p.MigrationWeight = 0.20
			}
			for _, drop := range []int{2, 3} {
				for _, o := range objs[:drop] {
					if _, visible := l.want[o.key]; visible {
						mustOK(t, l.s.DeleteObject("b", o.key))
						delete(l.want, o.key)
					}
				}
				l.offline(func() {
					_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
					mustOK(t, err)
				})
				state := fmt.Sprintf("retained-%d", len(objs)-drop)
				if lane != "keep" && (lane != "defer" || drop == 3) {
					df3Optimize(t, l, "curl", lane, state, p)
				} else {
					before := gf8WriteAccounting(t)
					finish, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
					mustOK(t, err)
					after := gf8WriteAccounting(t)
					df0Log(t, "DF3CARRY", map[string]any{"family": "curl", "lane": lane, "state": state,
						"disk_write_bytes": after["write_bytes"] - before["write_bytes"], "repack_bytes": finish.Repack.BytesWritten})
				}
				df2Allocation(t, l, "curl", lane, state, objs[drop:])
				l.exact("after retention transition")
			}
		})
	}
}

func df3FixedHistory(t *testing.T, family, lane string, objs []df0Object) {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	for _, o := range objs {
		l.put(o.key, o.raw)
	}
	if lane != "cdc" {
		mustOK(t, l.s.ensureFeature(agFeature))
		for i := 1; i < len(objs); i++ {
			b, mode := i-1, "distance-corrected"
			switch lane {
			case "gf2":
				mode = "bitpatch"
			case "oldest":
				b = 0
			case "periodic":
				b = (i - 1) / 2 * 2
			case "relative-adjacent":
				mode = "relative"
			case "relative-oldest":
				b, mode = 0, "relative"
			}
			base, target := objs[b], objs[i]
			c, err := prepareCompiledAuthority(t.Context(), l.man(base.key), l.man(target.key), base.raw, target.raw, mode)
			if err != nil {
				df0Log(t, "DF3REFUSAL", map[string]any{"family": family, "lane": lane, "target": target.key, "reason": err.Error()})
				continue
			}
			mustOK(t, l.s.stageCompiledAuthority(t.Context(), c, 0))
			rec := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
			_, _, err = l.s.authProve(rec, 3)
			mustOK(t, err)
			mustOK(t, l.s.authPublish(rec))
		}
	}
	_, err := l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	df2Allocation(t, l, family, lane, "fixed-visible", objs)
	df3Read(t, l, family, lane, "fixed-visible", objs[len(objs)-1])
}

func TestDF3FixedBaselines(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" {
		t.Skip("requires fixtures")
	}
	rows := df3FixtureRows()
	for _, r := range rows {
		t.Run(r.family, func(t *testing.T) {
			if os.Getenv("ZEROS3_DF3_CONFIRM") == "" && (r.family == "jq" || r.family == "libevent") {
				t.Skip("confirmation unopened")
			}
			objs := df2Inputs(t, r.family, root+"/"+r.family, r.files...)
			for _, lane := range []string{"cdc", "gf2", "adjacent", "oldest", "periodic", "relative-adjacent", "relative-oldest"} {
				t.Run(lane, func(t *testing.T) { df3FixedHistory(t, r.family, lane, objs) })
			}
		})
	}
}

func df3FixtureRows() []struct {
	family string
	files  []string
} {
	return []struct {
		family string
		files  []string
	}{
		{"curl", []string{"curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz"}},
		{"cmark", []string{"cmark-0.30.2.tar.gz", "cmark-0.30.3.tar.gz", "cmark-0.31.0.tar.gz", "cmark-0.31.1.tar.gz"}},
		{"jq", []string{"jq-1.6.tar.gz", "jq-1.7.tar.gz", "jq-1.7.1.tar.gz", "jq-1.8.0.tar.gz"}},
		{"libevent", []string{"libevent-2.1.9-beta.tar.gz", "libevent-2.1.10-stable.tar.gz", "libevent-2.1.11-stable.tar.gz", "libevent-2.1.12-stable.tar.gz"}},
	}
}

// Exercise a larger native graph with several source cohorts and two isolated
// direct objects. The payload changes model abrupt content shifts and small edits.
func TestDF3Scale(t *testing.T) {
	if os.Getenv("ZEROS3_DF3_FIXTURES") == "" {
		t.Skip("research panel")
	}
	for _, lane := range []string{"candidate-stock", "joint", "joint-no-cohort"} {
		t.Run(lane, func(t *testing.T) {
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			var objects []df0Object
			for i := range 24 {
				content := genRandomBytes(int64(160+i/6), 90<<10)
				for j := range 7 {
					at := 1000 + (i*729+j*4273)%85000
					content[at] ^= byte(i + j + 1)
				}
				if i == 8 || i == 19 {
					content = genRandomBytes(int64(821+i), 85<<10)
				}
				o := df0Object{key: fmt.Sprintf("version/%02d", i), raw: df3Gzip(t, content, fmt.Sprintf("version-%02d.tar", i))}
				l.put(o.key, o.raw)
				objects = append(objects, o)
			}
			p := df3Policy(lane)
			p.Canonical, p.Splice = false, false
			p.MaxEvals = 12000
			p.Oracle = false
			df3Optimize(t, l, "generated-24", lane, "visible", p)
			df2Allocation(t, l, "generated-24", lane, "visible", objects)
			last := objects[len(objects)-1]
			l.exact("cohort scale")
			df3Read(t, l, "generated-24", lane, "visible", last)
		})
	}
}

// Repack the same verified closure in different native physical orders.
// This leaves the source selection and archive compiler out of the comparison.
func TestDF3PlacementOrder(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" {
		t.Skip("requires known curl fixtures")
	}
	objs := df2Inputs(t, "curl", root+"/curl", "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz")
	seed := newAuthLab(t)
	seed.s.writeBinaryManifests = true
	for _, o := range objs {
		seed.put(o.key, o.raw)
	}
	mustOK(t, seed.s.ensureFeature(agFeature))
	for _, o := range objs[1:] {
		df2PublishVariant(t, seed, objs[0], o, "curl", false, true)
	}
	_, err := seed.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	seed.close()
	for _, order := range []struct {
		name   string
		layout packLayout
	}{{"digest", layoutDigest}, {"locality", layoutLocality}, {"reconstruction", layoutRecon}} {
		t.Run(order.name, func(t *testing.T) {
			l := &authLab{dir: t.TempDir(), t: t}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
			l.open()
			defer l.close()
			reach, err := l.s.reachabilityScan(false, nil)
			mustOK(t, err)
			res, err := l.s.repack(&reach, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: order.layout})
			mustOK(t, err)
			df0Log(t, "DF3REPACK", map[string]any{"family": "curl", "lane": order.name, "read_bytes": res.BytesRead, "written_bytes": res.BytesWritten})
			df2Allocation(t, l, "curl", order.name, "relative-oldest", objs)
			df3Read(t, l, "curl", order.name, "relative-oldest", objs[len(objs)-1])
		})
	}
}

func TestDF3ServiceControls(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" || os.Getenv("ZEROS3_DF3_CONFIRM") == "" {
		t.Skip("requires frozen confirmation inputs")
	}
	for _, row := range df3FixtureRows() {
		if row.family != "libevent" {
			continue
		}
		objs := df2Inputs(t, row.family, root+"/"+row.family, row.files...)
		last := objs[len(objs)-1]
		for _, lane := range []string{"archive-packed", "joint-read"} {
			t.Run(lane, func(t *testing.T) {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				for _, o := range objs {
					l.put(o.key, o.raw)
				}
				mustOK(t, l.s.ensureFeature(agFeature))
				df3Optimize(t, l, row.family, lane, "service-seed", df3Policy(lane))
				l.close()
				t.Run("mixed-maintenance", func(t *testing.T) { df0Trial(t, l, last, lane, 0, 2, 24, false, true) })
				t.Run("namespace", func(t *testing.T) { df2NamespaceControl(t, l, row.family, lane, last) })
			})
		}
	}
}

// Same read weights isolate candidate generation, joint placement and
// cohort exchange at the signed-read frontier.
func TestDF3ReadMatchedControls(t *testing.T) {
	root := os.Getenv("ZEROS3_DF3_FIXTURES")
	if root == "" || os.Getenv("ZEROS3_DF3_CONFIRM") == "" {
		t.Skip("requires confirmation fixtures")
	}
	for _, r := range df3FixtureRows() {
		if r.family != "jq" && r.family != "libevent" {
			continue
		}
		t.Run(r.family, func(t *testing.T) {
			objs := df2Inputs(t, r.family, root+"/"+r.family, r.files...)
			for _, lane := range []string{"archive-read", "archive-joint-read", "sequential-read", "joint-read-no-cohort"} {
				t.Run(lane, func(t *testing.T) { df3History(t, r.family, lane, objs) })
			}
		})
	}
}
