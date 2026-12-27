package main

// DF196: object versions for S3 clients (section 16zs). The oracle is a model written from Amazon's description of versioning: a key is a
// stack of versions and delete markers. It is compared over HTTP, by listing and by reading every version.

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type df196Version struct {
	id, body string
	marker   bool
}

// df196Model holds the versions of every key, the newest first.
type df196Model map[string][]df196Version

func (m df196Model) put(k string, v df196Version) {
	m[k] = append([]df196Version{v}, m[k]...)
}

func (m df196Model) drop(k, id string) (had bool, marker bool) {
	i := slices.IndexFunc(m[k], func(v df196Version) bool { return v.id == id })
	if i < 0 {
		return false, false
	}
	marker = m[k][i].marker
	if m[k] = slices.Delete(slices.Clone(m[k]), i, i+1); len(m[k]) == 0 {
		delete(m, k)
	}
	return true, marker
}

type df196Lab struct {
	t      *testing.T
	s      *Store
	mu     sync.RWMutex
	h      http.Handler
	ts     *httptest.Server
	signer testSigner
}

func newDF196Lab(t *testing.T, s *Store) *df196Lab {
	l := &df196Lab{t: t, signer: testSigner{accessKey: "AKIATESTACCESSKEY0001", secretKey: "TestSecretKeyForZeroS3UnitTests0123456789", region: "us-east-1"}}
	l.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.mu.RLock()
		defer l.mu.RUnlock()
		l.h.ServeHTTP(w, r)
	}))
	t.Cleanup(l.ts.Close)
	l.serve(s)
	return l
}

func (l *df196Lab) serve(s *Store) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.s, l.h = s, NewServer(s, Credentials{AccessKeyID: l.signer.accessKey, SecretAccessKey: l.signer.secretKey}, "us-east-1")
}

