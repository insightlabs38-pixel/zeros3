package main

// DF203: lifecycle rules (section 16zs2). The oracle is a model from Amazon's description of the rules, in whole days since 1970. Whole
// months pass in a bubble with a clock of its own, in which the server carries out the rules by itself.

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// df203Lab speaks to a server without a network, which a bubble could not wait for.
type df203Lab struct {
	t      testing.TB
	s      *Store
	h      http.Handler
	signer testSigner
}

func newDF203Lab(t testing.TB, s *Store) *df203Lab {
	l := &df203Lab{t: t, signer: testSigner{accessKey: "AKIATESTACCESSKEY0001", secretKey: "TestSecretKeyForZeroS3UnitTests0123456789", region: "us-east-1"}}
	l.serve(s)
	return l
}

func (l *df203Lab) serve(s *Store) {
	l.s, l.h = s, NewServer(s, Credentials{AccessKeyID: l.signer.accessKey, SecretAccessKey: l.signer.secretKey}, "us-east-1")
}

func (l *df203Lab) do(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	l.t.Helper()
	req, err := http.NewRequest(method, "http://z"+path, strings.NewReader(body))
	if err != nil {
		l.t.Fatal(err)
	}
	signTestRequest(l.t.(*testing.T), req, l.signer, req.URL.Path, req.URL.RawQuery, []byte(body), time.Now(), nil)
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	req.RequestURI = path
	w := httptest.NewRecorder()
	l.h.ServeHTTP(w, req)
	return w
}

func (l *df203Lab) want(code int, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	l.t.Helper()
	w := l.do(method, path, body, headers...)
	if w.Code != code {
		l.t.Fatalf("%s %s: %d %s, want %d", method, path, w.Code, w.Body, code)
	}
	return w
}

func (l *df203Lab) rules(bucket string, rules ...string) {
	l.t.Helper()
	l.want(200, "PUT", "/"+bucket+"?lifecycle", df203XML(rules...))
}

func df203XML(rules ...string) string {
	return `<LifecycleConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/">` + strings.Join(rules, "") + "</LifecycleConfiguration>"
}

func df203Rule(filter, actions string) string {
	return "<Rule><Status>Enabled</Status><Filter>" + filter + "</Filter>" + actions + "</Rule>"
}

// list is what clients see: key, ID ("null" without versions), marker or not, the newest first.
func (l *df203Lab) list(bucket string) (out []string) {
	l.t.Helper()
	marker, id := "", ""
	for {
		q := url.Values{"versions": {""}, "max-keys": {"7"}}
		if marker != "" {
			q.Set("key-marker", marker)
			if id != "" {
				q.Set("version-id-marker", id)
			}
		}
		var page struct {
			IsTruncated         bool
			NextKeyMarker       string
			NextVersionIdMarker string
			Items               []struct {
				XMLName  xml.Name
				Key      string
				ID       string `xml:"VersionId"`
				IsLatest bool
			} `xml:",any"`
		}
		if err := xml.Unmarshal(l.want(200, "GET", "/"+bucket+"?"+q.Encode(), "").Body.Bytes(), &page); err != nil {
			l.t.Fatal(err)
		}
		for _, v := range page.Items {
			if v.XMLName.Local == "Version" || v.XMLName.Local == "DeleteMarker" {
				out = append(out, fmt.Sprintf("%s %s %v %v", v.Key, v.ID, v.XMLName.Local == "DeleteMarker", v.IsLatest))
			}
		}
		if !page.IsTruncated {
			return out
		}
		marker, id = page.NextKeyMarker, page.NextVersionIdMarker
	}
}

// ---- the model ----

type df203Rules struct {
	prefix     string
	more, less int // sizes, exclusive; less 0: any
	days       int
	date       int64 // day
	markers    bool
	old, newer int
	uploads    int
}

func (r df203Rules) xml() string {
	f := "<Prefix>" + r.prefix + "</Prefix>"
	if r.more >= 0 || r.less > 0 {
		f = "<And>" + f
		if r.more >= 0 {
			f += fmt.Sprintf("<ObjectSizeGreaterThan>%d</ObjectSizeGreaterThan>", r.more)
		}
		if r.less > 0 {
			f += fmt.Sprintf("<ObjectSizeLessThan>%d</ObjectSizeLessThan>", r.less)
		}
		f += "</And>"
	}
	a := ""
	switch {
	case r.days > 0:
		a += fmt.Sprintf("<Expiration><Days>%d</Days></Expiration>", r.days)
	case r.date > 0:
		a += "<Expiration><Date>" + time.Unix(r.date*86400, 0).UTC().Format("2006-01-02T15:04:05.000Z") + "</Date></Expiration>"
	case r.markers:
		a += "<Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>"
	}
	if r.old > 0 {
		a += fmt.Sprintf("<NoncurrentVersionExpiration><NoncurrentDays>%d</NoncurrentDays>", r.old)
		if r.newer > 0 {
			a += fmt.Sprintf("<NewerNoncurrentVersions>%d</NewerNoncurrentVersions>", r.newer)
		}
		a += "</NoncurrentVersionExpiration>"
	}
	if r.uploads > 0 {
		a += fmt.Sprintf("<AbortIncompleteMultipartUpload><DaysAfterInitiation>%d</DaysAfterInitiation></AbortIncompleteMultipartUpload>", r.uploads)
	}
	return df203Rule(f, a)
}

func (r df203Rules) covers(key string, size int) bool {
	return strings.HasPrefix(key, r.prefix) && size > r.more && (r.less == 0 || size < r.less)
}

