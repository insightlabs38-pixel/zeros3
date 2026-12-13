package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMA2798Concurrent(t *testing.T) {
	for _, lane := range []string{"tiny", "wide"} {
		t.Run(lane, func(t *testing.T) {
			store := os.Getenv("MA2784_FIXTURE")
			archive := os.Getenv("MA2777_ARCHIVES")
			if lane == "wide" {
				store = os.Getenv("MA2788_FIXTURE")
			}
			if store == "" || archive == "" {
				t.Skip("native archive inputs only")
			}
			s, e := OpenStoreShared(store)
			mustOK(t, e)
			defer s.Close()
			srv, signer := newTestServerAndSignerFor(t, s)
			corpus := ma2777SourceCorpus(t, archive)
			if lane == "wide" {
				corpus = ma2788Bytes(t)
			}
			var g sync.WaitGroup
			start := make(chan struct{})
			for c := 0; c < 8; c++ {
				g.Add(1)
				go func(c int) {
					defer g.Done()
					<-start
					for i := 0; i < 36; i++ {
						keyIdx := (i*3 + c) % ma2784Objects
						key := ma2784Key(keyIdx)
						var data []byte
						if lane == "wide" {
							keyIdx = (i*7 + c) % ma2788Keys
							key = fmt.Sprintf("wide%02d", keyIdx)
							data = corpus[keyIdx*ma2788Parts*ma2788Piece : (keyIdx+1)*ma2788Parts*ma2788Piece]
						} else {
							data = ma2784Data(corpus, keyIdx)
						}
						req, p, q := mustAuthTestRequest("GET", "/audit/"+key, nil)
						status := http.StatusOK
						if i%4 != 0 {
							n := 991
							if lane == "wide" {
								n = 4096
							}
							from := (i*763 + c*32) % (len(data) - n)
							req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, from+n-1))
							data = data[from : from+n]
							status = http.StatusPartialContent
						}
						signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
						rr := httptest.NewRecorder()
						srv.ServeHTTP(rr, req)
						if rr.Code != status || !bytes.Equal(data, rr.Body.Bytes()) {
							t.Errorf("concurrent bytes differ: lane=%s client=%d request=%d status=%d", lane, c, i, rr.Code)
							return
						}
					}
				}(c)
			}
			close(start)
			g.Wait()
			t.Logf("MA2798 concurrent signed lane=%s clients=8 requests=288", lane)
		})
	}
}
