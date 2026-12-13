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
	"runtime"
	"testing"
	"time"
)

const (
	ma2784Objects = 8
	ma2784Pieces  = 128
)

func ma2784Key(i int) string { return fmt.Sprintf("archive%02d", i) }

func ma2784Data(raw []byte, i int) []byte {
	at := ((i + 1) * 16001) % (ma2777ArchiveN - ma2784Pieces) * 64
	return raw[at : at+ma2784Pieces*64]
}

func TestMA2784BuildSignedPackedFixture(t *testing.T) {
	src, dst, archives := os.Getenv("MA2784_SOURCE"), os.Getenv("MA2784_BUILD"), os.Getenv("MA2777_ARCHIVES")
	if src == "" || dst == "" || archives == "" {
		t.Skip("native fixture only")
	}
	b9Grouped(t, 64<<10)
	mustOK(t, exec.Command("cp", "-a", src, dst).Run())
	s, e := OpenStore(dst)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	mustOK(t, s.ensureAuthFormat())
	buf := ma2777SourceCorpus(t, archives)
	for j := 0; j < ma2784Objects; j++ {
		b := ma2784Data(buf, j)
		refs := make([]chunkRef, ma2784Pieces)
		ps := make([]authPiece, len(refs))
		for i := range refs {
			sum := sha256.Sum256(b[i*64 : i*64+64])
			refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", sum), Length: 64}
			ps[i] = authPiece{SHA: sum, Len: 64}
		}
		sha := sha256.Sum256(b)
		man := buildManifestV1FromRefs(refs, int64(len(b)), sha, fmt.Sprintf("%x", md5.Sum(b)), "application/octet-stream", nil)
		id, d, e := s.publishManifest(man)
		mustOK(t, e)
		_, e = s.commitObjectRootChecked("audit", ma2784Key(j), id, d, man, nil)
		mustOK(t, e)
		rec := authRecord{SHA: sha, Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: ps}
		mustOK(t, s.authPublish(&rec))
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dst)
	mustOK(t, e)
	defer re.Close()
	for j := 0; j < ma2784Objects; j++ {
		_, got, e := re.GetObject("audit", ma2784Key(j))
		mustOK(t, e)
		if !bytes.Equal(got, ma2784Data(buf, j)) {
			t.Fatal("wrong rooted packed source", j)
		}
	}
	v, e := re.Verify(true)
	mustOK(t, e)
	if !v.OK() || v.AuthoritiesVerified != ma2784Objects {
		t.Fatal("deep verification failed", v.AuthoritiesVerified, v.Issues)
	}
	if q := re.LocatorStats(); q.Runs < 3 {
		t.Fatal("too few persisted runs", q)
	}
	t.Logf("MA2784 seed objects=%d real_pieces=%d runs=%d", ma2784Objects, ma2784Objects*ma2784Pieces, re.LocatorStats().Runs)
}

func TestMA2784SignedPackedSelections(t *testing.T) {
	dir, archive := os.Getenv("MA2784_FIXTURE"), os.Getenv("MA2777_ARCHIVES")
	if dir == "" || archive == "" {
		t.Skip("paired signed fixture only")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	if s.ccache.enabled() {
		t.Fatal("shared chunk cache must be disabled to exercise packed lookup")
	}
	s.SetAuthorityCache(0)
	st := s.LocatorStats()
	if st.Runs < 3 {
		t.Fatal("missing multi-run signed fixtures", st)
	}
	srv, key := newTestServerAndSignerFor(t, s)
	buf := ma2777SourceCorpus(t, archive)
	const rounds = 96
	var wall, cpu time.Duration
	var check uint64
	win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for i := 0; i < rounds; i++ {
		index := i % ma2784Objects
		want := ma2784Data(buf, index)
		req, p, q := mustAuthTestRequest("GET", "/audit/"+ma2784Key(index), nil)
		status := http.StatusOK
		if i%3 != 0 {
			offset := (i*331 + 19) % (len(want) - 1450)
			end := offset + 991 + (i%3)*97
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, end-1))
			status = http.StatusPartialContent
			want = want[offset:end]
		}
		signTestRequest(t, req, key, p, q, nil, time.Now(), nil)
		resp := httptest.NewRecorder()
		c, t0 := df72CPU(), time.Now()
		srv.ServeHTTP(resp, req)
		wall += time.Since(t0)
		cpu += df72CPU() - c
		if resp.Code != status || !bytes.Equal(want, resp.Body.Bytes()) {
			t.Fatal("signed packed payload differs", i, resp.Code)
		}
		check += uint64(len(want))
	}
	runtime.ReadMemStats(&b)
	levels, windows := ma2783Levels.Load()-l0, ma2784WinHits.Load()-win0
	if ma2783Count && authPackWindows && windows == 0 {
		t.Fatal("expected verified packed window hits")
	}
	if !authPackWindows && windows != 0 {
		t.Fatal("unexpected opt-in packed window hits")
	}
	t.Logf("MA2784 lane=%s arm=%s pair=%s count=%t requests=%d result_bytes=%d levels=%d windows=%d wall=%d cpu=%d alloc=%d",
		os.Getenv("MA2784_LANE"), os.Getenv("MA2784_MODE"), os.Getenv("MA2784_PAIR"), ma2783Count, rounds, check, levels, windows, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
}
