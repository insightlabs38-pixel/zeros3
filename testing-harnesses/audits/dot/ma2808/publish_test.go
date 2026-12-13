package main

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func ma2808Payloads(t *testing.T, which string, n int) [][]byte {
	root := os.Getenv("MA2777_ARCHIVES")
	out := make([][]byte, 0, n)
	if which == "dense" || which == "short" {
		corpus := ma2777SourceCorpus(t, root)
		for i := 0; i < n; i++ {
			out = append(out, corpus[i*64:(i+1)*64])
		}
		return out
	}
	seen := make(map[[32]byte]struct{}, n)
	for _, v := range []string{"7", "8", "9"} {
		f, e := os.Open(filepath.Join(root, "libarchive-3.8."+v+".tar.gz"))
		mustOK(t, e)
		z, e := gzip.NewReader(f)
		mustOK(t, e)
		for len(out) < n {
			var b [256]byte
			_, e := io.ReadFull(z, b[:])
			if e == io.EOF || e == io.ErrUnexpectedEOF {
				break
			}
			mustOK(t, e)
			h := sha256.Sum256(b[:])
			if _, ok := seen[h]; ok {
				continue
			}
			seen[h] = struct{}{}
			out = append(out, bytes.Clone(b[:]))
		}
		mustOK(t, z.Close())
		mustOK(t, f.Close())
		if len(out) == n {
			break
		}
	}
	if len(out) != n {
		t.Fatal("insufficient distinct release chunks", len(out), n)
	}
	return out
}
func TestMA2808Publish(t *testing.T) {
	shape, v := os.Getenv("MA2808_SHAPE"), os.Getenv("MA2808_VERSION")
	if shape == "" {
		t.Skip("native exact paired pack publication only")
	}
	rows, e := strconv.Atoi(os.Getenv("MA2808_ROWS"))
	mustOK(t, e)
	payloads := ma2808Payloads(t, shape, rows)
	keys := make([][32]byte, rows)
	for i, p := range payloads {
		keys[i] = sha256.Sum256(p)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	if v == "2" {
		mustOK(t, s.ensureFeature(packHeaderV2Feature))
	}
	var comp *packCompressor
	if shape == "real-compressed" {
		comp = newCompressor(true)
	}
	runtime.GC()
	var m0, m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m0)
	c, t0 := df72CPU(), time.Now()
	b, e := s.newPackBuilder(tierHot, comp, rows)
	mustOK(t, e)
	defer b.Abort()
	if b.v2 != (v == "2") {
		t.Fatal("unexpected pack format", v, b.v2)
	}
	for i, p := range payloads {
		b.Add(keys[i], p)
	}
	path, entries, e := b.Finish()
	anc, ant := df72CPU()-c, time.Since(t0)
	runtime.ReadMemStats(&m1)
	mustOK(t, e)
	c, t0 = df72CPU(), time.Now()
	info, e := s.publishPackExact(tierHot, path, entries, &b.sum)
	pc, pt := df72CPU()-c, time.Since(t0)
	runtime.ReadMemStats(&m2)
	mustOK(t, e)
	if info.id != fmt.Sprintf("%x", b.sum) || len(entries) != rows {
		t.Fatal("wrong publication identity", info.id, rows)
	}
	encoded := 0
	for _, ent := range entries {
		if ent.codec != packCodecRaw {
			encoded++
		}
	}
	if shape == "real-compressed" && encoded == 0 {
		t.Fatal("no real compressed records")
	}
	mustOK(t, s.CreateBucket("audit"))
	mustOK(t, s.ensureAuthFormat())
	var want []byte
	parts := min(64, rows)
	refs := make([]chunkRef, parts)
	ps := make([]authPiece, parts)
	for i := 0; i < parts; i++ {
		k := (i*37 + 11) % rows
		want = append(want, payloads[k]...)
		refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", keys[k]), Length: int64(len(payloads[k]))}
		ps[i] = authPiece{SHA: keys[k], Len: int64(len(payloads[k]))}
	}
	sha := sha256.Sum256(want)
	manifest := buildManifestV1FromRefs(refs, int64(len(want)), sha, fmt.Sprintf("%x", md5.Sum(want)), "application/octet-stream", nil)
	id, d, e := s.publishManifest(manifest)
	mustOK(t, e)
	_, e = s.commitObjectRootChecked("audit", "seed", id, d, manifest, nil)
	mustOK(t, e)
	rec := authRecord{SHA: sha, Size: int64(len(want)), Gen: 1, Form: authFormPin, Pieces: ps}
	mustOK(t, s.authPublish(&rec))
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	check, e := re.Verify(true)
	mustOK(t, e)
	if !check.OK() || check.AuthoritiesVerified != 1 {
		t.Fatal("deep verified root failed", check.AuthoritiesVerified, check.Issues)
	}
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := 0; i < 12; i++ {
		req, p, q := mustAuthTestRequest("GET", "/audit/seed", nil)
		code := http.StatusOK
		body := want
		if i%3 != 0 {
			n := min(4096, len(body)/2)
			from := (97*i + 13) % (len(body) - n)
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, from+n-1))
			body, code = body[from:from+n], http.StatusPartialContent
		}
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		rr := httptest.NewRecorder()
		srv.ServeHTTP(rr, req)
		if rr.Code != code || !bytes.Equal(body, rr.Body.Bytes()) {
			t.Fatal("signed rooted response differs", i, rr.Code)
		}
	}
	data, e := os.ReadFile(info.path)
	mustOK(t, e)
	h := sha256.Sum256(data)
	t.Logf("MA2808 shape=%s version=%s arm=%s pair=%s rows=%d encoded=%d body=%s file=%x bytes=%d signed=12 build_cpu=%d build_wall=%d build_alloc=%d pub_cpu=%d pub_wall=%d pub_alloc=%d",
		shape, v, os.Getenv("MA2808_MODE"), os.Getenv("MA2808_PAIR"), rows, encoded, info.id, h, len(data), anc.Nanoseconds(), ant.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, pc.Nanoseconds(), pt.Nanoseconds(), m2.TotalAlloc-m1.TotalAlloc)
}