func (l *df196Lab) do(method, path, body string, headers ...string) (int, http.Header, string) {
	l.t.Helper()
	req := mustSignedRequest(l.t, l.signer, method, l.ts.URL+path, []byte(body))
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := l.ts.Client().Do(req)
	if err != nil {
		l.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		l.t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(b)
}

func (l *df196Lab) want(code int, method, path, body string, headers ...string) (http.Header, string) {
	l.t.Helper()
	got, h, b := l.do(method, path, body, headers...)
	if got != code {
		l.t.Fatalf("%s %s: %d %s, want %d", method, path, got, b, code)
	}
	return h, b
}

func (l *df196Lab) enable(bucket string) {
	l.t.Helper()
	l.want(200, http.MethodPut, "/"+bucket+"?versioning", `<VersioningConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Status>Enabled</Status></VersioningConfiguration>`)
}

// put returns the new version's ID.
func (l *df196Lab) put(path, body string) string {
	l.t.Helper()
	h, _ := l.want(200, http.MethodPut, path, body)
	return h.Get("x-amz-version-id")
}

// del returns the marker's ID.
func (l *df196Lab) del(path string) string {
	l.t.Helper()
	h, _ := l.want(204, http.MethodDelete, path, "")
	if h.Get("x-amz-delete-marker") != "true" {
		l.t.Fatalf("DELETE %s left no marker", path)
	}
	return h.Get("x-amz-version-id")
}

type df196Item struct {
	XMLName  xml.Name
	Key      string `xml:"Key"`
	ID       string `xml:"VersionId"`
	Latest   bool   `xml:"IsLatest"`
	Size     int    `xml:"Size"`
	ETag     string `xml:"ETag"`
	Modified string `xml:"LastModified"`
	Prefix   string `xml:"Prefix"`
}

type df196Page struct {
	XMLName       xml.Name    `xml:"ListVersionsResult"`
	Items         []df196Item `xml:",any"`
	Truncated     bool        `xml:"IsTruncated"`
	NextKey       string      `xml:"NextKeyMarker"`
	NextID        string      `xml:"NextVersionIdMarker"`
	MaxKeys       int         `xml:"MaxKeys"`
	Name          string      `xml:"Name"`
	KeyMarker     string      `xml:"KeyMarker"`
	VersionMarker string      `xml:"VersionIdMarker"`
	EncodingType  string      `xml:"EncodingType"`
}

func (l *df196Lab) page(bucket string, q url.Values) df196Page {
	l.t.Helper()
	_, b := l.want(200, http.MethodGet, "/"+bucket+"?versions&"+strings.ReplaceAll(q.Encode(), "+", "%20"), "")
	var p df196Page
	if err := xml.Unmarshal([]byte(b), &p); err != nil {
		l.t.Fatal(err, b)
	}
	p.Items = slices.DeleteFunc(p.Items, func(i df196Item) bool {
		return i.XMLName.Local != "Version" && i.XMLName.Local != "DeleteMarker" && i.XMLName.Local != "CommonPrefixes"
	})
	return p
}

// list reads all pages of size n, and gives lines to compare.
func (l *df196Lab) list(bucket, prefix, delimiter string, n int) (out []string) {
	l.t.Helper()
	q := url.Values{"max-keys": {fmt.Sprint(n)}, "prefix": {prefix}, "delimiter": {delimiter}}
	for {
		p := l.page(bucket, q)
		if len(p.Items) > n || p.Truncated && len(p.Items) != n {
			l.t.Fatalf("a page of %d has %d items, truncated: %v", n, len(p.Items), p.Truncated)
		}
		for _, i := range p.Items {
			if i.XMLName.Local == "CommonPrefixes" {
				out = append(out, "prefix "+i.Prefix)
				continue
			}
			out = append(out, fmt.Sprintf("%s %s %s %v %d", i.XMLName.Local, i.Key, i.ID, i.Latest, i.Size))
		}
		if !p.Truncated {
			slices.Sort(out) // prefixes come behind the versions of their page
			return out
		}
		q.Set("key-marker", p.NextKey)
		if q.Del("version-id-marker"); p.NextID != "" {
			q.Set("version-id-marker", p.NextID)
		}
	}
}

func (m df196Model) list(prefix, delimiter string) (out []string) {
	for k, l := range m {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		if i := strings.Index(k[len(prefix):], delimiter); delimiter != "" && i >= 0 {
			if g := "prefix " + k[:len(prefix)+i+len(delimiter)]; !slices.Contains(out, g) {
				out = append(out, g)
			}
			continue
		}
		for i, v := range l {
			name := "Version"
			if v.marker {
				name = "DeleteMarker"
			}
			out = append(out, fmt.Sprintf("%s %s %s %v %d", name, k, v.id, i == 0, len(v.body)))
		}
	}
	slices.Sort(out)
	return out
}

// check compares everything a client can see of the bucket with the model.
func (l *df196Lab) check(what, bucket string, m df196Model, r *rand.Rand) {
	l.t.Helper()
	for _, x := range [][2]string{{"", ""}, {"a/", ""}, {"", "/"}, {"a/", "/"}, {"none", ""}} {
		if got, want := l.list(bucket, x[0], x[1], 1+r.IntN(9)), m.list(x[0], x[1]); !slices.Equal(got, want) {
			more := slices.DeleteFunc(slices.Clone(got), func(x string) bool { return slices.Contains(want, x) })
			less := slices.DeleteFunc(slices.Clone(want), func(x string) bool { return slices.Contains(got, x) })
			l.t.Fatalf("%s: listing %q gives %d, too much:\n%s\nmissing:\n%s", what, x, len(got), strings.Join(more, "\n"), strings.Join(less, "\n"))
		}
	}
	for k, vs := range m {
		path := "/" + bucket + "/" + k
		for i, v := range vs {
			for _, p := range []string{path + "?versionId=" + v.id, path} {
				if p == path && i > 0 {
					continue
				}
				code, h, b := l.do(http.MethodGet, p, "")
				switch {
				case h.Get("x-amz-version-id") != v.id || (h.Get("x-amz-delete-marker") == "true") != v.marker:
					l.t.Fatalf("%s: GET %s: %d %v", what, p, code, h)
				case v.marker && p == path && code == 404, v.marker && p != path && code == 405, !v.marker && code == 200 && b == v.body:
				default:
					l.t.Fatalf("%s: GET %s: %d %q, want %+v", what, p, code, b, v)
				}
			}
		}
	}
}

// Random requests of S3 clients in a bucket with versions, among appends, uploads, copies, restores, seals, folds, checkpoints and
// reopens. Clients see what the model says, and every way to open the store gives the state of the original frames.
func TestDF196Model(t *testing.T) {
	df144Small(t, 97)
	for _, mode := range []string{"txn", "split"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ZEROS3_PUBLICATION", mode)
			d := newDF144Load(t, 196)
			t.Cleanup(func() { d.s.Close() })
			l, m, r := newDF196Lab(t, d.s), df196Model{}, rand.New(rand.NewPCG(196, uint64(len(mode))))
			l.enable("b")
			keys := []string{"a", "a/1", "a/2", "a/s/x", "a/s/y", "z&<\"", "ü/ö"}
			var gone [][2]string
			promoted, runs := 0, 0
			for i := range 900 {
				k := keys[r.IntN(len(keys))]
				path := "/b/" + (&url.URL{Path: k}).EscapedPath()
				d.keys[[2]string{"b", k}] = true
				body := fmt.Sprintf("body %d", i)
				top := len(m[k]) > 0 && !m[k][0].marker
				switch y := r.IntN(100); {
				case y < 30:
					m.put(k, df196Version{id: l.put(path, body), body: body})
				case y < 36 && top: // an append is a version of its own
					h, _ := l.want(200, http.MethodPut, path, "+", "x-amz-write-offset-bytes", fmt.Sprint(len(m[k][0].body)))
					m.put(k, df196Version{id: h.Get("x-amz-version-id"), body: m[k][0].body + "+"})
				case y < 50:
					m.put(k, df196Version{id: l.del(path), marker: true})
				case y < 72 && len(m[k]) > 0:
					n := 0 // mostly the newest
					if r.IntN(3) == 0 {
						n = r.IntN(len(m[k]))
					}
					v := m[k][n]
					h, _ := l.want(204, http.MethodDelete, path+"?versionId="+v.id, "")
					if h.Get("x-amz-version-id") != v.id || (h.Get("x-amz-delete-marker") == "true") != v.marker {
						t.Fatalf("delete of %+v: %v", v, h)
					}
					m.drop(k, v.id)
					if n == 0 && len(m[k]) > 0 && !m[k][0].marker {
						promoted++
					}
					gone = append(gone, [2]string{path, v.id})
				case y < 78: // a batch
					var x strings.Builder
					type want struct{ k, id string }
					var ws []want
					for range 1 + r.IntN(6) {
						w := want{k: keys[r.IntN(len(keys))]}
						if len(m[w.k]) > 0 && r.IntN(2) == 0 {
							w.id = m[w.k][r.IntN(len(m[w.k]))].id
						}
						x.WriteString("<Object><Key>")
						xml.EscapeText(&x, []byte(w.k))
						x.WriteString("</Key>")
						if w.id != "" {
							x.WriteString("<VersionId>" + w.id + "</VersionId>")
						}
						x.WriteString("</Object>")
						ws = append(ws, w)
						d.keys[[2]string{"b", w.k}] = true
					}
					_, b := l.want(200, http.MethodPost, "/b?delete", "<Delete>"+x.String()+"</Delete>")
					var res struct {
						Deleted []struct {
							Key, VersionId, DeleteMarkerVersionId string
							DeleteMarker                          bool
						}
						Error []struct{ Key, Code, Message string }
					}
					mustOK(t, xml.Unmarshal([]byte(b), &res))
					if len(res.Error) > 0 || len(res.Deleted) != len(ws) {
						t.Fatal(b)
					}
					for j, w := range ws {
						g := res.Deleted[j]
						if w.id == "" {
							m.put(w.k, df196Version{id: g.DeleteMarkerVersionId, marker: true})
							if g.VersionId != "" || !g.DeleteMarker || g.DeleteMarkerVersionId == "" {
								t.Fatal(b)
							}
						} else if _, marker := m.drop(w.k, w.id); g.VersionId != w.id || g.DeleteMarker != marker || marker && g.DeleteMarkerVersionId != w.id {
							t.Fatal(b)
						}
					}
				case y < 84 && len(m[k]) > 0: // a version that was becomes the newest: a copy onto itself
					v := m[k][r.IntN(len(m[k]))]
					code, h, b := l.do(http.MethodPut, path, "", "x-amz-copy-source", path+"?versionId="+v.id)
					if v.marker != (code == 400) || !v.marker && h.Get("x-amz-copy-source-version-id") != v.id {
						t.Fatal(code, b, h)
					}
					if !v.marker {
						m.put(k, df196Version{id: h.Get("x-amz-version-id"), body: v.body})
					}
				case y < 87: // an upload
					_, b := l.want(200, http.MethodPost, path+"?uploads", "")
					id := between(b, "<UploadId>", "</UploadId>")
					h, _ := l.want(200, http.MethodPut, path+"?partNumber=1&uploadId="+id, body)
					h, _ = l.want(200, http.MethodPost, path+"?uploadId="+id, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+h.Get("ETag")+"</ETag></Part></CompleteMultipartUpload>")
					m.put(k, df196Version{id: h.Get("x-amz-version-id"), body: body})
				case y < 90 && len(m[k]) > 0: // the store's own restore
					v := m[k][r.IntN(len(m[k]))]
					if e, _, err := d.s.RestoreObjectVersion("b", k, v.id); err == nil {
						m.put(k, df196Version{id: e.manifestUUID, body: v.body})
					} else if !v.marker && v.id != m[k][0].id { // the current one is no row
						t.Fatal(err)
					}
				case y < 92 && i%4 == 0: // and its prune
					keep := 2 + r.IntN(3)
					d.s.maintPruneHistory(keep)
					for k, vs := range m {
						n := keep
						if !vs[0].marker {
							n++ // the object is no row
						}
						m[k] = vs[:min(n, len(vs))]
					}
				case y < 96:
					if rep := d.seal(); rep.Fold != nil {
						runs += rep.Fold.Runs
					}
				default:
					mustOK(t, d.s.nsConsolidate(true))
				}
				for k, v := range m {
					if len(v) == 0 {
						delete(m, k)
					}
				}
				if i%150 == 149 {
					l.check(fmt.Sprint("step ", i), "b", m, r)
					d.check(fmt.Sprint("step ", i))
					l.serve(d.s)
					l.check(fmt.Sprint("reopened at step ", i), "b", m, r)
				}
			}
			for _, g := range gone[:40] {
				l.want(404, http.MethodGet, g[0]+"?versionId="+g[1], "")
				l.want(204, http.MethodDelete, g[0]+"?versionId="+g[1], "") // again
			}
			d.seal()
			if promoted < 20 || runs == 0 {
				t.Fatalf("%d promoted, %d runs", promoted, runs)
			}
			rep, err := d.s.Verify(true)
			if err != nil || !rep.OK() {
				t.Fatal(err, rep)
			}
			// The rest goes as a client empties a bucket: page by page, deleting what each names.
			l.want(409, http.MethodDelete, "/b", "")
			q := url.Values{"max-keys": {"7"}}
			for {
				p := l.page("b", q)
				var x strings.Builder
				for _, i := range p.Items {
					x.WriteString("<Object><Key>")
					xml.EscapeText(&x, []byte(i.Key))
					x.WriteString("</Key><VersionId>" + i.ID + "</VersionId></Object>")
				}
				if len(p.Items) > 0 {
					l.want(200, http.MethodPost, "/b?delete", "<Delete><Quiet>true</Quiet>"+x.String()+"</Delete>")
				}
				if !p.Truncated {
					break
				}
				q.Set("key-marker", p.NextKey)
				q.Set("version-id-marker", p.NextID)
			}
			l.check("emptied", "b", df196Model{}, r)
			d.check("emptied")
			l.serve(d.s)
			l.want(204, http.MethodDelete, "/b", "")
			l.want(200, http.MethodPut, "/b", "")
			if _, b := l.want(200, http.MethodGet, "/b?versioning", ""); strings.Contains(b, "Status") {
				t.Fatalf("a new bucket keeps versions: %s", b)
			}
		})
	}
}

