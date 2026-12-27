package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- a consumer, written from the documentation of the feed alone (section 16zs3) ----

type df224Bucket struct {
	versioned bool
	lifecycle string
	cur       map[string]ChangeObject
	rows      map[string][]ChangeObject // retained, in the order they were kept
	uploads   map[string]string         // upload ID: key
}

type df224Consumer struct {
	t       testing.TB
	b       map[string]*df224Bucket
	gone    map[string]map[string][]ChangeObject // the retained rows of buckets that went
	roots   map[string]uint64
	cursor  string
	last    [2]uint64 // seq and i of the last event applied
	through uint64
	events  int
	open    uint64 // the commit whose end is still to come, 0: none
}

func newDF224Consumer(t testing.TB) *df224Consumer {
	return &df224Consumer{t: t, b: map[string]*df224Bucket{}, gone: map[string]map[string][]ChangeObject{}, roots: map[string]uint64{}}
}

func df224Same(a, b *ChangeObject) bool {
	return a != nil && b != nil && a.Version == b.Version && a.ETag == b.ETag && a.Size == b.Size && a.Type == b.Type
}

func (c *df224Consumer) bucket(e *ChangeEvent) *df224Bucket {
	c.t.Helper()
	b := c.b[e.Bucket]
	if b == nil {
		c.t.Fatalf("%+v: no such bucket", e)
	}
	return b
}

func (c *df224Consumer) dropRow(b *df224Bucket, key, id string) bool {
	rows := b.rows[key]
	i := slices.IndexFunc(rows, func(o ChangeObject) bool { return o.Kept == id })
	if i < 0 {
		return false
	}
	if b.rows[key] = slices.Delete(rows, i, i+1); len(b.rows[key]) == 0 {
		delete(b.rows, key)
	}
	return true
}

func (c *df224Consumer) apply(e *ChangeEvent) {
	c.t.Helper()
	at := [2]uint64{e.Seq, uint64(e.I)}
	if at[0] < c.last[0] || at[0] == c.last[0] && at[1] <= c.last[1] || e.Seq <= c.through && c.open != e.Seq {
		c.t.Fatalf("event %v after %v (through %d): out of order or twice", at, c.last, c.through)
	}
	if c.open != 0 && c.open != e.Seq {
		c.t.Fatalf("commit %d ended without its last event", c.open)
	}
	c.last, c.open = at, e.Seq
	if e.End {
		c.open = 0
	}
	c.events++
	switch e.Op {
	case "bucket":
		if c.b[e.Bucket] != nil || e.Created == nil {
			c.t.Fatalf("%+v: bucket again", e)
		}
		c.b[e.Bucket] = &df224Bucket{cur: map[string]ChangeObject{}, rows: map[string][]ChangeObject{}, uploads: map[string]string{}}
		if rows := c.gone[e.Bucket]; rows != nil { // what a bucket without versions retained is kept beyond it (section 16zs3)
			c.b[e.Bucket].rows = rows
			delete(c.gone, e.Bucket)
		}
	case "bucket-config":
		b := c.bucket(e)
		if e.Versioning != "" {
			b.versioned = true
		}
		if e.Lifecycle != nil {
			b.lifecycle = *e.Lifecycle
		}
	case "bucket-delete":
		b := c.bucket(e)
		if len(b.cur) > 0 || len(b.uploads) > 0 {
			c.t.Fatalf("%+v: a bucket with objects or uploads went", e)
		}
		if len(b.rows) > 0 {
			if b.versioned {
				c.t.Fatalf("%+v: a bucket with versions went", e)
			}
			c.gone[e.Bucket] = b.rows
		}
		delete(c.b, e.Bucket)
	case "put":
		b := c.bucket(e)
		cur, had := b.cur[e.Key]
		if e.Old != nil {
			if !had || !df224Same(&cur, e.Old) {
				c.t.Fatalf("%+v: old is %+v, not what was current (%v %+v)", e, e.Old, had, cur)
			}
			b.rows[e.Key] = append(b.rows[e.Key], *e.Old)
		}
		n := *e.New
		n.Kept = ""
		b.cur[e.Key] = n
		if e.Upload != "" {
			if b.uploads[e.Upload] != e.Key {
				c.t.Fatalf("%+v: no such upload", e)
			}
			delete(b.uploads, e.Upload)
		}
	case "delete":
		b := c.bucket(e)
		cur, had := b.cur[e.Key]
		if !had || e.Old == nil || !df224Same(&cur, e.Old) || e.Old.Kept == "" {
			c.t.Fatalf("%+v: deletes %+v, current was %v %+v", e, e.Old, had, cur)
		}
		delete(b.cur, e.Key)
		b.rows[e.Key] = append(b.rows[e.Key], *e.Old)
	case "marker":
		b := c.bucket(e)
		if _, had := b.cur[e.Key]; had || !b.versioned || e.New == nil || e.New.Type != versionMarkerType || e.New.Kept != e.New.Version {
			c.t.Fatalf("%+v: a marker over a current object, or in a bucket without versions", e)
		}
		b.rows[e.Key] = append(b.rows[e.Key], *e.New)
	case "forget":
		if !c.dropRow(c.bucket(e), e.Key, e.Version) {
			c.t.Fatalf("%+v: forgets what was not kept", e)
		}
	case "upload":
		c.bucket(e).uploads[e.Upload] = e.Key
	case "abort":
		b := c.bucket(e)
		if b.uploads[e.Upload] != e.Key {
			c.t.Fatalf("%+v: no such upload", e)
		}
		delete(b.uploads, e.Upload)
	case "root":
		k := e.Root.Kind + ":" + e.Root.ID
		if c.roots[k]+1 != e.Root.Generation || len(e.Root.Commitment) != 64 {
			c.t.Fatalf("%+v: generation %d follows %d", e.Root, e.Root.Generation, c.roots[k])
		}
		c.roots[k] = e.Root.Generation
	default:
		c.t.Fatalf("%+v: unknown change", e)
	}
}

