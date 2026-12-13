package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA2815Publish(t *testing.T) {
	source := os.Getenv("MA2815_FIXTURE")
	if source == "" {
		t.Skip("immutable native archived pack fixture only")
	}
	share, e := strconv.Atoi(os.Getenv("MA2815_HIT"))
	mustOK(t, e)
	if share != 0 && share != 30 && share != 100 {
		t.Fatal("unexpected held fraction")
	}
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	n, e := strconv.Atoi(os.Getenv("MA2815_ROWS"))
	mustOK(t, e)
	if n != 65536 {
		t.Fatal("wrong dense fixture size", n)
	}
	parts := make([][]byte, n)
	sums := make([][32]byte, n)
	wantHit := 0
	for i := range parts {
		if i%100 < share {
			j := (i*1171 + 13) % ma2777ArchiveN
			parts[i] = raw[j*64 : (j+1)*64]
			wantHit++
		} else {
			parts[i] = df63Body(8100000+i, 64)
		}
		sums[i] = sha256.Sum256(parts[i])
	}
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", source, dir).Run())
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	s.locMergeWait()
	st := s.packSnap()
	if q := s.LocatorStats(); q.Runs < 3 {
		t.Fatal("requires real persisted levels", q)
	}
	for i, k := range sums {
		_, has := st.lookup(k)
		if has != (i%100 < share) {
			t.Fatal("wrong held roster", i, has)
		}
	}
	b, e := s.newPackBuilder(tierHot, nil, n)
	mustOK(t, e)
	defer b.Abort()
	for i, p := range parts {
		b.Add(sums[i], p)
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, t0 := df72CPU(), time.Now()
	info, e := s.publishPackExact(tierHot, path, entries, &b.sum)
	pc, pt := df72CPU()-c, time.Since(t0)
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	if info.id != fmt.Sprintf("%x", b.sum) || len(entries) != n {
		t.Fatal("invalid pack publication")
	}
	var whole []byte
	const k = 32
	refs := make([]chunkRef, k)
	ps := make([]authPiece, k)
	for i := 0; i < k; i++ {
		j := (i*117 + 17) % n
		p := parts[j]
		whole = append(whole, p...)
		refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", sums[j]), Length: int64(len(p))}
		ps[i] = authPiece{SHA: sums[j], Len: int64(len(p))}
	}
	mustOK(t, s.CreateBucket("audit"))
	mustOK(t, s.ensureAuthFormat())
	root := sha256.Sum256(whole)
	man := buildManifestV1FromRefs(refs, int64(len(whole)), root, fmt.Sprintf("%x", md5.Sum(whole)), "application/octet-stream", nil)
	id, d, e := s.publishManifest(man)
	mustOK(t, e)
	_, e = s.commitObjectRootChecked("audit", "mixed", id, d, man, nil)
	mustOK(t, e)
	rec := authRecord{SHA: root, Size: int64(len(whole)), Gen: 1, Form: authFormPin, Pieces: ps}
	mustOK(t, s.authPublish(&rec))
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	if os.Getenv("MA2815_FULL") == "1" {
		out, e := re.Verify(true)
		mustOK(t, e)
		if !out.OK() || out.AuthoritiesVerified != 1 {
			t.Fatal("deep verify did not replay native publication", out.AuthoritiesVerified, out.Issues)
		}
	}
	for i := 0; i < 256; i++ {
		j := (i*61 + 3) % n
		got, e := re.casRead(sums[j])
		mustOK(t, e)
		if !bytes.Equal(got, parts[j]) {
			t.Fatal("native retained bytes differ", j)
		}
	}
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := 0; i < 12; i++ {
		req, p, q := mustAuthTestRequest("GET", "/audit/mixed", nil)
		want, code := whole, http.StatusOK
		if i%3 != 0 {
			from := (97*i + 13) % (len(whole) - 459)
			want, code = whole[from:from+459], http.StatusPartialContent
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, from+458))
		}
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		rr := httptest.NewRecorder()
		srv.ServeHTTP(rr, req)
		if rr.Code != code || !bytes.Equal(rr.Body.Bytes(), want) {
			t.Fatal("native signed response differs", i, rr.Code)
		}
	}
	data, e := os.ReadFile(info.path)
	mustOK(t, e)
	hash := sha256.Sum256(data)
	t.Logf("MA2815 hit=%d held=%d arm=%s pair=%s rows=%d body=%s file=%x signed=12 pub_cpu=%d pub_wall=%d pub_alloc=%d",
		share, wantHit, os.Getenv("MA2815_MODE"), os.Getenv("MA2815_PAIR"), n, info.id, hash, pc.Nanoseconds(), pt.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
}
