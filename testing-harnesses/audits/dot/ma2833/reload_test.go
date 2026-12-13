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
	"strconv"
	"testing"
	"time"
)

func TestMA2833Reload(t *testing.T) {
	n, e := strconv.Atoi(os.Getenv("MA2833_PACKS"))
	if e != nil {
		t.Skip("native reload comparison only")
	}
	useLooseLayout(t, "keep fixture manifest publication outside the sealed-pack inventory")
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := t.TempDir()
	w, e := OpenStore(dir)
	mustOK(t, e)
	defer w.Close()
	const width = 128
	refs := make([]chunkRef, 0, 16)
	dst := tierPackDir(dir, tierHot)
	mustOK(t, os.MkdirAll(dst, 0755))
	for i := 0; i < n; i++ {
		data := raw[i*width : (i+1)*width]
		sum := sha256.Sum256(data)
		b, e := w.newPackBuilder(tierHot, nil, 1)
		mustOK(t, e)
		b.Add(sum, data)
		stage, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != 1 {
			t.Fatal("wrong physical pack shape", len(rows))
		}
		mustOK(t, os.Rename(stage, filepath.Join(dst, fmt.Sprintf("%x", b.sum)+packFileSuffix)))
		if i < 16 {
			refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", sum), Length: width})
		}
	}
	mustOK(t, w.reloadPacks())
	if len(w.packSnap().packs) != n {
		t.Fatal("missing real pack files", len(w.packSnap().packs), n)
	}
	mustOK(t, w.CreateBucket("audit"))
	body := raw[:16*width]
	m := buildManifestV1FromRefs(refs, int64(len(body)), sha256.Sum256(body), fmt.Sprintf("%x", md5.Sum(body)), "application/octet-stream", nil)
	id, d, e := w.publishManifest(m)
	mustOK(t, e)
	_, e = w.commitObjectRootChecked("audit", "seed", id, d, m, nil)
	mustOK(t, e)
	// Complete fixture publication and settle the inventory before timing.
	mustOK(t, w.reloadPacks())
	if st := w.packSnap(); len(st.packs) != n || st.gone != nil {
		t.Fatalf("fixture inventory changed after manifest publication: %d", len(st.packs))
	}
	before := hashTree(t, dst)
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, w0 := df72CPU(), time.Now()
	const loops = 4
	for i := 0; i < loops; i++ {
		mustOK(t, w.reloadPacks())
		st := w.packSnap()
		if len(st.packs) != n || st.gone != nil {
			t.Fatalf("reload changed live inventory %d %t", len(st.packs), st.gone != nil)
		}
	}
	cpu, wall := df72CPU()-c, time.Since(w0)
	runtime.ReadMemStats(&z)
	if hashTree(t, dst) != before {
		t.Fatal("reload changed bytes")
	}
	v, e := w.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	srv, signer := newTestServerAndSignerFor(t, w)
	for i := range 4 {
		first := 33 + i*123
		last := first + 1023
		req, p, q := mustAuthTestRequest("GET", "/audit/seed", nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", first, last))
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		r := httptest.NewRecorder()
		srv.ServeHTTP(r, req)
		if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), body[first:last+1]) {
			t.Fatal("exact signed proof failed", i, r.Code)
		}
	}
	t.Logf("MA2833 packs=%d arm=%s pair=%s loops=%d id=%s signed=4 alloc=%d cpu=%d wall=%d",
		n, os.Getenv("MA2832_MODE"), os.Getenv("MA2833_PAIR"), loops, before, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
