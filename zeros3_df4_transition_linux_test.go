//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type df4Transition struct {
	PublishNS, FinalizeNS, CPU              int64
	PublishWrites, FinalizeWrites, Repacked int64
}

func df4Move(t *testing.T, l *authLab, name string, publish func(context.Context)) df4Transition {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 75*time.Second)
	defer cancel()
	startIO := satCounterFile("/proc/self/io")
	cpu, start := fb13CPU(), time.Now()
	publish(ctx)
	published := time.Now()
	publishIO := satCounterFile("/proc/self/io")
	finish, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	finalized := time.Now()
	endIO := satCounterFile("/proc/self/io")
	result := df4Transition{
		PublishNS: published.Sub(start).Nanoseconds(), FinalizeNS: finalized.Sub(published).Nanoseconds(),
		CPU: int64(fb13CPU() - cpu), PublishWrites: publishIO["write_bytes"] - startIO["write_bytes"],
		FinalizeWrites: endIO["write_bytes"] - publishIO["write_bytes"], Repacked: finish.Repack.BytesWritten,
	}
	df0Log(t, "DF4MIGRATE", map[string]any{"name": name, "phase": result, "publish_io": satDiff(startIO, publishIO),
		"finalize_io": satDiff(publishIO, endIO), "compaction": finish.Compact})
	return result
}

type df4Steady struct {
	allocation int64
	cpuPerRead float64
	resident   int
}

func df4MeasureSteady(t *testing.T, l *authLab, o df0Object, name string) df4Steady {
	t.Helper()
	tot, packs, manifests := fb13Allocation(t, l.dir)
	srv, signer := newTestServerAndSignerFor(t, l.s)
	var cache *df4Overlay
	if name == "cache" {
		cache = newDF4Overlay("lru", 1<<20)
		srv.researchReplay = func(ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
			return cache.serve(l.s, ctx, bucket, key, man)
		}
	}
	server := httptest.NewServer(srv)
	defer server.Close()
	client := &http.Client{Timeout: 30 * time.Second}
	q := df4Request{kind: "whole", path: "/b/" + o.key, payload: o.raw, digest: sha256.Sum256(o.raw)}
	df4SignedPhase(t, l, server, signer, client, name, "warmup", []df4Request{q, q}, 1, 0)
	requests := make([]df4Request, 256)
	for i := range requests {
		requests[i] = q
	}
	cpu := df4SignedPhase(t, l, server, signer, client, name, "steady", requests, 1, 0)
	rec, err := l.s.authLoad(q.digest)
	mustOK(t, err)
	form := "cdc"
	if rec != nil {
		form = string(rec.Form)
	}
	df0Log(t, "DF4ALLOCATION", map[string]any{"name": name, "form": form, "total": tot, "packs": packs, "manifests": manifests})
	result := df4Steady{allocation: tot, cpuPerRead: float64(cpu) / float64(len(requests))}
	if cache != nil {
		a, f := cache.counts()
		df0Log(t, "DF4STEADYCACHE", map[string]any{"cache": a, "flights": f})
		if a.Hits < 256 || f.Producers != 1 {
			t.Fatalf("warm cache not established: %+v %+v", a, f)
		}
		result.resident = a.Resident
	}
	return result
}

// Price measured CPU and byte costs under explicitly varied hypothetical rates.
// The prices and demand sequences are sensitivity inputs, not measured SLAs.
func df4AnalyzeMigration(t *testing.T, compact, cache, direct df4Steady, promote, revert df4Transition) {
	t.Helper()
	traces := map[string][]int{
		"short-spike": {12, 12, 180, 12, 12, 12, 12, 12},
		"sustained":   {12, 12, 180, 180, 180, 180, 180, 180, 180, 180, 180, 180},
		"oscillating": {12, 180, 12, 180, 12, 180, 12, 180, 12, 180},
		"ramp":        {12, 24, 48, 96, 192, 384, 768, 192, 48, 12},
	}
	const nsPerWriteByte = 8.0
	switchCost := func(m df4Transition) float64 {
		return float64(m.CPU) + nsPerWriteByte*float64(m.PublishWrites+m.FinalizeWrites)
	}
	// One measured compact replay seeds a cache. The next cache epoch pays
	// byte rent. Dropping the transient copy has no disk write.
	copyCost := compact.cpuPerRead
	moves := df4MoveCost{{0, copyCost, switchCost(promote)}, {0, 0, switchCost(promote)}, {switchCost(revert), switchCost(revert) + copyCost, 0}}
	for _, name := range []string{"short-spike", "sustained", "oscillating", "ramp"} {
		demand := traces[name]
		for _, rent := range []float64{1, 25, 125} {
			var epochs []df4EpochCost
			for _, requests := range demand {
				n := float64(requests)
				epochs = append(epochs, df4EpochCost{
					n * compact.cpuPerRead,
					n*cache.cpuPerRead + rent*float64(cache.resident),
					n*direct.cpuPerRead + float64(direct.allocation-compact.allocation),
				})
			}
			oracle := df4Hindsight(epochs, moves)
			var static = moves[0]
			for _, epoch := range epochs {
				for state, cost := range epoch {
					static[state] += cost
				}
			}
			for _, policy := range []string{"keep", "immediate", "consecutive", "rent"} {
				price, changes := df4Online(epochs, moves, policy)
				df0Log(t, "DF4ECONOMICS", map[string]any{"trace": name, "cache_ns_per_byte_epoch": rent, "disk_ns_per_byte_epoch": 1,
					"write_ns_per_byte": nsPerWriteByte, "policy": policy, "cost_ns": price, "oracle_ns": oracle,
					"static_ns_compact_cache_direct": static, "moves_to_compact_cache_direct": changes})
			}
		}
	}
}

