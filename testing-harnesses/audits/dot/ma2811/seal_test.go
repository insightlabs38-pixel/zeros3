package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA2811Seal(t *testing.T) {
	v := os.Getenv("MA2811_VERSION")
	if v == "" {
		t.Skip("native retained segment fixture only")
	}
	useProductionLayout(t)
	n, e := strconv.Atoi(os.Getenv("MA2811_RECORDS"))
	mustOK(t, e)
	data := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	if v == "1" {
		mustOK(t, s.Close())
		df61DropFeature(t, dir, segHeaderV2Feature)
		s, e = OpenStore(dir)
		mustOK(t, e)
	}
	defer s.Close()
	if !s.segmentsEnabled() {
		t.Fatal("production segment writer unavailable")
	}
	recs := make([]segRecord, n)
	for i := range recs {
		recs[i].data = data[i*64 : (i+1)*64]
		recs[i].sum = sha256.Sum256(recs[i].data)
	}
	mustOK(t, s.segs.commit(recs))
	s.segs.mu.Lock()
	seg := s.segs.active
	s.segs.mu.Unlock()
	if seg == nil || len(seg.entries) != n || seg.v2 != (v == "2") {
		t.Fatal("unexpected active segment", v, n)
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, t0 := df72CPU(), time.Now()
	s.sealSegments()
	cpu, wall := df72CPU()-c, time.Since(t0)
	runtime.ReadMemStats(&z)
	packs := packFiles(t, dir)
	if len(packs) != 1 || len(segFiles(t, dir)) != 0 {
		t.Fatal("seal did not publish exactly one pack", len(packs))
	}
	_, parsed, e := verifyPackFile(packs[0])
	mustOK(t, e)
	if len(parsed) != n {
		t.Fatal("wrong sealed index count")
	}
	for i, p := range parsed {
		if p.sha != recs[i].sum || p.logical != 64 || p.v2 != seg.v2 {
			t.Fatal("wrong sealed row", i)
		}
	}
	want := data[:min(n, 32)*64]
	ps := make([]authPiece, len(want)/64)
	refs := make([]chunkRef, len(ps))
	for i := range ps {
		h := recs[i].sum
		ps[i] = authPiece{SHA: h, Len: 64}
		refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", h), Length: 64}
	}
	mustOK(t, s.CreateBucket("a"))
	mustOK(t, s.ensureAuthFormat())
	h := sha256.Sum256(want)
	man := buildManifestV1FromRefs(refs, int64(len(want)), h, fmt.Sprintf("%x", md5.Sum(want)), "application/octet-stream", nil)
	id, d, e := s.publishManifest(man)
	mustOK(t, e)
	_, e = s.commitObjectRootChecked("a", "sample", id, d, man, nil)
	mustOK(t, e)
	rec := authRecord{SHA: h, Size: int64(len(want)), Gen: 1, Form: authFormPin, Pieces: ps}
	mustOK(t, s.authPublish(&rec))
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := 0; i < 8; i++ {
		req, p, q := mustAuthTestRequest("GET", "/a/sample", nil)
		body, code := want, http.StatusOK
		if i%2 == 1 {
			at := i * 11
			last := min(at+311, len(body))
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, last-1))
			body, code = body[at:last], http.StatusPartialContent
		}
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		rr := httptest.NewRecorder()
		srv.ServeHTTP(rr, req)
		if rr.Code != code || !bytes.Equal(rr.Body.Bytes(), body) {
			t.Fatal("sealed signed response differs", i)
		}
	}
	file, e := os.ReadFile(packs[0])
	mustOK(t, e)
	h = sha256.Sum256(file)
	t.Logf("MA2811 version=%s rows=%d arm=%s pair=%s file=%x bytes=%d signed=8 cpu=%d wall=%d alloc=%d", v, n, os.Getenv("MA2811_TAIL"), os.Getenv("MA2811_PAIR"), h, len(file), cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
}
