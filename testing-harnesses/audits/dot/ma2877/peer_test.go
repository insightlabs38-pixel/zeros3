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
	"slices"
	"sync"
	"testing"
	"time"
)

func TestMA2877AppliedReopen(t *testing.T) {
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
	t.Logf("MA2877 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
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

	peer, e := openStore(roots, false, nsCheckpointDefault())
	mustOK(t, e)
	defer peer.Close()
	srv, signer := newTestServerAndSignerFor(t, peer)
	verify := func(at int) int64 {
		req, p, q := mustAuthTestRequest("GET", "/audit/ranges", nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+4095))
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		rec := httptest.NewRecorder()
		now := time.Now()
		srv.ServeHTTP(rec, req)
		elapsed := time.Since(now).Nanoseconds()
		if rec.Code != http.StatusPartialContent || !bytes.Equal(rec.Body.Bytes(), want[at:at+4096]) {
			t.Errorf("peer signed range mismatch at %d status %d", at, rec.Code)
		}
		return elapsed
	}
	for i := range 16 {
		verify(i * 11)
	}
	const peers = 2
	const reads = 96
	for pair := range 7 {
		for order := range 2 {
			candidate := (pair+order)%2 == 1
			arm := "fence"
			ma2865Workers.Store(0)
			if candidate {
				arm = "compact"
				ma2865Workers.Store(2)
			}
			ma2871Variant.Store(2)
			ma2865ParallelCount.Store(0)
			var samples [peers * reads]int64
			var wg sync.WaitGroup
			start := make(chan struct{})
			for k := range peers {
				wg.Go(func() {
					<-start
					for i := range reads {
						n := k*reads + i
						at := (n*163 + pair*311 + 19) % (len(want) - 4096)
						samples[n] = verify(at)
					}
				})
			}
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			close(start)
			v, e := openStore(roots, false, nsCheckpointDefault())
			reopen := time.Since(w)
			mustOK(t, e)
			if len(v.packSnap().packs) != packs {
				t.Fatal("reopened inventory differs")
			}
			if got := ma2865ParallelCount.Load(); (got > 0) != candidate {
				t.Fatal("unexpected worker gate", got)
			}
			mustOK(t, v.Close())
			wg.Wait()
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			slices.Sort(samples[:])
			if samples[0] <= 0 {
				t.Fatal("peer did not finish exact planned reads")
			}
			t.Logf("MA2877 lane=peer pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d reopen=%d peer95=%d signed=%d", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, reopen.Nanoseconds(), samples[(len(samples)*95)/100], len(samples))
		}
	}
	ma2865Workers.Store(0)
	ma2871Variant.Store(0)
	if got := hashTree(t, dir); got != expected {
		t.Fatal("physical pack tree differs", got, expected)
	}
	t.Logf("MA2877 complete signed=%d exact-pack-tree=%s", 7*2*peers*reads, expected)
}
