//go:build linux

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type df7Sample struct {
	Lineage string `json:"lineage"`
	Step    string `json:"step"`
	Size    int    `json:"sample_bytes"`
	SHA     string `json:"sample_sha256"`
}

func df7Histories(t *testing.T, root, split string) map[string][]df0Object {
	t.Helper()
	registry, err := os.ReadFile(filepath.Join("testing-harnesses/deep-frontier/DF7", split+".json"))
	mustOK(t, err)
	var set []df7Sample
	mustOK(t, json.Unmarshal(registry, &set))
	result := make(map[string][]df0Object)
	slices.SortFunc(set, func(a, b df7Sample) int {
		ast, _ := strconv.Atoi(a.Step)
		bst, _ := strconv.Atoi(b.Step)
		return cmp.Or(cmp.Compare(a.Lineage, b.Lineage), cmp.Compare(ast, bst))
	})
	for _, pin := range set {
		raw, err := os.ReadFile(filepath.Join(root, pin.Lineage, pin.Step+".safetensors"))
		mustOK(t, err)
		digest := sha256.Sum256(raw)
		if len(raw) != pin.Size || hex.EncodeToString(digest[:]) != pin.SHA {
			t.Fatalf("sample does not match manifest for %s step %s", pin.Lineage, pin.Step)
		}
		// Prefix with the ordinal so native oldest-first behavior is explicit.
		key := fmt.Sprintf("checkpoint/%02d-step-%s.safetensors", len(result[pin.Lineage]), pin.Step)
		result[pin.Lineage] = append(result[pin.Lineage], df0Object{key: key, raw: raw})
	}
	return result
}

func df7NativeHistory(t *testing.T, lineage, lane string, inputs []df0Object) {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	for _, sample := range inputs {
		l.put(sample.key, sample.raw)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	start, cpu := time.Now(), fb13CPU()
	initialIO := satCounterFile("/proc/self/io")
	switch lane {
	case "archive", "archive-read":
		p := df3Policy("archive-joint-read")
		if lane == "archive" {
			p.ReadWeight, p.WholeWeight = 0, 0
		}
		df3Optimize(t, l, lineage, lane, "visible", p)
	case "zn7", "zn7-compact":
		report, err := l.s.AuthorityMigrateContext(ctx, AuthPolicy{
			AllowDelta: true, NoReadCost: true, Apply: true, Order: "oldest",
			MaxDepth: 2, MaxBases: 3, Candidates: 3, Workers: 2, MinSaving: 0.005,
			CompactNumericBases: lane == "zn7-compact",
		})
		mustOK(t, err)
		reasons := map[string]int{}
		for _, plan := range report.Plans {
			reasons[plan.Reason]++
		}
		df0Log(t, "DF7ZN7", map[string]any{"lineage": lineage, "count": len(inputs), "reasons": reasons})
	case "oracle", "full-oracle", "partial-oracle", "oldest", "nearest":
		catalog := df7Catalog(t, ctx, l, inputs)
		selection := df7Select(t, catalog, lineage, lane)
		df7Materialize(t, ctx, l, inputs, catalog, selection)
	case "cdc":
	default:
		t.Fatalf("unknown lane %s", lane)
	}
	staged := satCounterFile("/proc/self/io")
	_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	df0Log(t, "DF7BUILD", map[string]any{"lineage": lineage, "lane": lane, "count": len(inputs),
		"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
		"stage_io": satDiff(initialIO, staged), "placement_io": satDiff(staged, satCounterFile("/proc/self/io"))})
	l.offline(func() {})
	l.verifyOK("visible checkpoint history")
	last := inputs[len(inputs)-1]
	df7Retained(t, l, lineage, lane, "visible", len(inputs), last)
	entries, err := l.s.captureSnapshotEntries("b", "checkpoint")
	mustOK(t, err)
	if len(entries) != len(inputs) {
		t.Fatal("missing checkpoint in snapshot")
	}
	snapshot := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
		SnapshotID: snapshot, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "checkpoint", Entries: entries}))
	for _, sample := range inputs[:len(inputs)-1] {
		mustOK(t, l.s.DeleteObject("b", sample.key))
		delete(l.want, sample.key)
	}
	before := satCounterFile("/proc/self/io")
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.verifyOK("snapshot-pinned checkpoint history")
	df7Retained(t, l, lineage, lane, "snapshot", len(inputs), last)
	mustOK(t, l.s.deleteSnapshot(snapshot))
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	df0Log(t, "DF7RETIRE_IO", map[string]any{"lineage": lineage, "lane": lane, "count": len(inputs),
		"io": satDiff(before, satCounterFile("/proc/self/io"))})
	l.offline(func() {})
	l.verifyOK("pruned checkpoint lineage")
	l.exact("pruned checkpoint signed exactness")
	df7Retained(t, l, lineage, lane, "pruned", len(inputs), last)
	df7ReanchorDirect(t, ctx, l, lineage, lane, len(inputs), last)
}