func (v df203Version) String() string {
	return fmt.Sprintf("{%s %d %v %s to %s}", v.id, v.size, v.marker, v.born.Format("0102 150405"), v.old.Format("0102 150405"))
}

type df203Version struct {
	id     string
	size   int
	marker bool
	born   time.Time
	old    time.Time // when it was replaced
}

func df203Day(t time.Time) int64 { return t.Unix() / 86400 }

// expired is the model's pass at an instant: vs is a key's stack, the newest first, of which the first is current unless the key was
// deleted in a bucket without versions (gone). It returns what is left, and whether the current object expires.
func df203Expired(rules []df203Rules, key string, vs []df203Version, gone bool, now time.Time) (left []df203Version, expires bool) {
	over := func(t time.Time, days int) bool { return df203Day(now) > df203Day(t)+int64(days) }
	content := 0 // noncurrent versions with content that stay
	for i, v := range vs {
		if i == 0 && !gone {
			left = append(left, v)
			continue
		}
		dead := false
		if v.marker { // the store knows when a marker was replaced only by what is left above it (S3_COMPAT)
			v.old = vs[i-1].born
		}
		for _, r := range rules {
			small := r.more >= 0 || r.less > 0
			if r.old > 0 && r.covers(key, v.size) && !(v.marker && small) && over(v.old, r.old) && content >= r.newer {
				dead = true
			}
		}
		if dead {
			continue
		}
		if !v.marker {
			content++
		}
		left = append(left, v)
	}
	if gone || len(vs) == 0 {
		return left, false
	}
	top := vs[0]
	for _, r := range rules {
		small := r.more >= 0 || r.less > 0
		due := r.days > 0 && over(top.born, r.days) || r.date > 0 && df203Day(now) >= r.date
		if !top.marker && due && r.covers(key, top.size) {
			expires = true
		}
		if top.marker && len(left) == 1 && !small && strings.HasPrefix(key, r.prefix) && (due || r.markers) {
			return nil, false
		}
	}
	return left, expires
}

// Two buckets live for simulated months under random rules that change, with overwrites, deletes, undeletes and uploads, reopened from the
// journal and from checkpoints. Nobody asks for a pass. At every noon clients see what the model says.
func TestDF203Months(t *testing.T) {
	for seed := range uint64(4) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { // no two bubbles share what the store starts once
			dir := t.TempDir()
			synctest.Test(t, func(t *testing.T) { df203Months(t, dir, seed) })
		})
	}
}