// snapshot is a consumer of the state the store lists at one commit.
func (c *df224Consumer) snapshot(e *ChangeEvent) {
	c.t.Helper()
	switch e.Op {
	case "bucket":
		c.b[e.Bucket] = &df224Bucket{versioned: e.Versioning != "", cur: map[string]ChangeObject{}, rows: map[string][]ChangeObject{}, uploads: map[string]string{}}
		if e.Lifecycle != nil {
			c.b[e.Bucket].lifecycle = *e.Lifecycle
		}
	case "have":
		c.bucket(e).cur[e.Key] = *e.New
	case "kept":
		rows := map[string][]ChangeObject{}
		if b := c.b[e.Bucket]; b != nil {
			rows = b.rows
		} else if c.gone[e.Bucket] != nil {
			rows = c.gone[e.Bucket]
		}
		rows[e.Key] = append(rows[e.Key], *e.Old)
		if c.b[e.Bucket] == nil {
			c.gone[e.Bucket] = rows
		}
	case "upload":
		c.bucket(e).uploads[e.Upload] = e.Key
	default:
		c.t.Fatalf("%+v in a snapshot", e)
	}
}

func (c *df224Consumer) state() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(c.gone)) {
		for _, k := range slices.Sorted(maps.Keys(c.gone[name])) {
			fmt.Fprintf(&b, "gone %s %s kept %+v\n", name, k, c.gone[name][k])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.b)) {
		x := c.b[name]
		fmt.Fprintf(&b, "bucket %s versioned=%v lifecycle=%q\n", name, x.versioned, x.lifecycle)
		for _, k := range slices.Sorted(maps.Keys(x.cur)) {
			fmt.Fprintf(&b, "  %s = %+v\n", k, x.cur[k])
		}
		for _, k := range slices.Sorted(maps.Keys(x.rows)) {
			fmt.Fprintf(&b, "  %s kept %+v\n", k, x.rows[k])
		}
		for _, id := range slices.Sorted(maps.Keys(x.uploads)) {
			fmt.Fprintf(&b, "  upload %s %s\n", x.uploads[id], id)
		}
	}
	return b.String()
}

// ---- reading -----------------------------------------------------------------------------

type df224Reader struct {
	t     testing.TB
	s     *Store
	h     http.Handler
	owner string // the path's prefix, for an owner
}

func newDF224Reader(t testing.TB, s *Store) *df224Reader {
	return &df224Reader{t: t, s: s, h: newDF203Lab(t, s).h}
}

func (r *df224Reader) get(q url.Values) *httptest.ResponseRecorder {
	r.t.Helper()
	l := &df203Lab{t: r.t, s: r.s, h: r.h, signer: testSigner{accessKey: "AKIATESTACCESSKEY0001", secretKey: "TestSecretKeyForZeroS3UnitTests0123456789", region: "us-east-1"}}
	return l.do("GET", r.owner+zeros3ChangesPath+"?"+q.Encode(), "")
}

// page reads one page and checks its form. A refusal is returned as its code.
func (r *df224Reader) page(q url.Values, each func(*ChangeEvent)) (ChangesHead, ChangesEnd, string) {
	r.t.Helper()
	w := r.get(q)
	if w.Code != 200 {
		var e syncErrorBody
		json.Unmarshal(w.Body.Bytes(), &e)
		if w.Code != 410 && w.Code != 404 && w.Code != 400 {
			r.t.Fatalf("GET changes %s: %d %s", q.Encode(), w.Code, w.Body)
		}
		return ChangesHead{}, ChangesEnd{}, e.Code
	}
	if ct := w.Header().Get("Content-Type"); ct != changesType {
		r.t.Fatalf("content type %q", ct)
	}
	h, end, err := changesDecode(bytes.NewReader(w.Body.Bytes()), func(e *ChangeEvent) error {
		if each != nil {
			each(e)
		}
		return nil
	})
	if err != nil {
		r.t.Fatalf("GET changes %s: %v\n%s", q.Encode(), err, w.Body)
	}
	return h, end, ""
}

// drain reads into c from its cursor to the end, by pages of random size, with the bucket filter given; it returns the
// refusal that stopped it, if any.
func (r *df224Reader) drain(c *df224Consumer, rng *rand.Rand, scope url.Values) string {
	r.t.Helper()
	for {
		q := url.Values{"limit": {fmt.Sprint(1 + rng.IntN(9))}}
		maps.Copy(q, scope)
		if c.cursor != "" {
			q.Set("after", c.cursor)
		}
		h, end, code := r.page(q, c.apply)
		if code != "" {
			return code
		}
		if end.Through < c.through || end.Head != h.Head || end.Through > h.Head {
			r.t.Fatalf("through %d after %d, head %d/%d", end.Through, c.through, end.Head, h.Head)
		}
		c.cursor, c.through = end.Cursor, max(end.Through, c.through)
		if !end.More {
			if c.open != 0 {
				r.t.Fatalf("the feed ended inside commit %d", c.open)
			}
			return ""
		}
	}
}

// resync makes c what a snapshot says.
func (r *df224Reader) resync(c *df224Consumer, scope url.Values) {
	r.t.Helper()
	q := url.Values{"snapshot": {"1"}, "versions": {"1"}}
	maps.Copy(q, scope)
	*c = *newDF224Consumer(c.t)
	h, end, code := r.page(q, c.snapshot)
	if code != "" || !h.Snapshot || end.Through != h.Head {
		r.t.Fatalf("snapshot: %s %+v %+v", code, h, end)
	}
	c.cursor, c.through, c.last = end.Cursor, end.Through, [2]uint64{end.Through, 1 << 62}
}