func between(s, a, b string) string {
	_, s, _ = strings.Cut(s, a)
	s, _, _ = strings.Cut(s, b)
	return s
}

func TestDF196Meaning(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("plain"))
	code := func(want string, c int, method, path, body string, headers ...string) {
		t.Helper()
		if _, b := l.want(c, method, path, body, headers...); method != http.MethodHead && !strings.Contains(b, "<Code>"+want+"</Code>") {
			t.Fatalf("%s %s: %s, want %s", method, path, b, want)
		}
	}
	// Before: nothing says versions, but the state can be asked for and the current objects are listed as S3 lists them.
	if id := l.put("/b/old", "zero"); id != "" {
		t.Fatal("an ID in a bucket without versions")
	}
	l.put("/b/old", "one")
	l.put("/b/dead", "x")
	l.want(204, http.MethodDelete, "/b/dead", "")
	if _, b := l.want(200, http.MethodGet, "/b?versioning", ""); strings.Contains(b, "Status") {
		t.Fatal(b)
	}
	if got := l.list("b", "", "", 1); !slices.Equal(got, []string{"Version old null true 3"}) {
		t.Fatal(got)
	}
	code("InvalidArgument", 400, "GET", "/b/old?versionId=3f2b", "")
	if s.hasFeature(objectVersionsFeature) {
		t.Fatal("the store is fenced already")
	}
	// What cannot be done is refused, and changes nothing.
	code("NotImplemented", 501, "PUT", "/b?versioning", "<VersioningConfiguration><Status>Suspended</Status></VersioningConfiguration>")
	code("NotImplemented", 501, "PUT", "/b?versioning", "<VersioningConfiguration><Status>Enabled</Status><MfaDelete>Enabled</MfaDelete></VersioningConfiguration>")
	code("IllegalVersioningConfigurationException", 400, "PUT", "/b?versioning", "<VersioningConfiguration/>")
	code("MalformedXML", 400, "PUT", "/b?versioning", "<Other/>")
	code("NotImplemented", 501, "DELETE", "/b?versioning", "")
	code("NotImplemented", 501, "PUT", "/b?versions", "")
	code("NotImplemented", 501, "PUT", "/none?versioning", "<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>")
	if s.keepsVersions("b") {
		t.Fatal("enabled by a refused request")
	}

	l.enable("b")
	l.enable("b")
	if _, b := l.want(200, http.MethodGet, "/b?versioning", ""); !strings.Contains(b, "<Status>Enabled</Status>") {
		t.Fatal(b)
	}
	// What was there is a version now. What had been replaced or deleted is not, as on S3, but the store still has it.
	p := l.page("b", nil)
	if len(p.Items) != 1 || p.Items[0].Key != "old" || p.Items[0].ID == "null" || !p.Items[0].Latest {
		t.Fatalf("%+v", p)
	}
	old := p.Items[0].ID
	rows, _, err := s.ListVersions("b", "old")
	mustOK(t, err)
	code("NoSuchVersion", 404, "GET", "/b/old?versionId="+rows[0].versionID, "")
	code("NoSuchVersion", 404, "GET", "/b/old?versionId=null", "")
	l.want(204, "DELETE", "/b/old?versionId="+rows[0].versionID, "") // names nothing
	if got := mustVersions(t, s, "b", "old"); len(got) != 1 {
		t.Fatal("a client deleted history it cannot see")
	}
	v2 := l.put("/b/old", "two")
	if h, b := l.want(206, "GET", "/b/old?versionId="+old, "", "Range", "bytes=1-"); b != "ne" || h.Get("Content-Range") != "bytes 1-2/3" {
		t.Fatal(b, h)
	}
	if h, _ := l.want(200, "HEAD", "/b/old?versionId="+old, ""); h.Get("ETag") != etagOf("one") || h.Get("x-amz-version-id") != old {
		t.Fatal(h)
	}
	code("PreconditionFailed", 412, "GET", "/b/old?versionId="+old, "", "If-Match", etagOf("two"))
	l.want(304, "GET", "/b/old?versionId="+old, "", "If-None-Match", etagOf("one"))

	// Markers.
	m1 := l.del("/b/old")
	m2 := l.del("/b/old") // S3 adds one each time
	m3 := l.del("/b/never")
	h, b := l.want(404, "GET", "/b/old", "")
	if h.Get("x-amz-delete-marker") != "true" || h.Get("x-amz-version-id") != m2 || !strings.Contains(b, "NoSuchKey") {
		t.Fatal(h, b)
	}
	if h, _ = l.want(404, "HEAD", "/b/old", ""); h.Get("x-amz-delete-marker") != "true" {
		t.Fatal(h)
	}
	if h, _ = l.want(404, "GET", "/b/absent", ""); h.Get("x-amz-delete-marker") != "" {
		t.Fatal(h)
	}
	if h, _ = l.want(405, "GET", "/b/old?versionId="+m1, ""); h.Get("Allow") != "DELETE" || h.Get("Last-Modified") == "" {
		t.Fatal(h)
	}
	l.want(405, "HEAD", "/b/old?versionId="+m1, "")
	if _, b := l.want(200, "GET", "/b?list-type=2", ""); strings.Contains(b, "<Key>") {
		t.Fatal(b)
	}
	code("NoSuchKey", 404, "PUT", "/b/copy", "", "x-amz-copy-source", "/b/old")
	code("InvalidRequest", 400, "PUT", "/b/copy", "", "x-amz-copy-source", "/b/old?versionId="+m1)
	code("NoSuchVersion", 404, "PUT", "/b/copy", "", "x-amz-copy-source", "/b/old?versionId="+newUUIDv7())
	code("InvalidArgument", 400, "PUT", "/b/copy", "", "x-amz-copy-source", "/b/old?versionId=")
	// Undelete: the object is what it was, date and ID included.
	l.want(204, "DELETE", "/b/old?versionId="+m1, "") // not the newest: still deleted
	l.want(404, "GET", "/b/old", "")
	l.want(204, "DELETE", "/b/old?versionId="+m2, "")
	if h, b := l.want(200, "GET", "/b/old", ""); b != "two" || h.Get("x-amz-version-id") != v2 {
		t.Fatal(h, b)
	}
	l.want(204, "DELETE", "/b/never?versionId="+m3, "")
	// The newest goes for good, the one before is current.
	l.want(204, "DELETE", "/b/old?versionId="+v2, "")
	if h, b := l.want(200, "GET", "/b/old", ""); b != "one" || h.Get("x-amz-version-id") != old {
		t.Fatal(h, b)
	}
	// The source of a part, and of an object elsewhere.
	l.put("/b/old", "three")
	_, b = l.want(200, "POST", "/plain/big?uploads", "")
	up := between(b, "<UploadId>", "</UploadId>")
	h, b = l.want(200, "PUT", "/plain/big?partNumber=1&uploadId="+up, "", "x-amz-copy-source", "b/old?versionId="+old)
	if h.Get("x-amz-copy-source-version-id") != old || between(b, "<ETag>", "</ETag>") == "" {
		t.Fatal(h, b)
	}
	h, _ = l.want(200, "PUT", "/plain/copy", "", "x-amz-copy-source", "b/old?versionId="+old)
	if _, b := l.want(200, "GET", "/plain/copy", ""); b != "one" || h.Get("x-amz-version-id") != "" {
		t.Fatal(h, b)
	}
	code("NoSuchVersion", 404, "PUT", "/plain/copy", "", "x-amz-copy-source", "/plain/copy?versionId="+old)
	// Listing: parameters S3 refuses, and names.
	code("InvalidArgument", 400, "GET", "/b?versions&version-id-marker="+old, "")
	code("InvalidArgument", 400, "GET", "/b?versions&max-keys=-1", "")
	code("InvalidArgument", 400, "GET", "/b?versions&encoding-type=x", "")
	l.put("/b/a%01%20b", "odd")
	if p := l.page("b", url.Values{"encoding-type": {"url"}, "max-keys": {"1"}}); p.Items[0].Key != "a%01%20b" || p.NextKey != "a%01%20b" || p.EncodingType != "url" {
		t.Fatalf("%+v", p)
	}
	if p := l.page("b", url.Values{"max-keys": {"0"}}); len(p.Items) != 0 || p.Truncated {
		t.Fatalf("%+v", p)
	}
	// A transaction gives IDs and markers as the single operations do since DF228 (TestDF228Versions).
	for _, q := range []TransactionRequest{{Do: []TransactionChange{{Put: "s3://b/t", Text: df188Text("x")}}}, {Do: []TransactionChange{{Move: "s3://b/old", To: "s3://plain/t"}}}} {
		if res, err := s.Transact(t.Context(), q); err != nil || q.Do[0].Move != "" && res.Markers != 1 {
			t.Fatal(res, err)
		}
	}
	if _, b := l.want(200, "GET", "/b/old?versionId="+old, ""); b != "one" { // the moved version is still there by its ID
		t.Fatal(b)
	}
	code("NoSuchKey", 404, "GET", "/b/old", "")
	if h, _ := l.want(204, "DELETE", "/b/t", ""); h.Get("x-amz-delete-marker") != "true" {
		t.Fatal(h)
	}
	mustOK2(s.Transact(t.Context(), TransactionRequest{Do: []TransactionChange{{Copy: "s3://plain/t", To: "s3://plain/t2"}}}))
	// The other bucket is as ever.
	l.put("/plain/k", "1")
	l.put("/plain/k", "2")
	if h, _ := l.want(204, "DELETE", "/plain/k", ""); h.Get("x-amz-version-id") != "" || h.Get("x-amz-delete-marker") != "" {
		t.Fatal(h)
	}
	for _, r := range mustVersions(t, s, "plain", "k") {
		if versionShown(r) {
			t.Fatal("a row of an ordinary bucket carries its manifest's name")
		}
	}
	// Deleted without a marker, as a crash between two frames leaves it: an older marker that goes brings nothing back.
	l.put("/b/torn", "1")
	low := l.del("/b/torn")
	l.put("/b/torn", "2")
	r := &rootCommitReq{bucket: "b", key: "torn", deleteRoot: true, restore: true}
	s.submitRootCommit(r)
	mustOK(t, r.err)
	l.want(204, "DELETE", "/b/torn?versionId="+low, "")
	l.want(404, "GET", "/b/torn", "")
	// Not empty while a version or a marker is left.
	mustOK(t, s.CreateBucket("c"))
	l.enable("c")
	one := l.put("/c/k", "1")
	gone := l.del("/c/k")
	l.want(409, "DELETE", "/c", "")
	l.want(204, "DELETE", "/c/k?versionId="+one, "")
	l.want(409, "DELETE", "/c", "")
	l.want(204, "DELETE", "/c/k?versionId="+gone, "")
	l.want(204, "DELETE", "/c", "")
	// An object that was written, and is gone for S3, before the bucket kept versions has no ID to give, though its reply comes later.
	mustOK(t, s.CreateBucket("late"))
	testHook = func(p string) {
		if p == hookAfterApplyBeforeResponse {
			testHook = nil
			mustOK2(s.PutObject("late", "k", []byte("newer"), "", nil))
			mustOK(t, s.KeepVersions("late"))
		}
	}
	id := l.put("/late/k", "older")
	testHook = nil
	if id != "" || !s.keepsVersions("late") {
		t.Fatalf("ID %q for what is no version", id)
	}
}

