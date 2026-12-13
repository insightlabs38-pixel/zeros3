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

const ma2788Piece = 64 << 10
const ma2788Parts = 8
const ma2788Keys = 36

func ma2788Bytes(t *testing.T) []byte {
	t.Helper()
	root := os.Getenv("MA2777_ARCHIVES")
	if root == "" {
		t.Skip("pinned local release files only")
	}
	data := make([]byte, 0, ma2788Keys*ma2788Parts*ma2788Piece)
	for q, rel := range []string{"7", "8", "9"} {
		b, e := os.ReadFile(filepath.Join(root, "libarchive-3.8."+rel+".tar.gz"))
		mustOK(t, e)
		at := (q + 1) * 84 * 1024
		data = append(data, b[at:at+ma2788Keys/3*ma2788Parts*ma2788Piece]...)
	}
	return data
}

func TestMA2788SeedWide(t *testing.T) {
	path := os.Getenv("MA2788_SEED")
	if path == "" {
		t.Skip("native fixture only")
	}
	b9Grouped(t, 64<<10)
	corpus := ma2788Bytes(t)
	s, e := OpenStore(path)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	mustOK(t, s.ensureAuthFormat())
	const step = 24
	for i := 0; i < ma2788Keys*ma2788Parts; i += step {
		b, e := s.newPackBuilder(tierHot, nil, step)
		mustOK(t, e)
		for j := i; j < i+step; j++ {
			data := corpus[j*ma2788Piece : (j+1)*ma2788Piece]
			b.Add(sha256.Sum256(data), data)
		}
		staged, entries, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPackExact(tierHot, staged, entries, &b.sum)
		mustOK(t, e)
	}
	s.locMergeWait()
	for j := 0; j < ma2788Keys; j++ {
		body := corpus[j*ma2788Parts*ma2788Piece : (j+1)*ma2788Parts*ma2788Piece]
		refs := make([]chunkRef, ma2788Parts)
		ps := make([]authPiece, ma2788Parts)
		for i := 0; i < ma2788Parts; i++ {
			h := sha256.Sum256(body[i*ma2788Piece : (i+1)*ma2788Piece])
			refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", h), Length: ma2788Piece}
			ps[i] = authPiece{SHA: h, Len: ma2788Piece}
		}
		key := fmt.Sprintf("wide%02d", j)
		sha := sha256.Sum256(body)
		man := buildManifestV1FromRefs(refs, int64(len(body)), sha, fmt.Sprintf("%x", md5.Sum(body)), "application/octet-stream", nil)
		id, d, e := s.publishManifest(man)
		mustOK(t, e)
		_, e = s.commitObjectRootChecked("audit", key, id, d, man, nil)
		mustOK(t, e)
		rec := authRecord{SHA: sha, Size: int64(len(body)), Gen: 1, Form: authFormPin, Pieces: ps}
		mustOK(t, s.authPublish(&rec))
	}
	mustOK(t, s.Close())
	re, e := OpenStore(path)
	mustOK(t, e)
	defer re.Close()
	st := re.LocatorStats()
	if st.Runs < 3 {
		t.Fatal("too few persisted lookup levels", st.Runs)
	}
	v, e := re.Verify(true)
	mustOK(t, e)
	if !v.OK() || v.AuthoritiesVerified != ma2788Keys {
		t.Fatal("bad rooted fixture", v.AuthoritiesVerified, v.Issues)
	}
	t.Logf("MA2788 seed objects=%d bytes=%d runs=%d", ma2788Keys, len(corpus), st.Runs)
}

func TestMA2788WideSigned(t *testing.T) {
	path := os.Getenv("MA2788_FIXTURE")
	if path == "" {
		t.Skip("native fixture only")
	}
	s, e := OpenStoreShared(path)
	mustOK(t, e)
	defer s.Close()
	s.SetAuthorityCache(0)
	srv, signer := newTestServerAndSignerFor(t, s)
	corpus := ma2788Bytes(t)
	hits := s.ccache.stats().Hits
	const rounds = 108
	for phase := 0; phase < 3; phase++ {
		var wall, cpu time.Duration
		var n int
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		r0 := s.LocatorStats().RowsRead
		for i := 0; i < rounds; i++ {
			keyIdx := (i*19 + 11) % ma2788Keys
			want := corpus[keyIdx*ma2788Parts*ma2788Piece : (keyIdx+1)*ma2788Parts*ma2788Piece]
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/wide%02d", keyIdx), nil)
			status := http.StatusOK
			if i%12 != 0 {
				width := 4096
				if i%3 == 0 {
					width = 54133
				}
				at := (i*761 + 17) % (len(want) - width)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+width-1))
				status = http.StatusPartialContent
				want = want[at : at+width]
			}
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			rec := httptest.NewRecorder()
			c, t0 := df72CPU(), time.Now()
			srv.ServeHTTP(rec, req)
			cpu += df72CPU() - c
			wall += time.Since(t0)
			if rec.Code != status || !bytes.Equal(want, rec.Body.Bytes()) {
				t.Fatal("native signed payload differs", phase, i, rec.Code)
			}
			n += len(want)
		}
		runtime.ReadMemStats(&b)
		hitNow := s.ccache.stats().Hits
		t.Logf("MA2788 arm=%s pair=%s budget=%s phase=%d requests=%d bytes=%d hits=%d rows=%d cpu=%d wall=%d alloc=%d", os.Getenv("MA2788_ARM"), os.Getenv("MA2788_PAIR"), os.Getenv("ZEROS3_CHUNK_CACHE_MIB"), phase, rounds, n, hitNow-hits, s.LocatorStats().RowsRead-r0, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		hits = hitNow
	}
}
