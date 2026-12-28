package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type rawReach2700 struct {
	loaded   bool
	issues   []VerifyIssue
	sha      [32]byte
	ok       bool
	total    int64
	obj      [32]byte
	sums     []byte
	ends     []int64
	tree     listRef
	nodes    []graphRef
	expanded bool
}

// Healthy binary-only reference. Same exact manifest read and decoder,
// copy digest once as bytes, leave native legacy/error path outside scope.
func rawAnalyze2700(s *Store, id string, want [32]byte, h *packHandles) (*rawReach2700, error) {
	out := &rawReach2700{}
	data, verified, e := s.loadManifestBytesV(id, want, h)
	if e != nil {
		return nil, e
	}
	if !isBinaryManifest(data) {
		return nil, fmt.Errorf("reference binary only")
	}
	out.loaded = true
	if verified {
		out.sha = want
	} else {
		out.sha = sha256.Sum256(data)
	}
	var obj []byte
	var bm manifestV1
	var rows []byte
	if isPagedManifest(data) {
		bm, rows, e = decodePagedManifest(data, false, false, &obj)
		if e == nil {
			out.tree, bm.pages = bm.pages.list, nil
		}
	} else {
		bm, rows, e = expandManifest(data, false, false, &obj, s.listNodeStored(h), nil)
	}
	if e != nil {
		return nil, e
	}
	if len(obj) != 32 {
		return nil, fmt.Errorf("actual binary object digest length")
	}
	copy(out.obj[:], obj)
	out.total = bm.TotalLength
	if bm.ManifestFormatVersion != manifestFormatVersion || bm.CDCFormatVersion != cdcFormatVersion || bm.HashAlgorithm != "sha256" {
		return nil, fmt.Errorf("binary declaration")
	}
	n := len(rows) / manifestBinChunk
	out.sums, out.ends = make([]byte, 32*n), make([]int64, n)
	var end int64
	for i := 0; i < n; i++ {
		row := rows[i*manifestBinChunk:]
		copy(out.sums[i*32:], row[:32])
		end += int64(binary.LittleEndian.Uint32(row[32:]))
		out.ends[i] = end
	}
	if end+out.tree.bytes != out.total {
		return nil, fmt.Errorf("binary lengths")
	}
	out.ok = true
	return out, nil
}
func TestBacklogRawReachManifest2700(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var keys []string
	var bodies [][]byte
	var staged []TransactionChange
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 4096 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 256<<10 {
			return nil
		}
		key, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, key)
		bodies = append(bodies, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + key, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	var entries []*objectEntry
	for _, key := range keys {
		obj, e := s.objFind("fixture", key)
		must(e)
		if obj == nil {
			t.Fatal("actual root absent")
		}
		entries = append(entries, obj)
	}
	if len(entries) < 3500 {
		t.Fatal("actual root count", len(entries))
	}
	h := &packHandles{}
	defer h.close()
	for i, obj := range entries {
		a := s.analyzeManifest(obj.manifestUUID, obj.manifestSHA256, h, false)
		b, e := rawAnalyze2700(s, obj.manifestUUID, obj.manifestSHA256, h)
		must(e)
		digest, e := decodeHexSHA256(a.objSHA)
		must(e)
		if !a.ok || !b.ok || a.loaded != b.loaded || a.sha != b.sha || a.total != b.total || digest != b.obj || !bytes.Equal(a.sums, b.sums) || !slices.Equal(a.ends, b.ends) || a.tree != b.tree || len(a.issues) != 0 || len(b.issues) != 0 || sha256.Sum256(bodies[i]) != b.obj {
			t.Fatal("exact native binary verdict", i)
		}
	}
	t.Logf("actual struct size stock=%d reference=%d", reflect.TypeOf(reachManifest{}).Size(), reflect.TypeOf(rawReach2700{}).Size())
	for rep := 0; rep < 5; rep++ {
		for a0 := 0; a0 < 2; a0++ {
			arm := (a0 + rep) % 2
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			at := time.Now()
			var total int64
			var stock []*reachManifest
			var alt []*rawReach2700
			for _, obj := range entries {
				if arm == 0 {
					v := s.analyzeManifest(obj.manifestUUID, obj.manifestSHA256, h, false)
					if !v.ok {
						t.Fatal(v.issues)
					}
					stock = append(stock, v)
					total += v.total
				} else {
					v, e := rawAnalyze2700(s, obj.manifestUUID, obj.manifestSHA256, h)
					must(e)
					alt = append(alt, v)
					total += v.total
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&m1)
			t.Logf("actual native binary roots=%d arm=%d rep=%d total=%d scan wall=%s alloc=%d", len(entries), arm, rep, total, wall, m1.TotalAlloc-m0.TotalAlloc)
			runtime.KeepAlive(stock)
			runtime.KeepAlive(alt)
		}
	}
	for i, key := range keys {
		_, v, e := s.GetObject("fixture", key)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("actual current", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
