package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"
)

// TestDF75OpenScan (D67-X): owner and shared opens of a txnpub store whose
// active segment holds ZEROS3_DF75_N small objects, with and without reuse of
// the unit collection's segment scans. Measurement only (env-gated):
// ZEROS3_DF75_STORE=dir ZEROS3_DF75_N=n [ZEROS3_DF75_ROUNDS=r].
func TestDF75OpenScan(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF75_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF75_STORE")
	}
	n := df19EnvInt("ZEROS3_DF75_N", 20000)
	rounds := df19EnvInt("ZEROS3_DF75_ROUNDS", 7)
	df56Writer(t, true)
	if _, err := os.Stat(filepath.Join(dir, "FORMAT.json")); err != nil {
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		var wg sync.WaitGroup
		for w := range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				body := make([]byte, 1024)
				for i := w; i < n; i += 16 {
					copy(body, fmt.Sprintf("object %d", i))
					if _, err := s.PutObject("b", fmt.Sprintf("k%07d", i), body, "", nil); err != nil {
						t.Error(err)
						return
					}
				}
			}()
		}
		wg.Wait()
		img := dir + ".img"
		mustOK(t, os.MkdirAll(img, 0o755))
		copyTree(t, dir, img) // a kill image: the active segment stays unsealed
		mustOK(t, s.Close())
		mustOK(t, os.RemoveAll(dir))
		mustOK(t, os.Rename(img, dir))
	}
	var segBytes int64
	ents, _ := os.ReadDir(filepath.Join(dir, segDirName))
	for _, e := range ents {
		if fi, err := e.Info(); err == nil {
			segBytes += fi.Size()
		}
	}
	times := map[string][]time.Duration{}
	for r := range rounds {
		for _, reuse := range []bool{r%2 == 0, r%2 != 0} {
			segScanReuse = reuse
			for _, owner := range []bool{true, false} {
				t0 := time.Now()
				s, err := openStore(dir, owner, true)
				d := time.Since(t0)
				mustOK(t, err)
				if owner { // keep the active segment unsealed for the next round, as after a kill
					s.segs.mu.Lock()
					if a := s.segs.active; a != nil {
						a.f.Close()
					}
					s.segs.active = nil
					s.segs.mu.Unlock()
				}
				mustOK(t, s.Close())
				times[fmt.Sprintf("owner=%v/reuse=%v", owner, reuse)] = append(times[fmt.Sprintf("owner=%v/reuse=%v", owner, reuse)], d)
			}
		}
	}
	segScanReuse = true
	keys := make([]string, 0, len(times))
	for k := range times {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := times[k]
		sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
		t.Logf(`{"case":%q,"unsealed_segment_bytes":%d,"median_ms":%.2f,"min_ms":%.2f}`, k, segBytes,
			float64(v[len(v)/2].Microseconds())/1000, float64(v[0].Microseconds())/1000)
	}
}