func mustCurrent(t testing.TB, s *Store, bucket, key string) string {
	t.Helper()
	e, err := s.lookupObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return e.manifestUUID
}

func mustVersions(t testing.TB, s *Store, bucket, key string) []*historyVersionEntry {
	t.Helper()
	rows, _, err := s.ListVersions(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func mustSum(x string) [32]byte {
	sum, err := decodeHexSHA256(x)
	if err != nil {
		panic(err)
	}
	return sum
}

func etagOf(body string) string { return `"` + fmt.Sprintf("%x", md5Sum([]byte(body))) + `"` }

// Operation IDs: a repeated delete finds its marker, whatever happened since; a deleted version's own receipt goes with it.
func TestDF196Receipts(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("b"))
	l.enable("b")
	id := newUUIDv7()
	h, _ := l.want(200, "PUT", "/b/k", "one", operationIDHeader, id)
	v := h.Get("x-amz-version-id")
	l.put("/b/k", "two")
	if h, _ := l.want(200, "PUT", "/b/k", "one", operationIDHeader, id); h.Get("x-amz-version-id") != v {
		t.Fatal(h)
	}
	del := newUUIDv7()
	h, _ = l.want(204, "DELETE", "/b/k", "", operationIDHeader, del)
	marker := h.Get("x-amz-version-id")
	l.put("/b/k", "three")
	if h, _ = l.want(204, "DELETE", "/b/k", "", operationIDHeader, del); h.Get("x-amz-version-id") != marker || h.Get("x-amz-delete-marker") != "true" {
		t.Fatal(h)
	}
	if _, b := l.want(200, "GET", "/b/k", ""); b != "three" {
		t.Fatal("a repeated delete deleted again")
	}
	src := newUUIDv7()
	h, _ = l.want(200, "PUT", "/b/c", "", "x-amz-copy-source", "/b/k?versionId="+v, operationIDHeader, src)
	if again, _ := l.want(200, "PUT", "/b/c", "", "x-amz-copy-source", "/b/k?versionId="+v, operationIDHeader, src); again.Get("x-amz-version-id") != h.Get("x-amz-version-id") {
		t.Fatal(again)
	}
	l.want(501, "DELETE", "/b/k?versionId="+v, "", operationIDHeader, newUUIDv7())
	// The same ID with another version of the source is another copy.
	three := mustCurrent(t, s, "b", "k")
	h, _ = l.want(200, "PUT", "/b/c", "", "x-amz-copy-source", "/b/k?versionId="+three, operationIDHeader, src)
	if _, b := l.want(200, "GET", "/b/c?versionId="+h.Get("x-amz-version-id"), ""); b != "three" {
		t.Fatalf("the copy of another version is %q", b)
	}
	if n := len(l.list("b", "", "", 100)); n != 6 {
		t.Fatalf("%d versions", n)
	}
}

const df196KillEnv = "ZEROS3_DF196_KILL"

// Killed anywhere, a delete of either kind is done, not done, or half done in one of the two ways that the section names; the same
// request then completes it.
func TestDF196Killed(t *testing.T) {
	if v := os.Getenv(df196KillEnv); v != "" {
		var point, version string
		fmt.Sscanf(v, "%s %s", &point, &version)
		s, err := OpenStore(os.Getenv("ZEROS3_DF196_STORE"))
		mustOK(t, err)
		testHook = func(p string) {
			if p == point {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		if version == "-" {
			version = ""
		}
		s.submitRootCommit(&rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: version})
		t.Fatal("missed the cut")
	}
	for _, c := range []struct{ mode, point string }{
		{"txn", hookSegBeforeWrite}, {"txn", hookSegAfterWrite}, {"txn", hookSegAfterSync}, {"txn", hookTxnUnitDurable}, {"txn", hookAfterJournalSync},
		{"split", hookAfterJournalWriteBeforeSync}, {"split", hookAfterJournalSync}, {"split", "cut"},
	} {
		for _, what := range []string{"delete", "newest", "marker"} {
			t.Run(c.mode+"-"+c.point+"-"+what, func(t *testing.T) {
				t.Setenv("ZEROS3_PUBLICATION", c.mode)
				dir := filepath.Join(t.TempDir(), "s")
				s := df188Open(t, dir)
				mustOK(t, s.CreateBucket("b"))
				mustOK(t, s.KeepVersions("b"))
				l := newDF196Lab(t, s)
				before, r := df196Model{}, rand.New(rand.NewPCG(1, 2))
				for _, body := range []string{"one", "two"} {
					before.put("k", df196Version{id: l.put("/b/k", body), body: body})
				}
				id := "-"
				if what == "marker" {
					before.put("k", df196Version{id: l.del("/b/k"), marker: true})
				}
				if what != "delete" {
					id = before["k"][0].id
				}
				from := s.journal.end.Load()
				if c.point == "cut" { // between the two frames, which a write that did not reach the disk whole leaves
					s.submitRootCommit(&rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: strings.Trim(id, "-")})
					log, err := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
					mustOK(t, err)
					at := from + journalHeaderSize + int64(log[from+16])<<24 + int64(log[from+17])<<16 + int64(log[from+18])<<8 + int64(log[from+19]) + 4
					if at >= s.journal.end.Load() {
						t.Fatal("one frame only")
					}
					mustOK(t, s.Close())
					mustOK(t, os.Truncate(filepath.Join(dir, "journal", "visibility.log"), at))
					os.Remove(filepath.Join(dir, "journal", journalWatermarkName))
				} else {
					mustOK(t, s.Close())
					child := exec.Command(os.Args[0], "-test.run=^TestDF196Killed$")
					child.Env = append(os.Environ(), df196KillEnv+"="+c.point+" "+id, "ZEROS3_DF196_STORE="+dir)
					out, err := child.CombinedOutput()
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
						t.Fatalf("expected a SIGKILL: %v\n%s", err, out)
					}
				}
				s = df188Open(t, dir)
				l.serve(s)
				code, h, b := l.do("GET", "/b/k", "")
				switch {
				case c.point == "cut" && what == "delete": // deleted, no marker
					if code != 404 || h.Get("x-amz-delete-marker") != "" {
						t.Fatal(code, h)
					}
				case c.point == "cut" && what == "newest":
					if code != 200 || b != "one" {
						t.Fatal(code, b)
					}
				case c.point == "cut":
					if code != 200 || b != "two" || len(l.list("b", "", "", 9)) != 3 {
						t.Fatal(code, b, l.list("b", "", "", 9))
					}
				}
				// Repeated, it is done, whether it had been or not.
				after := df196Model{"k": slices.Clone(before["k"])}
				if what == "delete" {
					if code != 404 || h.Get("x-amz-delete-marker") == "" {
						after.put("k", df196Version{id: l.del("/b/k"), marker: true})
					} else {
						after.put("k", df196Version{id: h.Get("x-amz-version-id"), marker: true})
					}
				} else {
					l.want(204, "DELETE", "/b/k?versionId="+id, "")
					after.drop("k", id)
				}
				l.check("repeated", "b", after, r)
				after.put("k", df196Version{id: l.put("/b/k", "next"), body: "next"})
				l.check("going on", "b", after, r)
				mustOK(t, s.Close())
				s = df188Open(t, dir)
				l.serve(s)
				l.check("opened again", "b", after, r)
				rep, err := s.Verify(true)
				if err != nil || !rep.OK() {
					t.Fatal(err, rep)
				}
			})
		}
	}
}

