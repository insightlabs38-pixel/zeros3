//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func df14FileAllocation(t *testing.T, path string) (int64, int64) {
	t.Helper()
	info, err := os.Stat(path)
	mustOK(t, err)
	return info.Size(), info.Sys().(*syscall.Stat_t).Blocks * 512
}

type df14Accounting struct {
	Logical   int64
	Allocated int64
	Files     int
}

func df14Inventory(t *testing.T, l *authLab, family, mode, state string, objects []df0Object) {
	t.Helper()
	categories := make(map[string]df14Accounting)
	var packHeaders, indexBytes, packExtent, payload int64
	var records, packs uint64
	err := filepath.WalkDir(l.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(l.dir, path)
		if err != nil {
			return err
		}
		logical, allocated := df14FileAllocation(t, path)
		cat, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		switch {
		case strings.HasSuffix(path, packFileSuffix):
			cat = "pack"
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			id, err := readPackIndexIdentity(f, logical)
			f.Close()
			if err != nil {
				return err
			}
			packs++
			records += id.count
			packHeaders += int64(id.count) * packRecordHeaderSize
			indexBytes += int64(id.length)
			packExtent += logical
			payload += int64(id.offset) - packHeaderSize - int64(id.count)*packRecordHeaderSize
		case strings.HasPrefix(cat, "locator-generation"):
			cat = "persistent-locator"
		case strings.Contains(rel, "similarity"):
			cat = "similarity"
		case strings.Contains(cat, "snapshot"):
			cat = "snapshot"
		case strings.Contains(rel, "namespace-") || strings.Contains(rel, "metadata-page"):
			cat = "namespace"
		case strings.Contains(cat, "journal"):
			cat = "journal"
		case strings.Contains(rel, "manifests"):
			cat = "manifest"
		case filepath.Ext(path) == ".body":
			cat = "authority"
		case strings.HasPrefix(rel, "rep"):
			cat = "representation-files"
		}
		v := categories[cat]
		v.Files++
		v.Logical += logical
		v.Allocated += allocated
		categories[cat] = v
		return nil
	})
	mustOK(t, err)
	repIDs := make(map[[32]byte]bool)
	st := l.s.packSnap()
	var rootBytes, repBytes, edgeCount, manifestRefs, bodies, graphs, locatorBytes, locatorDups int64
	for _, ix := range st.levels {
		locatorBytes += int64(cap(ix.recs)+cap(ix.dups))*int64(unsafe.Sizeof(locRec{})) + int64(cap(ix.tbl))*4
		locatorDups += int64(len(ix.dups))
		if ix.disk != nil {
			locatorBytes += int64(len(ix.disk.tags)) * 8
		}
	}
	for _, obj := range objects {
		if l.want[obj.key] != nil {
			manifestRefs += int64(len(l.man(obj.key).Chunks))
		}
		rec, err := l.s.authLoad(sha256.Sum256(obj.raw))
		mustOK(t, err)
		if rec == nil {
			continue
		}
		bodies++
		edgeCount += int64(len(rec.Bases))
		if rec.Root != nil {
			graphs++
			root, err := rec.Root.marshal()
			mustOK(t, err)
			rootBytes += int64(len(root))
			closure, err := l.s.repClosureOf(rec.Root)
			mustOK(t, err)
			for _, item := range closure.logic {
				if item.rep && !repIDs[item.id] {
					repIDs[item.id] = true
					raw, err := l.s.casRead(item.id)
					mustOK(t, err)
					rep, err := unmarshalRep(raw, repProdLimits)
					mustOK(t, err)
					repBytes += int64(len(raw))
					edgeCount += int64(len(rep.Members) + len(rep.Indexes))
				}
			}
		}
	}
	var total int64
	for _, v := range categories {
		total += v.Allocated
	}
	df0Log(t, "DF14_INVENTORY", map[string]any{"family": family, "mode": mode, "state": state, "by_class": categories,
		"pack_headers": packHeaders, "pack_index": indexBytes, "pack_payload": payload, "pack_extent": packExtent, "pack_count": packs,
		"physical_records": records, "locator_duplicate_count": locatorDups, "locator_array_bytes": locatorBytes,
		"locator_distinct": st.distinct(), "manifest_chunk_edges": manifestRefs, "visible_authority_records": bodies,
		"embedded_root_bytes": rootBytes, "rep_recipe_bytes": repBytes, "structural_edges": edgeCount, "visible_rep_roots": graphs,
		"allocated": total})
}

