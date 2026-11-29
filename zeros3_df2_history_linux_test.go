//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func df2Inputs(t *testing.T, family, root string, files ...string) []df0Object {
	t.Helper()
	var objects []df0Object
	for i, name := range files {
		raw, err := os.ReadFile(filepath.Join(root, name))
		mustOK(t, err)
		sum := sha256.Sum256(raw)
		df0Log(t, "DF2INPUT", map[string]any{"family": family, "file": name, "sha256": fmt.Sprintf("%x", sum), "bytes": len(raw)})
		objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
	}
	return objects
}

func df2Allocation(t *testing.T, l *authLab, family, lane, state string, objects []df0Object) {
	t.Helper()
	l.close()
	total, packs, manifests := fb13Allocation(t, l.dir)
	l.open()
	reach, err := l.s.reachabilityScan(false, nil)
	mustOK(t, err)
	if !reach.OK() {
		t.Fatal("history closure has missing records")
	}
	used := reach.liveSet().chunks
	groups := [5]map[[32]byte]bool{}
	for i := range groups {
		groups[i] = make(map[[32]byte]bool)
	}
	for _, obj := range objects {
		sum := sha256.Sum256(obj.raw)
		rec, err := l.s.authLoad(sum)
		mustOK(t, err)
		if rec == nil || rec.Root == nil || (rec.Form != authFormRep) {
			if rec == nil {
				for _, part := range gf1NativeParts(t, obj.raw, l.man(obj.key)) {
					groups[0][part.member.SHA] = true
				}
			}
			continue
		}
		wire, err := l.s.casRead(rec.Root.Rep)
		mustOK(t, err)
		rep, err := unmarshalRep(wire, repProdLimits)
		mustOK(t, err)
		sourceCount := 0
		switch rep.Kind {
		case repKindDeflateTranslate:
			p, err := parseDeflateTranslate(rep.Recipe)
			mustOK(t, err)
			sourceCount = len(p.index.Sources)
		case repKindBitPatch:
			p, err := parseBitPatchLayout(rep)
			mustOK(t, err)
			sourceCount = len(p.sourceEnd)
		default:
			continue
		}
		groups[3][rec.Root.Rep] = true
		for i, m := range rep.Members {
			if i < sourceCount {
				groups[1][m.SHA] = true
			} else {
				groups[2][m.SHA] = true
			}
		}
	}
	labels := []string{"visible_cdc", "additional_basis", "target_program", "recipe", "other"}
	breakdown := make(map[string][4]int64)
	for j, key := range used.keys {
		logical := used.lens[j]
		group := 4
		for i := 0; i < group; i++ {
			if groups[i][key] {
				group = i
				break
			}
		}
		var stored, loose int64
		if locs := l.s.packLocs(key); len(locs) > 0 {
			stored = int64(locs[0].stored)
		}
		if fi, err := os.Stat(l.s.chunkPath(key)); err == nil {
			loose = fi.Sys().(*syscall.Stat_t).Blocks * 512
		} else if !os.IsNotExist(err) {
			mustOK(t, err)
		}
		n := breakdown[labels[group]]
		breakdown[labels[group]] = [4]int64{n[0] + 1, n[1] + logical, n[2] + stored, n[3] + loose}
	}
	l.verifyOK("DF2 history " + state)
	var inputBytes int
	for _, obj := range objects {
		inputBytes += len(obj.raw)
	}
	df0Log(t, "DF2STORAGE", map[string]any{"family": family, "lane": lane, "state": state, "versions": len(objects),
		"input_bytes": inputBytes, "allocated": total, "pack_allocated": packs, "manifest_allocated": manifests, "breakdown_records_logical_pack_payload_loose_allocated": breakdown})
}