// Writers, deleters and readers of the same keys while maintenance prunes nothing and collects what goes, and while the bucket begins to keep
// versions: an ID that a client was given names its bytes until a client deletes it.
func TestDF196Concurrent(t *testing.T) {
	s := newTestStore(t)
	l := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("b"))
	var wg sync.WaitGroup
	type mine struct{ path, id, body string }
	kept := make([][]mine, 6)
	stop := time.Now().Add(1500 * time.Millisecond)
	for w := range 6 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(7, uint64(w)))
			for i := 0; time.Now().Before(stop); i++ {
				path := fmt.Sprintf("/b/k%d", r.IntN(4))
				body := strings.Repeat(fmt.Sprintf("%d-%d ", w, i), 1+r.IntN(3000))
				if id := l.put(path, body); id != "" {
					kept[w] = append(kept[w], mine{path, id, body})
				}
				l.want(204, "DELETE", path, "")
				if n := len(kept[w]); n > 0 {
					j := r.IntN(n)
					v := kept[w][j]
					if _, b := l.want(200, "GET", v.path+"?versionId="+v.id, ""); b != v.body {
						t.Errorf("version %s has other bytes", v.id)
					}
					if n > 4 {
						l.want(204, "DELETE", v.path+"?versionId="+v.id, "")
						kept[w] = slices.Delete(kept[w], j, j+1)
						l.want(404, "GET", v.path+"?versionId="+v.id, "")
					}
				}
			}
		})
	}
	time.Sleep(100 * time.Millisecond)
	l.enable("b")
	for time.Now().Before(stop) {
		if _, err := s.maintainPass(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 80, TargetBytes: 1 << 20}); err != nil {
			t.Error(err)
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	wg.Wait()
	listed := map[string]bool{}
	for _, x := range l.list("b", "", "", 1000) {
		listed[strings.Fields(x)[2]] = true
	}
	n := 0
	for _, k := range kept {
		for _, v := range k {
			if n++; !listed[v.id] {
				t.Fatalf("%s is not listed", v.id)
			}
			if _, b := l.want(200, "GET", v.path+"?versionId="+v.id, ""); b != v.body {
				t.Fatalf("version %s has other bytes", v.id)
			}
		}
	}
	rep, err := s.Verify(true)
	if n == 0 || err != nil || !rep.OK() {
		t.Fatal(n, err, rep)
	}
}

