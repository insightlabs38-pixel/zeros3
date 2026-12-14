package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA2873AppliedReopen(t *testing.T) {
	if os.Getenv("MA2777_ARCHIVES") == "" {
		t.Skip("release corpus absent")
	}
	useLooseLayout(t, "native full-reopen comparison on immutable packs")
	roots := t.TempDir()
	s, e := OpenStore(roots)
	mustOK(t, e)
	storeID := s.formatSnapshot().StoreID
	mustOK(t, s.ensureFeature(packHeaderV2Feature))
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := tierPackDir(roots, tierHot)
	mustOK(t, os.MkdirAll(dir, 0755))
	var refs []chunkRef
	const width = 64
	const packs = 4352
	const reuse = 256
	want := make([]byte, 0, 512*width)
	if locResidentRecords != 1<<20 {
		t.Fatal("requires the production resident-record threshold", locResidentRecords)
	}
	for i := range packs {
		b, e := s.newPackBuilder(tierHot, nil, reuse)
		mustOK(t, e)
		for j := 0; j < reuse; j++ {
			k := i*reuse + j
			var p [width]byte
			at := (k % ma2777ArchiveN) * width
			copy(p[:], raw[at:at+width])
			binary.LittleEndian.PutUint64(p[:8], uint64(k))
			h := sha256.Sum256(p[:])
			b.Add(h, p[:])
			if k < 512 {
				want = append(want, p[:]...)
				refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", h), Length: width})
			}
		}
		f, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != reuse || !rows[0].v2 {
			t.Fatal("wrong native pack mode")
		}
		mustOK(t, os.Rename(f, filepath.Join(dir, fmt.Sprintf("%x", b.sum)+packFileSuffix)))
	}
	mustOK(t, s.reloadPacks())
	stat := s.LocatorStats()
	if stat.RunRows != packs*reuse || stat.Runs < 2 {
		t.Fatal("store did not create native million-row coverage", stat)
	}
	t.Logf("MA2873 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
	mustOK(t, s.CreateBucket("audit"))
	m := buildManifestV1FromRefs(refs, int64(len(want)), sha256.Sum256(want), fmt.Sprintf("%x", md5.Sum(want)), "application/octet-stream", nil)
	id, d, e := s.publishManifest(m)
	mustOK(t, e)
	_, e = s.commitObjectRootChecked("audit", "ranges", id, d, m, nil)
	mustOK(t, e)
	mustOK(t, s.Close())
	files, e := listPackInventory(roots, storeFormatVersionTiers-1)
	mustOK(t, e)
	if len(files) != packs {
		t.Fatal("wrong physical inventory", len(files))
	}
	expected := hashTree(t, dir)
	seed := newLocRunSet(roots, storeID, false)
	defer seed.close()
	if len(seed.man.Runs) != stat.Runs {
		t.Fatal("persistent manifest differs")
	}
	for _, procs := range []int{1, 2} {
		prev := runtime.GOMAXPROCS(procs)
		for pair := range 7 {
			for order := range 4 {
				candidate := (pair + order) % 4
				ma2870Arm.Store([]uint32{0, 1, 0, 1}[candidate])
				ma2865Workers.Store([]int32{0, 0, 2, 2}[candidate])
				ma2871Variant.Store(2)
				ma2865ParallelCount.Store(0)
				arm := []string{"fence", "reserve", "compact", "both"}[candidate]
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				v, e := openStore(roots, false, nsCheckpointDefault())
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				mustOK(t, e)
				if got := ma2865ParallelCount.Load(); (got > 0) != (candidate >= 2) {
					t.Fatal("wrong overlap scope", got, candidate)
				}
				if len(v.packSnap().packs) != packs {
					t.Fatal("full reopen lost packs", len(v.packSnap().packs))
				}
				if pair == 0 {
					rr, e := v.Verify(true)
					mustOK(t, e)
					if !rr.OK() {
						t.Fatal(rr.Issues)
					}
				}
				svr, signer := newTestServerAndSignerFor(t, v)
				for i := range 6 {
					at := (i*277 + pair*311 + 41) % (len(want) - 4096)
					req, p, q := mustAuthTestRequest("GET", "/audit/ranges", nil)
					req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+4095))
					signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
					r := httptest.NewRecorder()
					svr.ServeHTTP(r, req)
					if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), want[at:at+4096]) {
						t.Fatalf("signed range mismatch %d %d", i, r.Code)
					}
				}
				mustOK(t, v.Close())
				t.Logf("MA2873 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d signed=6", procs, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
		runtime.GOMAXPROCS(prev)
	}
	ma2870Arm.Store(0)
	ma2865Workers.Store(0)
	ma2871Variant.Store(0)
	if got := hashTree(t, dir); got != expected {
		t.Fatal("read-only reopen changed physical packs", got, expected)
	}
	t.Logf("MA2873 complete signed=336 exact-pack-tree=%s", expected)
}
