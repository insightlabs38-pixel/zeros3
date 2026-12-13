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

func TestMA2824DenseApplied(t *testing.T) {
	if os.Getenv("MA2824_APPLY") != "1" {
		t.Skip("dense applied compaction diagnostic")
	}
	useLooseLayout(t, "programmatically seed valid loose CAS records for compaction")
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	const objects, records, width = 64, 256, 128
	dirs := map[string]bool{}
	for j := range objects {
		first := j * records * width
		data := raw[first : first+records*width]
		refs := make([]chunkRef, 0, records)
		for i := 0; i < len(data); i += width {
			p := data[i : i+width]
			h := sha256.Sum256(p)
			dst := s.chunkPath(h)
			d := filepath.Dir(dst)
			if !dirs[d] {
				mustOK(t, os.MkdirAll(d, 0755))
				dirs[d] = true
			}
			mustOK(t, os.WriteFile(dst, p, 0600))
			refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", h), Length: width})
		}
		key := fmt.Sprintf("release-%02d", j)
		m := buildManifestV1FromRefs(refs, int64(len(data)), sha256.Sum256(data), fmt.Sprintf("%x", md5.Sum(data)), "application/octet-stream", nil)
		id, d, e := s.publishManifest(m)
		mustOK(t, e)
		_, e = s.commitObjectRootChecked("audit", key, id, d, m, nil)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 512<<10, 1<<16, false
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, w0 := df72CPU(), time.Now()
	rep, e := compactStore(dir, opt)
	c, w := df72CPU()-c0, time.Since(w0)
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	if rep.PacksWritten < 3 || rep.ChunksPacked < 16000 || rep.ChunksPacked != rep.LooseRemoved {
		t.Fatalf("not dense native compaction: %+v", rep)
	}
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	vr, e := re.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := range 8 {
		j := i * 9
		req, path, query := mustAuthTestRequest("GET", fmt.Sprintf("/audit/release-%02d", j), nil)
		const off, n = 117, 4096
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
		signTestRequest(t, req, signer, path, query, nil, time.Now(), nil)
		r := httptest.NewRecorder()
		srv.ServeHTTP(r, req)
		start := j*records*width + off
		if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), raw[start:start+n]) {
			t.Fatal("signed range differs", j, r.Code)
		}
	}
	t.Logf("MA2824 apply=1 arm=%s pair=%s rows=%d packs=%d bytes=%d id=%s signed=8 alloc=%d cpu=%d wall=%d",
		os.Getenv("MA2820_MODE"), os.Getenv("MA2820_PAIR"), rep.ChunksPacked, rep.PacksWritten, rep.PackBytes,
		hashTree(t, filepath.Join(dir, "packs")), z.TotalAlloc-a.TotalAlloc, c.Nanoseconds(), w.Nanoseconds())
}
