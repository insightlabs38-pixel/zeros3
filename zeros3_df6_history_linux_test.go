//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestDF6DevelopmentHistories(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned DF6 package archives")
	}
	meta := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		t.Run(family, func(t *testing.T) {
			objects := df6Objects(t, root, meta[family])
			for _, lane := range []string{"cdc", "archive-read", "wire", "wire-aligned", "projection", "projection-explicit", "projection-optimized", "patch-from"} {
				t.Run(lane, func(t *testing.T) { df6History(t, family, lane, objects) })
			}
		})
	}
}

func df6Objects(t *testing.T, root string, fixtures []df6Fixture) []df0Object {
	t.Helper()
	var objects []df0Object
	for i, f := range fixtures {
		raw := f.read(t, root)
		objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
		df0Log(t, "DF6INPUT", map[string]any{"family": f.family, "file": f.name, "sha": f.sha, "bytes": len(raw)})
	}
	return objects
}

func df6History(t *testing.T, family, lane string, objects []df0Object) {
	t.Helper()
	if lane == "patch-from" {
		df6CLIPatchHistory(t, family, objects)
		return
	}
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cpu, start := fb13CPU(), time.Now()
	ioStart := satCounterFile("/proc/self/io")
	switch lane {
	case "archive-read":
		df3Optimize(t, l, family, lane, "visible", df3Policy("archive-joint-read"))
	case "wire", "wire-aligned":
		for _, o := range objects[1:] {
			var c *compiledAuthCandidate
			var err error
			base := objects[0]
			if lane == "wire-aligned" {
				c, _, err = df6AlignedCandidate(t, ctx, l.man(base.key), l.man(o.key), base.raw, o.raw)
			} else {
				c, err = prepareCompiledAuthority(ctx, l.man(base.key), l.man(o.key), base.raw, o.raw, "bitpatch")
			}
			if errors.Is(err, errRepUnsupported) || errors.Is(err, errRepLimit) {
				df0Log(t, "DF6HISTORY_REFUSAL", map[string]any{"family": family, "lane": lane, "key": o.key, "error": err.Error()})
				continue
			}
			mustOK(t, err)
			mustOK(t, l.s.stageCompiledAuthority(ctx, c, 0))
			rec := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
			_, _, err = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, err)
			mustOK(t, l.s.authPublish(rec))
		}
	case "projection", "projection-explicit", "projection-optimized":
		var synthetic []string
		if lane == "projection-optimized" {
			synthetic = df6OptimizeProjectedBases(t, ctx, l, family, objects)
		}
		for _, o := range objects {
			_, err := l.s.publishZstdWindowProjection(ctx, l.man(o.key), o.raw, 0, 32<<10, lane == "projection-explicit")
			if errors.Is(err, errRepUnsupported) || errors.Is(err, errRepLimit) {
				df0Log(t, "DF6HISTORY_REFUSAL", map[string]any{"family": family, "lane": lane, "key": o.key, "error": err.Error()})
				continue
			}
			mustOK(t, err)
		}
		if len(synthetic) > 0 {
			for _, key := range synthetic {
				mustOK(t, l.s.DeleteObject("b", key))
			}
			l.offline(func() {
				_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Prefix: "normalized/", KeepLast: pruneKeep(0)}, true)
				mustOK(t, err)
			})
		}
	}
	staging, stageCPU := time.Since(start), fb13CPU()-cpu
	ioStaged := satCounterFile("/proc/self/io")
	if lane != "archive-read" {
		_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
		mustOK(t, err)
	}
	ioFinal := satCounterFile("/proc/self/io")
	df0Log(t, "DF6HISTORY_BUILD", map[string]any{"family": family, "lane": lane, "staging_wall_ns": staging.Nanoseconds(),
		"staging_cpu_ns": stageCPU.Nanoseconds(), "stage_io": satDiff(ioStart, ioStaged), "finalize_io": satDiff(ioStaged, ioFinal)})
	l.offline(func() {})
	l.verifyOK("DF6 complete visible native history")
	df6RetentionReceipt(t, l, family, lane, "visible", objects)
	steady := objects[len(objects)-1]
	q := df0Queries(len(steady.raw), 96, 930621)
	q = slices.DeleteFunc(q, func(q df0Query) bool { return q.kind == "put" })
	l.close()
	eviction := df0DropPages(t, l.dir)
	l.open()
	for round := range 2 {
		if round == 1 {
			slices.Reverse(q)
		}
		row := df0SignedRun(t, l, steady, q, 1, false)
		row["family"], row["lane"], row["round"] = family, lane, round
		if round == 0 {
			row["initial_eviction"] = eviction
		}
		df0Log(t, "DF6HISTORY_READ", row)
	}
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	if len(entries) != len(objects) {
		t.Fatal("history snapshot did not cover the entire measured cohort")
	}
	snapshot := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
		SnapshotID: snapshot, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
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
	l.verifyOK("DF6 snapshot-pinned history after prune")
	df6RetentionReceipt(t, l, family, lane, "snapshot", objects)
	mustOK(t, l.s.deleteSnapshot(snapshot))
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.exact("DF6 retained compressed output after snapshot removal")
	l.verifyOK("DF6 compiled closure after retirement")
	df6RetentionReceipt(t, l, family, lane, "pruned", objects[len(objects)-1:])
}