func df203Months(t *testing.T, dir string, seed uint64) {
	r := rand.New(rand.NewPCG(203, seed))
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)
	open := func() *Store {
		s, err := openStoreWith(dir, true, true, false)
		mustOK(t, err)
		s.startLifecycle(time.Now)
		return s
	}
	time.Sleep(time.Duration(r.IntN(86400)) * time.Second)
	l := newDF203Lab(t, open())
	defer func() { l.s.Close() }()
	for _, b := range []string{"v", "p"} {
		l.want(200, "PUT", "/"+b, "")
	}
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	keys := []string{"a", "a/1", "a/2", "b/1", "b/2", "c"}
	model := map[string]map[string][]df203Version{"v": {}, "p": {}}
	gone := map[string]bool{} // keys of p that have no object
	rules := map[string][]df203Rules{}
	type upload struct {
		bucket, key, id string
		born            time.Time
	}
	var uploads []upload
	random := func() (out []df203Rules) {
		for range 1 + r.IntN(4) {
			x := df203Rules{more: -1, prefix: []string{"", "a", "a/", "b/", "b/2", "nothing"}[r.IntN(6)]}
			small := r.IntN(3) == 0
			if small {
				x.more, x.less = r.IntN(30)-1, 40+r.IntN(80)
			}
			switch r.IntN(5) {
			case 0, 1:
				x.days = 1 + r.IntN(12)
			case 2:
				x.date = df203Day(time.Now()) + int64(r.IntN(15)) - 2
			case 3:
				x.markers = !small
			}
			if r.IntN(2) == 0 || x.days+int(x.date) == 0 && !x.markers {
				if x.old = 1 + r.IntN(9); r.IntN(2) == 0 {
					x.newer = 1 + r.IntN(3)
				}
			}
			if !small && r.IntN(2) == 0 {
				x.uploads = 1 + r.IntN(6)
			}
			out = append(out, x)
		}
		return out
	}
	push := func(b, k string, v df203Version) {
		if vs := model[b][k]; len(vs) > 0 && !(b == "p" && gone[k]) {
			vs[0].old = v.born
		}
		model[b][k] = append([]df203Version{v}, model[b][k]...)
	}
	remove := func(b, k, id string) {
		vs := model[b][k]
		if b == "p" {
			if len(vs) > 0 && !gone[k] {
				vs[0].old, gone[k] = time.Now(), true
			}
			return
		}
		push(b, k, df203Version{id: id, marker: true, born: time.Now()})
	}
	pass := func(b string) { // the rules, as they are carried out now
		for _, k := range keys {
			left, expires := df203Expired(rules[b], k, model[b][k], b == "p" && gone[k], time.Now())
			model[b][k] = left
			if expires {
				remove(b, k, "?")
			}
		}
		uploads = slices.DeleteFunc(uploads, func(u upload) bool {
			return u.bucket == b && slices.ContainsFunc(rules[b], func(x df203Rules) bool {
				return x.uploads > 0 && strings.HasPrefix(u.key, x.prefix) && df203Day(time.Now()) > df203Day(u.born)+int64(x.uploads)
			})
		})
	}
	removed, checks := 0, 0
	check := func() {
		t.Helper()
		checks++
		var want, got []string
		for _, k := range keys {
			for i, v := range model["v"][k] {
				want = append(want, fmt.Sprintf("%s %v %v", k, v.marker, i == 0))
			}
		}
		for i, x := range l.list("v") {
			f := strings.Fields(x)
			got = append(got, f[0]+" "+f[2]+" "+f[3])
			if i < len(want) { // the IDs of markers that the rules left are learned here
				n := 0
				for _, k := range keys {
					for j := range model["v"][k] {
						if n == i {
							if v := &model["v"][k][j]; v.id == "?" {
								v.id = f[1]
							} else if v.id != f[1] {
								t.Errorf("%v: %s is version %s, want %s", time.Now(), k, f[1], v.id)
							}
						}
						n++
					}
				}
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%v, rules %+v:\n got %q\nwant %q\n%v", time.Now(), rules["v"], got, want, model["v"])
		}
		for _, k := range keys { // without versions: the object, and what the store retains
			vs := model["p"][k]
			w := l.do("GET", "/p/"+k, "")
			if ok := len(vs) > 0 && !gone[k]; (w.Code == 200) != ok || ok && w.Body.Len() != vs[0].size {
				t.Fatalf("%v, rules %+v: GET %s: %d, %d bytes, want %+v (gone %v)", time.Now(), rules["p"], k, w.Code, w.Body.Len(), vs, gone[k])
			}
			rows, err := l.s.historyRows("p", "", k)
			mustOK(t, err)
			n := len(vs)
			if n > 0 && !gone[k] {
				n--
			}
			if len(rows[k]) != n {
				t.Fatalf("%v, rules %+v: %s retains %d versions, want %d: %+v", time.Now(), rules["p"], k, len(rows[k]), n, vs)
			}
		}
		n := 0
		for _, b := range []string{"v", "p"} {
			page, err := l.s.ListMultipartUploads(b, "", "", "", "", 1000)
			mustOK(t, err)
			for _, u := range page.uploads {
				if !slices.ContainsFunc(uploads, func(x upload) bool { return x.id == u.uploadID }) {
					t.Fatalf("upload %s/%s should be gone", b, u.key)
				}
				n++
			}
		}
		if n != len(uploads) {
			t.Fatalf("%v: %d uploads, want %d", time.Now(), n, len(uploads))
		}
	}
	count := func() (n int) {
		for _, m := range model {
			for _, vs := range m {
				n += len(vs)
			}
		}
		return n + len(uploads)
	}
	for day := range 90 {
		for range r.IntN(7) {
			time.Sleep(time.Duration(1+r.IntN(5000)) * time.Second)
			b, k := []string{"v", "p"}[r.IntN(2)], keys[r.IntN(len(keys))]
			switch x := r.IntN(10); {
			case x < 6:
				v := df203Version{size: r.IntN(130), born: time.Now()}
				w := l.want(200, "PUT", "/"+b+"/"+k, strings.Repeat("x", v.size))
				if v.id = w.Header().Get("x-amz-version-id"); b == "p" && gone[k] {
					push(b, k, v)
					gone[k] = false
				} else {
					push(b, k, v)
				}
			case x < 8:
				remove(b, k, l.want(204, "DELETE", "/"+b+"/"+k, "").Header().Get("x-amz-version-id"))
			case x < 9 && len(model["v"][k]) > 0: // a client deletes the newest version: the one below is current again
				l.want(204, "DELETE", "/v/"+k+"?versionId="+model["v"][k][0].id, "")
				model["v"][k] = model["v"][k][1:]
			default:
				id, err := l.s.CreateMultipartUpload(b, k, "", nil)
				mustOK(t, err)
				uploads = append(uploads, upload{b, k, id, time.Now()})
			}
		}
		if day%9 == 1 {
			for _, b := range []string{"v", "p"} {
				if rules[b] = random(); r.IntN(5) == 0 {
					rules[b] = nil
					l.want(204, "DELETE", "/"+b+"?lifecycle", "")
					l.want(404, "GET", "/"+b+"?lifecycle", "")
				} else {
					all := df203Rules{more: -1, days: 1, old: 1, uploads: 1}.xml()
					x := []string{strings.Replace(all, "Enabled", "Disabled", 1)}
					for _, y := range rules[b] {
						x = append(x, y.xml())
					}
					l.rules(b, x...)
				}
				time.Sleep(3 * time.Second) // what is due goes at once
				synctest.Wait()
				before := count()
				pass(b)
				removed += before - count()
			}
			check()
		}
		switch r.IntN(12) {
		case 0:
			mustOK(t, l.s.nsPublishNow(0))
			fallthrough
		case 1:
			mustOK(t, l.s.Close())
			l.serve(open())
			synctest.Wait() // a server that starts looks at every bucket
			before := count()
			pass("v")
			pass("p")
			removed += before - count()
		}
		midnight := time.Now().UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
		time.Sleep(time.Until(midnight) - time.Second)
		check() // nothing goes a second too early
		time.Sleep(time.Second + time.Millisecond)
		before := count()
		pass("v")
		pass("p")
		removed += before - count()
		time.Sleep(3 * time.Second)
		synctest.Wait()
		check()
	}
	if st := l.s.lifecycleStatus(); removed < 60 || !st.Enabled {
		t.Fatalf("%d versions went in all, %+v", removed, st)
	}
	res, err := l.s.Verify(true)
	if mustOK(t, err); !res.OK() {
		t.Fatalf("%+v", res)
	}
	t.Logf("%d checks, %d expired", checks, removed)
}

