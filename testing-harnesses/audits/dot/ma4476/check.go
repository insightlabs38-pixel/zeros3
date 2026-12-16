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

type source4476 struct {
	repSource
	bytes int64
	calls int64
}

func (s *source4476) ReadAt(i [32]byte, b []byte, o int64) (int, error) {
	n, e := s.repSource.ReadAt(i, b, o)
	s.bytes += int64(n)
	s.calls++
	return n, e
}
func (s *source4476) DirectVerified(i [32]byte) bool { return repAlreadyVerified(s.repSource, i) }
func ok4476(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4476WarmAndWholeBloom(t *testing.T) {
	parent := os.Getenv("MA4476_STORES")
	for _, arm := range []string{"control-focus", "write-focus"} {
		t.Run(arm, func(t *testing.T) {
			s, e := OpenStore(filepath.Join(parent, arm))
			ok4476(t, e)
			defer s.Close()
			s.setRepMode(repModePrefer)
			s.rep.hardCodecs.Store(true)
			creds := Credentials{AccessKeyID: "MA4476", SecretAccessKey: "loopback-fixture"}
			h := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer h.Close()
			cfg := syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: h.Client()}
			for _, key := range []string{"wide-dispersed.parquet", "wide-clustered.parquet"} {
				resp, raw, e := cfg.signAndDo(t.Context(), http.MethodGet, "/b/"+key, nil, nil)
				ok4476(t, e)
				if resp.StatusCode != 200 {
					t.Fatal("whole seed", resp.StatusCode)
				}
				f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
				ok4476(t, e)
				_, m, e := s.HeadObject("b", key)
				ok4476(t, e)
				root, e := s.loadRepRoot(m.ManifestUUID)
				ok4476(t, e)
				var intervals [][2]int64
				for _, r := range f.RowGroups {
					for _, col := range r.Chunks {
						if col.Bloom[1] > 0 {
							intervals = append(intervals, col.Bloom)
						}
					}
				}
				if len(intervals) != 40 {
					t.Fatal("wide witness geometry", len(intervals))
				}
				cache := newRepReadCache(16 << 20)
				run := func(off, n int64) (int64, int64) {
					ss := s.newRepSource(root.Descs, nil)
					m := &source4476{repSource: ss}
					cl, e := (&repEnv{Src: m, Limits: repProdLimits, Cache: cache}).open(root.Rep)
					ok4476(t, e)
					b, _, e := repSCReadParquetRange(cl, off, n)
					ok4476(t, e)
					ss.close()
					if !bytes.Equal(b, raw[off:off+n]) {
						t.Fatal("outcome differs", key, off, n)
					}
					return m.bytes, m.calls
				}
				first := intervals[0]
				run(first[0], min(first[1], 64))
				var bytesSum, callsSum int64
				for _, x := range intervals {
					y, z := run(x[0], min(x[1], 64))
					bytesSum += y
					callsSum += z
				}
				whole, calls := run(0, int64(len(raw)))
				t.Logf("MA4476 arm=%s key=%s warm_header_bytes=%d warm_header_reads=%d whole_source_bytes=%d whole_source_reads=%d", arm, key, bytesSum, callsSum, whole, calls)
			}
		})
	}
}
