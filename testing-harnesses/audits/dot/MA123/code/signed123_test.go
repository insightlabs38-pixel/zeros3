package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestMA123Signed(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	l := b5Family(t)
	l.close()
	b5Repack(t, l.dir, repackOptions{BlockLog: 15})
	l.open()
	var traces packTrace
	l.s.packTrace = &traces
	saveW, saveP := authPackWindows, authPrefetch
	authPackWindows = true
	defer func() { authPackWindows, authPrefetch = saveW, saveP }()
	server, signer := newTestServerAndSignerFor(t, l.s)
	front := httptest.NewServer(server)
	defer front.Close()
	for _, pf := range []bool{false, true} {
		authPrefetch = pf
		l.s.purgeReadCaches()
		traces.WinReads.Store(0)
		traces.WinBytes.Store(0)
		var wg sync.WaitGroup
		for i := range 36 {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				key := fmt.Sprintf("k/v%d", i%3)
				want := l.want[key]
				size := []int{4096, 65536, 256 << 10}[i%3]
				off := (123456 + i*6211) % (len(want) - size)
				req := mustSignedRequest(t, signer, http.MethodGet, front.URL+"/b/"+key, nil)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+size-1))
				r, e := front.Client().Do(req)
				if e != nil {
					t.Error(e)
					return
				}
				defer r.Body.Close()
				got, e := io.ReadAll(r.Body)
				if e != nil || r.StatusCode != http.StatusPartialContent || !bytes.Equal(got, want[off:off+size]) {
					t.Errorf("%s [%d,+%d) status=%d: %v", key, off, size, r.StatusCode, e)
				}
			}(i)
		}
		wg.Wait()
		fmt.Printf("SIGNED123\t%t\t36\t%d\t%d\n", pf, traces.WinReads.Load(), traces.WinBytes.Load())
	}
}