func (r *df224Reader) same(what string, c *df224Consumer, scope url.Values) {
	r.t.Helper()
	snap := newDF224Consumer(r.t)
	r.resync(snap, scope)
	if got, want := c.state(), snap.state(); got != want {
		r.t.Fatalf("%s: the feed's state differs from the store's:\n%s\nwant\n%s", what, got, want)
	}
}

// ---- the model test ----------------------------------------------------------------------

type df224Lab struct {
	*df203Lab
	t    *testing.T
	dir  string
	rng  *rand.Rand
	plan map[string]map[string]string // bucket, key: ETag of the current object, for the buckets without versions
	ids  []string                     // versions of v seen in replies
}

func (l *df224Lab) put(bucket, key string) {
	l.t.Helper()
	body := fmt.Sprintf("%s/%s %d", bucket, key, l.rng.Uint64())
	w := l.want(200, "PUT", "/"+bucket+"/"+key, body)
	if bucket == "v" {
		l.ids = append(l.ids, w.Header().Get("x-amz-version-id"))
	} else {
		l.plan[bucket][key] = fmt.Sprintf("%x", md5.Sum([]byte(body)))
	}
}

func (l *df224Lab) upload(key string, complete bool) {
	l.t.Helper()
	w := l.want(200, "POST", "/p/"+key+"?uploads", "")
	m := regexp.MustCompile(`<UploadId>([^<]+)</UploadId>`).FindStringSubmatch(w.Body.String())
	body := fmt.Sprintf("part of %s %d", key, l.rng.Uint64())
	w = l.want(200, "PUT", "/p/"+key+"?partNumber=1&uploadId="+url.QueryEscape(m[1]), body)
	if !complete {
		l.want(204, "DELETE", "/p/"+key+"?uploadId="+url.QueryEscape(m[1]), "")
		return
	}
	l.want(200, "POST", "/p/"+key+"?uploadId="+url.QueryEscape(m[1]),
		`<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>`+w.Header().Get("ETag")+`</ETag></Part></CompleteMultipartUpload>`)
	sum := md5.Sum([]byte(body))
	parts := md5.Sum(sum[:])
	l.plan["p"][key] = hex.EncodeToString(parts[:]) + "-1"
}

func (l *df224Lab) txn(q TransactionRequest, apply func(m map[string]string)) {
	l.t.Helper()
	if _, err := l.s.Transact(context.Background(), q); err != nil {
		l.t.Fatal(err)
	}
	apply(l.plan["p"])
}

// planned compares the current objects of the buckets without versions with what the requests made of them.
func (l *df224Lab) planned(c *df224Consumer) {
	l.t.Helper()
	for name, want := range l.plan {
		b := c.b[name]
		got := map[string]string{}
		if b != nil {
			for k, o := range b.cur {
				got[k] = o.ETag
			}
		}
		if !maps.Equal(got, want) {
			l.t.Fatalf("bucket %s: the feed says %v, the requests %v", name, got, want)
		}
	}
}

// Random requests of every kind that changes the namespace, read by a consumer in pages of random sizes and checked at
// every look: against the store's own snapshot, and for buckets without versions against what the requests did. Seals,
// folds and reopens come between; a cursor that a fold passed is refused and the consumer starts over from a snapshot.
func TestDF224Model(t *testing.T) {
	folded := 0
	for seed := range uint64(4) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { folded += df224Model(t, seed) })
	}
	if folded == 0 {
		t.Fatal("no cursor was ever folded away")
	}
}

