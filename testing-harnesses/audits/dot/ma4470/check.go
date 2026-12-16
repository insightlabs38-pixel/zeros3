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

type src4470 struct {
	repSource
	read  int64
	calls int
}

func (s *src4470) ReadAt(k [32]byte, p []byte, off int64) (int, error) {
	n, e := s.repSource.ReadAt(k, p, off)
	s.read += int64(n)
	s.calls++
	return n, e
}
func (s *src4470) DirectVerified(k [32]byte) bool { return repAlreadyVerified(s.repSource, k) }
func ok4470(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4470BloomFrameChoices(t *testing.T) {
	defer func() { ma4470GapMode = 0 }()
	for _, key := range []string{"wide-dispersed.parquet", "wide-clustered.parquet"} {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4464_FIXTURE"), key))
		ok4470(t, e)
		f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
		ok4470(t, e)
		var filters [][2]int64
		for _, row := range f.RowGroups {
			for _, col := range row.Chunks {
				if col.Bloom[1] > 0 {
					filters = append(filters, col.Bloom)
				}
			}
		}
		if len(filters) < 24 {
			t.Fatal("expected large filter cloud", len(filters))
		}
		for _, mode := range []int{0, 1, 2} {
			t.Run(fmt.Sprintf("%s/%d", key, mode), func(t *testing.T) {
				ma4470GapMode = mode
				st, e := OpenStore(t.TempDir())
				ok4470(t, e)
				defer st.Close()
				st.setRepMode(repModePrefer)
				st.rep.hardCodecs.Store(true)
				st.SetWindowCache(0)
				st.SetAuthorityCache(0)
				ok4470(t, st.CreateBucket("b"))
				creds := Credentials{AccessKeyID: "MA4470", SecretAccessKey: "loopback-only"}
				web := httptest.NewServer(NewServer(st, creds, "us-east-1"))
				defer web.Close()
				cfg := syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
				uri := "/b/" + key
				r, b, e := cfg.signAndDo(t.Context(), http.MethodPut, uri, raw, map[string]string{"Content-Type": "application/vnd.apache.parquet"})
				ok4470(t, e)
				if r.StatusCode != 200 {
					t.Fatal(r.StatusCode, string(b))
				}
				_, man, e := st.HeadObject("b", key)
				ok4470(t, e)
				rt, e := st.loadRepRoot(man.ManifestUUID)
				ok4470(t, e)
				orig := st.newRepSource(rt.Descs, nil)
				ro := &repEnv{Src: orig, Limits: repProdLimits}
				call, e := ro.open(rt.Rep)
				ok4470(t, e)
				recipe, e := repSCparquetRecipe(call)
				ok4470(t, e)
				orig.close()
				var fullBytes, tinyBytes int64
				calls := 0
				num := int64(0)
				snapshot := st.rep.rangeReads.Load()
				for _, rng := range filters {
					off, n := rng[0], rng[1]
					for _, wide := range []bool{false, true} {
						q := min(int64(64), n)
						if wide {
							q = n
						}
						br, p, e := cfg.signAndDo(t.Context(), http.MethodGet, uri, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+q-1)})
						ok4470(t, e)
						if br.StatusCode != 206 || !bytes.Equal(p, raw[off:off+q]) {
							t.Fatal("signed Bloom interval mismatch", off, q, br.StatusCode)
						}
						num++
						built := st.newRepSource(rt.Descs, nil)
						measured := &src4470{repSource: built}
						rctx, e := (&repEnv{Src: measured, Limits: repProdLimits}).open(rt.Rep)
						ok4470(t, e)
						got, _, e := repSCReadParquetRange(rctx, off, q)
						ok4470(t, e)
						built.close()
						if !bytes.Equal(got, raw[off:off+q]) {
							t.Fatal("native direct source bytes differ", off, q)
						}
						if wide {
							fullBytes += measured.read
						} else {
							tinyBytes += measured.read
						}
						calls += measured.calls
					}
				}
				if st.rep.rangeReads.Load()-snapshot != num {
					t.Fatal("candidate range avoided representation", mode, num)
				}
				r, b, e = cfg.signAndDo(t.Context(), http.MethodGet, uri, nil, nil)
				ok4470(t, e)
				if r.StatusCode != 200 || !bytes.Equal(b, raw) {
					t.Fatal("signed full object differs")
				}
				t.Logf("MA4470 case=%s mode=%d requests=%d components=%d recipe=%d full_source=%d tiny_source=%d source_calls=%d", key, mode, num, len(rt.Descs), len(recipe), fullBytes, tinyBytes, calls)
			})
		}
	}
}