// Let the existing native optimizer jointly choose the forms of synthetic
// window-reduced basis objects. The originals retain them only through the
// real authority graph once the synthetic namespace keys are pruned.
func df6OptimizeProjectedBases(t *testing.T, ctx context.Context, l *authLab, family string, objects []df0Object) []string {
	t.Helper()
	var keys []string
	for i, o := range objects {
		proj, err := prepareZstdWindowProjection(ctx, o.raw)
		if errors.Is(err, errRepUnsupported) || errors.Is(err, errRepLimit) {
			continue
		}
		mustOK(t, err)
		key := fmt.Sprintf("normalized/%02d", i)
		_, err = l.s.PutObject("b", key, proj.wire, "application/zstd", nil)
		mustOK(t, err)
		keys = append(keys, key)
	}
	policy := df3Policy("archive-joint-read")
	policy.Bucket, policy.Prefix = "b", "normalized/"
	policy.ReadWeight, policy.WholeWeight = 0, 0
	df3Optimize(t, l, family, "projection-optimized", "synthetic-candidate-bases", policy)
	forms := make([]string, 0, len(keys))
	for _, key := range keys {
		man := l.man(key)
		id, err := decodeHexSHA256(man.ObjectSHA256)
		mustOK(t, err)
		rec, err := l.s.authLoad(id)
		mustOK(t, err)
		if rec != nil {
			forms = append(forms, authFormName(rec.Form))
			continue
		}
		pieces, err := chunkPieces(man)
		mustOK(t, err)
		rec = &authRecord{SHA: id, Size: man.TotalLength, Form: authFormPin, Gen: 1, Pieces: pieces}
		_, _, err = l.s.authProveContext(ctx, rec, nil, 0)
		mustOK(t, err)
		mustOK(t, l.s.authPublish(rec))
		forms = append(forms, "cdc/pin")
	}
	df0Log(t, "DF6OPTIMIZED_BASES", map[string]any{"family": family, "forms": forms})
	return keys
}

func df6RetentionReceipt(t *testing.T, l *authLab, family, lane, state string, objects []df0Object) {
	t.Helper()
	total, packs, manifests := fb13Allocation(t, l.dir)
	var exactBytes int
	var forms []string
	for _, o := range objects {
		exactBytes += len(o.raw)
		rec, err := l.s.authLoad(sha256.Sum256(o.raw))
		mustOK(t, err)
		if rec == nil {
			forms = append(forms, "cdc")
		} else {
			forms = append(forms, authFormName(rec.Form))
		}
	}
	df0Log(t, "DF6HISTORY_PHYSICAL", map[string]any{"family": family, "lane": lane, "state": state, "wire_bytes": exactBytes,
		"physical_bytes": total, "packs": packs, "manifests": manifests, "authority_forms": forms})
	if lane == "projection" || lane == "projection-explicit" {
		df6ComponentAccounting(t, l, family, lane, state, objects)
	}
}