func df203Set[T any](t *testing.T, p *T, v T) {
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

func df203Must(t *testing.T, x string) *lifecycle {
	t.Helper()
	l, err := parseLifecycleXML([]byte(df203XML(x)))
	mustOK(t, err)
	return l
}

// What S3 accepts is kept as it was written, through a journal, a checkpoint, the JSON of the command line and a fold; what the store cannot carry
// out is refused with S3's code and changes nothing.
func TestDF203Configuration(t *testing.T) {
	dir := t.TempDir()
	open := func() *Store {
		s, err := openStoreWith(dir, true, true, false)
		mustOK(t, err)
		return s
	}
	s := open()
	defer func() { s.Close() }()
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/b", "")
	l.want(404, "GET", "/b?lifecycle", "")
	l.want(501, "GET", "/none?lifecycle", "")
	l.want(204, "DELETE", "/b?lifecycle", "")
	if s.hasFeature(objectLifecycleFeature) {
		t.Fatal("a store without rules is marked")
	}
	good := df203XML(
		`<Rule><ID>logs &amp; more</ID><Status>Enabled</Status><Filter><Prefix>logs/</Prefix></Filter><Expiration><Days>30</Days></Expiration><AbortIncompleteMultipartUpload><DaysAfterInitiation>7</DaysAfterInitiation></AbortIncompleteMultipartUpload></Rule>`,
		`<Rule><ID>old</ID><Status>Enabled</Status><Prefix></Prefix><NoncurrentVersionExpiration><NoncurrentDays>90</NoncurrentDays><NewerNoncurrentVersions>3</NewerNoncurrentVersions></NoncurrentVersionExpiration></Rule>`,
		`<Rule><ID>off</ID><Status>Disabled</Status><Filter><And><Prefix>a</Prefix><ObjectSizeGreaterThan>10</ObjectSizeGreaterThan><ObjectSizeLessThan>12</ObjectSizeLessThan></And></Filter><Expiration><Date>2031-01-01T00:00:00Z</Date></Expiration></Rule>`,
		`<Rule><ID>markers</ID><Status>Enabled</Status><Filter></Filter><Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration></Rule>`)
	l.want(200, "PUT", "/b?lifecycle", good)
	same := func(what string) {
		t.Helper()
		if got := l.want(200, "GET", "/b?lifecycle", "").Body.String(); strings.TrimPrefix(got, xml.Header) != good {
			t.Fatalf("%s:\n%s\n%s", what, got, good)
		}
		w := l.want(200, "PUT", "/b/logs/x", "y")
		want := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 31).Format(http.TimeFormat)
		if h := w.Header().Get("x-amz-expiration"); h != `expiry-date="`+want+`", rule-id="logs+%26+more"` {
			t.Fatalf("%s: %q", what, h)
		}
	}
	same("as set")
	for _, bad := range []struct{ code, xml string }{
		{"MalformedXML", "<Lifecycle"},
		{"MalformedXML", df203XML()},
		{"MalformedXML", df203XML(`<Rule><Status>Enabled</Status><Expiration><Days>1</Days></Expiration></Rule>`)},
		{"MalformedXML", df203XML(`<Rule><Status>On</Status><Prefix/><Expiration><Days>1</Days></Expiration></Rule>`)},
		{"MalformedXML", df203XML(df203Rule("", "<Expiration></Expiration>"))},
		{"MalformedXML", df203XML(df203Rule("", "<Expiration><Days>1</Days><Date>2031-01-01T00:00:00Z</Date></Expiration>"))},
		{"MalformedXML", df203XML(df203Rule("", "<Expiration><Days>1</Days><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>"))},
		{"MalformedXML", df203XML(df203Rule("<Prefix>a</Prefix><ObjectSizeLessThan>5</ObjectSizeLessThan>", "<Expiration><Days>1</Days></Expiration>"))},
		{"MalformedXML", df203XML(df203Rule("", "<NoncurrentVersionExpiration><NewerNoncurrentVersions>3</NewerNoncurrentVersions></NoncurrentVersionExpiration>"))},
		{"InvalidArgument", df203XML(df203Rule("", "<Expiration><Days>0</Days></Expiration>"))},
		{"InvalidArgument", df203XML(df203Rule("", "<Expiration><Days>-3</Days></Expiration>"))},
		{"InvalidArgument", df203XML(df203Rule("", "<Expiration><Date>2031-01-01T10:00:00Z</Date></Expiration>"))},
		{"InvalidArgument", df203XML(df203Rule("", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>101</NewerNoncurrentVersions></NoncurrentVersionExpiration>"))},
		{"InvalidArgument", df203XML(df203Rule("<And><ObjectSizeGreaterThan>5</ObjectSizeGreaterThan><ObjectSizeLessThan>6</ObjectSizeLessThan></And>", "<Expiration><Days>1</Days></Expiration>"))},
		{"InvalidRequest", df203XML(df203Rule("", ""))},
		{"InvalidRequest", df203XML(df203Rule("<ObjectSizeLessThan>5</ObjectSizeLessThan>", "<AbortIncompleteMultipartUpload><DaysAfterInitiation>1</DaysAfterInitiation></AbortIncompleteMultipartUpload>"))},
		{"InvalidArgument", df203XML(strings.Repeat(`<Rule><ID>x</ID><Status>Enabled</Status><Prefix/><Expiration><Days>1</Days></Expiration></Rule>`, 2))},
		// Narrower than the store understands: taken without the condition it would delete too much.
		{"NotImplemented", df203XML(df203Rule("<Tag><Key>a</Key><Value>b</Value></Tag>", "<Expiration><Days>1</Days></Expiration>"))},
		{"NotImplemented", df203XML(df203Rule("<And><Prefix>a</Prefix><Tag><Key>a</Key><Value>b</Value></Tag></And>", "<Expiration><Days>1</Days></Expiration>"))},
		{"NotImplemented", df203XML(df203Rule("", "<Transition><Days>1</Days><StorageClass>GLACIER</StorageClass></Transition>"))},
		{"NotImplemented", df203XML(df203Rule("", "<Expiration><Days>1</Days><Hours>3</Hours></Expiration>"))},
	} {
		if w := l.do("PUT", "/b?lifecycle", bad.xml); w.Code < 400 || !strings.Contains(w.Body.String(), "<Code>"+bad.code+"<") {
			t.Fatalf("%s: %d %s, want %s", bad.xml, w.Code, w.Body, bad.code)
		}
	}
	same("after refusals")
	for _, x := range []string{`{"Rules":[{"Status":"Enabled","Filter":{"Tag":{"Key":"a","Value":"b"}},"Expiration":{"Days":1}}]}`,
		`{"Rules":[{"Status":"Enabled","Prefix":"","Transitions":[{"Days":1,"StorageClass":"GLACIER"}]}]}`, `{"Rules":[{"Status":"Enabled","Prefix":"","Expiration":{"Days":1}}]} {}`} {
		if _, err := parseLifecycleJSON([]byte(x)); err == nil {
			t.Fatalf("taken: %s", x)
		}
	}
	c, err := s.lifecycleOf("b")
	mustOK(t, err)
	if again, err := parseLifecycleJSON([]byte(c.text)); err != nil || again.text != c.text {
		t.Fatalf("%v: %s", err, c.text)
	}
	mustOK(t, s.Close())
	s = open()
	l.serve(s)
	same("from the journal")
	mustOK(t, s.nsPublishNow(0))
	mustOK(t, s.Close())
	s = open()
	l.serve(s)
	same("from a checkpoint")
	if !s.hasFeature(objectLifecycleFeature) {
		t.Fatal("older builds would drop the rules")
	}
	// "Never" in the words of many a client: nothing may take the longest age for one that has passed.
	for _, days := range []int{106750, 106752, 200000, lifecycleMaxDays} {
		n := fmt.Sprint(days)
		l.rules("b", df203Rule("", "<Expiration><Days>"+n+"</Days></Expiration><NoncurrentVersionExpiration><NoncurrentDays>"+n+"</NoncurrentDays></NoncurrentVersionExpiration><AbortIncompleteMultipartUpload><DaysAfterInitiation>"+n+"</DaysAfterInitiation></AbortIncompleteMultipartUpload>"))
		if h := l.want(200, "HEAD", "/b/logs/x", "").Header().Get("x-amz-expiration"); !strings.Contains(h, " "+fmt.Sprint(time.Now().UTC().AddDate(0, 0, days+1).Year())+" ") {
			t.Fatal(h)
		}
		c, err := s.lifecycleOf("b")
		mustOK(t, err)
		if rep, err := s.runLifecycle(t.Context(), "b", c, time.Now(), false, nil); err != nil || rep.did() || rep.Scanned == 0 {
			t.Fatalf("%d days: %v %+v", days, err, rep)
		}
	}
	l.want(204, "DELETE", "/b?lifecycle", "")
	if h := l.want(200, "HEAD", "/b/logs/x", "").Header().Get("x-amz-expiration"); h != "" {
		t.Fatal(h)
	}
	mustOK(t, s.Close())
	s = open()
	l.serve(s)
	l.want(404, "GET", "/b?lifecycle", "")
}

// Between the choice and the commit an object is overwritten, a marker covered, the rules replaced, the bucket closed or fenced: what is
// there then stays, and is not lost from sight.
func TestDF203Meanwhile(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/v", "")
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	later := time.Now().Add(72 * time.Hour)
	rule := df203Rule("", "<Expiration><Days>1</Days></Expiration><NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>1</NewerNoncurrentVersions></NoncurrentVersionExpiration>")
	run := func(meanwhile func()) LifecycleReport {
		t.Helper()
		c, err := s.lifecycleOf("v")
		mustOK(t, err)
		once := false
		testHook = func(p string) {
			if p == hookLifecycleCommit && !once {
				once = true
				testHook = nil
				meanwhile()
			}
		}
		defer func() { testHook = nil }()
		rep, err := s.runLifecycle(t.Context(), "v", c, later, false, nil)
		mustOK(t, err)
		if !once {
			t.Fatal("nothing was chosen")
		}
		return rep
	}
	get := func(want string) {
		t.Helper()
		if b := l.want(200, "GET", "/v/k", "").Body.String(); b != want {
			t.Fatalf("%q, want %q", b, want)
		}
	}
	l.rules("v", rule)
	l.want(200, "PUT", "/v/k", "one")
	if rep := run(func() { l.want(200, "PUT", "/v/k", "two") }); rep.Changed != 1 || rep.did() || rep.Next == nil {
		t.Fatalf("%+v", rep)
	}
	get("two")
	for _, b := range []string{"three", "four"} {
		l.want(200, "PUT", "/v/k", b)
	}
	// Two of three old versions are one too many; a client takes the newest of them away meanwhile: then only one more goes.
	vs := l.list("v")
	rep := run(func() { l.want(204, "DELETE", "/v/k?versionId="+strings.Fields(vs[1])[1], "") })
	if rep.Rules[0].Versions != 1 || rep.Rules[0].Objects != 1 {
		t.Fatalf("%+v", rep)
	}
	if vs := l.list("v"); len(vs) != 3 { // marker, four, two
		t.Fatal(vs)
	}
	l.want(200, "PUT", "/v/k", "five")
	if rep := run(func() { l.want(204, "DELETE", "/v?lifecycle", "") }); rep.did() || rep.Changed == 0 {
		t.Fatalf("carried out by rules that were gone: %+v", rep)
	}
	get("five")
	l.rules("v", rule)
	var open func()
	if rep := run(func() {
		f, err := s.closeScope("v", "")
		mustOK(t, err)
		open = f
	}); rep.did() || rep.Refused == 0 || rep.Next == nil {
		t.Fatalf("%+v", rep)
	}
	open()
	get("five")
	fence := func(on bool) {
		s.commitMu.Lock()
		defer s.commitMu.Unlock()
		if s.owners.fence == nil {
			s.owners.fence = map[string]bool{}
		}
		s.owners.fence["v"] = on
	}
	if rep := run(func() { fence(true) }); rep.did() || rep.Refused == 0 {
		t.Fatalf("%+v", rep)
	}
	fence(false)
	get("five")
	if rep := run(func() {}); rep.Rules[0].Objects != 1 || rep.Changed+rep.Refused != 0 {
		t.Fatalf("%+v", rep)
	}
}

// A marker that carries the receipt of a delete stays as long as the delete can be repeated.
func TestDF203Receipts(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/v", "")
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	l.rules("v", df203Rule("", "<Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>"))
	c, err := s.lifecycleOf("v")
	mustOK(t, err)
	id := newUUIDv7()
	marker := l.want(204, "DELETE", "/v/k", "", operationIDHeader, id).Header().Get("x-amz-version-id")
	l.want(204, "DELETE", "/v/other", "")
	rep, err := s.runLifecycle(t.Context(), "v", c, time.Now(), false, nil)
	if err != nil || rep.Rules[0].Markers != 1 || rep.Next == nil {
		t.Fatalf("%v %+v", err, rep)
	}
	if again := l.want(204, "DELETE", "/v/k", "", operationIDHeader, id).Header().Get("x-amz-version-id"); again != marker {
		t.Fatalf("the repeated delete left %s, the first %s", again, marker)
	}
	if rep, err = s.runLifecycle(t.Context(), "v", c, time.Now().Add(25*time.Hour), false, nil); err != nil || rep.Rules[0].Markers != 1 || len(l.list("v")) != 0 {
		t.Fatalf("%v %+v %v", err, rep, l.list("v"))
	}
}

// A pass that is cut off after any commit, with the store reopened from disk, leaves what fewer commits would have; carried on it ends where an
// uncut one does. Keys have more versions than a frame, and windows and batches are small. The plan told before what would go.
func TestDF203Cut(t *testing.T) {
	df203Set(t, &lifecycleFrame, 7)
	df203Set(t, &lifecycleBatch, 3)
	df203Set(t, &lifecycleWindow, 5)
	src := t.TempDir()
	s := df188Open(t, src)
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/v", "")
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	l.rules("v", df203Rule("<Prefix>k</Prefix>", "<Expiration><Days>2</Days></Expiration><NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>2</NewerNoncurrentVersions></NoncurrentVersionExpiration><AbortIncompleteMultipartUpload><DaysAfterInitiation>1</DaysAfterInitiation></AbortIncompleteMultipartUpload>"),
		df203Rule("<Prefix>m/</Prefix>", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays></NoncurrentVersionExpiration><Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>"))
	for i := range 19 {
		l.want(200, "PUT", "/v/k/long", fmt.Sprint(i))
		l.want(200, "PUT", fmt.Sprintf("/v/k/%d", i%11), fmt.Sprint("x", i))
		l.want(200, "PUT", fmt.Sprintf("/v/k/%d!", i%11), fmt.Sprint("z", i)) // the next key after a window's last begins with it
		l.want(200, "PUT", fmt.Sprintf("/v/m/%d", i%5), fmt.Sprint("y", i))
		l.want(200, "PUT", fmt.Sprintf("/v/other/%d", i%5), "stays")
	}
	for i := range 4 {
		l.want(204, "DELETE", fmt.Sprintf("/v/m/%d", i), "")
	}
	for range 3 {
		_, err := s.CreateMultipartUpload("v", "k/up", "", nil)
		mustOK(t, err)
	}
	later := time.Now().Add(100 * time.Hour)
	plan, err := s.planLifecycle(t.Context(), lifecycleRequest{Bucket: "v", At: &later})
	mustOK(t, err)
	mustOK(t, s.Close())
	state := func(s *Store) string {
		l.serve(s)
		out := l.list("v")
		for i := range out { // markers that a pass leaves have IDs of their own
			if f := strings.Fields(out[i]); f[2] == "true" && f[3] == "true" {
				f[1] = "?"
				out[i] = strings.Join(f, " ")
			}
		}
		return strings.Join(append(out, fmt.Sprint(len(s.uploads))), "\n")
	}
	largest := func(s *Store) (n int) { // most versions that one frame removed
		_, aerr, err := scanJournalRange(s.journal.log, 0, s.journal.end.Load(), 0, false, func(rec journalRecord) error {
			if rec.recType == recordTypePruneHistory {
				p, err := parsePruneHistoryPayload(rec.payload)
				mustOK(t, err)
				ids := 0
				for _, e := range p.Entries {
					ids += len(e.VersionIDs)
				}
				n = max(n, ids)
			}
			return nil
		})
		mustOK(t, errors.Join(aerr, err))
		return n
	}
	settle := func(s *Store, c *lifecycle) { // to these passes a version replaced just now is old, too
		for range 9 {
			rep, err := s.runLifecycle(t.Context(), "v", c, later, false, nil)
			if mustOK(t, err); !rep.did() {
				return
			}
		}
		t.Fatal("passes find something for ever")
	}
	var want string
	total := 0
	for cut := 0; ; cut++ {
		dir := filepath.Join(t.TempDir(), "s")
		mustOK(t, os.CopyFS(dir, os.DirFS(src)))
		s := df188Open(t, dir)
		c, err := s.lifecycleOf("v")
		mustOK(t, err)
		ctx, cancel := context.WithCancel(t.Context())
		n := 0
		pace := func(time.Duration) {
			if n++; n == cut {
				cancel()
			}
		}
		rep, err := s.runLifecycle(ctx, "v", c, later, false, pace)
		if cut == 0 {
			mustOK(t, err)
			if m := largest(s); m < lifecycleFrame || m > 2*lifecycleFrame {
				t.Fatalf("a frame of %d versions", m)
			}
			settle(s, c)
			if want, total = state(s), n; !slices.Equal(rep.Rules, plan.Rules) || rep.Rules[0].Versions != 16 || rep.Rules[0].Objects != 23 || rep.Rules[1].Markers == 0 || total < 12 {
				t.Fatalf("%d commits\n%+v\n%+v", n, rep, plan)
			}
		} else if cut < total && !errors.Is(err, context.Canceled) {
			t.Fatalf("cut %d of %d: %v", cut, total, err)
		}
		mustOK(t, s.Close())
		if cut > 0 {
			s = df188Open(t, dir)
			c, err = s.lifecycleOf("v")
			mustOK(t, err)
			settle(s, c)
			if got := state(s); got != want {
				t.Fatalf("cut after %d of %d:\n%s\nwant\n%s", cut, total, got, want)
			}
			mustOK(t, s.Close())
		}
		cancel()
		if cut == total {
			break
		}
	}
}

// Writers, readers and clients that delete go on while passes run back to back and content is collected. Whatever was written after the last
// rule could apply is there, whole.
func TestDF203Concurrent(t *testing.T) {
	df203Set(t, &lifecycleBatch, 16)
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	l := newDF203Lab(t, s)
	for _, b := range []string{"v", "p"} {
		l.want(200, "PUT", "/"+b, "")
		l.rules(b, df203Rule("", "<Expiration><Days>1</Days></Expiration><NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>1</NewerNoncurrentVersions></NoncurrentVersionExpiration>"))
	}
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	// To these passes everything is old; what a pass must not touch is what it did not choose. A key's newest state may go only as itself, so its
	// last write is found either as the object or as the retained version.
	var stop atomic.Bool
	var wg sync.WaitGroup
	last := [4]map[string]string{}
	for w := range last {
		last[w] = map[string]string{}
		wg.Go(func() {
			for i := 0; !stop.Load(); i++ {
				b, k := []string{"v", "p"}[i%2], fmt.Sprintf("w%d/%d", w, i%23)
				body := fmt.Sprintf("%s %d", k, i)
				if _, err := s.PutObject(b, k, []byte(body), "", nil); err != nil {
					t.Error(err)
					return
				}
				last[w][b+"/"+k] = body
			}
		})
	}
	passes, gone := 0, int64(0)
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); passes++ {
		for _, b := range []string{"v", "p"} {
			c, err := s.lifecycleOf(b)
			mustOK(t, err)
			rep, err := s.runLifecycle(t.Context(), b, c, time.Now().Add(72*time.Hour), false, nil)
			mustOK(t, err)
			gone += rep.Rules[0].Objects + rep.Rules[0].Versions
		}
		if passes%4 == 0 {
			_, err := s.maintainOnline(t.Context(), defaultMaintOptions())
			mustOK(t, err)
		}
	}
	stop.Store(true)
	wg.Wait()
	if gone < 100 {
		t.Fatalf("%d passes, %d gone", passes, gone)
	}
	found := 0
	for _, m := range last {
		for at, want := range m {
			b, k, _ := strings.Cut(at, "/")
			body, err := df191Read(s, b, k)
			if errors.Is(err, errNoSuchKey) {
				rows, herr := s.historyRows(b, "", k)
				mustOK(t, herr)
				var e *historyVersionEntry
				for _, x := range rows[k] {
					if !versionMarker(x) {
						e = x
					}
				}
				if e == nil {
					t.Fatalf("%s: the last write is gone for good", at)
				}
				if e.etag != strings.Trim(etagOf(want), `"`) {
					t.Fatalf("%s: retained is another one", at)
				}
				continue
			}
			mustOK(t, err)
			if found++; body != want {
				t.Fatalf("%s is %q, want %q", at, body, want)
			}
		}
	}
	res, err := s.Verify(true)
	if mustOK(t, err); !res.OK() {
		t.Fatalf("%+v", res)
	}
	t.Logf("%d passes, %d gone, %d objects left", passes, gone, found)
}

// The native requests and the command: state, plan, run; also on a stopped store.
func TestDF203Commands(t *testing.T) {
	dir := t.TempDir()
	s := df188Open(t, dir)
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/b", "")
	for i := range 5 {
		l.want(200, "PUT", fmt.Sprintf("/b/t/%d", i), "12345")
	}
	l.want(409, "POST", zeros3LifecyclePath, "") // nobody carries rules out here
	l.want(404, "POST", zeros3LifecyclePath+"?plan=", `{"bucket":"b"}`)
	l.want(404, "POST", zeros3LifecyclePath+"?plan=", `{"bucket":"c"}`)
	l.want(400, "POST", zeros3LifecyclePath+"?plan=", `{"bucket":"b","rules":{"Rules":[]}}`)
	at := time.Now().AddDate(0, 0, 9).UTC().Format(time.RFC3339)
	var rep LifecycleReport
	mustOK(t, json.Unmarshal(l.want(200, "POST", zeros3LifecyclePath+"?plan=", `{"bucket":"b","at":"`+at+`","rules":{"Rules":[{"ID":"x","Status":"Enabled","Filter":{"Prefix":"t/"},"Expiration":{"Days":7}}]}}`).Body.Bytes(), &rep))
	if !rep.Plan || rep.Rules[0] != (LifecycleCount{Rule: "x", Objects: 5, ObjectBytes: 25}) {
		t.Fatalf("%+v", rep)
	}
	if w := l.want(200, "GET", "/b?list-type=2", ""); strings.Count(w.Body.String(), "<Key>") != 5 {
		t.Fatal("a plan changed something")
	}
	s.startLifecycle(time.Now)
	l.rules("b", df203Rule("<Prefix>t/</Prefix>", "<Expiration><Date>2020-01-01T00:00:00Z</Date></Expiration>"))
	l.want(202, "POST", zeros3LifecyclePath, "")
	var st LifecycleStatus
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		st = LifecycleStatus{}
		mustOK(t, json.Unmarshal(l.want(200, "GET", zeros3LifecyclePath, "").Body.Bytes(), &st))
		if st.Passes > 0 && !st.Buckets[0].Due {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("%+v", st)
		}
	}
	if w := l.want(200, "GET", "/b?list-type=2", ""); strings.Count(w.Body.String(), "<Key>") != 0 || !st.Enabled {
		t.Fatalf("%+v", st)
	}
	id, err := s.CreateMultipartUpload("b", "u", "", nil)
	mustOK(t, err)
	l.rules("b", df203Rule("", "<AbortIncompleteMultipartUpload><DaysAfterInitiation>3</DaysAfterInitiation></AbortIncompleteMultipartUpload>"))
	want := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 4).Format(http.TimeFormat)
	if h := l.want(200, "GET", "/b/u?uploadId="+id, "").Header(); h.Get("x-amz-abort-date") != want || h.Get("x-amz-abort-rule-id") == "" {
		t.Fatal(h)
	}
	l.want(200, "PUT", "/c", "")
	_, err = s.CreateMultipartUpload("c", "u", "", nil)
	mustOK(t, err)
	later := time.Now().AddDate(0, 0, 9)
	if rep, err = s.planLifecycle(t.Context(), lifecycleRequest{Bucket: "b", At: &later}); err != nil || rep.Rules[0].Uploads != 1 {
		t.Fatalf("%v %+v", err, rep)
	}
	mustOK(t, s.Close())
}

// Below an owner's path a bucket's settings are settings: the pin answered 200 to PUT ?versioning there and changed nothing. What rules
// remove gives a budget its room back.
func TestDF203Scopes(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF203Lab(t, s)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "alpha"})
	at := zeros3OwnerPrefix + "alpha"
	l.want(200, "PUT", at+"/mine", "")
	l.want(200, "PUT", "/other", "")
	l.want(200, "PUT", at+"/mine?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	if !s.keepsVersions("mine") {
		t.Fatal("acknowledged, and not done")
	}
	rules := df203XML(df203Rule("", "<Expiration><Days>1</Days></Expiration><NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays></NoncurrentVersionExpiration>"))
	l.want(200, "PUT", at+"/mine?lifecycle", rules)
	if c, err := s.lifecycleOf("mine"); err != nil || c == nil {
		t.Fatal(err)
	}
	for _, m := range []string{"GET", "PUT", "DELETE"} {
		l.want(404, m, at+"/other?lifecycle", rules)
	}
	l.want(501, "GET", at+zeros3LifecyclePath, "")
	if b := l.want(200, "GET", at+zeros3SyncInfoPath, "").Body.String(); strings.Contains(b, `"lifecycle"`) {
		t.Fatal("announced, and not served")
	}
	if b := l.want(200, "GET", zeros3SyncInfoPath, "").Body.String(); !strings.Contains(b, `"lifecycle":1`) {
		t.Fatal(b)
	}

	limit := BudgetSize(30)
	mustOK(t, s.attachBudgets(BudgetPolicy{Version: 1, Scopes: []BudgetScope{{Name: "m", Members: []string{"mine"}, MaxRetainedBytes: &limit}}}))
	for range 3 {
		l.want(200, "PUT", "/mine/k", "0123456789")
	}
	l.want(403, "PUT", "/mine/k", "0123456789")
	c, err := s.lifecycleOf("mine")
	mustOK(t, err)
	rep, err := s.runLifecycle(t.Context(), "mine", c, time.Now().Add(72*time.Hour), false, nil)
	if err != nil || rep.Rules[0].Versions != 2 || rep.Rules[0].Objects != 1 {
		t.Fatalf("%v %+v", err, rep)
	}
	l.want(200, "PUT", "/mine/k", "0123456789")
	l.want(200, "PUT", "/mine/k", "0123456789")
	l.want(403, "PUT", "/mine/k", "0123456789")
}
