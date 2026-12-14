package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA2866AppliedReopen(t *testing.T) {
	if os.Getenv("MA2777_ARCHIVES") == "" {
		t.Skip("release corpus absent")
	}
	useLooseLayout(t, "native full-reopen comparison on immutable packs")
	for _, lane := range []struct {
		name     string
		n, noise int
	}{{"tiny", 16, 0}, {"clean", 4096, 0}, {"clutter", 4096, 16384}} {
		t.Run(lane.name, func(t *testing.T) {
			roots := t.TempDir()
			s, e := OpenStore(roots)
			mustOK(t, e)
			mustOK(t, s.ensureFeature(packHeaderV2Feature))
			raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
			dir := tierPackDir(roots, tierHot)
			mustOK(t, os.MkdirAll(dir, 0755))
			var refs []chunkRef
			const width = 64
			packs := lane.n
			const reuse = 4
			want := raw[:min(512, packs*reuse)*width]
			for i := range packs {
				b, e := s.newPackBuilder(tierHot, nil, reuse)
				mustOK(t, e)
				for j := 0; j < reuse; j++ {
					k := i*reuse + j
					p := raw[k*width : (k+1)*width]
					h := sha256.Sum256(p)
					b.Add(h, p)
					if k < min(512, packs*reuse) {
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
			mustOK(t, s.CreateBucket("audit"))
			m := buildManifestV1FromRefs(refs, int64(len(want)), sha256.Sum256(want), fmt.Sprintf("%x", md5.Sum(want)), "application/octet-stream", nil)
			id, d, e := s.publishManifest(m)
			mustOK(t, e)
			_, e = s.commitObjectRootChecked("audit", "ranges", id, d, m, nil)
			mustOK(t, e)
			mustOK(t, s.Close())
			expected := hashTree(t, dir)
			for i := range lane.noise {
				mustOK(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("noise-%05d.tmp", i)), nil, 0600))
			}
			for pair := range 7 {
				for order := range 2 {
					candidate := (pair+order)%2 == 1
					ma2866Enabled.Store(candidate)
					arm := "stock"
					if candidate {
						arm = "gate"
					}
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
						length := min(4096, len(want)/2)
						at := (i*277 + pair*311 + 41) % (len(want) - length)
						req, p, q := mustAuthTestRequest("GET", "/audit/ranges", nil)
						req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+length-1))
						signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
						r := httptest.NewRecorder()
						svr.ServeHTTP(r, req)
						if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), want[at:at+length]) {
							t.Fatalf("signed range mismatch %d %d", i, r.Code)
						}
					}
					mustOK(t, v.Close())
					t.Logf("MA2866 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d signed=6", lane.name, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
			ma2866Enabled.Store(false)
			for i := range lane.noise {
				mustOK(t, os.Remove(filepath.Join(dir, fmt.Sprintf("noise-%05d.tmp", i))))
			}
			if got := hashTree(t, dir); got != expected {
				t.Fatal("read-only reopen changed physical packs", got, expected)
			}
			t.Logf("MA2866 lane=%s complete signed=84 exact-pack-tree=%s", lane.name, expected)
		})
	}
}
