//go:build df230ab

package main

// The cost of a store without followers (DF230): PUTs of 1 KiB from 8 workers through the S3 handler. Built on the pin and
// on the candidate alike (it names nothing of section 16zl3).
//   go test -tags df230ab -run TestDF230ABPut -v .

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDF230ABPut(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/b", "")
	body := strings.Repeat("z", 1024)
	round := func(r int) time.Duration {
		t0 := time.Now()
		var wg sync.WaitGroup
		for w := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 500 {
					if c := l.do("PUT", fmt.Sprintf("/b/r%d/w%d/%d", r, w, i), body).Code; c != 200 {
						t.Errorf("PUT: %d", c)
						return
					}
				}
			}()
		}
		wg.Wait()
		return time.Since(t0)
	}
	round(-1)
	for r := range 3 {
		d := round(r)
		get := time.Now()
		for i := range 500 {
			l.do("GET", fmt.Sprintf("/b/r%d/w0/%d", r, i), "")
		}
		fmt.Printf("DF230AB round %d: 4000 PUTs %.1f ms, 500 GETs %.1f ms\n", r, float64(d.Microseconds())/1000, float64(time.Since(get).Microseconds())/1000)
	}
}