func df2History(t *testing.T, family, lane string, objects []df0Object, retention bool) {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	before := gf8WriteAccounting(t)
	start, cpu := time.Now(), fb13CPU()
	for _, obj := range objects {
		l.put(obj.key, obj.raw)
	}
	if lane != "cdc" {
		mustOK(t, l.s.ensureFeature(agFeature))
	}
	switch lane {
	case "archive":
		ctx, cancel := context.WithTimeout(t.Context(), 75*time.Second)
		defer cancel()
		_, err := l.s.AuthorityOptimize(ctx, OptimizePolicy{
			AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
			Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true,
		})
		mustOK(t, err)
	case "gf2", "adjacent", "oldest", "periodic", "compact", "relative-oldest", "relative-adjacent":
		for i := 1; i < len(objects); i++ {
			baseIndex := i - 1
			switch lane {
			case "oldest", "relative-oldest":
				baseIndex = 0
			case "periodic":
				baseIndex -= baseIndex % 2
			}
			base, target := objects[baseIndex], objects[i]
			if lane == "gf2" {
				_, err := gf2PublishNative(t, l.s, l.man(base.key), l.man(target.key), base.raw, target.raw)
				mustOK(t, err)
			} else if lane == "compact" || lane == "relative-oldest" || lane == "relative-adjacent" {
				df2PublishVariant(t, l, base, target, family, lane == "compact" && baseIndex != 0, lane != "compact")
			} else {
				stats := gf7Publish(t, l, base.raw, target.raw, l.man(base.key), l.man(target.key))
				df0Log(t, "DF2COMPILE", map[string]any{"family": family, "lane": lane, "basis": baseIndex, "target": i, "stats": stats})
			}
		}
	}
	maintenance, err := l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	after := gf8WriteAccounting(t)
	for k := range after {
		after[k] -= before[k]
	}
	df0Log(t, "DF2BUILD", map[string]any{"family": family, "lane": lane, "versions": len(objects),
		"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": int64(fb13CPU() - cpu), "io": after, "repack_read": maintenance.Repack.BytesRead, "repack_written": maintenance.Repack.BytesWritten})
	df2Allocation(t, l, family, lane, "visible", objects)
	if !retention {
		return
	}

	last := objects[len(objects)-1]
	rng := rand.New(rand.NewPCG(0xdf20409, 0xdf26409))
	queries := make([]df0Query, 0, 24)
	for range 8 {
		queries = append(queries, df0Query{kind: "whole"})
		for _, q := range []df0Query{{kind: "range4", n: 4096}, {kind: "range64", n: 64 << 10}} {
			q.n = min(q.n, len(last.raw))
			q.off = rng.IntN(len(last.raw) - q.n + 1)
			queries = append(queries, q)
		}
	}
	rng.Shuffle(len(queries), func(i, j int) { queries[i], queries[j] = queries[j], queries[i] })
	if got := gf2SignedReader(t, l)(last.key, 0, 0); !bytes.Equal(last.raw, got) {
		t.Fatal("warm signed GET differs")
	}
	for round := range 2 {
		if round == 1 {
			slices.Reverse(queries)
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		readStart, diskStart := df2ProcRead()
		row := df0SignedRun(t, l, last, queries, 1, false)
		runtime.ReadMemStats(&after)
		readEnd, diskEnd := df2ProcRead()
		row["process_read_bytes"], row["disk_read_bytes"] = readEnd-readStart, diskEnd-diskStart
		row["gc_cycles"], row["gc_pause_ns"] = after.NumGC-before.NumGC, after.PauseTotalNs-before.PauseTotalNs
		row["family"], row["lane"], row["versions"], row["round"] = family, lane, len(objects), round
		df0Log(t, "DF2READ", row)
	}
	if os.Getenv("ZEROS3_DF2_SERVICE") == "1" && (lane == "archive" || lane == "oldest" || lane == "relative-oldest") {
		l.close()
		t.Run("service-cold", func(t *testing.T) {
			df0Trial(t, l, last, lane, 0, 1, 1, true, false)
		})
		t.Run("service-maintenance", func(t *testing.T) {
			df0Trial(t, l, last, lane, 0, 2, 24, false, true)
		})
		t.Run("service-namespace", func(t *testing.T) { df2NamespaceControl(t, l, family, lane, last) })
		l.open()
	}
	entries, err := l.s.captureSnapshotEntries("b", "version")
	mustOK(t, err)
	if len(entries) != len(objects) {
		t.Fatal("snapshot omitted an object")
	}
	id := newUUIDv7()
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "version", Entries: entries}))
	_, err = l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	df2Allocation(t, l, family, lane, "snapshot", objects)
	for _, obj := range objects[:len(objects)-1] {
		mustOK(t, l.s.DeleteObject("b", obj.key))
		delete(l.want, obj.key)
	}
	prune := func() {
		l.offline(func() {
			_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
			mustOK(t, err)
		})
		_, err := l.s.finishAuthorityArchive(t.Context(), 0)
		mustOK(t, err)
	}
	prune()
	df2Allocation(t, l, family, lane, "pruned-snapshot-retained", objects[len(objects)-1:])
	mustOK(t, l.s.deleteSnapshot(id))
	prune()
	df2Allocation(t, l, family, lane, "pruned-snapshot-removed", objects[len(objects)-1:])
	l.exact("DF2 after history prune and GC")
}

func df2ProcRead() (int64, int64) {
	data, _ := os.ReadFile("/proc/self/io")
	var rchar, disk int64
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, _ := strings.Cut(line, ": ")
		switch key {
		case "rchar":
			rchar, _ = strconv.ParseInt(value, 10, 64)
		case "read_bytes":
			disk, _ = strconv.ParseInt(value, 10, 64)
		}
	}
	return rchar, disk
}