func df224Model(t *testing.T, seed uint64) (expired int) {
	df144Small(t, 2<<20)
	if seed%2 == 1 {
		df188Parts(t, 120) // transactions of several parts, read on from their middle
	}
	rng := rand.New(rand.NewPCG(224, seed))
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close() }()
	l := &df224Lab{df203Lab: newDF203Lab(t, s), t: t, dir: dir, rng: rng, plan: map[string]map[string]string{"p": {}}}
	for _, b := range []string{"p", "v"} {
		l.want(200, "PUT", "/"+b, "")
	}
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	r := newDF224Reader(t, s)
	c := newDF224Consumer(t)
	pScope := url.Values{"bucket": {"p"}}
	cp := newDF224Consumer(t) // of bucket p alone
	r.resync(cp, pScope)
	first := "" // a cursor kept from the start, until a fold passes it
	keys := []string{"a", "b", "c", "d/1", "d/2", "e"}
	key := func() string { return keys[rng.IntN(len(keys))] }
	for step := range 260 {
		switch k := rng.IntN(20); {
		case k < 4:
			l.put("p", key())
		case k < 7:
			l.put("v", key())
		case k == 7:
			k := key()
			l.want(204, "DELETE", "/p/"+k, "")
			delete(l.plan["p"], k)
		case k == 8:
			l.want(204, "DELETE", "/v/"+key(), "")
		case k == 9 && len(l.ids) > 0:
			id := l.ids[rng.IntN(len(l.ids))]
			code := l.do("DELETE", "/v/"+key()+"?versionId="+id, "").Code
			if code != 204 && code != 400 && code != 404 {
				t.Fatalf("delete by version: %d", code)
			}
		case k == 10:
			a, b := key(), key()
			if _, ok := l.plan["p"][a]; ok && a != b {
				l.txn(TransactionRequest{Do: []TransactionChange{{Move: "s3://p/" + a, To: "s3://p/" + b}}}, func(m map[string]string) { m[b] = m[a]; delete(m, a) })
			}
		case k == 11:
			x, y := fmt.Sprint(rng.Uint64()), fmt.Sprint(rng.Uint64())
			a, b := key(), key()
			if a != b {
				l.txn(TransactionRequest{Do: []TransactionChange{{Put: "s3://p/" + a, Text: &x}, {Put: "s3://p/" + b, Text: &y}}}, func(m map[string]string) {
					m[a], m[b] = fmt.Sprintf("%x", md5.Sum([]byte(x))), fmt.Sprintf("%x", md5.Sum([]byte(y)))
				})
			}
		case k == 12:
			l.txn(TransactionRequest{Do: []TransactionChange{{DeletePrefix: "s3://p/d/"}}}, func(m map[string]string) {
				maps.DeleteFunc(m, func(k, _ string) bool { return strings.HasPrefix(k, "d/") })
			})
		case k == 13:
			l.upload(key(), rng.IntN(2) == 0)
		case k == 14: // a bucket that comes and goes
			if l.plan["q"] == nil {
				l.want(200, "PUT", "/q", "")
				l.plan["q"] = map[string]string{}
				l.put("q", key())
			} else {
				for k := range l.plan["q"] {
					l.want(204, "DELETE", "/q/"+k, "")
				}
				l.want(204, "DELETE", "/q", "")
				delete(l.plan, "q")
			}
		case k == 15: // lifecycle rules, and a pass of a later day
			rules := []string{df203Rule("<Prefix></Prefix>", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>1</NewerNoncurrentVersions></NoncurrentVersionExpiration>"),
				df203Rule("<Prefix>d/</Prefix>", "<Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>")}
			l.rules("v", rules[:1+rng.IntN(2)]...)
			lc, err := s.lifecycleOf("v")
			mustOK(t, err)
			if _, err := s.runLifecycle(context.Background(), "v", lc, time.Now().Add(72*time.Hour), false, nil); err != nil {
				t.Fatal(err)
			}
		case k == 16:
			if _, err := s.maintainJournalSeal(1); err != nil {
				t.Fatal(err)
			}
		case k == 17:
			mustOK(t, s.Close())
			s, err = OpenStore(dir)
			mustOK(t, err)
			l.df203Lab = newDF203Lab(t, s)
			r = newDF224Reader(t, s)
		case k >= 18:
			if code := r.drain(c, rng, nil); code == "ChangesExpired" {
				expired++
				r.resync(c, nil)
			} else if code != "" {
				t.Fatalf("step %d: %s", step, code)
			}
			if first == "" {
				first = c.cursor
			}
			r.same(fmt.Sprintf("step %d", step), c, nil)
			l.planned(c)
			if code := r.drain(cp, rng, pScope); code == "ChangesExpired" {
				r.resync(cp, pScope)
			}
			r.same(fmt.Sprintf("step %d, bucket p", step), cp, pScope)
		}
	}
	if code := r.drain(c, rng, nil); code == "ChangesExpired" {
		expired++
		r.resync(c, nil)
	}
	r.same("end", c, nil)
	l.planned(c)
	// The oldest cursor is served if nothing folded past it, and refused if something did.
	st, err := s.ChangesStatus()
	mustOK(t, err)
	_, _, code := r.page(url.Values{"after": {first}}, nil)
	if st.Folded > 0 != (code == "ChangesExpired") {
		t.Fatalf("folded through %d, the first cursor got %q", st.Folded, code)
	}
	if code != "" {
		expired++
	}
	// A narrow scope sees the same changes of its keys as the whole feed.
	if st.Folded == 0 {
		whole, part := newDF224Consumer(t), newDF224Consumer(t)
		r.drain(whole, rng, nil)
		r.drain(part, rng, url.Values{"bucket": {"p"}, "prefix": {"d/"}})
		w := whole.b["p"]
		p := part.b["p"]
		for k := range w.cur {
			if strings.HasPrefix(k, "d/") != (p.cur[k] != ChangeObject{}) || strings.HasPrefix(k, "d/") && w.cur[k] != p.cur[k] {
				t.Fatalf("%s: %+v in the scope, %+v in all", k, p.cur[k], w.cur[k])
			}
		}
		if len(part.b) != 1 {
			t.Fatalf("a bucket's feed has %d buckets", len(part.b))
		}
	}
	return expired
}

// df224Ops lists what a page says, one line per event.
func df224Ops(t testing.TB, r *df224Reader, q url.Values) (ops []string, end ChangesEnd) {
	t.Helper()
	_, end, code := r.page(q, func(e *ChangeEvent) {
		x := e.Op + " " + e.Bucket + "/" + e.Key
		switch {
		case e.Op == "forget":
			x += " " + e.Version
		case e.Op == "abort" || e.Op == "upload":
			x += " " + e.Upload
		case e.Op == "root":
			x = fmt.Sprintf("root %s %s %d %s", e.Root.Kind, e.Root.ID, e.Root.Generation, e.Root.Commitment)
		case e.Old != nil:
			x += " old " + e.Old.Version
		case e.New != nil:
			x += " new " + e.New.Version
		}
		ops = append(ops, x)
	})
	if code != "" {
		t.Fatalf("%s: %s", q.Encode(), code)
	}
	return ops, end
}