// Measure the real conversion of a surviving dependent to an independent
// native model representation, charging readback, staging and placement.
func df7ReanchorDirect(t *testing.T, ctx context.Context, l *authLab, lineage, lane string, count int, latest df0Object) {
	t.Helper()
	s := l.s
	id := sha256.Sum256(latest.raw)
	cur, err := s.authLoad(id)
	mustOK(t, err)
	if cur == nil || len(cur.Bases) == 0 {
		return
	}
	before, cpu, started := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
	data := l.read(latest.key, byteRange{0, int64(len(latest.raw)) - 1})
	if sha256.Sum256(data) != id {
		t.Fatal("cannot reanchor from unverified bytes")
	}
	mem := make(map[[32]byte][]byte)
	root, _, err := s.repConstructMem(l.man(latest.key), bytes.NewReader(data), nil, 0, true, mem)
	mustOK(t, err)
	mustOK(t, s.repStageMem(root, mem))
	rec := &authRecord{SHA: id, Size: int64(len(data)), Gen: cur.Gen + 1, Form: authFormRep, Root: root}
	_, _, err = s.authProveContext(ctx, rec, nil, 0)
	mustOK(t, err)
	mustOK(t, s.authPublish(rec))
	published := satCounterFile("/proc/self/io")
	_, err = s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	df0Log(t, "DF7REANCHOR", map[string]any{"lineage": lineage, "lane": lane, "count": count,
		"wall_ns": time.Since(started).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
		"stage_io": satDiff(before, published), "carry_io": satDiff(published, satCounterFile("/proc/self/io"))})
	l.offline(func() {})
	l.verifyOK("reanchored surviving checkpoint")
	l.exact("reanchored signed exactness")
	df7Retained(t, l, lineage, lane, "reanchored", count, latest)
}

