package main

import (
	"bytes"
	"compress/flate"
	"sync"
	"testing"
)

func TestMA679ConcurrentPlanCodecsAreExact(t *testing.T) {
	var wg sync.WaitGroup
	for worker := range 6 {
		wg.Go(func() {
			for i := range 32 {
				p := genRandomBytes(int64(679+i+worker*73), 211+i*953)
				var z bytes.Buffer
				w, _ := flate.NewWriter(&z, flate.BestSpeed)
				if _, e := w.Write(p); e != nil {
					t.Error(e)
					return
				}
				if e := w.Close(); e != nil {
					t.Error(e)
					return
				}
				candidate := rgPlanDeflate(p)
				if !bytes.Equal(candidate, z.Bytes()) {
					t.Errorf("write parity worker=%d index=%d", worker, i)
					return
				}
				if _, e := rgPlanInflate(candidate[:len(candidate)-2]); e == nil {
					t.Error("truncated internal stream accepted")
					return
				}
				got, e := rgPlanInflate(candidate)
				if e != nil || !bytes.Equal(got, p) {
					t.Errorf("read/failure reset parity worker=%d index=%d error=%v", worker, i, e)
					return
				}
			}
		})
	}
	wg.Wait()
}