// What lifecycle rules remove reaches the feed like any removal, with the exact versions: current objects that expire, noncurrent
// versions, markers left alone and uploads given up (DF203), in buckets with versions and without.
func TestDF224Lifecycle(t *testing.T) {
	s := df188Open(t, t.TempDir())
	l := newDF203Lab(t, s)
	r := newDF224Reader(t, s)
	for _, b := range []string{"p", "v"} {
		l.want(200, "PUT", "/"+b, "")
	}
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	version := func(path, body string) string { return l.want(200, "PUT", path, body).Header().Get("x-amz-version-id") }
	version("/p/old/a", "a")
	version("/p/new/b", "b")
	w := l.want(200, "POST", "/p/old/u?uploads", "")
	upload := regexp.MustCompile(`<UploadId>([^<]+)</UploadId>`).FindStringSubmatch(w.Body.String())[1]
	v1, v2 := version("/v/k", "1"), version("/v/k", "2")
	v3 := version("/v/gone", "3")
	l.rules("p", df203Rule("<Prefix>old/</Prefix>", "<Expiration><Days>1</Days></Expiration><AbortIncompleteMultipartUpload><DaysAfterInitiation>1</DaysAfterInitiation></AbortIncompleteMultipartUpload>"))
	l.rules("v", df203Rule("<Prefix>k</Prefix>", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays></NoncurrentVersionExpiration>"),
		df203Rule("<Prefix>gone</Prefix>", "<Expiration><Days>1</Days></Expiration>"))
	_, before := df224Ops(t, r, url.Values{"from": {"now"}})
	c := newDF224Consumer(t)
	r.resync(c, nil)
	pOld, pNew := c.b["p"].cur["old/a"].Version, c.b["p"].cur["new/b"].Version
	pass := func(bucket string, days int) {
		lc, err := s.lifecycleOf(bucket)
		mustOK(t, err)
		if _, err := s.runLifecycle(context.Background(), bucket, lc, time.Now().Add(time.Duration(days)*24*time.Hour), false, nil); err != nil {
			t.Fatal(err)
		}
	}
	pass("p", 3)
	pass("v", 3)
	ops, _ := df224Ops(t, r, url.Values{"after": {before.Cursor}})
	if len(ops) != 5 {
		t.Fatalf("%d changes: %q", len(ops), ops)
	}
	want := []string{"delete p/old/a old " + pOld, "abort p/old/u " + upload, "forget v/k " + v1, "delete v/gone old " + v3}
	for _, x := range want {
		if !slices.Contains(ops, x) {
			t.Fatalf("%q lacks %q", ops, x)
		}
	}
	if i := slices.Index(ops, want[3]); i+1 >= len(ops) || !strings.HasPrefix(ops[i+1], "marker v/gone new ") {
		t.Fatalf("the expired current version of v/gone is followed by its marker: %q", ops)
	}
	r.drain(c, rand.New(rand.NewPCG(1, 2)), nil)
	r.same("after the rules", c, nil)
	if b := c.b["v"]; b.cur["k"].Version != v2 || c.b["p"].cur["new/b"].Version != pNew {
		t.Fatalf("what stays: %+v", b.cur)
	}
	// The version below the marker goes, and then the marker, which is all that is left of v/gone.
	l.rules("v", df203Rule("<Prefix>gone</Prefix>", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays></NoncurrentVersionExpiration><Expiration><ExpiredObjectDeleteMarker>true</ExpiredObjectDeleteMarker></Expiration>"))
	_, mark := df224Ops(t, r, url.Values{"from": {"now"}})
	pass("v", 6)
	pass("v", 7)
	ops, _ = df224Ops(t, r, url.Values{"after": {mark.Cursor}})
	if marker := c.b["v"].rows["gone"]; len(ops) != 2 || len(marker) != 2 || ops[0] != "forget v/gone "+v3 || ops[1] != "forget v/gone "+marker[1].Kept {
		t.Fatalf("markers: %q", ops)
	}
	r.drain(c, rand.New(rand.NewPCG(1, 3)), nil)
	r.same("markers", c, nil)
	if rows := c.b["v"].rows["gone"]; len(rows) != 0 {
		t.Fatalf("v/gone keeps %+v", rows)
	}
}

// A transaction's generations of trees and volumes are changes of its commit, in the order of its rows, with the numbers and
// commitments it answered; an owner's feed has its own buckets (by their creation) and roots, and nothing else.
func TestDF224Roots(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	r := newDF224Reader(t, s)
	_, start := df224Ops(t, r, url.Values{"from": {"now"}})
	tree, vol := newUUIDv7(), newUUIDv7()
	one := "1"
	res, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://b/now", Text: &one}},
		Roots: []TransactionRoot{{Tree: tree, Create: true, Do: []FileTreeOp{df204Put("n", "1")}}, {Volume: vol, Create: true, Size: df204Size, Write: []TransactionWrite{df204Write(0, "1")}}}})
	mustOK(t, err)
	var evs []ChangeEvent
	_, end, _ := r.page(url.Values{"after": {start.Cursor}}, func(e *ChangeEvent) { evs = append(evs, *e) })
	if len(evs) != 3 || end.Through != evs[0].Seq {
		t.Fatalf("%+v", evs)
	}
	roots := map[string]TransactionRooted{}
	for _, x := range res.Roots {
		roots[x.Tree+x.Volume] = x
	}
	for i, e := range evs {
		if e.Seq != evs[0].Seq || e.I != i || !e.Txn || e.End != (i == 2) {
			t.Fatalf("event %d of one commit: %+v", i, e)
		}
		if e.Op == "root" {
			x := roots[e.Root.ID]
			if x.Generation != e.Root.Generation || x.Commitment != e.Root.Commitment || e.Root.Kind != map[bool]string{true: "tree", false: "volume"}[x.Tree != ""] {
				t.Fatalf("%+v is not %+v", e.Root, x)
			}
		}
	}
	two := "2"
	_, err = s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://c/x", Text: &two}},
		Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1}}})
	mustOK(t, err)
	c := newDF224Consumer(t)
	r.drain(c, rand.New(rand.NewPCG(2, 2)), nil)
	if c.roots["tree:"+tree] != 2 || c.roots["volume:"+vol] != 2 {
		t.Fatalf("roots %v", c.roots)
	}
	// Bucket c goes and comes back; the owner holds the new one, b's tree, and neither b nor the volume.
	mustOK(t, s.DeleteObject("c", "x"))
	mustOK(t, s.DeleteBucket("c"))
	mustOK(t, s.CreateBucket("c"))
	mustOK(t, s.CreateBucket("d"))
	three := "3"
	_, err = s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://c/y", Text: &three}, {Put: "s3://d/z", Text: &three}},
		Roots: []TransactionRoot{{Tree: tree, Expect: 2}, {Volume: vol, Expect: 2}}})
	mustOK(t, err)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:c", "tree:" + tree}})
	r.owner = zeros3OwnerPrefix + "o"
	ops, _ := df224Ops(t, r, nil)
	want := []string{"root tree " + tree + " 1", "root tree " + tree + " 2", "bucket c/", "put c/y", "root tree " + tree + " 3"}
	if len(ops) != len(want) {
		t.Fatalf("the owner's feed: %q", ops)
	}
	for i := range want {
		if !strings.HasPrefix(ops[i], want[i]) {
			t.Fatalf("the owner's feed: %q, want %q", ops, want)
		}
	}
	if _, _, code := r.page(url.Values{"bucket": {"b"}}, nil); code != "NoSuchBucket" {
		t.Fatalf("another's bucket below the owner: %q", code)
	}
	snap := newDF224Consumer(t)
	r.resync(snap, nil)
	if len(snap.b) != 1 || snap.b["c"] == nil || len(snap.b["c"].cur) != 1 {
		t.Fatalf("the owner's snapshot: %s", snap.state())
	}
	r.owner = ""
	if ops, _ := df224Ops(t, r, url.Values{"bucket": {"c"}}); len(ops) != 6 { // two buckets of that name, each made and filled
		t.Fatalf("bucket c by name: %q", ops)
	}
}