func TestDF4TransitionCosts(t *testing.T) {
	fixtures := os.Getenv("ZEROS3_DF4_DEVELOPMENT")
	if fixtures == "" {
		t.Skip("requires pinned DF3 libevent development releases")
	}
	l, objects := df4LibeventSeed(t, fixtures)
	l.open()
	defer l.close()
	o := objects[1]
	id := sha256.Sum256(o.raw)
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
		CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))

	compact := df4MeasureSteady(t, l, o, "compact")
	cache := df4MeasureSteady(t, l, o, "cache")
	toDirect := df4Move(t, l, "compact-to-direct", func(context.Context) {
		mustOK(t, l.s.AuthorityRevert(id))
	})
	direct := df4MeasureSteady(t, l, o, "direct")
	rec, err := l.s.authLoad(id)
	mustOK(t, err)
	if rec != nil && rec.Form != authFormPin {
		t.Fatal("direct transition retained non-CDC authority")
	}
	l.verifyOK("DF4 direct migration with retained snapshot")
	toCompact := df4Move(t, l, "direct-to-compact", func(ctx context.Context) {
		report, err := l.s.AuthorityOptimize(ctx, df3Policy("joint-read"))
		mustOK(t, err)
		df0Log(t, "DF4REPLAN", map[string]any{"candidate_seconds": report.CandidateSeconds, "search_seconds": report.SearchSeconds,
			"changes": report.Changes, "options": report.Options, "failures": report.Failed})
		if report.Failed != 0 {
			t.Fatal("optimizer publication failed")
		}
	})
	rec, err = l.s.authLoad(id)
	mustOK(t, err)
	if rec == nil || rec.Form != authFormRep {
		t.Fatalf("replan did not restore the compact target: %+v", rec)
	}
	l.close()
	l.open()
	l.verifyOK("DF4 round-trip with retained snapshot")
	for _, object := range objects {
		if got := gf2SignedReader(t, l)(object.key, 0, 0); sha256.Sum256(got) != sha256.Sum256(object.raw) {
			t.Fatalf("DF4 migration changed signed bytes for %s", object.key)
		}
	}
	df4AnalyzeMigration(t, compact, cache, direct, toDirect, toCompact)
}

func TestDF4DeferredFinalization(t *testing.T) {
	fixtures := os.Getenv("ZEROS3_DF4_DEVELOPMENT")
	if fixtures == "" {
		t.Skip("requires pinned DF3 libevent development releases")
	}
	seed, objects := df4LibeventSeed(t, fixtures)
	target := objects[1]
	targetID := sha256.Sum256(target.raw)
	for _, mode := range []string{"finalize-each", "defer-finalize", "wait-for-expiry", "keep-compact"} {
		t.Run(mode, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
			l.open()
			defer l.close()
			entries, err := l.s.captureSnapshotEntries("b", "version")
			mustOK(t, err)
			snapshot := newUUIDv7()
			mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
				SnapshotID: snapshot, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
			for _, o := range objects {
				if o.key != target.key {
					mustOK(t, l.s.DeleteObject("b", o.key))
				}
			}
			readAndAllocate := func(state string) {
				t.Helper()
				total, packs, manifests := fb13Allocation(t, l.dir)
				got := gf2SignedReader(t, l)(target.key, 0, 0)
				if sha256.Sum256(got) != targetID {
					t.Fatalf("%s did not preserve the surviving body", state)
				}
				l.verifyOK(state)
				df0Log(t, "DF4RETENTION", map[string]any{"mode": mode, "state": state, "allocation": total,
					"packs": packs, "manifests": manifests})
			}
			promote := func(context.Context) { mustOK(t, l.s.AuthorityRevert(targetID)) }
			switch mode {
			case "finalize-each":
				df4Move(t, l, mode+"-before-expiry", promote)
			case "defer-finalize":
				before := satCounterFile("/proc/self/io")
				cpu, start := fb13CPU(), time.Now()
				promote(t.Context())
				df0Log(t, "DF4DEFER", map[string]any{"mode": mode, "cpu_ns": int64(fb13CPU() - cpu),
					"wall_ns": time.Since(start).Nanoseconds(), "io": satDiff(before, satCounterFile("/proc/self/io"))})
			}
			readAndAllocate("snapshot-retained")
			mustOK(t, l.s.deleteSnapshot(snapshot))
			l.offline(func() {
				_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
				mustOK(t, err)
			})
			publish := func(context.Context) {}
			if mode == "wait-for-expiry" {
				publish = promote
			}
			df4Move(t, l, mode+"-after-expiry", publish)
			l.offline(func() {})
			readAndAllocate("pruned-survivor")
		})
	}
}