// The seams with what else keeps or carries versions: owners, scope archives, budgets, the fence.
func TestDF196Seams(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	s := df188Open(t, dir)
	l := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("b"))
	l.enable("b")
	m, r := df196Model{}, rand.New(rand.NewPCG(3, 4))
	for _, x := range []string{"one", "two", "", "three", "", ""} {
		if x == "" {
			m.put("a/k", df196Version{id: l.del("/b/a/k"), marker: true})
		} else {
			m.put("a/k", df196Version{id: l.put("/b/a/k", x), body: x})
		}
	}
	m.put("a/l", df196Version{id: l.put("/b/a/l", "l"), body: "l"})
	m.put("a/l", df196Version{id: l.put("/b/a/l", "ll"), body: "ll"})
	l.check("before", "b", m, r)
	// A scope with its versions, in another store: the IDs are the same once that bucket keeps versions, too.
	x, err := s.scopeNow("b", "")
	mustOK(t, err)
	d := df188Open(t, t.TempDir())
	for _, row := range append(slices.Clone(x.rows), func() (l []scopeRow) {
		for _, e := range x.d.Entries {
			l = append(l, scopeRow{snapshotEntryV1: e})
		}
		return l
	}()...) {
		man, err := s.readVerifiedManifest(row.ManifestUUID, mustSum(row.ManifestSHA256))
		mustOK(t, err)
		b, err := s.manifestBytes(man)
		mustOK(t, err)
		ing, err := d.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		mustOK(t, err)
		mustOK(t, ing.finishIngest())
		_, sum, err := d.publishManifest(man)
		mustOK(t, err)
		if fmt.Sprintf("%x", sum) != row.ManifestSHA256 {
			t.Fatal("the copy of a manifest has another digest")
		}
	}
	mustOK2(d.importScope(x))
	mustOK(t, d.KeepVersions("b"))
	l2 := newDF196Lab(t, d)
	l2.check("imported", "b", m, r)

	// The fence, and its way through a checkpoint and a reopen.
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	f, err := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(f), `"`+objectVersionsFeature+`"`) {
		t.Fatal(string(f))
	}
	s = df188Open(t, dir)
	l.serve(s)
	l.check("reopened", "b", m, r)
	if _, b := l.want(200, "GET", "/b?versioning", ""); !strings.Contains(b, "Enabled") {
		t.Fatal(b)
	}
}

