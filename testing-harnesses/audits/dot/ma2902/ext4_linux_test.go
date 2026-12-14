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
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestMA2902AppliedReopen(t *testing.T) {
	if os.Getenv("MA2777_ARCHIVES") == "" {
		t.Skip("release corpus absent")
	}
	useLooseLayout(t, "native full-reopen comparison on immutable packs")
	roots, e := os.MkdirTemp(filepath.Join("..", "tmp"), "native-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(roots)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(roots, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("ext4 fixture required, statfs magic=%x", fs.Type)
	}
	t.Logf("MA2902 fixture filesystem magic=%x", fs.Type)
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
	t.Logf("MA2902 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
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
	advice := make([]string, 0, len(files)+len(seed.man.Runs))
	for _, f := range files {
		advice = append(advice, f.path)
	}
	for _, f := range seed.man.Runs {
		advice = append(advice, filepath.Join(seed.dir, f))
	}
	for _, name := range advice {
		f, e := os.Open(name)
		mustOK(t, e)
		mustOK(t, f.Sync())
		mustOK(t, f.Close())
	}
	for _, mode := range []string{"warm", "evict"} {
		for pair := range 7 {
			for order := range 2 {
				candidate := (pair+order)%2 == 1
				arm := "mib"
				size := uint32(1 << 20)
				if candidate {
					arm = "k256"
					size = 256 << 10
				}
				ma2883Limit.Store(size)
				ma2883Reads.Store(0)
				runtime.GC()
				runtime.GC()
				if mode == "evict" {
					for _, name := range advice {
						mustOK(t, ma2902Advise(name))
					}
				}
				present, pages := 0, 0
				for j := 0; j < len(files); j += 139 {
					a, z, e := ma2902Residency(advice[j])
					mustOK(t, e)
					present += a
					pages += z
				}
				for _, name := range advice[len(files):] {
					a, z, e := ma2902Residency(name)
					mustOK(t, e)
					present += a
					pages += z
				}
				if pages == 0 {
					t.Fatal("file residency was not sampled")
				}

				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				v, e := openStore(roots, false, nsCheckpointDefault())
				cpu, wall := df72CPU()-c, time.Since(w)
				readcalls := ma2883Reads.Load()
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
				t.Logf("MA2902 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d signed=6 resident=%d samplepages=%d reads=%d", mode, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, present, pages, readcalls)
			}
		}
	}
	ma2883Limit.Store(0)
	if got := hashTree(t, dir); got != expected {
		t.Fatal("read-only reopen changed physical packs", got, expected)
	}
	t.Logf("MA2902 complete signed=168 exact-pack-tree=%s", expected)
}

func ma2902Advise(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	// Linux POSIX_FADV_DONTNEED, offset=0 and length=0 for this test-owned file.
	_, _, x := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
	if x != 0 {
		return x
	}
	return nil
}

func ma2902Residency(path string) (int, int, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return 0, 0, e
	}
	n := int(st.Size())
	if n == 0 {
		return 0, 0, nil
	}
	p, e := syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_PRIVATE)
	if e != nil {
		return 0, 0, e
	}
	defer syscall.Munmap(p)
	ps := os.Getpagesize()
	vec := make([]byte, (n+ps-1)/ps)
	_, _, x := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&p[0])), uintptr(n), uintptr(unsafe.Pointer(&vec[0])))
	runtime.KeepAlive(p)
	if x != 0 {
		return 0, 0, x
	}
	seen := 0
	for _, v := range vec {
		seen += int(v & 1)
	}
	return seen, len(vec), nil
}