// Cursors name a place in one journal: a wrong one is refused, never read from somewhere else; a commit larger than a page is
// read on from its middle, also across the parts of a transaction; a narrow scope moves on through what it does not want.
func TestDF224Cursors(t *testing.T) {
	df188Parts(t, 600)
	dir := t.TempDir()
	s := df188Open(t, dir)
	r := newDF224Reader(t, s)
	_, empty := df224Ops(t, r, url.Values{"from": {"now"}}) // of a journal without a frame
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("o"))
	if ops, _ := df224Ops(t, r, url.Values{"after": {empty.Cursor}}); len(ops) != 2 {
		t.Fatalf("after an empty journal: %q", ops)
	}
	_, start := df224Ops(t, r, nil)
	var do []TransactionChange
	for i := range 300 {
		x := fmt.Sprint(i)
		do = append(do, TransactionChange{Put: fmt.Sprintf("s3://b/k/%04d", i), Text: &x})
	}
	_, err := s.Transact(context.Background(), TransactionRequest{Do: do})
	mustOK(t, err)
	if fs := s.journal.nextSeq - 1 - start.Through; fs < 10 {
		t.Fatalf("the transaction has %d parts", fs)
	}
	whole, wend := df224Ops(t, r, url.Values{"after": {start.Cursor}, "limit": {"1000"}})
	var parts []string
	cur := start.Cursor
	pages := 0
	for {
		ops, end := df224Ops(t, r, url.Values{"after": {cur}, "limit": {"7"}})
		parts, cur = append(parts, ops...), end.Cursor
		pages++
		if pages > 2 && end.Scanned > wend.Scanned/10 {
			t.Fatalf("page %d read %d bytes of the transaction's %d again", pages, end.Scanned, wend.Scanned)
		}
		if !end.More {
			break
		}
		if end.Through != start.Through {
			t.Fatalf("through %d inside the transaction", end.Through)
		}
	}
	if !slices.Equal(parts, whole) || len(whole) != 300 || pages != 43 || cur != wend.Cursor {
		t.Fatalf("%d pages, %d events against %d", pages, len(parts), len(whole))
	}
	// Refusals.
	other := df188Open(t, t.TempDir())
	mustOK(t, other.CreateBucket("b"))
	_, foreign, _ := newDF224Reader(t, other).page(url.Values{}, nil)
	raw, _ := parseChangeCursor(cur)
	tampered := raw
	tampered.pos.crc ^= 1
	ahead := raw
	ahead.pos.seq++
	for cursor, code := range map[string]string{"zc1.x": "InvalidArgument", cur + "A": "InvalidArgument", foreign.Cursor: "ChangesForeign",
		tampered.String(): "ChangesForeign", ahead.String(): "ChangesForeign"} {
		if _, _, got := r.page(url.Values{"after": {cursor}}, nil); got != code {
			t.Fatalf("%s: %q, want %q", cursor, got, code)
		}
	}
	// A scope that has nothing of many commits moves on in bounded pages.
	old := changesScanBudget
	changesScanBudget = 4 << 10
	defer func() { changesScanBudget = old }()
	for i := range 200 {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("k/%04d", i)))
	}
	mustOK(t, s.CreateBucket("late"))
	cur, n, through := cur, 0, uint64(0)
	for {
		h, end, code := r.page(url.Values{"after": {cur}, "bucket": {"late"}}, nil)
		if code != "" || end.Through < through || end.Scanned > 2*changesScanBudget {
			t.Fatalf("%s %+v", code, end)
		}
		cur, through, n = end.Cursor, end.Through, n+1
		if !end.More {
			if end.Events != 1 || end.Through != h.Head {
				t.Fatalf("the last page: %+v", end)
			}
			break
		}
	}
	if n < 3 {
		t.Fatalf("%d pages", n)
	}
	// A cursor of what a copy of the store does not have yet is ahead of the copy.
	mustOK(t, s.Close())
	copyDir := t.TempDir()
	df224Copy(t, dir, copyDir)
	s = df188Open(t, dir)
	r = newDF224Reader(t, s)
	mustOK(t, s.DeleteObject("b", "k/0250"))
	_, now := df224Ops(t, r, url.Values{"from": {"now"}})
	r2 := newDF224Reader(t, df188Open(t, copyDir))
	if h, e, code := r2.page(url.Values{"after": {now.Cursor}}, nil); code != "ChangesForeign" {
		c1, _ := parseChangeCursor(now.Cursor)
		c2, _ := parseChangeCursor(e.Cursor)
		t.Fatalf("the copy: %q %+v %+v %+v %+v", code, h, e, c1, c2)
	}
	if ops, _ := df224Ops(t, r2, url.Values{"after": {cur}}); len(ops) != 0 {
		t.Fatalf("where the copy ends: %q", ops)
	}
}