func df2NamespaceControl(t *testing.T, seed *authLab, family, lane string, target df0Object) {
	t.Helper()
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
	l.open()
	defer l.close()
	srv, signer := newTestServerAndSignerFor(t, l.s)
	httpSrv := httptest.NewServer(srv)
	defer httpSrv.Close()
	req := func(method, path string, body []byte, status int) ([]byte, int64) {
		t.Helper()
		start := time.Now()
		res := doSignedRequest(t, httpSrv.Client(), httpSrv.URL, signer, method, path, body, nil)
		data, err := io.ReadAll(res.Body)
		mustOK(t, err)
		mustOK(t, res.Body.Close())
		if res.StatusCode != status {
			t.Fatalf("%s %s returned %d", method, path, res.StatusCode)
		}
		return data, time.Since(start).Nanoseconds()
	}
	times := make(map[string][]int64)
	for i := range 6 {
		key := fmt.Sprintf("/b/df2-side-%d", i)
		_, put := req("PUT", key, []byte{byte(i)}, http.StatusOK)
		_, head := req("HEAD", "/b/"+target.key, nil, http.StatusOK)
		list, listNS := req("GET", "/b?list-type=2&prefix=version%2F", nil, http.StatusOK)
		if !bytes.Contains(list, []byte("<Key>"+target.key+"</Key>")) {
			t.Fatal("list omitted latest release")
		}
		_, del := req("DELETE", key, nil, http.StatusNoContent)
		times["put"] = append(times["put"], put)
		times["head"] = append(times["head"], head)
		times["list"] = append(times["list"], listNS)
		times["delete"] = append(times["delete"], del)
	}
	df0Log(t, "DF2NAMESPACE", map[string]any{"family": family, "lane": lane, "latency_ns": times})
}

func TestDF2NativeHistory(t *testing.T) {
	root := os.Getenv("ZEROS3_DF0_INPUT")
	if root == "" {
		t.Skip("set ZEROS3_DF0_INPUT to the DF0 fixture directory")
	}
	fixtures := []struct {
		name, root string
		files      []string
	}{
		{"curl", root, []string{"curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz"}},
		{"lua", root, []string{"lua-5.4.6.tar.gz", "lua-5.4.7.tar.gz", "lua-5.4.8.tar.gz"}},
		{"nginx", root, []string{"nginx-1.27.2.tar.gz", "nginx-1.27.3.tar.gz", "nginx-1.27.4.tar.gz"}},
	}
	if typeScript := os.Getenv("ZEROS3_DF2_TYPESCRIPT"); typeScript != "" {
		fixtures = append(fixtures, struct {
			name, root string
			files      []string
		}{"typescript", typeScript, []string{"1/package.tgz", "2/package.tgz"}})
	}
	if confirm := os.Getenv("ZEROS3_DF2_CONFIRM"); confirm != "" {
		fixtures = append(fixtures, struct {
			name, root string
			files      []string
		}{"zlib", confirm, []string{"zlib-1.2.12.tar.gz", "zlib-1.2.13.tar.gz", "zlib-1.3.tar.gz", "zlib-1.3.1.tar.gz"}},
			struct {
				name, root string
				files      []string
			}{"make", confirm, []string{"make-4.2.1.tar.gz", "make-4.3.tar.gz", "make-4.4.tar.gz", "make-4.4.1.tar.gz"}})
	}
	if supplemental := os.Getenv("ZEROS3_DF2_CMARK"); supplemental != "" {
		fixtures = append(fixtures, struct {
			name, root string
			files      []string
		}{"cmark", supplemental, []string{"cmark-0.30.2.tar.gz", "cmark-0.30.3.tar.gz", "cmark-0.31.0.tar.gz", "cmark-0.31.1.tar.gz"}})
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			objects := df2Inputs(t, fixture.name, fixture.root, fixture.files...)
			for n := 1; n <= len(objects); n++ {
				t.Run(fmt.Sprintf("prefix-%d", n), func(t *testing.T) {
					lanes := []string{"cdc", "archive", "gf2", "adjacent", "oldest", "periodic", "compact", "relative-oldest", "relative-adjacent"}
					if n == 1 {
						lanes = lanes[:2]
					} else if n == 2 {
						lanes = append(lanes[:4], "relative-oldest") // Anchor policies coincide for a pair.
					}
					if os.Getenv("ZEROS3_DF2_REVERSE") == "1" {
						slices.Reverse(lanes)
					}
					for _, lane := range lanes {
						t.Run(lane, func(t *testing.T) { df2History(t, fixture.name, lane, objects[:n], n == 2 || n == len(objects)) })
					}
				})
			}
		})
	}
}
