package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// Abstract state: newest first, V is a live data version, M a marker.
// IDs and data bytes are intentionally not part of state equality.
// Every valid transition out of every state reachable in five steps is
// exercised from a minimal witness, including actual middle retirement.
func TestBacklogVersionStateConformance2442(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(err)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	actions := []byte{'P', 'D', 'H', 'T', 'I'}
	transition := func(state string, a byte) (string, bool) {
		switch a {
		case 'P':
			return "V" + state, true
		case 'D':
			return "M" + state, true
		case 'H':
			if len(state) > 0 {
				return state[1:], true
			}
		case 'T':
			if len(state) > 1 {
				return state[:len(state)-1], true
			}
		case 'I':
			if len(state) > 2 {
				return state[:1] + state[2:], true
			}
		}
		return "", false
	}
	type abstract struct{ state, path string }
	all := []abstract{{"", ""}}
	seen := map[string]bool{"": true}
	for i := 0; i < len(all); i++ {
		x := all[i]
		if len(x.path) >= 5 {
			continue
		}
		for _, a := range actions {
			if next, ok := transition(x.state, a); ok && !seen[next] {
				seen[next] = true
				all = append(all, abstract{next, x.path + string(a)})
			}
		}
	}
	type version struct {
		id     string
		marker bool
		body   []byte
	}
	type state struct {
		key      string
		versions []version
		retired  []string
	}
	root := t.TempDir()
	s, err := OpenStore(root)
	must(err)
	defer func() { s.Close() }()
	must(s.CreateBucket("versions"))
	must(s.KeepVersions("versions"))
	cred := Credentials{AccessKeyID: "LOCAL2442", SecretAccessKey: "OwnedVersionModel"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer func() { srv.Close() }()
	requests := 0
	call := func(method, path string, body []byte) (int, http.Header, []byte) {
		t.Helper()
		requests++
		req, e := http.NewRequest(method, srv.URL+path, bytes.NewReader(body))
		must(e)
		must(signSigV4Request(req, cred, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(body)), time.Now()))
		resp, e := srv.Client().Do(req)
		must(e)
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		must(e)
		return resp.StatusCode, resp.Header, b
	}
	reqPath := func(key, id string) string {
		p := "/versions/" + key
		if id != "" {
			p += "?versionId=" + url.QueryEscape(id)
		}
		return p
	}
	type xmlRow struct {
		XMLName xml.Name
		Key     string
		ID      string `xml:"VersionId"`
		Latest  bool   `xml:"IsLatest"`
		Size    int64
	}
	check := func(x *state, why string) {
		t.Helper()
		code, h, b := call("GET", reqPath(x.key, ""), nil)
		if len(x.versions) == 0 {
			if code != 404 || h.Get(versionMarkerHeader) != "" {
				t.Fatalf("%s empty current status=%d", why, code)
			}
		} else {
			want := x.versions[0]
			if want.marker {
				if code != 404 || h.Get(versionIDHeader) != want.id || h.Get(versionMarkerHeader) != "true" {
					t.Fatalf("%s marker current status=%d", why, code)
				}
			} else if code != 200 || h.Get(versionIDHeader) != want.id || !bytes.Equal(b, want.body) {
				t.Fatalf("%s data current status=%d", why, code)
			}
		}
		for _, v := range x.versions {
			code, h, b = call("GET", reqPath(x.key, v.id), nil)
			if v.marker {
				if code != 405 || h.Get(versionIDHeader) != v.id || h.Get(versionMarkerHeader) != "true" {
					t.Fatalf("%s explicit marker status=%d", why, code)
				}
			} else if code != 200 || h.Get(versionIDHeader) != v.id || !bytes.Equal(b, v.body) {
				t.Fatalf("%s explicit data status=%d", why, code)
			}
		}
		for _, id := range x.retired {
			code, _, _ = call("GET", reqPath(x.key, id), nil)
			if code != 404 {
				t.Fatalf("%s retired version status=%d", why, code)
			}
		}
		// Use the actual HTTP XML listing in one-element pages, preserving
		// interleaved Version/DeleteMarker order rather than splitting arrays.
		var got []xmlRow
		q := url.Values{"versions": {""}, "prefix": {x.key}, "max-keys": {"1"}}
		for pages := 0; ; pages++ {
			if pages > len(x.versions)+1 {
				t.Fatal("listing pagination progress", why)
			}
			code, _, b = call("GET", "/versions?"+q.Encode(), nil)
			if code != 200 {
				t.Fatalf("%s list status=%d %s", why, code, b)
			}
			dec := xml.NewDecoder(bytes.NewReader(b))
			trunc := false
			var nextKey, nextID string
			for {
				tok, e := dec.Token()
				if e == io.EOF {
					break
				}
				must(e)
				st, ok := tok.(xml.StartElement)
				if !ok {
					continue
				}
				switch st.Name.Local {
				case "Version", "DeleteMarker":
					var v xmlRow
					must(dec.DecodeElement(&v, &st))
					got = append(got, v)
				case "IsTruncated":
					must(dec.DecodeElement(&trunc, &st))
				case "NextKeyMarker":
					must(dec.DecodeElement(&nextKey, &st))
				case "NextVersionIdMarker":
					must(dec.DecodeElement(&nextID, &st))
				}
			}
			if !trunc {
				break
			}
			if nextKey == "" || nextID == "" {
				t.Fatal("missing continuation", why)
			}
			q.Set("key-marker", nextKey)
			q.Set("version-id-marker", nextID)
		}
		if len(got) != len(x.versions) {
			t.Fatalf("%s list length=%d want=%d", why, len(got), len(x.versions))
		}
		for i, v := range got {
			want := x.versions[i]
			if v.Key != x.key || v.ID != want.id || v.Latest != (i == 0) || (v.XMLName.Local == "DeleteMarker") != want.marker || !want.marker && v.Size != int64(len(want.body)) {
				t.Fatalf("%s row %d mismatch %v %v", why, i, v, want.id)
			}
		}
	}
	states := []state{}
	coverage := map[string]int{}
	writes := 0
	for _, x := range all {
		for _, a := range actions {
			next, ok := transition(x.state, a)
			if !ok {
				continue
			}
			y := state{key: fmt.Sprintf("key-%05d", len(states))}
			path := x.path + string(a)
			for i, op := range []byte(path) {
				switch op {
				case 'P', 'D':
					offset := (len(states)*377 + i*151) % (len(raw) - 512)
					var body []byte
					method := "DELETE"
					if op == 'P' {
						body = slices.Clone(raw[offset : offset+512])
						method = "PUT"
					}
					c, h, _ := call(method, reqPath(y.key, ""), body)
					writes++
					if c != map[bool]int{true: 200, false: 204}[op == 'P'] {
						t.Fatalf("path=%s step=%d method=%s status=%d", path, i, method, c)
					}
					id := h.Get(versionIDHeader)
					if id == "" || slices.Contains(y.retired, id) || slices.ContainsFunc(y.versions, func(v version) bool { return v.id == id }) {
						t.Fatal("new version identity", path, i, id)
					}
					if op == 'D' && h.Get(versionMarkerHeader) != "true" {
						t.Fatal("marker receipt", path)
					}
					y.versions = append([]version{{id: id, marker: op == 'D', body: body}}, y.versions...)
				default:
					pos := 0
					if op == 'T' {
						pos = len(y.versions) - 1
					}
					if op == 'I' {
						pos = 1
					}
					id := y.versions[pos].id
					c, _, _ := call("DELETE", reqPath(y.key, id), nil)
					writes++
					if c != 204 {
						t.Fatalf("path=%s retire=%d status=%d", path, i, c)
					}
					y.retired = append(y.retired, id)
					y.versions = slices.Delete(y.versions, pos, pos+1)
				}
			}
			var abstract strings.Builder
			for _, v := range y.versions {
				if v.marker {
					abstract.WriteByte('M')
				} else {
					abstract.WriteByte('V')
				}
			}
			if abstract.String() != next {
				t.Fatal("reference transition disagreement")
			}
			check(&y, "path="+path)
			states = append(states, y)
			coverage[x.state+":"+string(a)]++
		}
	}
	must(s.nsConsolidate(true))
	if s.ns.gen == nil {
		t.Fatal("actual persisted namespace generation")
	}
	srv.Close()
	must(s.Close())
	s, err = OpenStore(root)
	must(err)
	srv = httptest.NewServer(NewServer(s, cred, "us-east-1"))
	if s.ns.gen == nil {
		t.Fatal("actual persisted reopened namespace")
	}
	for i := range states {
		check(&states[i], fmt.Sprintf("reopen-%d", i))
	}
	v, err := s.Verify(true)
	must(err)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("abstract_states=%d unique_state_action_pairs=%d concrete_workloads=%d mutation_requests=%d total_signed_requests=%d all_reopened=%d", len(all), len(coverage), len(states), writes, requests, len(states))
}