func TestDF14NamespaceAccounting(t *testing.T) {
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	secret := sha256.Sum256([]byte("DF14 namespace fixture"))
	mustOK(t, os.WriteFile(filepath.Join(l.dir, "journal", "metadata-page-key"), secret[:], 0600))
	l.s.writeMetadataPages = true
	var visible []df0Object
	for version := range 3 {
		for i := range 80 {
			key := fmt.Sprintf("version/norm-%03d", i)
			data := []byte(fmt.Sprintf("independent small version body %d for key %d", version, i))
			l.put(key, data)
			if version == 2 {
				visible = append(visible, df0Object{key: key, raw: data})
			}
		}
	}
	df14Snapshot(t, l)
	mustOK(t, l.s.nsConsolidate(true))
	pages, err := l.s.verifyMetadataPages()
	mustOK(t, err)
	df14Inventory(t, l, "namespace-history", "existing-paged", "240-versions", visible)
	df0Log(t, "DF14_NAMESPACE", map[string]any{"visible": len(visible), "input_versions": 240, "page_geometry": pages})
}

func df14Seed(t *testing.T, family, lane string, objects []df0Object) *authLab {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	ctx := t.Context()
	switch lane {
	case "cdc":
	case "archive", "mixed":
		p := df3Policy("archive-joint-read")
		if lane == "mixed" {
			p = df3Policy("joint-read")
		}
		df3OptimizeWithin(t, l, family, lane, "visible", p, 3*time.Minute)
	default:
		df12Install(t, ctx, l, family, lane, objects)
	}
	_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("DF14 exact packed fixture")
	return l
}

func df14Snapshot(t *testing.T, l *authLab) string {
	t.Helper()
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
		SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
	return id
}

func df14BuildV2(t *testing.T, root string, format storeFormat, family, lane string) {
	t.Helper()
	runtime.GC()
	var start, end runtime.MemStats
	runtime.ReadMemStats(&start)
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	cpu, wall, io := fb13CPU(), time.Now(), satCounterFile("/proc/self/io")
	packs, err := buildLocatorGeneration(root, format)
	close(done)
	high := <-peak
	mustOK(t, err)
	runtime.ReadMemStats(&end)
	wire, allocated := df14FileAllocation(t, filepath.Join(root, locatorGenerationName))
	df0Log(t, "DF14_BUILD_V2", map[string]any{"family": family, "mode": lane, "packs": packs, "wire_bytes": wire,
		"allocated": allocated, "cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "wall_ns": time.Since(wall).Nanoseconds(),
		"heap_start": start.HeapAlloc, "peak_heap": high, "allocated_heap": end.TotalAlloc - start.TotalAlloc, "io": satDiff(io, satCounterFile("/proc/self/io"))})
}

func TestDF14Inventory(t *testing.T) {
	mdn := os.Getenv("ZEROS3_DF14_MDN")
	lua := os.Getenv("ZEROS3_DF10_DF0")
	t.Setenv("ZEROS3_ARCHIVE_BUCKET_REPLAY", "1")
	t.Setenv("ZEROS3_ARCHIVE_EXPLICIT_HEADERS", "1")
	if mdn == "" || lua == "" {
		t.Skip("set DF14 MDN and DF10 Lua corpus paths")
	}
	panels := []struct {
		family, mode string
		data         []df0Object
	}{
		{"mdn", "cdc", df12Inputs(t, mdn, []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"})},
		{"mdn", "fine-small", df12Inputs(t, mdn, []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"})},
		{"lua", "archive", df10Inputs(t, "lua")},
		{"edit-move", "local-tree", df12Generated()["synthetic-edit-move"]},
	}
	for _, p := range panels {
		t.Run(p.family+"-"+p.mode, func(t *testing.T) {
			l := df14Seed(t, p.family, p.mode, p.data)
			df14Inventory(t, l, p.family, p.mode, "visible", p.data)
			id := df14Snapshot(t, l)
			df14Inventory(t, l, p.family, p.mode, "snapshot", p.data)
			if p.mode == "cdc" {
				stage, err := l.s.buildAuthSimilarityStage()
				mustOK(t, err)
				mustOK(t, l.s.publishAuthSimilarityStage(filepath.Base(stage.Directory)))
				df14Inventory(t, l, p.family, p.mode, "similarity", p.data)
			}
			mustOK(t, l.s.deleteSnapshot(id))
			format := l.s.formatSnapshot()
			l.offline(func() { df14BuildV2(t, l.dir, format, p.family, p.mode) })
			df14Inventory(t, l, p.family, p.mode, "v2-generation", p.data)
		})
	}
}
