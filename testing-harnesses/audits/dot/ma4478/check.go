package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type source4478 struct {
	repSource
	n, calls int64
}

func (s *source4478) ReadAt(i [32]byte, b []byte, o int64) (int, error) {
	n, e := s.repSource.ReadAt(i, b, o)
	s.n += int64(n)
	s.calls++
	return n, e
}
func (s *source4478) DirectVerified(i [32]byte) bool { return repAlreadyVerified(s.repSource, i) }
func ok4478(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4478SSTTailRead(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	ok4478(t, e)
	defer s.Close()
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	s.SetWindowCache(0)
	ok4478(t, s.CreateBucket("b"))
	creds := Credentials{AccessKeyID: "MA4478", SecretAccessKey: "isolated-test-store"}
	h := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer h.Close()
	c := syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: h.Client()}
	for _, name := range []string{"small-flat", "wide-flat", "wide-index", "wide-paired", "narrow-index"} {
		t.Run(name, func(t *testing.T) {
			key := name + ".sst"
			raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4478_FIXTURES"), key))
			ok4478(t, e)
			table, e := repSSOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredSSTLimits())
			ok4478(t, e)
			rejection := table.Reject()
			published, body, e := c.signAndDo(t.Context(), http.MethodPut, "/b/"+key, raw, nil)
			ok4478(t, e)
			if published.StatusCode != 200 {
				t.Fatal("put", published.StatusCode, string(body))
			}
			type ask struct {
				name string
				o, n int64
			}
			var q []ask
			block := func(k string, h repSSHandle) {
				if h.Size == 0 || h.Off >= uint64(len(raw)) {
					return
				}
				n := int64(h.Size) + repSStrailerLen
				if n < 1 || int64(h.Off)+n > int64(len(raw)) {
					t.Fatal("bad recorded handle", k)
				}
				q = append(q, ask{k + "-prefix", int64(h.Off), min(n, 64)}, ask{k + "-whole", int64(h.Off), n})
			}
			q = append(q, ask{"footer", int64(len(raw)) - 53, 53})
			block("metaindex", table.Footer.Metaindex)
			block("top-index", table.Footer.Index)
			var meta []string
			for k := range table.Meta {
				meta = append(meta, k)
			}
			sort.Strings(meta)
			for _, k := range meta {
				if strings.Contains(k, "filter") || k == "rocksdb.properties" {
					block(k, table.Meta[k])
				}
			}
			if len(table.Blocks) > 1 {
				block("middle-data", table.Blocks[len(table.Blocks)/2])
			}
			before := s.rep.rangeReads.Load()
			for _, a := range q {
				r, b, e := c.signAndDo(t.Context(), http.MethodGet, "/b/"+key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a.o, a.o+a.n-1)})
				ok4478(t, e)
				if r.StatusCode != 206 || !bytes.Equal(b, raw[a.o:a.o+a.n]) {
					t.Fatal("signed exact", a, r.StatusCode)
				}
			}
			d := s.rep.rangeReads.Load() - before
			if rejection != nil {
				if name != "wide-paired" || d != 0 {
					t.Fatal("unexpected refusal", rejection, d)
				}
				t.Logf("MA4478 case=%s native=false signed=%d refusal=%v", name, len(q), rejection)
				return
			}
			if d != int64(len(q)) || len(q) < 5 {
				t.Fatal("native signed readiness", d, len(q))
			}
			_, m, e := s.HeadObject("b", key)
			ok4478(t, e)
			rt, e := s.loadRepRoot(m.ManifestUUID)
			ok4478(t, e)
			cache := newRepReadCache(24 << 20)
			get := func(a ask) (int64, int64, int64) {
				src := s.newRepSource(rt.Descs, nil)
				defer src.close()
				cnt := &source4478{repSource: src}
				cl, e := (&repEnv{Src: cnt, Limits: repProdLimits, Cache: cache}).open(rt.Rep)
				ok4478(t, e)
				if cl.Rep.Kind != repKindSST {
					t.Fatal("not SST", cl.Rep.Kind)
				}
				var got bytes.Buffer
				st, e := repSCsstRangeTo(cl, &got, a.o, a.n)
				ok4478(t, e)
				if !bytes.Equal(got.Bytes(), raw[a.o:a.o+a.n]) {
					t.Fatal("direct", a)
				}
				return cnt.n, cnt.calls, st.Bytes
			}
			get(q[0])
			t.Logf("MA4478 case=%s native=true signed=%d blocks=%d tail=%d", name, len(q), len(table.Blocks), int64(len(raw))-table.DataEnd)
			for _, a := range q {
				b, n, v := get(a)
				t.Logf("MA4478 case=%s probe=%s offset=%d request=%d fetched=%d calls=%d auth=%d", name, a.name, a.o, a.n, b, n, v)
				if a.o >= table.DataEnd && (v != int64(len(raw))-table.DataEnd || b < v) {
					t.Fatal("tail charge", a, b, v)
				}
			}
		})
	}
}