func df7Retained(t *testing.T, l *authLab, lineage, lane, state string, count int, latest df0Object) {
	t.Helper()
	allocated, packs, man := fb13Allocation(t, l.dir)
	rep, err := l.s.authLoad(sha256.Sum256(latest.raw))
	mustOK(t, err)
	form, depth, bases, numericUsed := "cdc", 0, 0, -1
	if rep != nil {
		form, depth, bases = authFormName(rep.Form), int(rep.Depth), len(rep.Bases)
		if rep.Form == authFormDelta && authZN7IsContainer(l.s.newAuthCtx(), rep) {
			obj, err := ncNumcoreOpenObject(&authZN7Locked{r: newPieceSeq(l.s.newAuthCtx(), rep.Pieces)}, pieceTotal(rep.Pieces))
			mustOK(t, err)
			used := map[uint8]bool{}
			if obj.GapMode == 1 {
				used[obj.GapSlot] = true
			}
			for _, td := range obj.T {
				if td.Ref != nil {
					used[td.Ref.Slot] = true
				}
			}
			numericUsed = len(used)
			if lane == "zn7-compact" && (len(obj.Bases) != numericUsed || len(rep.Bases) != numericUsed+len(obj.Aux)) {
				t.Fatal("the authority graph retains an unused compressed base")
			}
		}
	}
	df0Log(t, "DF7ALLOC", map[string]any{"lineage": lineage, "lane": lane, "state": state, "count": count,
		"bytes": allocated, "packs": packs, "manifests": man, "last_form": form, "last_depth": depth, "last_bases": bases, "numeric_used_bases": numericUsed})
	if state == "snapshot" {
		return
	}
	// Cover different tensor regions, avoiding a query panel concentrated near the header.
	layout, err := repSTParse(bytes.NewReader(latest.raw), int64(len(latest.raw)), repSTOptions{})
	mustOK(t, err)
	queries := []df0Query{{kind: "head"}}
	for i, tensor := range layout.Tensors {
		length := tensor.End - tensor.Begin
		start := layout.DataStart + tensor.Begin
		for _, n := range []int64{4 << 10, 64 << 10} {
			if length < n {
				continue
			}
			kind := "range4"
			if n > 4096 {
				kind = "range64"
			}
			queries = append(queries, df0Query{kind: kind, id: i + 1, off: int(start + (length-n)/2), n: int(n)})
		}
	}
	for range 2 {
		queries = append(queries, df0Query{kind: "whole", id: len(queries)})
	}
	l.close()
	eviction := df0DropPages(t, l.dir)
	l.open()
	for round := range 2 {
		row := df0SignedRun(t, l, latest, queries, 1, false)
		row["lineage"], row["lane"], row["state"], row["count"] = lineage, lane, state, count
		row["round"] = round
		if round == 0 {
			row["initial_eviction"] = eviction
		}
		df0Log(t, "DF7READ", row)
		slices.Reverse(queries)
	}
}

func TestDF7DevelopmentControls(t *testing.T) {
	root := os.Getenv("ZEROS3_DF7_DEVELOPMENT")
	if root == "" {
		t.Skip("requires the pinned DF7 development sample set")
	}
	for lineage, input := range df7Histories(t, root, "development") {
		for _, n := range []int{2, 3, 4} {
			for _, lane := range []string{"cdc", "archive", "archive-read", "zn7", "zn7-compact"} {
				t.Run(fmt.Sprintf("%s/n%d/%s", lineage, n, lane), func(t *testing.T) {
					df7NativeHistory(t, lineage, lane, input[:n])
				})
			}
		}
	}
}

func TestDF7CompactNumericSlots(t *testing.T) {
	var bases []ncNumcoreBaseInfo
	for i := range 4 {
		bases = append(bases, ncNumcoreBaseInfo{ID: ncNumcoreID{byte(i + 1)}, Len: 4096})
	}
	o := ncNumcoreObject{Bases: bases, GapMode: 1, GapSlot: 2, T: []ncNumcoreTDir{
		{Ref: &ncNumcoreRef{Slot: 3}}, {Ref: &ncNumcoreRef{Slot: 1}}, {Ref: &ncNumcoreRef{Slot: 3}}, {},
	}}
	if got := o.compactBaseSlots(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("wrong retained slots: %v", got)
	}
	if o.GapSlot != 1 || o.T[0].Ref.Slot != 2 || o.T[1].Ref.Slot != 0 || o.T[2].Ref.Slot != 2 ||
		o.Bases[0].ID[0] != 2 || o.Bases[1].ID[0] != 3 || o.Bases[2].ID[0] != 4 {
		t.Fatalf("the gap or tensor references changed source identity: %+v", o)
	}
	if got := (&ncNumcoreObject{Bases: bases}).compactBaseSlots(); len(got) != 0 {
		t.Fatal("a direct program retains unused source slots")
	}
}

