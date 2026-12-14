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

func TestMA2876AppliedReopen(t *testing.T) {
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
	t.Logf("MA2876 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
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
	for pair := range 7 {
		for order := range 4 {
			armIdx := (pair + order) % 4
			ma2876Decoder.Store([]uint32{0, 1, 4, 5}[armIdx])
			arm := []string{"fence", "reserve", "borrow", "both"}[armIdx]
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			v, e := openStore(roots, false, nsCheckpointDefault())
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			mustOK(t, e)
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
			t.Logf("MA2876 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d signed=6", "default", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
		}
	}
	ma2876Decoder.Store(0)
	if got := hashTree(t, dir); got != expected {
		t.Fatal("read-only reopen changed physical packs", got, expected)
	}
	t.Logf("MA2876 complete signed=168 exact-pack-tree=%s", expected)
	t.Run("run-checksum-refusals", ma2876ChecksumRefusals)
}

func ma2876ChecksumRefusals(t *testing.T) {
	root := os.Getenv("MA2876_SMALL")
	if root == "" {
		root = filepath.Join("..", "..", "ma2777", "tmp", "archive-fixture")
	}
	const name = "r0000000000000001.zlr"
	data, e := os.ReadFile(filepath.Join(root, locRunDirName, name))
	mustOK(t, e)
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != "bfddd098c4ba8b20a46468d466e59989a4eb3a3526a09bf9fe5e6afc37732f45" {
		t.Fatal("unexpected small-run fixture", got)
	}
	n := binary.LittleEndian.Uint64(data[8:])
	nb := binary.LittleEndian.Uint32(data[24:])
	fp := locRunHeader + int(n)*locRunRow
	pack := fp + int(n)*2 + (1<<nb)*4
	for _, i := range []int{0, fp, pack} {
		original := data[i]
		data[i] ^= 1
		dest := t.TempDir()
		mustOK(t, os.WriteFile(filepath.Join(dest, name), data, 0600))
		data[i] = original
		r, stock := openLocRun(dest, name, &locRunStats{})
		if stock == nil || r != nil {
			t.Fatal("stock wrongly accepts checksum mutation", i)
		}
		for _, arm := range []int{1, 4, 5} {
			v, e := ma2874OpenLocRun(dest, name, &locRunStats{}, arm)
			if v != nil || fmt.Sprint(e) != fmt.Sprint(stock) {
				t.Fatal("checksum error ordering or type changed", i, arm, e, stock)
			}
		}
	}
}
