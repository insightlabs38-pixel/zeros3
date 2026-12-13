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

func TestMA2850PhysicalPublish(t *testing.T) {
	if os.Getenv("MA2850_MODE") == "" {
		t.Skip("native pack publication holdout")
	}
	useLooseLayout(t, "measure physical signed pack publication without changing segment count")
	const n, width, tries = 4096, 64, 96
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(packHeaderV2Feature))
	dst := tierPackDir(dir, tierHot)
	mustOK(t, os.MkdirAll(dst, 0755))
	build := func(k int) (string, []packEntry, [32]byte) {
		b, e := s.newPackBuilder(tierHot, nil, 1)
		mustOK(t, e)
		d := raw[k*width : (k+1)*width]
		b.Add(sha256.Sum256(d), d)
		path, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != 1 || !rows[0].v2 {
			t.Fatal("unexpected native pack geometry")
		}
		return path, rows, b.sum
	}
	for i := 0; i < n; i++ {
		file, _, id := build(i)
		mustOK(t, os.Rename(file, filepath.Join(dst, fmt.Sprintf("%x", id)+packFileSuffix)))
	}
	mustOK(t, s.reloadPacks())
	before := s.packSnap()
	if len(before.packs) != n || before.gone != nil {
		t.Fatal("wrong seed inventory", len(before.packs))
	}
	type work struct {
		path    string
		entries []packEntry
		id      [32]byte
	}
	w := make([]work, tries)
	var refs []chunkRef
	var want []byte
	newCount := 0
	for i := range w {
		k := n + i
		if i%4 == 1 {
			k = i
		} else {
			newCount++
		}
		w[i].path, w[i].entries, w[i].id = build(k)
		p := w[i].entries[0]
		refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", p.sha), Length: width})
		want = append(want, raw[k*width:(k+1)*width]...)
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, w0 := df72CPU(), time.Now()
	for _, x := range w {
		info, e := s.publishPackExact(tierHot, x.path, x.entries, &x.id)
		if e != nil || info.id != fmt.Sprintf("%x", x.id) {
			t.Fatalf("publication mismatch %v", e)
		}
	}
	cpu, wall := df72CPU()-c, time.Since(w0)
	runtime.ReadMemStats(&z)
	if len(s.packSnap().packs) != n+newCount || len(before.packs) != n {
		t.Fatal("duplicate/append altered published membership")
	}
	mustOK(t, s.CreateBucket("audit"))
	m := buildManifestV1FromRefs(refs, int64(len(want)), sha256.Sum256(want), fmt.Sprintf("%x", md5.Sum(want)), "application/octet-stream", nil)
	id, d, e := s.publishManifest(m)
	mustOK(t, e)
	_, e = s.commitObjectRootChecked("audit", "seed", id, d, m, nil)
	mustOK(t, e)
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	if len(re.packSnap().packs) != n+newCount {
		t.Fatal("reopened pack count differs")
	}
	v, e := re.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := range 8 {
		a := i*95 + 3
		b := a + 3581
		req, p, q := mustAuthTestRequest("GET", "/audit/seed", nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, b-1))
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		r := httptest.NewRecorder()
		srv.ServeHTTP(r, req)
		if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), want[a:b]) {
			t.Fatal("exact signed replay mismatch", i)
		}
	}
	t.Logf("MA2850 rows=%d arm=%s pair=%s publishes=%d added=%d exact=%s signed=8 alloc=%d cpu=%d wall=%d",
		n, os.Getenv("MA2850_MODE"), os.Getenv("MA2850_PAIR"), tries, newCount, hashTree(t, dst), z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