func df224Copy(t *testing.T, from, to string) {
	t.Helper()
	mustOK(t, filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), b, 0o644)
	}))
}

// Waiting: a reader at the end gets a change as soon as it is committed, and an empty page with the head when none comes.
func TestDF224Wait(t *testing.T) {
	s := df188Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	r := newDF224Reader(t, s)
	_, now := df224Ops(t, r, url.Values{"from": {"now"}})
	t0 := time.Now()
	ops, end := df224Ops(t, r, url.Values{"after": {now.Cursor}, "wait": {"1"}})
	if len(ops) != 0 || time.Since(t0) < 900*time.Millisecond || end.Cursor != now.Cursor {
		t.Fatalf("%q %+v after %s", ops, end, time.Since(t0))
	}
	lab := newDF203Lab(t, s)
	go func() {
		time.Sleep(100 * time.Millisecond)
		lab.want(200, "PUT", "/b/x", "x")
	}()
	t0 = time.Now()
	ops, _ = df224Ops(t, r, url.Values{"after": {now.Cursor}, "wait": {"5"}})
	if len(ops) != 1 || time.Since(t0) > 2*time.Second {
		t.Fatalf("%q after %s", ops, time.Since(t0))
	}
	// A narrow reader waits through changes it does not want.
	go func() {
		time.Sleep(50 * time.Millisecond)
		lab.want(200, "PUT", "/b/y", "y")
		time.Sleep(50 * time.Millisecond)
		lab.want(200, "PUT", "/b/z/1", "z")
	}()
	_, now = df224Ops(t, r, url.Values{"from": {"now"}})
	ops, _ = df224Ops(t, r, url.Values{"after": {now.Cursor}, "wait": {"5"}, "bucket": {"b"}, "prefix": {"z/"}})
	if len(ops) != 1 || !strings.HasPrefix(ops[0], "put b/z/1") {
		t.Fatalf("%q", ops)
	}
}

// Writers beside a reader that waits: every acknowledged write is read once, in the order in which it was acknowledged for its key.
func TestDF224Concurrent(t *testing.T) {
	s := df188Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	r := newDF224Reader(t, s)
	const writers, each = 4, 40
	acked := make([][]string, writers)
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			lab := newDF203Lab(t, s)
			for i := range each {
				key := fmt.Sprintf("w%d/%d", w, i%3)
				if i%5 == 4 {
					x := fmt.Sprint(i)
					res, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://b/" + key, Text: &x}}})
					if err != nil {
						t.Error(err)
						return
					}
					acked[w] = append(acked[w], key+" "+strings.Trim(res.Objects[0].ETag, `"`))
					continue
				}
				h := lab.want(200, "PUT", "/b/"+key, fmt.Sprint(w, " ", i))
				acked[w] = append(acked[w], key+" "+strings.Trim(h.Header().Get("ETag"), `"`))
			}
		})
	}
	c := newDF224Consumer(t)
	r.resync(c, nil)
	var seen []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		for c.events < writers*each {
			q := url.Values{"after": {c.cursor}, "limit": {"5"}, "wait": {"5"}}
			_, end, code := r.page(q, func(e *ChangeEvent) {
				c.apply(e)
				seen = append(seen, e.Key+" "+e.New.ETag)
			})
			if code != "" {
				t.Error(code)
				return
			}
			c.cursor = end.Cursor
		}
	}()
	wg.Wait()
	<-done
	r.same("end", c, nil)
	for w := range writers {
		var mine []string
		for _, x := range seen {
			if strings.HasPrefix(x, fmt.Sprintf("w%d/", w)) {
				mine = append(mine, x)
			}
		}
		if !slices.Equal(mine, acked[w]) {
			t.Fatalf("writer %d: read %q, acknowledged %q", w, mine, acked[w])
		}
	}
}

func FuzzDF224Cursor(f *testing.F) {
	f.Add(changeCursor{pos: changePos{seq: 1}}.String())
	f.Add(changeCursor{store: [16]byte{1}, epoch: [8]byte{2}, pos: changePos{off: 1 << 40, seq: 99, i: 3, crc: 7}}.String())
	f.Add("zc1.")
	f.Fuzz(func(t *testing.T, x string) {
		c, err := parseChangeCursor(x)
		if err == nil && c.String() != x {
			t.Fatalf("%q reads as %q", x, c.String())
		}
	})
}