func TestDF7CompactedOldReader(t *testing.T) {
	root, binary := os.Getenv("ZEROS3_DF7_DEVELOPMENT"), os.Getenv("ZEROS3_DF7_OLD_READER")
	if root == "" || binary == "" {
		t.Skip("requires DF7 development samples and the previous single-file reader")
	}
	inputs := df7Histories(t, root, "development")["olmo"]
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, sample := range inputs {
		l.put(sample.key, sample.raw)
	}
	ctx := t.Context()
	_, err := l.s.AuthorityMigrateContext(ctx, AuthPolicy{
		AllowDelta: true, NoReadCost: true, Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 3,
		Candidates: 3, Workers: 2, MinSaving: 0.005, CompactNumericBases: true,
	})
	mustOK(t, err)
	final := inputs[len(inputs)-1]
	rec, err := l.s.authLoad(sha256.Sum256(final.raw))
	mustOK(t, err)
	if rec == nil || rec.Form != authFormDelta || len(rec.Bases) != 1 || !authZN7IsContainer(l.s.newAuthCtx(), rec) {
		t.Fatal("expected one reachable base for the last compacted ZN7 record")
	}
	for _, sample := range inputs[:len(inputs)-1] {
		mustOK(t, l.s.DeleteObject("b", sample.key))
		delete(l.want, sample.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.exact("compacted numeric read with retired predecessors")
	l.verifyOK("compacted numeric closure")
	l.close()
	stdout, stderr, status := runZeros3CLI(t, binary, "verify", "-deep", "-store", l.dir)
	if status != 0 {
		t.Fatalf("previous engine could not verify compacted ZN7 store: %d %s %s", status, stdout, stderr)
	}
	df0Log(t, "DF7OLD_READER", map[string]any{"code": status, "bases": len(rec.Bases), "deep_verification": true})
}

func TestDF7IndependentHistories(t *testing.T) {
	root := os.Getenv("ZEROS3_DF7_CONFIRMATION")
	if root == "" {
		t.Skip("requires frozen DF7 confirmation samples")
	}
	inputs := df7Histories(t, root, "confirmation")
	lineages := []string{"smollm", "stanford-moments"}
	lanes := []string{"cdc", "archive", "archive-read", "zn7", "zn7-compact", "oracle", "partial-oracle"}
	counts := []int{2, 3, 4}
	if os.Getenv("ZEROS3_DF7_REVERSE") == "1" {
		slices.Reverse(lineages)
		slices.Reverse(lanes)
		slices.Reverse(counts)
	}
	for _, lineage := range lineages {
		t.Run(lineage, func(t *testing.T) {
			df7NumericLanes(t, lineage, inputs[lineage])
			for _, n := range counts {
				for _, lane := range lanes {
					t.Run(fmt.Sprintf("n%d/%s", n, lane), func(t *testing.T) {
						df7NativeHistory(t, lineage, lane, inputs[lineage][:n])
					})
				}
			}
		})
	}
}

func TestDF7CompactedNumericRetainsImportanceMatrix(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	source, matrix, target := zn7QuantFixture(t, ncQcoreQ4_K, 12, ncQcoreStrict)
	l := newAuthLab(t)
	l.put("model/00-basis.gguf", source)
	l.put("model/01-imatrix.dat", matrix)
	l.put("model/02-target.gguf", target)
	l.migrate(AuthPolicy{
		MinSaving: 0.05, MaxDepth: 2, MaxBases: 2, MaxReadAmp: -1,
		AllowDelta: true, CompactNumericBases: true,
	})
	rec := mustLoad(t, l.s, sha256.Sum256(target))
	if len(rec.Bases) != 2 || rec.Bases[0].SHA != sha256.Sum256(source) || rec.Bases[1].SHA != sha256.Sum256(matrix) {
		t.Fatalf("missing required source or importance matrix: %+v", rec.Bases)
	}
	for _, key := range []string{"model/00-basis.gguf", "model/01-imatrix.dat"} {
		mustOK(t, l.s.DeleteObject("b", key))
		delete(l.want, key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	l.reclaim()
	l.verifyOK("compacted quantized closure keeps source and matrix")
	l.exact("compacted quantized signed exactness")
}