func df6ComponentAccounting(t *testing.T, l *authLab, family, lane, state string, objects []df0Object) {
	t.Helper()
	plain, projected, wrapper := map[[32]byte]int64{}, map[[32]byte]int64{}, map[[32]byte]int64{}
	add := func(dst map[[32]byte]int64, refs []chunkRef) {
		for _, ref := range refs {
			id, err := decodeHexSHA256(ref.SHA256)
			mustOK(t, err)
			dst[id] = ref.Length
		}
	}
	var detected int
	for _, obj := range objects {
		rec, err := l.s.authLoad(sha256.Sum256(obj.raw))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta || len(rec.Bases) != 1 {
			continue
		}
		a := mustLoad(t, l.s, rec.Bases[0].SHA)
		if a.Form != authFormRep || a.Root == nil {
			continue
		}
		data, err := l.s.casRead(a.Root.Rep)
		mustOK(t, err)
		z, err := unmarshalRep(data, repProdLimits)
		mustOK(t, err)
		if z.Kind != repKindZstd {
			continue
		}
		detected++
		semantic := z.Members[len(z.Members)-1]
		under, err := l.s.repClosureOf(&repRoot{Rep: semantic.Child, Descs: a.Root.Descs})
		mustOK(t, err)
		all, err := l.s.repClosureOf(a.Root)
		mustOK(t, err)
		add(plain, under.chunks)
		add(projected, all.chunks)
		refs, err := l.s.authRecordChunks(rec)
		mustOK(t, err)
		add(wrapper, refs)
	}
	var rawPlain, program, restores int64
	memo := make(map[[32]byte]int64)
	for id, n := range projected {
		price := l.s.physChunk(id, n, memo, true)
		if _, ok := plain[id]; ok {
			rawPlain += price
		} else {
			program += price
		}
	}
	for id, n := range wrapper {
		if _, duplicate := projected[id]; !duplicate {
			restores += l.s.physChunk(id, n, memo, true)
		}
	}
	df0Log(t, "DF6CLOSURE_PRICE", map[string]any{"family": family, "lane": lane, "state": state, "covered": detected,
		"packed_plaintext_closure": rawPlain, "packed_replay_description": program, "packed_window_restore_program": restores,
		"plain_unique_components": len(plain), "projected_unique_components": len(projected), "restore_unique_components": len(wrapper)})
}

func df6CLIPatchHistory(t *testing.T, family string, objects []df0Object) {
	t.Helper()
	zstd, err := exec.LookPath("zstd")
	mustOK(t, err)
	dir := t.TempDir()
	base := filepath.Join(dir, "basis.zst")
	mustOK(t, os.WriteFile(base, objects[0].raw, 0o600))
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	l.put("stored/basis", objects[0].raw)
	for i, o := range objects[1:] {
		target := filepath.Join(dir, fmt.Sprintf("target-%d.zst", i))
		mustOK(t, os.WriteFile(target, o.raw, 0o600))
		var selected []byte
		for _, level := range []string{"-3", "-19"} {
			pfile := filepath.Join(dir, fmt.Sprintf("patch-%d%s.zst", i, level))
			start := time.Now()
			cmd := exec.CommandContext(t.Context(), zstd, "-q", level, "--patch-from="+base, target, "-o", pfile)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("reference patch-from failed: %v %s", err, out)
			}
			buildWall := time.Since(start)
			buildCPU := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
			start = time.Now()
			replay := exec.CommandContext(t.Context(), zstd, "-qdc", "--patch-from="+base, pfile)
			out, err := replay.Output()
			mustOK(t, err)
			if !bytes.Equal(out, o.raw) {
				t.Fatal("reference patch did not reproduce original compressed target")
			}
			patch, err := os.ReadFile(pfile)
			mustOK(t, err)
			if selected == nil || len(patch) < len(selected) {
				selected = patch
			}
			df0Log(t, "DF6PATCH_FROM", map[string]any{"family": family, "target": o.key, "basis_bytes": len(objects[0].raw),
				"level": level, "patch_bytes": len(patch), "reference_wall_ns": time.Since(start).Nanoseconds(),
				"build_wall_ns": buildWall.Nanoseconds(), "build_cpu_ns": buildCPU.Nanoseconds(),
				"reference_cpu_ns": (replay.ProcessState.UserTime() + replay.ProcessState.SystemTime()).Nanoseconds()})
		}
		l.put(fmt.Sprintf("stored/patch-%d", i), selected)
	}
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("exactly retained native basis plus standalone patch bytes")
	total, packs, manifests := fb13Allocation(t, l.dir)
	df0Log(t, "DF6HISTORY_PHYSICAL", map[string]any{"family": family, "lane": "patch-from", "state": "visible",
		"physical_bytes": total, "packs": packs, "manifests": manifests})
}

