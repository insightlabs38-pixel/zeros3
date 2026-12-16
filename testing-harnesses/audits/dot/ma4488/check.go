package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

type vxReplay4488 struct {
	Current   int64      `json:"current_fetched"`
	Useful    int64      `json:"measured_useful_span_bytes"`
	Overfetch int64      `json:"overfetch"`
	Meta      [][2]int64 `json:"metadata"`
	Coalesced [2]int64   `json:"coalesced"`
	Disjoint  [][2]int64 `json:"disjoint"`
}

func ok4488(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4488VortexRanges(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("MA4488_FILE"))
	ok4488(t, e)
	if hex := fmt.Sprintf("%x", sha256.Sum256(b)); hex != "0b2e999526c229dd6f7b268fbac60e11d9d175c20cf8055a8159bd1c458b16c7" {
		t.Fatal("fixture identity", hex)
	}
	raw, e := os.ReadFile(os.Getenv("MA4488_PLAN"))
	ok4488(t, e)
	var p vxReplay4488
	ok4488(t, json.Unmarshal(raw, &p))
	if len(p.Meta) != 2 || len(p.Disjoint) != 6 || p.Current-p.Useful != p.Overfetch {
		t.Fatal("invalid trace", p)
	}
	s, e := OpenStore(t.TempDir())
	ok4488(t, e)
	defer s.Close()
	ok4488(t, s.CreateBucket("b"))
	auth := Credentials{AccessKeyID: "MA4488", SecretAccessKey: "test-only"}
	h := httptest.NewServer(NewServer(s, auth, "us-east-1"))
	defer h.Close()
	c := syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: h.Client()}
	key := "/b/wide.vortex"
	r, b0, e := c.signAndDo(t.Context(), http.MethodPut, key, b, nil)
	ok4488(t, e)
	if r.StatusCode != 200 {
		t.Fatal(r.StatusCode, string(b0))
	}
	fetch := func(bounds [][2]int64) (int64, [][]byte) {
		var n int64
		var out [][]byte
		for _, a := range bounds {
			if a[0] < 0 || a[1] > int64(len(b)) || a[0] >= a[1] {
				t.Fatal("trace span", a)
			}
			h, body, e := c.signAndDo(t.Context(), http.MethodGet, key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a[0], a[1]-1)})
			ok4488(t, e)
			if h.StatusCode != 206 || !bytes.Equal(body, b[a[0]:a[1]]) {
				t.Fatal("signed result", a, h.StatusCode)
			}
			n += int64(len(body))
			out = append(out, body)
		}
		return n, out
	}
	m, m0 := fetch(p.Meta)
	u, actual := fetch(p.Disjoint)
	f, whole := fetch([][2]int64{p.Coalesced})
	if len(m0) != 2 || m+u != p.Useful || m+f != p.Current {
		t.Fatal("signed accounting", m, u, f)
	}
	for i, a := range p.Disjoint {
		x, y := a[0]-p.Coalesced[0], a[1]-p.Coalesced[0]
		if x < 0 || y > int64(len(whole[0])) || !bytes.Equal(actual[i], whole[0][x:y]) {
			t.Fatal("selected segments differ", i)
		}
	}
	before := s.rep.rangeReads.Load()
	rr, all, e := c.signAndDo(t.Context(), http.MethodGet, key, nil, nil)
	ok4488(t, e)
	if rr.StatusCode != 200 || !bytes.Equal(all, b) {
		t.Fatal("whole exactness", rr.StatusCode)
	}
	t.Logf("MA4488 disjoint_requests=%d disjoint_bytes=%d fused_requests=%d fused_bytes=%d extra_bytes=%d structural_range_counter=%d", len(p.Disjoint)+len(p.Meta), m+u, 1+len(p.Meta), m+f, f-u, before)
}
