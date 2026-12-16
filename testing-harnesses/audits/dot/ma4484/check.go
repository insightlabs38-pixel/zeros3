package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func ok4484(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4484HardOnlyLookup(t *testing.T) {
	for _, k := range []string{"wide-dispersed.parquet", "pa_brotli.parquet", "pa_lz4_raw.parquet"} {
		t.Run(k, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4484_FIXTURES"), k))
			ok4484(t, e)
			s, e := OpenStore(t.TempDir())
			ok4484(t, e)
			defer s.Close()
			s.setRepMode(repModePrefer)
			s.rep.hardCodecs.Store(true)
			s.SetWindowCache(0)
			ok4484(t, s.CreateBucket("b"))
			auth := Credentials{AccessKeyID: "MA4484", SecretAccessKey: "test-only"}
			web := httptest.NewServer(NewServer(s, auth, "us-east-1"))
			defer web.Close()
			c := syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: web.Client()}
			path := "/b/" + k
			r, b, e := c.signAndDo(t.Context(), http.MethodPut, path, raw, map[string]string{"Content-Type": "application/vnd.apache.parquet"})
			ok4484(t, e)
			if r.StatusCode != 200 {
				t.Fatal("put", r.StatusCode, string(b))
			}
			_, m, e := s.HeadObject("b", k)
			ok4484(t, e)
			rt, e := s.loadRepRoot(m.ManifestUUID)
			ok4484(t, e)
			src0 := s.newRepSource(rt.Descs, nil)
			cl, e := (&repEnv{Src: src0, Limits: repProdLimits}).open(rt.Rep)
			ok4484(t, e)
			rec, e := repSCparquetParsed(cl)
			ok4484(t, e)
			src0.close()
			var chosen [][2]int64
			var widths [2]int
			for _, p := range rec.Segs {
				if p.Total < 2 {
					continue
				}
				hard := (p.Kind == repPQSegData || p.Kind == repPQSegDict) && p.Comp >= repPQcompHard
				slot := 0
				if hard {
					slot = 1
				}
				if widths[slot] >= 8 {
					continue
				}
				chosen = append(chosen, [2]int64{p.Off + 1, min(p.Total-1, 128)})
				widths[slot]++
			}
			if widths[0] == 0 || ((k == "wide-dispersed.parquet") != (widths[1] == 0)) {
				t.Fatal("unexpected hard/normal geometry", widths)
			}
			type sample struct{ stats repPQRangeStats }
			var truth []sample
			var counts [2]int64
			for arm := 0; arm < 2; arm++ {
				set4484(arm == 1)
				count4484(true)
				rc := newRepReadCache(24 << 20)
				ii := 0
				snapshot := s.rep.rangeReads.Load()
				for loop := 0; loop < 2; loop++ {
					for _, a := range chosen {
						resp, p, e := c.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a[0], a[0]+a[1]-1)})
						ok4484(t, e)
						if resp.StatusCode != 206 || !bytes.Equal(p, raw[a[0]:a[0]+a[1]]) {
							t.Fatal("signed range", a, resp.StatusCode)
						}
						src := s.newRepSource(rt.Descs, nil)
						x, e := (&repEnv{Src: src, Limits: repProdLimits, Cache: rc}).open(rt.Rep)
						ok4484(t, e)
						p, st, e := repSCReadParquetRange(x, a[0], a[1])
						ok4484(t, e)
						src.close()
						if !bytes.Equal(p, raw[a[0]:a[0]+a[1]]) {
							t.Fatal("exact direct", a)
						}
						if arm == 0 {
							truth = append(truth, sample{st})
						} else if truth[ii].stats != st {
							t.Fatal("cache behavior changed", ii, truth[ii].stats, st)
						}
						ii++
					}
				}
				if s.rep.rangeReads.Load()-snapshot != int64(ii) {
					t.Fatal("signed fallback", ii)
				}
				resp, p, e := c.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
				ok4484(t, e)
				if resp.StatusCode != 200 || !bytes.Equal(p, raw) {
					t.Fatal("signed whole", resp.StatusCode)
				}
				counts[arm] = count4484(false)
			}
			if checked4484 && (counts[0] <= counts[1] || (widths[1] == 0 && counts[1] != 0) || (widths[1] > 0 && counts[1] == 0)) {
				t.Fatal("unexpected memo probes", counts, widths)
			}
			if widths[1] > 0 {
				firstCold, thenWarm := false, false
				for j := range chosen {
					firstCold = firstCold || truth[j].stats.Pages > 0
					thenWarm = thenWarm || (truth[j].stats.Pages > 0 && truth[len(chosen)+j].stats.Pages == 0)
				}
				if !firstCold || !thenWarm {
					t.Fatal("no cascade hit witness", firstCold, thenWarm)
				}
			}
			t.Logf("MA4484 key=%s normal=%d hard=%d signed=%d probes=%d/%d instrumented=%t", k, widths[0], widths[1], 4*len(chosen), counts[0], counts[1], checked4484)
		})
	}
}
