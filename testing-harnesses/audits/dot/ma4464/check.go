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

func ok4464(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4464SignedBloomIntervals(t *testing.T) {
	for _, name := range []string{"arrival-bloom-0-0.parquet", "cluster-bloom-0-0.parquet"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4464_FIXTURE"), name))
			ok4464(t, e)
			f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
			ok4464(t, e)
			var filter [][2]int64
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					if c.Bloom[1] > 0 {
						filter = append(filter, c.Bloom)
					}
				}
			}
			if len(filter) < 4 {
				t.Fatal("real Bloom metadata missing", len(filter))
			}
			s, e := OpenStore(t.TempDir())
			ok4464(t, e)
			defer s.Close()
			s.setRepMode(repModePrefer)
			s.rep.hardCodecs.Store(true)
			s.SetWindowCache(0)
			s.SetAuthorityCache(0)
			ok4464(t, s.CreateBucket("b"))
			creds := Credentials{AccessKeyID: "MA4464", SecretAccessKey: "local-signed-only"}
			web := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer web.Close()
			cfg := syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
			uri := "/b/" + name
			r, b, e := cfg.signAndDo(t.Context(), http.MethodPut, uri, raw, map[string]string{"Content-Type": "application/vnd.apache.parquet"})
			ok4464(t, e)
			if r.StatusCode != 200 {
				t.Fatal(r.StatusCode, string(b))
			}
			_, m, e := s.HeadObject("b", name)
			ok4464(t, e)
			rt, e := s.loadRepRoot(m.ManifestUUID)
			ok4464(t, e)
			source := s.newRepSource(rt.Descs, nil)
			defer source.close()
			call, e := (&repEnv{Src: source, Limits: repProdLimits}).open(rt.Rep)
			ok4464(t, e)
			pp, e := repSCparquetParsed(call)
			ok4464(t, e)
			var demanded, frameComp, members, inline, peakSize int64
			gets := int64(0)
			prior := s.rep.rangeReads.Load()
			for _, bloom := range filter {
				off, n := bloom[0], bloom[1]
				if off < 0 || n < 1 || off+n > int64(len(raw)) {
					t.Fatal("bad Bloom interval", bloom)
				}
				demanded += n
				touched := int64(0)
				for _, seg := range pp.Segs {
					if seg.Off >= off+n || seg.Off+seg.Total <= off {
						continue
					}
					switch seg.Kind {
					case repPQSegFrameComp:
						frameComp += seg.Total
						members++
						touched += seg.Total
					case repPQSegFrame:
						inline += min(off+n, seg.Off+seg.Total) - max(off, seg.Off)
					default:
						t.Fatal("Bloom interval not preserved as framing", off, n, seg.Kind)
					}
				}
				peakSize = max(peakSize, touched)
				for _, q := range []int64{n, min(64, n)} {
					w, b, e := cfg.signAndDo(t.Context(), http.MethodGet, uri, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+q-1)})
					ok4464(t, e)
					if w.StatusCode != 206 || !bytes.Equal(b, raw[off:off+q]) {
						t.Fatal("Bloom signed range differs", off, q, w.StatusCode)
					}
					gets++
				}
			}
			if s.rep.rangeReads.Load()-prior != gets {
				t.Fatal("signed ranges missed real representation", gets, s.rep.rangeReads.Load()-prior)
			}
			w, b, e := cfg.signAndDo(t.Context(), http.MethodGet, uri, nil, nil)
			ok4464(t, e)
			if w.StatusCode != 200 || !bytes.Equal(b, raw) {
				t.Fatal("whole signed replay differs")
			}
			t.Logf("MA4464 exact filters=%d signed=%d demand=%d whole_frame_bytes=%d inline_overlap=%d members=%d peak_frame=%d object=%d", len(filter), gets, demanded, frameComp, inline, members, peakSize, len(raw))
		})
	}
}