// Listing as clients do that know neither ListObjectsV2 nor its tokens, and from a key of their choice: every combination against a
// scan of the names, on a bucket and on a file tree.
func TestDF196ListObjects(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("b"))
	keys := []string{"a", "a/", "a/1", "a/2/x", "a/2/y", "a0", "b/c", "b/d", "c", "ü/1", "ü/2"}
	w := df150New(t, s)
	for _, k := range keys {
		l.put("/b/"+(&url.URL{Path: k}).EscapedPath(), k)
	}
	files := []string{"a0", "b/c", "b/d", "b/e/f", "c", "ü/1", "ü/2"}
	for _, k := range files {
		mustOK(t, w.MkdirAll(filepath.Dir(k), 0o755))
		df150Put(t, w, k, []byte(k))
	}
	tree := df150Commit(t, w)
	type result struct {
		XMLName               xml.Name `xml:"ListBucketResult"`
		Marker, StartAfter    *string
		NextMarker            string
		NextContinuationToken string
		KeyCount              *int
		IsTruncated           bool
		Contents              []struct{ Key string }
		CommonPrefixes        []struct{ Prefix string }
	}
	walk := func(bucket string, v1 bool, prefix, delimiter, after string, most int) (out []string) {
		t.Helper()
		q := url.Values{"prefix": {prefix}, "delimiter": {delimiter}, "max-keys": {fmt.Sprint(most)}}
		name := "marker"
		if !v1 {
			name = "start-after"
			q.Set("list-type", "2")
		}
		if after != "" {
			q.Set(name, after)
		}
		for range 40 {
			var x result
			_, b := l.want(200, "GET", "/"+bucket+"?"+strings.ReplaceAll(q.Encode(), "+", "%20"), "")
			mustOK(t, xml.Unmarshal([]byte(b), &x))
			if v1 != (x.Marker != nil) || v1 != (x.KeyCount == nil) || !v1 && (after != "") != (x.StartAfter != nil) || v1 && x.NextContinuationToken != "" {
				t.Fatal(b)
			}
			var page []string
			for _, c := range x.Contents {
				page = append(page, c.Key)
			}
			for _, c := range x.CommonPrefixes {
				page = append(page, c.Prefix)
			}
			slices.Sort(page)
			if out = append(out, page...); !x.IsTruncated {
				return out
			}
			if v1 {
				q.Set("marker", x.NextMarker)
			} else {
				q.Set("continuation-token", x.NextContinuationToken)
			}
		}
		t.Fatal("the listing does not end")
		return nil
	}
	for _, x := range []struct {
		bucket string
		names  []string
	}{{"b", keys}, {"tree-" + tree.Tree, files}} {
		for _, prefix := range []string{"", "a", "a/", "b/", "ü"} {
			for _, delimiter := range []string{"", "/"} {
				for _, after := range []string{"", "a", "a/", "a/1", "a/2/x", "b/c", "b/", "bb", "ü/1", "zz"} {
					var want []string
					for _, k := range x.names {
						if !strings.HasPrefix(k, prefix) || k <= after {
							continue
						}
						if g, ok := listGroup(k, prefix, delimiter); ok {
							if k = g; g == after || slices.Contains(want, g) {
								continue
							}
						}
						want = append(want, k)
					}
					slices.Sort(want)
					for _, v1 := range []bool{true, false} {
						for _, most := range []int{1, 2, 1000} {
							if got := walk(x.bucket, v1, prefix, delimiter, after, most); !slices.Equal(got, want) {
								t.Fatalf("%s v1=%v prefix %q delimiter %q after %q by %d: %q, want %q", x.bucket, v1, prefix, delimiter, after, most, got, want)
							}
						}
					}
				}
			}
		}
	}
	// Names as they were given, in answers that SDKs hand on as they come.
	req := mustSignedRequest(t, l.signer, "PUT", l.ts.URL+"/b/meta", nil)
	req.Header.Set("x-amz-meta-run-id", "7")
	rec := httptest.NewRecorder()
	req.RequestURI = req.URL.RequestURI()
	l.h.ServeHTTP(rec, req)
	get := mustSignedRequest(t, l.signer, "GET", l.ts.URL+"/b/meta", nil)
	get.RequestURI = get.URL.RequestURI()
	rec = httptest.NewRecorder()
	l.h.ServeHTTP(rec, get)
	if v := rec.Header()["x-amz-meta-run-id"]; len(v) != 1 || v[0] != "7" {
		t.Fatal(rec.Header())
	}
}