func TestDF6IndependentHistories(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_CONFIRMATION")
	if root == "" {
		t.Skip("requires independent DF6 package archives")
	}
	meta := df6Fixtures(t, "confirm")
	reverse := os.Getenv("ZEROS3_DF6_REVERSE") == "1"
	for _, family := range []string{"findutils", "libpng"} {
		t.Run(family, func(t *testing.T) {
			objects := df6Objects(t, root, meta[family])
			for _, n := range []int{2, 3} {
				t.Run(fmt.Sprintf("n%d", n), func(t *testing.T) {
					lanes := []string{"cdc", "archive-read", "wire", "projection", "projection-explicit", "projection-optimized", "patch-from"}
					if n == 3 {
						lanes = append(lanes, "wire-aligned")
					}
					if reverse {
						slices.Reverse(lanes)
					}
					for _, lane := range lanes {
						t.Run(lane, func(t *testing.T) { df6History(t, family, lane, objects[:n]) })
					}
				})
			}
		})
	}
}

// The close packaging-only pair had the strongest isolated decision reuse.
// Measure its complete native dependency budget before interpreting that
// residual result as a plausible whole-store gain.
func TestDF6RepackPairFrontier(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	f := df6Fixtures(t, "dev")["zstd"]
	o := df6Objects(t, root, f[1:])
	for _, lane := range []string{"cdc", "wire", "projection", "projection-explicit", "projection-optimized", "patch-from"} {
		t.Run(lane, func(t *testing.T) { df6History(t, "zstd-repack-only", lane, o) })
	}
}

// Isolate the composition cost while keeping the native Zstandard body,
// content, and repr unit plan fixed. The unwrapped control has the bounded
// header and is only used to price the decoder, never as the original.
func TestDF6UnwrappedProjectionControl(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	raw := df6Fixtures(t, "dev")["zstd"][1].read(t, root)
	for _, explicit := range []bool{false, true} {
		t.Run(fmt.Sprint(explicit), func(t *testing.T) {
			l := newAuthLab(t)
			l.put("wrapped", raw)
			mustOK(t, l.s.ensureFeature(agFeature))
			shape, err := l.s.publishZstdWindowProjection(t.Context(), l.man("wrapped"), raw, 0, 32<<10, explicit)
			mustOK(t, err)
			l.put("projected", shape.wire)
			_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, err)
			l.offline(func() {})
			l.verifyOK("DF6 wrapper ablation exact bytes")
			requests := df0Queries(len(raw), 96, 26019)
			requests = slices.DeleteFunc(requests, func(q df0Query) bool { return q.kind == "put" })
			for round := range 2 {
				objects := []df0Object{{key: "wrapped", raw: raw}, {key: "projected", raw: shape.wire}}
				if round == 1 {
					slices.Reverse(objects)
				}
				for _, object := range objects {
					row := df0SignedRun(t, l, object, requests, 1, false)
					row["lane"], row["round"], row["explicit"] = object.key, round, explicit
					df0Log(t, "DF6WRAPPER_CONTROL", row)
				}
			}
		})
	}
}

func TestDF6ProjectedOptimizerEligibility(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development archive pins")
	}
	families := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		t.Run(family, func(t *testing.T) {
			l := newAuthLab(t)
			mustOK(t, l.s.ensureFeature(agFeature))
			for i, f := range families[family] {
				raw := f.read(t, root)
				projected, err := prepareZstdWindowProjection(t.Context(), raw)
				mustOK(t, err)
				l.put(fmt.Sprintf("normalized/%02d", i), projected.wire)
			}
			policy := df3Policy("archive-joint-read")
			policy.ReadWeight, policy.WholeWeight, policy.Apply = 0, 0, false
			found, err := l.s.AuthorityOptimize(t.Context(), policy)
			mustOK(t, err)
			if found.Canon == nil {
				t.Fatal("native eligibility comparison did not reach the canonical planner")
			}
			df0Log(t, "DF6OPT_ELIGIBILITY", map[string]any{"family": family, "canon": found.Canon,
				"options": found.Options, "changes": found.Changes, "selected": found.Planned, "direct": found.CDCOnly})
		})
	}
}
