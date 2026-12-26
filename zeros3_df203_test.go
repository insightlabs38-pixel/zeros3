package main

// DF203: lifecycle rules (section 16zs2). The oracle is a model from Amazon's description of the rules, in whole days since 1970. Whole
// months pass in a bubble with a clock of its own, in which the server carries out the rules by itself.

import (
	"bytes"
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
					var x []string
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

var _ = []any{bytes.Equal, context.Background, json.Marshal, errors.Is, os.ReadFile, filepath.Join, (*sync.Mutex)(nil), atomic.AddInt64}
