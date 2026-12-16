package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func ok4474(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

type store4474 struct {
	s    *Store
	http *httptest.Server
	c    syncClientConfig
}

func open4474(t *testing.T, path string) *store4474 {
	s, e := OpenStore(path)
	ok4474(t, e)
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	s.SetWindowCache(0)
	creds := Credentials{AccessKeyID: "MA4474", SecretAccessKey: "local-signed-only"}
	web := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	return &store4474{s, web, syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}}
}
func (x *store4474) close(t *testing.T) {
	if x.s == nil {
		return
	}
	x.http.Close()
	e := x.s.Close()
	x.s = nil
	ok4474(t, e)
}
func (x *store4474) put(t *testing.T, key string, raw []byte) {
	r, b, e := x.c.signAndDo(t.Context(), http.MethodPut, "/b/"+key, raw, map[string]string{"Content-Type": "application/vnd.apache.parquet"})
	ok4474(t, e)
	if r.StatusCode != 200 {
		t.Fatal(r.StatusCode, string(b))
	}
}
func (x *store4474) recipe(t *testing.T, key string) [32]byte {
	_, m, e := x.s.HeadObject("b", key)
	ok4474(t, e)
	rt, e := x.s.loadRepRoot(m.ManifestUUID)
	ok4474(t, e)
	src := x.s.newRepSource(rt.Descs, nil)
	defer src.close()
	call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(rt.Rep)
	ok4474(t, e)
	raw, e := repSCparquetRecipe(call)
	ok4474(t, e)
	return sha256.Sum256(raw)
}
func sizes4474(t *testing.T, path string) (logical, allocated int64) {
	ok4474(t, filepath.WalkDir(path, func(_ string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		x, e := d.Info()
		if e != nil {
			return e
		}
		if x.Mode().IsRegular() {
			logical += x.Size()
			if n, ok := x.Sys().(*syscall.Stat_t); ok {
				allocated += n.Blocks * 512
			}
		}
		return nil
	}))
	return
}
func TestMA4474Producer(t *testing.T) {
	dir := os.Getenv("MA4474_WRITER")
	x := open4474(t, dir)
	defer x.close(t)
	ok4474(t, x.s.CreateBucket("b"))
	for _, k := range []string{"wide-dispersed.parquet", "wide-clustered.parquet", "small.parquet"} {
		b, e := os.ReadFile(filepath.Join(os.Getenv("MA4474_FIXTURES"), k))
		ok4474(t, e)
		x.put(t, k, b)
	}
	t.Logf("MA4474 native producer small recipe=%x", x.recipe(t, "small.parquet"))
}
func TestMA4474PristineReader(t *testing.T) {
	dir := os.Getenv("MA4474_WRITER")
	x := open4474(t, dir)
	defer x.close(t)
	rawInputs := map[string][]byte{}
	wants := 0
	for _, k := range []string{"wide-dispersed.parquet", "wide-clustered.parquet", "small.parquet"} {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4474_FIXTURES"), k))
		ok4474(t, e)
		rawInputs[k] = raw
		f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
		ok4474(t, e)
		baseline := x.s.rep.rangeReads.Load()
		count := int64(0)
		for _, g := range f.RowGroups {
			for _, z := range g.Chunks {
				if z.Bloom[1] <= 0 {
					continue
				}
				lo, l := z.Bloom[0], z.Bloom[1]
				for _, n := range []int64{l, min(l, 64)} {
					resp, b, e := x.c.signAndDo(t.Context(), http.MethodGet, "/b/"+k, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+n-1)})
					ok4474(t, e)
					if resp.StatusCode != 206 || !bytes.Equal(b, raw[lo:lo+n]) {
						t.Fatal("previous binary signed read differs", k, lo, n)
					}
					count++
				}
			}
		}
		if x.s.rep.rangeReads.Load()-baseline != count || count == 0 {
			t.Fatal("pristine engine fell back", k, count)
		}
		wants += int(count)
		w, b, e := x.c.signAndDo(t.Context(), http.MethodGet, "/b/"+k, nil, nil)
		ok4474(t, e)
		if w.StatusCode != 200 || !bytes.Equal(b, raw) {
			t.Fatal("pristine whole file differs", k)
		}
	}
	vr, e := x.s.Verify(true)
	ok4474(t, e)
	if !vr.OK() {
		t.Fatal("pristine deep check", vr.Issues)
	}
	candidateRecipe := x.recipe(t, "small.parquet")
	x.close(t)
	base := open4474(t, os.Getenv("MA4474_BASE"))
	defer base.close(t)
	ok4474(t, base.s.CreateBucket("b"))
	for _, k := range []string{"wide-dispersed.parquet", "wide-clustered.parquet", "small.parquet"} {
		base.put(t, k, rawInputs[k])
	}
	if expect := base.recipe(t, "small.parquet"); candidateRecipe != expect {
		t.Fatal("small native recipe changed", candidateRecipe, expect)
	}
	base.close(t)
	a, b := sizes4474(t, dir)
	c, d := sizes4474(t, os.Getenv("MA4474_BASE"))
	t.Logf("MA4474 signed pristine native structural reads=%d unchanged small recipe=%x candidate=%d/%d stock=%d/%d", wants, candidateRecipe, a, b, c, d)
}