// One owner's view shows versions of its own buckets alone, also as the source of a copy. A budget counts what the namespace holds.
func TestDF196Scopes(t *testing.T) {
	s, _, _ := df186Store(t, `{"name":"x","members":["mine"],"max_objects":100,"max_bytes":"100000","max_retained_bytes":"100000"}`, "mine", "theirs")
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:mine"}})
	l := newDF196Lab(t, s)
	for _, b := range []string{"mine", "theirs"} {
		l.enable(b)
	}
	secret := l.put("/theirs/k", "secret")
	v := l.put("/mine/k", "own")
	at := zeros3OwnerPrefix + "o"
	l.want(200, "PUT", at+"/mine/c", "", "x-amz-copy-source", "/mine/k?versionId="+v)
	l.want(404, "PUT", at+"/mine/c", "", "x-amz-copy-source", "/theirs/k?versionId="+secret)
	for _, q := range []string{"/theirs?versions", "/theirs?versioning", "/theirs/k?versionId=" + secret} {
		l.want(404, "GET", at+q, "")
	}
	l.want(404, "DELETE", at+"/theirs/k?versionId="+secret, "")
	if _, b := l.want(200, "GET", at+"/mine?versions", ""); !strings.Contains(b, v) {
		t.Fatal(b)
	}
	r := rand.New(rand.NewPCG(5, 6))
	m := df196Model{}
	for i := range 400 {
		k := fmt.Sprint(r.IntN(4))
		switch x := r.IntN(10); {
		case x < 4:
			body := strings.Repeat("x", r.IntN(200))
			m.put(k, df196Version{id: l.put("/mine/"+k, body), body: body})
		case x < 6:
			m.put(k, df196Version{id: l.del("/mine/" + k), marker: true})
		case len(m[k]) > 0:
			id := m[k][r.IntN(1+r.IntN(len(m[k])))].id
			l.want(204, "DELETE", "/mine/"+k+"?versionId="+id, "")
			m.drop(k, id)
		}
		if i%20 == 19 {
			used, held := df186Use(s, "x")
			c := df186Count(t, s, func(bucket, _ string) bool { return bucket == "mine" })
			for _, k := range []int{budBytes, budObjects, budRetained} {
				if used[k] != c[k] || held[k] != 0 {
					t.Fatalf("step %d: %v held %v, the namespace has %v", i, used, held, c)
				}
			}
		}
	}
}
