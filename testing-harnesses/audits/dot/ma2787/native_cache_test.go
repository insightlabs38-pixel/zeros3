package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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

func TestMA2787SignedBodyCache(t *testing.T) {
	dir, archive := os.Getenv("MA2784_FIXTURE"), os.Getenv("MA2777_ARCHIVES")
	if dir == "" || archive == "" {
		t.Skip("paired signed fixture only")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	s.SetAuthorityCache(0)
	st := s.LocatorStats()
	if st.Runs < 3 {
		t.Fatal("missing multi-run signed fixtures", st)
	}
	srv, key := newTestServerAndSignerFor(t, s)
	buf := ma2777SourceCorpus(t, archive)
	const rounds = 96
	const phases = 6
	for phase := 0; phase < phases; phase++ {
		var wall, cpu time.Duration
		var check uint64
		win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()
		c0 := s.ccache.stats()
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
		c1 := s.ccache.stats()
		t.Logf("MA2787 budget=%s phase=%d count=%t requests=%d result_bytes=%d levels=%d windows=%d cache_hits=%d cache_misses=%d wall=%d cpu=%d alloc=%d",
			os.Getenv("ZEROS3_CHUNK_CACHE_MIB"), phase, ma2783Count, rounds, check, levels, windows, c1.Hits-c0.Hits, c1.Misses-c0.Misses, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}