// A backup that follows a bucket by its feed: what it holds is every object of the bucket, byte for byte, after a first copy from
// a snapshot, after small changes, when an object changes between the page and the fetch, and after a fold took the history its
// cursor needed (it starts over from a snapshot and fetches only what differs).
func TestDF224Mirror(t *testing.T) {
	df144Small(t, 2<<20)
	s := df188Open(t, t.TempDir())
	lab := newDF203Lab(t, s)
	signer := lab.signer
	ts := httptest.NewServer(lab.h)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: signer.region, Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}}
	for _, b := range []string{"p", "v"} {
		lab.want(200, "PUT", "/"+b, "")
	}
	lab.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	rng := rand.New(rand.NewPCG(224, 9))
	put := func(path string) {
		lab.want(200, "PUT", path, strings.Repeat(fmt.Sprint(rng.Uint64()), 1+rng.IntN(400)))
	}
	for _, b := range []string{"p", "v"} {
		for i := range 30 {
			put(fmt.Sprintf("/%s/k%02d", b, i))
		}
	}
	check := func(what, bucket string, m *changesMirror) {
		t.Helper()
		snap := newDF224Consumer(t)
		newDF224Reader(t, s).resync(snap, url.Values{"bucket": {bucket}})
		have := snap.b[bucket].cur
		if len(m.st.Objects) != len(have) || len(m.st.Pending) != 0 {
			t.Fatalf("%s: the backup has %d objects (%d pending), the bucket %d", what, len(m.st.Objects), len(m.st.Pending), len(have))
		}
		for k, o := range have {
			e := m.st.Objects[k]
			body := lab.want(200, "GET", "/"+bucket+"/"+k, "").Body.Bytes()
			b, err := os.ReadFile(filepath.Join(m.dir, "blobs", e.SHA256))
			if err != nil || e.Version != o.Version || e.ETag != o.ETag || !bytes.Equal(b, body) {
				t.Fatalf("%s: %s is %+v (%v), the bucket has %+v", what, k, e, err, o)
			}
		}
	}
	mirror := func(bucket string) *changesMirror {
		m := &changesMirror{dir: t.TempDir(), src: changesFrom(cfg), get: changesS3Get(cfg)}
		mustOK(t, m.load(bucket, ""))
		return m
	}
	for _, bucket := range []string{"p", "v"} {
		m := mirror(bucket)
		mustOK(t, m.run(context.Background(), 0, 0))
		check("first copy", bucket, m)
		if m.report.Resyncs != 1 || m.report.Fetched != 30 {
			t.Fatalf("first copy: %+v", m.report)
		}
		// Small changes, a removal, and a page whose object is replaced before it is fetched.
		put("/" + bucket + "/k03")
		put("/" + bucket + "/new")
		lab.want(204, "DELETE", "/"+bucket+"/k07", "")
		get := m.get
		raced := 0
		m.get = func(ctx context.Context, b, key string, want *ChangeObject, versioned bool) (io.ReadCloser, error) {
			if key == "new" && raced == 0 {
				raced++
				put("/" + bucket + "/new")
			}
			return get(ctx, b, key, want, versioned)
		}
		m.report = ChangesMirrorReport{}
		mustOK(t, m.run(context.Background(), 0, 1))
		if bucket == "p" && (len(m.st.Pending) != 1 || m.st.Pending[0] != "new") {
			t.Fatalf("pending: %q", m.st.Pending) // without versions the old one cannot be read any more
		}
		mustOK(t, m.run(context.Background(), 0, 0))
		check("changes", bucket, m)
		if want := map[string]int{"p": 2, "v": 3}[bucket]; m.report.Fetched != want || m.report.Removed != 1 || m.report.Resyncs != 0 {
			t.Fatalf("changes: %+v, want %d fetched", m.report, want)
		}
		// History the cursor needs is folded: the backup starts over and fetches what differs.
		through := m.st.Through
		for i := 0; ; i++ {
			put(fmt.Sprintf("/%s/k%02d", bucket, i%3))
			if _, err := s.maintainJournalSeal(1); err != nil {
				t.Fatal(err)
			}
			if st, _ := s.ChangesStatus(); st.Oldest > through+1 {
				break
			}
			if i > 200 {
				t.Fatal("nothing folded")
			}
		}
		m.report = ChangesMirrorReport{}
		mustOK(t, m.run(context.Background(), 0, 0))
		check("after the fold", bucket, m)
		if m.report.Resyncs != 1 || m.report.Fetched > 3 {
			t.Fatalf("after the fold: %+v", m.report)
		}
	}
}

// -changes-keep: folds leave at least that much of the newest journal whole, so a cursor within it stays good; without it they
// fold as before.
func TestDF224Keep(t *testing.T) {
	df144Small(t, 2<<20)
	for _, keep := range []int64{0, 24 << 10} {
		s := df188Open(t, t.TempDir())
		s.changesKeep.Store(keep)
		mustOK(t, s.CreateBucket("b"))
		lab := newDF203Lab(t, s)
		r := newDF224Reader(t, s)
		var cursors []ChangesEnd
		for i := range 600 {
			lab.want(200, "PUT", fmt.Sprintf("/b/k%d", i%4), fmt.Sprint(i))
			if i%20 == 19 {
				_, now := df224Ops(t, r, url.Values{"from": {"now"}})
				cursors = append(cursors, now)
				if _, err := s.maintainJournalSeal(1); err != nil {
					t.Fatal(err)
				}
			}
		}
		st, err := s.ChangesStatus()
		mustOK(t, err)
		if st.Folded == 0 || keep > 0 && st.Retained < keep || keep == 0 && st.Retained >= 24<<10 {
			t.Fatalf("keep %d: %+v", keep, st)
		}
		end, _ := s.journalEnd()
		for _, c := range cursors {
			p, _ := parseChangeCursor(c.Cursor)
			_, _, code := r.page(url.Values{"after": {c.Cursor}}, nil)
			if inside := end-p.pos.off <= keep; inside && code != "" || p.pos.seq < st.Oldest && code != "ChangesExpired" {
				t.Fatalf("keep %d: a cursor %d bytes from the end: %q (%+v)", keep, end-p.pos.off, code, st)
			}
		}
	}
}
