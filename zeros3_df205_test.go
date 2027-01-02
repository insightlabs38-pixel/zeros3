package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df205Open(t *testing.T, s *Store, o *owner, q ViewRequest) *ViewResult {
	t.Helper()
	r, err := s.ViewOpen(df205Req(q), o)
	mustOK(t, err)
	return r
}

func df205Req(q ViewRequest) ViewRequest {
	q.Version = viewVersion
	if q.View == "" {
		q.View = newUUIDv7()
	}
	return q
}

func df205Members(x *df179App) (ms []ViewMember) {
	for _, m := range x.members {
		ms = append(ms, ViewMember{Name: m.Name, Kind: m.Kind, ID: m.ID, Bucket: m.Bucket, Prefix: m.Prefix})
	}
	return ms
}

// df205All is everything a view shows: by path its ETag and bytes, read in batches, with the listing in pages.
func df205All(t *testing.T, c syncClientConfig, id string) map[string]string {
	t.Helper()
	c.Bucket = viewBucketPrefix + id
	l, err := listSourceObjects(c, "")
	mustOK(t, err)
	var reads []ViewRead
	for _, e := range l {
		reads = append(reads, ViewRead{e.Key, 0, e.Size})
	}
	out := map[string]string{}
	mustOK(t, viewReads(c, id, reads, func(i int, r ViewReadResult, b []byte) error {
		if r.Length != l[i].Size || r.Size != l[i].Size || strings.Trim(l[i].ETag, `"`) != r.ETag {
			t.Errorf("%s: %+v, listed %+v", l[i].Key, r, l[i])
		}
		out[l[i].Key] = r.ETag + " " + string(b)
		return nil
	}))
	return out
}

func df205Same(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	if !equalMaps(got, want) {
		t.Fatalf("%s: %d files, want %d, or other bytes", what, len(got), len(want))
	}
}

// One writer walks through all members, each write after the last was acknowledged. Every view must show a state between
// two of its writes, through S3 names and in one native request, and the same one at the end, when all heads are elsewhere.
func TestDF205OneCut(t *testing.T) {
	layer := volLayerBytes
	volLayerBytes = 256 << 10
	defer func() { volLayerBytes = layer }()
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	for i := range 50 { // enough for a catalog
		_, err := s.PutObject("b", fmt.Sprintf("app/x%02d", i), []byte{byte(i)}, "", nil)
		mustOK(t, err)
	}
	va, vb := df179Volume(t, s, 8<<20), df179Volume(t, s, 8<<20)
	a, b := df179Session(t, s, va).sess, df179Session(t, s, vb).sess
	w := df150New(t, s)
	df150Put(t, w, "n", make([]byte, 8))
	tree := df150Commit(t, w).Tree
	var stop atomic.Bool
	var wg sync.WaitGroup
	fail := func(err error) {
		if err != nil && !stop.Swap(true) {
			t.Error(err)
		}
	}
	step := func(n uint64) {
		p := binary.BigEndian.AppendUint64(nil, n)
		_, err := a.WriteAt(p, 5000)
		fail(err)
		_, err = b.WriteAt(p, 4090)
		fail(err)
		_, err = s.PutObject("b", "app/n", p, "", nil)
		fail(err)
		h, err := w.OpenFile("n", os.O_RDWR, 0)
		if err == nil {
			_, err = h.WriteAt(p, 0)
			err = errors.Join(err, h.Close())
		}
		if err == nil {
			_, err = w.Commit()
		}
		fail(err)
	}
	step(1)
	wg.Go(func() {
		for n := uint64(2); !stop.Load(); n++ {
			step(n)
		}
	})
	wg.Go(func() {
		rng := rand.New(rand.NewPCG(205, 1))
		for !stop.Load() {
			_, err := a.WriteAt(df150Bytes(rng, 60_000), 1<<20+rng.Int64N(6<<20))
			fail(err)
		}
	})
	ms := []ViewMember{{Name: "a", Kind: "volume", ID: va}, {Name: "docs", Kind: "snapshot", Bucket: "b", Prefix: "app"},
		{Name: "conf", Kind: "tree", ID: tree}, {Name: "b", Kind: "volume", ID: vb}}
	reads := []ViewRead{{"a.img", 5000, 8}, {"b.img", 4090, 8}, {"docs/n", 0, 8}, {"conf/n", 0, 8}, {"docs/none", 0, 8}}
	look := func(id string, s3 bool) (n [4]uint64) {
		t.Helper()
		if s3 {
			for i, q := range reads[:4] {
				r := df178Do(t, c, "GET", "/view-"+id+"/"+q.Path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.Offset, q.Offset+7)})
				if r.status != 206 || len(r.body) != 8 {
					t.Fatalf("%s: %d %s", q.Path, r.status, r.body)
				}
				n[i] = binary.BigEndian.Uint64(r.body)
			}
			return n
		}
		mustOK(t, viewReads(c, id, reads, func(i int, r ViewReadResult, b []byte) error {
			if i == 4 {
				if r.Error != "NoSuchKey" {
					t.Errorf("%+v", r)
				}
				return nil
			}
			n[i] = binary.BigEndian.Uint64(b)
			return nil
		}))
		return n
	}
	seen := map[string][4]uint64{}
	cuts := map[string]string{}
	for range 40 {
		r := df205Open(t, s, nil, ViewRequest{Members: ms})
		n := look(r.View, false)
		if n[0] < n[1] || n[1] < n[2] || n[2] < n[3] || n[0] > n[3]+1 {
			t.Fatalf("a state that never was: %v", n)
		}
		if r.Cut == "" || cuts[r.Cut] != "" {
			t.Fatalf("cut %q again, though the writer went on", r.Cut)
		}
		seen[r.View], cuts[r.Cut] = n, r.View
	}
	stop.Store(true)
	wg.Wait()
	step(1 << 40)
	for _, d := range []*VolumeSession{a, b} {
		_, _, err := d.Publish()
		mustOK(t, err)
	}
	for _, v := range []string{va, vb} {
		_, err := s.VolumeRetain(v, 1)
		mustOK(t, err)
	}
	_, err := s.FileTreeRetain(tree, 1)
	mustOK(t, err)
	err = df205Maintain(s)
	mustOK(t, err)
	for id, n := range seen {
		if got, s3 := look(id, false), look(id, true); got != n || s3 != n {
			t.Fatalf("view %s was %v, is %v and %v", id, n, got, s3)
		}
		mustOK(t, s.ViewEnd(id, nil))
	}
	// Nothing is left: the writers remove their checkpoints, the snapshots went with the views.
	step(1<<40 + 1)
	for _, d := range []*VolumeSession{a, b} {
		_, _, err := d.Publish()
		mustOK(t, err)
	}
	for _, v := range []string{va, vb} {
		df205Wait(t, "the checkpoints of the views go", func() bool { g, err := s.VolumeGenerations(v); return err == nil && len(g) <= 3 })
	}
	if l, err := os.ReadDir(filepath.Join(s.root, "snapshots")); err != nil || len(l) != 0 {
		t.Errorf("%d snapshots stay: %v", len(l), err)
	}
	if _, err := os.Lstat(filepath.Join(s.root, viewsDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("files of views stay: %v", err)
	}
	df145Verify(t, s)
}

// The names of a view against a bucket that holds the same files: both answer alike to lists, HEAD, GET, ranges and conditions.
func TestDF205Names(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	mustOK(t, s.CreateBucket("real"))
	mustOK(t, s.CreateBucket("src"))
	rng := rand.New(rand.NewPCG(205, 2))
	files := map[string][]byte{}
	put := func(bucket, key, name string, b []byte) {
		files[name] = b
		for _, x := range [][2]string{{bucket, key}, {"real", name}} {
			if x[0] == "" {
				continue
			}
			_, err := s.PutObject(x[0], x[1], b, "text/q", map[string]string{"m": "1"})
			mustOK(t, err)
		}
	}
	names := []string{"a", "a.b", "a-b", "b/x", "b/y/z", "b/y0", "b.c/d", "b0", "c/ä €", "c/&<>", "empty", "z/z/z", "b/", "b//q"}
	for i, n := range names {
		put("src", "p/"+n, "docs/"+n, df150Bytes(rng, []int{70, 100, 0, 90_000}[i%4]))
	}
	for i := range 60 {
		put("src", fmt.Sprintf("p/many/%d/%02d", i%4, i), fmt.Sprintf("docs/many/%d/%02d", i%4, i), []byte{byte(i)})
	}
	put("src", "few/a/1", "docs-few/a/1", []byte("1"))
	put("src", "few/b", "docs-few/b", []byte("22"))
	w := df150New(t, s)
	for i, n := range []string{"a", "a.b", "a-b/c", "a/b", "m/n"} {
		if n == "a" {
			n = "a0"
		}
		b := df150Bytes(rng, 10+i*40_000)
		mustOK(t, w.MkdirAll(filepath.Dir(n), 0o755))
		df150Put(t, w, n, b)
		put("", "", "docs.t/"+n, b)
	}
	mustOK(t, w.Mkdir("hollow", 0o755))
	tree := df150Commit(t, w).Tree
	vol := df179Volume(t, s, 5<<20)
	vw, err := s.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	img := make([]byte, 5<<20)
	copy(img[1<<20+77:], df150Bytes(rng, 200_000))
	_, err = vw.WriteAt(img[1<<20+77:][:200_000], 1<<20+77)
	mustOK(t, err)
	_, err = vw.Commit()
	mustOK(t, err)
	mustOK(t, vw.Close())
	put("", "", "docs.img", img)
	v := df205Open(t, s, nil, ViewRequest{Members: []ViewMember{{Name: "docs.t", Kind: "tree", ID: tree}, {Name: "docs", Kind: "volume", ID: vol},
		{Name: "docs-few", Kind: "snapshot", Bucket: "src", Prefix: "few"}}[0:1]})
	mustOK(t, s.ViewEnd(v.View, nil))
	// A volume and a snapshot cannot have one name; docs.img is that of a volume called docs, so the big snapshot has a view beside it.
	for _, x := range []struct {
		ms   []ViewMember
		drop string
	}{
		{[]ViewMember{{Name: "docs.t", Kind: "tree", ID: tree}, {Name: "docs", Kind: "snapshot", Bucket: "src", Prefix: "p"}, {Name: "docs-few", Kind: "snapshot", Bucket: "src", Prefix: "few"}}, "docs.img"},
		{[]ViewMember{{Name: "docs", Kind: "volume", ID: vol}, {Name: "docs-few", Kind: "snapshot", Bucket: "src", Prefix: "few"}, {Name: "docs.t", Kind: "tree", ID: tree}}, "docs/"},
	} {
		for name, b := range files {
			if strings.HasPrefix(name, x.drop) {
				mustOK(t, s.DeleteObject("real", name))
			} else if df205Lacks(s, "real", name) {
				_, err := s.PutObject("real", name, b, "text/q", map[string]string{"m": "1"})
				mustOK(t, err)
			}
		}
		v := df205Open(t, s, nil, ViewRequest{Members: x.ms})
		at := "/" + v.Bucket
		list := func(bucket, q string) string {
			r := df178Do(t, c, "GET", bucket+"?"+q, nil, nil)
			if r.status != 200 {
				t.Fatalf("list %s: %d %s", q, r.status, r.body)
			}
			return df178Vary.ReplaceAllString(string(r.body), "")
		}
		for _, prefix := range []string{"", "d", "docs", "docs/", "docs/b", "docs/b/", "docs/b/y", "docs/many", "docs/many/2", "docs-", "docs.", "docs.t/a", "docs.t/a/", "docs.i", "docs.img", "docs.imgx", "e", "zz"} {
			for _, delim := range []string{"", "/", ".", "s", "many/"} {
				for _, most := range []string{"1000", "7", "1", "0"} {
					for _, start := range []string{"", "docs/b/", "docs/many/1/9", "docs-few/b", "docs.im"} {
						if start != "" && most == "1" {
							continue
						}
						token := ""
						for pages := 0; ; pages++ {
							if pages > 200 {
								t.Fatalf("prefix %q delimiter %q most %s after %q: no end, at %q", prefix, delim, most, start, token)
							}
							q := url.Values{"list-type": {"2"}, "prefix": {prefix}, "delimiter": {delim}, "max-keys": {most}, "encoding-type": {"url"}}
							if start != "" {
								q.Set("start-after", start)
							}
							if token != "" {
								q.Set("continuation-token", token)
							}
							x := strings.ReplaceAll(q.Encode(), "+", "%20")
							want := list("/real", x)
							if got := list(at, x); got != want {
								t.Fatalf("prefix %q delimiter %q most %s after %q token %q:\n%s\nwant\n%s", prefix, delim, most, start, token, got, want)
							}
							_, rest, ok := strings.Cut(want, "<NextContinuationToken>")
							if !ok {
								break
							}
							token, _, _ = strings.Cut(rest, "<")
						}
					}
				}
			}
		}
		for name, b := range files {
			p := (&url.URL{Path: "/" + name}).EscapedPath()
			for _, rg := range []string{"", "bytes=0-7", "bytes=-9", fmt.Sprintf("bytes=%d-%d", len(b)/3, len(b)/2), fmt.Sprintf("bytes=%d-", len(b))} {
				h := map[string]string{}
				if rg != "" {
					h["Range"] = rg
				}
				for _, m := range []string{"GET", "HEAD"} {
					got, want := df178Do(t, c, m, at+p, nil, h), df178Do(t, c, m, "/real"+p, nil, h)
					if got.status != want.status || want.status < 300 && !bytes.Equal(got.body, want.body) ||
						want.status < 400 && got.h.Get("Content-Length") != want.h.Get("Content-Length") || got.h.Get("Content-Range") != want.h.Get("Content-Range") {
						t.Fatalf("%s %s %q: %d %v, a bucket says %d %v", m, name, rg, got.status, got.h, want.status, want.h)
					}
					if object := strings.HasPrefix(name, "docs/") || strings.HasPrefix(name, "docs-few/"); object && want.status < 300 &&
						(got.h.Get("X-Amz-Meta-M") != "1" || got.h.Get("Content-Type") != "text/q" || got.h.Get("Etag") != want.h.Get("Etag")) || got.h.Get(viewCutHeader) != v.Cut {
						t.Fatalf("%s: %v", name, got.h)
					}
				}
			}
			r := df178Do(t, c, "HEAD", at+p, nil, nil)
			if r.status != 200 {
				continue
			}
			for h, want := range map[string]int{"If-Match": 200, "If-None-Match": 304} {
				if got := df178Do(t, c, "GET", at+p, nil, map[string]string{h: r.h.Get("Etag")}).status; got != want {
					t.Errorf("%s %s: %d", name, h, got)
				}
			}
			if got := df178Do(t, c, "GET", at+p, nil, map[string]string{"If-Match": `"x"`}).status; got != 412 {
				t.Errorf("%s with another ETag: %d", name, got)
			}
		}
		for path, want := range map[string]int{"/docs.t": 404, "/docs.t/": 404, "/docs.t/hollow": 404, "/docs.t//a0": 404, "/docs.img/x": 404, "/nobody/a": 404, "?uploads": 501, "?location": 200, "/docs-few/b?versionId=x": 400} {
			if got := df178Do(t, c, "GET", at+path, nil, nil); got.status != want {
				t.Errorf("GET %s: %d %s", path, got.status, got.body)
			}
		}
		for _, x := range [][2]string{{"PUT", "/docs/a"}, {"DELETE", "/docs-few/b"}, {"POST", "/a?uploads"}, {"PUT", ""}, {"DELETE", ""}, {"POST", "?delete"}} {
			if got := df178Do(t, c, x[0], at+x[1], nil, nil); got.status != 403 {
				t.Errorf("%s %s: %d %s", x[0], x[1], got.status, got.body)
			}
		}
		if b := df178Do(t, c, "GET", "/", nil, nil).body; bytes.Contains(b, []byte("view-")) {
			t.Errorf("ListBuckets names a view: %s", b)
		}
		ends := []ViewRead{{"docs-few/b", 1, 100}, {"docs-few/b", 2, 9}, {"docs-few/b", 1 << 40, 9}, {"docs-few/b", 0, 0}, {"docs.t/a.b", 40_000, 4096}}
		mustOK(t, viewReads(c, v.View, ends, func(i int, r ViewReadResult, b []byte) error {
			want := files[ends[i].Path]
			size := int64(len(want))
			if want = want[min(ends[i].Offset, size):]; int64(len(want)) > ends[i].Length {
				want = want[:ends[i].Length]
			}
			if r.Size != size || !bytes.Equal(b, want) {
				t.Errorf("%+v: %+v and %d bytes, want %d", ends[i], r, len(b), len(want))
			}
			return nil
		}))
		var e ViewExtents
		if v.Members[0].Kind == "volume" {
			mustOK(t, viewSend(c, "GET", zeros3ViewExtentsPath+"?view="+v.View+"&path=docs.img&offset=1200000", nil, &e))
			if len(e.Extents) != 1 || e.Extents[0] != [2]int64{1_200_000, 1<<20 + 77 + 200_000 - 1_200_000 + 4096 - (1<<20+77+200_000)%4096} || e.Size != 5<<20 {
				t.Errorf("%+v", e)
			}
		}
		mustOK(t, s.ViewEnd(v.View, nil))
		if got := df178Do(t, c, "GET", at+"/docs-few/b", nil, nil); got.status != 404 || !bytes.Contains(got.body, []byte("NoSuchBucket")) {
			t.Errorf("after its end: %d %s", got.status, got.body)
		}
	}
	for _, q := range []ViewReads{{}, {[]ViewRead{{"a", -1, 1}}}, {[]ViewRead{{"a", 0, -1}}}, {[]ViewRead{{"a", 1 << 62, 1 << 62}}}, {make([]ViewRead, viewMaxReads+1)}} {
		v := df205Open(t, s, nil, ViewRequest{Members: []ViewMember{{Name: "t", Kind: "tree", ID: tree}}})
		b, _ := json.Marshal(q)
		if r := df178Do(t, c, "POST", zeros3ViewReadPath+"?view="+v.View, b, nil); r.status != 400 {
			t.Errorf("%d reads: %d", len(q.Reads), r.status)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
}

func df205Lacks(s *Store, bucket, key string) bool {
	_, _, err := s.HeadObject(bucket, key)
	return err != nil
}

// df205Maintain is one online pass of maintenance that collects and repacks.
func df205Maintain(s *Store) error {
	_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
	return err
}

// df205Idle waits until no request uses a view: a client has all of an answer a little before the handler lets go, and a view that ends in between is dropped by the handler, not by who ends it.
func df205Idle(t *testing.T, s *Store, id string) {
	t.Helper()
	w := &s.views
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(time.Millisecond) {
		w.mu.Lock()
		x := w.find(id, nil)
		n := -1
		if x != nil {
			n = x.uses
		}
		w.mu.Unlock()
		if n == 0 {
			return
		}
		if n < 0 || time.Now().After(end) {
			t.Fatalf("view %s has %d uses", id, n)
		}
	}
}

func df205Snaps(t *testing.T, s *Store) (out []string) {
	t.Helper()
	l, err := os.ReadDir(filepath.Join(s.root, "snapshots"))
	mustOK(t, err)
	for _, e := range l {
		out = append(out, strings.TrimSuffix(e.Name(), ".snap"))
	}
	return out
}

// How views begin, share and end, and what they keep meanwhile.
func TestDF205Life(t *testing.T) {
	least, retry := viewMinTTL, viewRetry
	viewMinTTL, viewRetry = time.Second, 30*time.Millisecond
	defer func() { viewMinTTL, viewRetry = least, retry }()
	rng := rand.New(rand.NewPCG(205, 3))
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	x := df179Make(t, s, rng)
	ms := df205Members(x)
	refused := func(want error, q ViewRequest) {
		t.Helper()
		if _, err := s.ViewOpen(df205Req(q), nil); !errors.Is(err, want) {
			t.Fatalf("%v, want %v", err, want)
		}
	}

	q := df205Req(ViewRequest{Members: ms})
	a := df205Open(t, s, nil, q)
	want := df205All(t, c, a.View)
	if len(want) < 45 || a.Members[1].Files < 40 || len(df205Snaps(t, s)) != 1 {
		t.Fatalf("%d files, %+v", len(want), a)
	}
	// The same request again is the same view; another one under its ID is refused.
	if r := df205Open(t, s, nil, q); !r.Present || r.Cut != a.Cut || len(s.Views(nil)) != 1 {
		t.Fatalf("%+v", r)
	}
	other := q
	other.Members = ms[:1]
	refused(errVolumeConflict, other)
	// What was not touched is not stored again.
	b := df205Open(t, s, nil, ViewRequest{Members: ms})
	if b.Cut != a.Cut || b.Shared || len(df205Snaps(t, s)) != 1 {
		t.Fatalf("%+v\n%+v", a, b)
	}
	x.step(t, rng)
	now := df205Open(t, s, nil, ViewRequest{Members: ms})
	young := df205Open(t, s, nil, ViewRequest{Members: ms, MaxAge: 3600})
	from := df205Open(t, s, nil, ViewRequest{From: a.View})
	if now.Cut == a.Cut || !young.Shared || young.Cut != now.Cut || !from.Shared || from.Cut != a.Cut || !from.At.Equal(a.At) || len(df205Snaps(t, s)) != 2 {
		t.Fatalf("%+v\n%+v\n%+v", now, young, from)
	}

	// Nothing takes a member away, neither one by one nor as the whole.
	step := func() {
		x.step(t, rng)
		_, err := s.VolumeRetain(x.vol, 1)
		mustOK(t, err)
		_, err = s.FileTreeRetain(x.tree, 1)
		mustOK(t, err)
	}
	step()
	for i, m := range a.Members {
		var err error
		switch i {
		case 0:
			err = s.VolumeDeleteGeneration(m.ID, m.Generation)
		case 1:
			err = s.deleteSnapshot(m.ID)
		case 2:
			err = s.FileTreeDeleteGeneration(m.ID, m.Generation)
		}
		if !errors.Is(err, errVolumeBusy) && !errors.Is(err, errSnapshotBusy) {
			t.Fatalf("%s was deleted: %v", m.Name, err)
		}
	}
	if err := s.VolumeDelete(x.vol); !errors.Is(err, errVolumeBusy) {
		t.Fatal(err)
	}
	for _, k := range slices.Sorted(maps205(want)) {
		if rest, ok := strings.CutPrefix(k, "docs/"); ok {
			mustOK(t, s.DeleteObject("b", "app/"+rest))
		}
	}
	err := df205Maintain(s)
	mustOK(t, err)
	df205Same(t, "after the heads went on", df205All(t, c, a.View), want)

	// Fixed members, by what the record says.
	keep := a.Members
	again := df205Open(t, s, nil, ViewRequest{Members: []ViewMember{{Name: "disk", Kind: "volume", ID: keep[0].ID, Generation: keep[0].Generation, Commitment: keep[0].Commitment},
		{Name: "docs", Kind: "snapshot", ID: keep[1].ID, Commitment: keep[1].Commitment}, {Name: "conf", Kind: "tree", ID: keep[2].ID, Generation: keep[2].Generation}}, Cut: a.Cut})
	df205Same(t, "by its record", df205All(t, c, again.View), want)
	refused(errVolumeConflict, ViewRequest{Members: ms, Cut: a.Cut})
	refused(errVolumeConflict, ViewRequest{Members: []ViewMember{{Name: "conf", Kind: "tree", ID: keep[2].ID, Generation: keep[2].Generation, Commitment: keep[0].Commitment}}})
	refused(errVolumeArgument, ViewRequest{Members: []ViewMember{{Name: "conf", Kind: "tree", ID: keep[2].ID, Commitment: keep[2].Commitment}}})
	refused(errNoSuchView, ViewRequest{From: newUUIDv7()})
	refused(errNoSuchBucket, ViewRequest{Members: []ViewMember{ms[0], {Name: "x", Kind: "snapshot", Bucket: "none"}}})
	refused(errNoSuchSnapshot, ViewRequest{Members: []ViewMember{{Name: "x", Kind: "snapshot", ID: newUUIDv7()}}})
	refused(errNoSuchFileTree, ViewRequest{Members: []ViewMember{{Name: "x", Kind: "tree", ID: keep[2].ID, Generation: 999}}})
	refused(errNoSuchVolume, ViewRequest{Members: []ViewMember{ms[1], {Name: "x", Kind: "volume", ID: newUUIDv7()}}})
	for _, q := range []ViewRequest{{}, {Members: ms, From: a.View}, {Members: ms, TTL: 1 << 20}, {Members: ms, TTL: -1}, {Members: append(slices.Clone(ms), ms[0])}, {Members: ms, Generation: 1},
		{Members: []ViewMember{{Name: "x.img", Kind: "tree", ID: x.tree}}}, {Members: []ViewMember{{Name: "a/b", Kind: "tree", ID: x.tree}}}, {Members: []ViewMember{{Name: "x", Kind: "bucket", ID: x.tree}}}} {
		refused(errVolumeArgument, q)
	}
	if n := len(df205Snaps(t, s)); n != 2 {
		t.Fatalf("refused requests left something: %d snapshots", n)
	}

	// The snapshot goes with the last view that shows it.
	snap := keep[1].ID
	for _, v := range []*ViewResult{a, b, from} {
		mustOK(t, s.ViewEnd(v.View, nil))
		if !slices.Contains(df205Snaps(t, s), snap) {
			t.Fatal("another view still reads it")
		}
	}
	df205Same(t, "the last one", df205All(t, c, again.View), want)
	if err := s.ViewEnd(a.View, nil); !errors.Is(err, errNoSuchView) {
		t.Fatal(err)
	}
	mustOK(t, s.ViewEnd(again.View, nil))

	// A capture shows what it did when it was taken, and prune leaves it while it is read.
	cp := df179Take(t, s, "", x.members...)
	v := df205Open(t, s, nil, ViewRequest{Capture: cp.Series})
	w2 := df205Open(t, s, nil, ViewRequest{Capture: cp.Series, Generation: 1, Cut: v.Cut})
	state := df205All(t, c, v.View)
	x.step(t, rng)
	df179Take(t, s, cp.Series)
	if p, err := s.CapturePrune(cp.Series, 1); err != nil || p.Kept != 1 {
		t.Fatalf("%+v %v", p, err)
	}
	df205Same(t, "a capture", df205All(t, c, w2.View), state)
	mustOK(t, s.ViewEnd(v.View, nil))
	mustOK(t, s.ViewEnd(w2.View, nil))
	if p, err := s.CapturePrune(cp.Series, 1); err != nil || p.Captures != 1 || p.Snapshots != 1 {
		t.Fatalf("%+v %v", p, err)
	}
	refused(errNoSuchFileTree, ViewRequest{Capture: cp.Series, Generation: 1})
	last, err := s.CaptureAt(cp.Series, 0, false)
	mustOK(t, err)
	lost := last.Members[1].ID // its place is taken by something else
	mustOK(t, s.deleteSnapshot(lost))
	refused(errNoSuchSnapshot, ViewRequest{Capture: cp.Series})
	_, err = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: lost, CreatedAt: time.Now().UTC(), SourceBucket: "b"}, s.publishSnapshotData)
	mustOK(t, err)
	refused(errVolumeConflict, ViewRequest{Capture: cp.Series})

	// Time. A view that is used stays, one that is not goes with what was made for it, but not under a reader.
	mustOK(t, s.ViewEnd(now.View, nil))
	mustOK(t, s.ViewEnd(young.View, nil))
	df205Wait(t, "views end", func() bool { return len(s.Views(nil)) == 0 })
	x.step(t, rng)
	had := len(df205Snaps(t, s))
	short, used, held := df205Open(t, s, nil, ViewRequest{Members: ms[1:2], TTL: 1}), df205Open(t, s, nil, ViewRequest{Members: ms, TTL: 1}), df205Open(t, s, nil, ViewRequest{Members: ms, TTL: 1})
	reading, done, err := s.views.use(held.View, nil)
	mustOK(t, err)
	for range 8 {
		time.Sleep(300 * time.Millisecond)
		if r := df178Do(t, c, "HEAD", "/"+used.Bucket, nil, nil); r.status != 200 {
			t.Fatal("a view in use ended")
		}
	}
	if s.views.has(short.View, nil) || !s.views.has(held.View, nil) {
		t.Fatal("the one that nobody named stays, or the one in use went")
	}
	df205Wait(t, "the file says that it goes on", func() bool {
		var l viewLease
		b, err := os.ReadFile(s.viewPath(used.View))
		return err == nil && json.Unmarshal(b, &l) == nil && l.Record.Expires.After(time.Now().Add(500*time.Millisecond))
	})
	mustOK(t, s.ViewEnd(used.View, nil))
	if n := len(df205Snaps(t, s)); n != had+1 {
		t.Fatalf("%d snapshots, had %d", n, had)
	}
	df205Wait(t, "the view is over", func() bool { _, err := os.Lstat(s.viewPath(used.View)); return err != nil })
	before := df205All(t, c, held.View)
	mustOK(t, s.ViewEnd(held.View, nil))
	if s.views.has(held.View, nil) {
		t.Fatal("found after its end")
	}
	for p := range before { // its reader goes on to the end
		f, err := reading.file(p)
		mustOK(t, err)
		r, err := f.reader(s)
		mustOK(t, err)
		b := make([]byte, f.e.size)
		if n, _ := r.ReadAt(b, 0); int64(n) != f.e.size {
			t.Fatalf("%s: %d bytes of %d", p, n, f.e.size)
		}
	}
	if !slices.Contains(df205Snaps(t, s), held.Members[1].ID) {
		t.Fatal("the snapshot went under a reader")
	}
	export := s.snapPin(held.Members[1].ID) // something else reads the snapshot at the end
	done()
	time.Sleep(3 * viewRetry)
	if n := len(df205Snaps(t, s)); n != had+1 {
		t.Fatalf("%d snapshots, had %d", n, had)
	}
	export()
	df205Wait(t, "the snapshot goes later", func() bool { return len(df205Snaps(t, s)) == had })
	df205Wait(t, "no files", func() bool { _, err := os.Lstat(filepath.Join(s.root, viewsDir)); return err != nil })
	if n := len(s.vols.readers) + len(s.snapPins); n != 0 {
		t.Errorf("%d pins stay: %v %v", n, s.vols.readers, s.snapPins)
	}
	df145Verify(t, s)
}

// A volume that somebody has open but has not written since its last checkpoint: the view keeps that one.
func TestDF205IdleWriter(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	vol := df179Volume(t, s, 1<<20)
	d := df179Session(t, s, vol).sess
	for _, publish := range []bool{false, true} {
		_, err := d.WriteAt([]byte("first\x00"), 100)
		mustOK(t, err)
		ms := []ViewMember{{Name: "v", Kind: "volume", ID: vol}}
		if publish {
			_, _, err = d.Publish()
			mustOK(t, err)
		} else {
			mustOK(t, s.ViewEnd(df205Open(t, s, nil, ViewRequest{Members: ms}).View, nil)) // makes a checkpoint
		}
		v := df205Open(t, s, nil, ViewRequest{Members: ms})
		for i := range 3 { // before anything is read
			_, err := d.WriteAt(fmt.Appendf(nil, "later%d", i), 100)
			mustOK(t, err)
			_, _, err = d.Publish()
			mustOK(t, err)
		}
		_, err = s.VolumeRetain(vol, 1)
		mustOK(t, err)
		d.clean()
		for _, b := range df205All(t, c, v.View) {
			if _, b, _ := strings.Cut(b, " "); len(b) != 1<<20 || b[100:106] != "first\x00" {
				t.Fatalf("%q", b[100:106])
			}
		}
		if g, err := s.VolumeGenerations(vol); err != nil || len(g) != 2 {
			t.Fatalf("%v generations: %v", g, err)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
}

// The snapshot of a large prefix stays for a while, serves the next views, which then cost what changed, and goes.
func TestDF205Linger(t *testing.T) {
	linger, least := viewLinger, viewLingerMin
	viewLinger, viewLingerMin = 300*time.Millisecond, 100
	defer func() { viewLinger, viewLingerMin = linger, least }()
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	put := func(i, n int) {
		_, err := s.PutObject("b", fmt.Sprintf("p/%03d", i), fmt.Appendf(nil, "%d-%d", i, n), "", nil)
		mustOK(t, err)
	}
	for i := range 300 {
		put(i, 0)
	}
	ms := []ViewMember{{Name: "d", Kind: "snapshot", Bucket: "b", Prefix: "p"}}
	open := func() (*ViewResult, map[string]string) {
		v := df205Open(t, s, nil, ViewRequest{Members: ms})
		return v, df205All(t, c, v.View)
	}
	a, was := open()
	mustOK(t, s.ViewEnd(a.View, nil))
	if n := len(df205Snaps(t, s)); n != 1 || len(s.Views(nil)) != 0 {
		t.Fatalf("%d snapshots", n)
	}
	b, now := open()
	if b.Cut != a.Cut || !equalMaps(was, now) || len(df205Snaps(t, s)) != 1 {
		t.Fatal("the same content was stored again")
	}
	df205Wait(t, "the first is over", func() bool {
		l, err := os.ReadDir(filepath.Join(s.root, viewsDir))
		return err == nil && len(l) == 1
	})
	df205Same(t, "taken over", df205All(t, c, b.View), was)
	mustOK(t, s.ViewEnd(b.View, nil))
	put(7, 1)
	base := s.snapScopes.by[nsKey("b", "p/")].base
	if done, ok := s.snapBase(base); !ok {
		t.Fatal("no base is left")
	} else {
		done()
	}
	// A view that fails after it has looked must not lose what the scope's log knew.
	if _, err := s.ViewOpen(df205Req(ViewRequest{Members: append(slices.Clone(ms), ViewMember{Name: "none", Kind: "snapshot", Bucket: "none"})}), nil); !errors.Is(err, errNoSuchBucket) {
		t.Fatal(err)
	}
	d, next := open()
	if d.Cut == a.Cut || next["d/007"] == was["d/007"] || len(next) != 300 {
		t.Fatal("the change is not in it")
	}
	mustOK(t, s.ViewEnd(d.View, nil))
	df205Wait(t, "all go", func() bool {
		_, err := os.Lstat(filepath.Join(s.root, viewsDir))
		return err != nil && len(df205Snaps(t, s)) == 0
	})
	// A crash, or a stop, before it went: the next open removes it.
	e, _ := open()
	mustOK(t, s.ViewEnd(e.View, nil))
	mustOK(t, s.Close())
	s = OpenStoreT(t, s.root)
	if len(df205Snaps(t, s)) != 0 || len(s.views.ending) != 0 {
		t.Fatal("it stays")
	}
	df145Verify(t, s)
}

func maps205(m map[string]string) func(func(string) bool) {
	return func(y func(string) bool) {
		for k := range m {
			if !y(k) {
				return
			}
		}
	}
}

func df205Wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("not in time: %s", what)
}

// Views outlive the process, on the stopped store, too. A crash at any step leaves a whole view or nothing.
func TestDF205Restart(t *testing.T) {
	rng := rand.New(rand.NewPCG(205, 4))
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df179Make(t, s, rng)
	ms := df205Members(x)
	v := df205Open(t, s, nil, ViewRequest{Members: ms})
	want := df205All(t, df145Serve(t, s), v.View)
	mustOK(t, s.Close())

	// Commands on the stopped store.
	s = OpenStoreT(t, dir)
	x.s = s
	x.step(t, rng)
	x.step(t, rng)
	for _, k := range []*rootKind{volumeKind, fileTreeKind} {
		id := map[*rootKind]string{volumeKind: x.vol, fileTreeKind: x.tree}[k]
		if n, err := s.rootGenerations(k, id); err != nil || len(n) < 3 {
			t.Fatal(n, err)
		}
		retain := s.VolumeRetain
		if k == fileTreeKind {
			retain = s.FileTreeRetain
		}
		_, err := retain(id, 1)
		mustOK(t, err)
		if n, err := s.rootGenerations(k, id); err != nil || len(n) != 2 {
			t.Fatalf("%v generations, want the head and the view's: %v", n, err)
		}
	}
	if s.views.m[v.View].timer != nil {
		t.Fatal("the time runs in a command")
	}
	mustOK(t, s.Close())
	_, err := gcCollect(dir, true)
	mustOK(t, err)
	s = df163Open(t, dir)
	c := df145Serve(t, s)
	df205Same(t, "after a restart", df205All(t, c, v.View), want)
	if r, err := s.ViewRenew(v.View, nil); err != nil || r.Cut != v.Cut || !r.At.Equal(v.At) {
		t.Fatalf("%+v %v", r, err)
	}
	df205Idle(t, s, v.View)
	mustOK(t, s.ViewEnd(v.View, nil))
	if n := df205Snaps(t, s); len(n) != 0 {
		t.Fatal(n)
	}
	mustOK(t, s.Close())

	// Crashes.
	crash := errors.New("crash")
	cut := func(s *Store, point string, fn func() error) (cut bool) {
		defer func() {
			testHook = nil
			if r := recover(); r != nil {
				if cut = true; r != crash {
					panic(r)
				}
			}
		}()
		testHook = func(p string) {
			if p == point {
				panic(crash)
			}
		}
		mustOK(t, fn())
		return false
	}
	for i, p := range []string{hookViewNamed, hookSnapCatalogNodes, hookViewMade, hookViewRecorded, hookViewEnding, hookViewDropped} {
		at := filepath.Join(t.TempDir(), "s")
		mustOK(t, os.CopyFS(at, os.DirFS(dir)))
		s := OpenStoreT(t, at)
		q := df205Req(ViewRequest{Members: ms})
		if !cut(s, p, func() error {
			if _, err := s.ViewOpen(q, nil); err != nil {
				return err
			}
			return s.ViewEnd(q.View, nil)
		}) {
			t.Fatalf("%s was not reached", p)
		}
		s = OpenStoreT(t, at)
		if whole := p == hookViewRecorded; whole != s.views.has(q.View, nil) || whole != (len(df205Snaps(t, s)) == 1) {
			t.Fatalf("%s: views %v, snapshots %v", p, s.Views(nil), df205Snaps(t, s))
		} else if whole {
			df205All(t, df145Serve(t, s), q.View)
			df205Idle(t, s, q.View)
			mustOK(t, s.ViewEnd(q.View, nil))
		}
		if l, err := os.ReadDir(filepath.Join(at, viewsDir)); err == nil || len(s.vols.readers)+len(s.snapPins) > 0 {
			t.Fatalf("%s: %v stays, or a pin", p, l)
		}
		if i == 0 {
			df145Verify(t, s)
		}
		mustOK(t, s.Close())
	}

	// Files that are over, of a member that is gone, or of a later build.
	s = OpenStoreT(t, dir)
	a, b, d := df205Open(t, s, nil, ViewRequest{Members: ms}), df205Open(t, s, nil, ViewRequest{Members: ms[2:]}), df205Open(t, s, nil, ViewRequest{Members: ms[:1]})
	mustOK(t, s.Close())
	edit := func(id string, fn func(l map[string]any)) {
		p := filepath.Join(dir, viewsDir, id+".json")
		raw, err := os.ReadFile(p)
		mustOK(t, err)
		var l map[string]any
		mustOK(t, json.Unmarshal(raw, &l))
		fn(l)
		raw, _ = json.Marshal(l)
		mustOK(t, os.WriteFile(p, raw, 0o644))
	}
	edit(a.View, func(l map[string]any) { l["record"].(map[string]any)["expires"] = time.Now().Add(-time.Second) })
	edit(b.View, func(l map[string]any) {
		l["record"].(map[string]any)["members"].([]any)[0].(map[string]any)["generation"] = 99
	})
	edit(d.View, func(l map[string]any) { l["version"] = viewSelectVersion + 1 })
	s = OpenStoreT(t, dir)
	l, err := os.ReadDir(filepath.Join(dir, viewsDir))
	if err != nil || len(l) != 1 || l[0].Name() != d.View+".json" || len(s.Views(nil)) != 0 || len(df205Snaps(t, s)) != 0 || len(s.vols.readers) != 0 {
		t.Fatalf("%v %v %v %v", l, s.Views(nil), df205Snaps(t, s), s.vols.readers)
	}
	df145Verify(t, s)
}

// An owner's address sees that owner's views and roots only, and one owner cannot use up all views.
func TestDF205Owners(t *testing.T) {
	rng := rand.New(rand.NewPCG(205, 5))
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	at := map[string]syncClientConfig{}
	members := map[string][]ViewMember{}
	views := map[string]ViewResult{}
	for _, o := range []string{"alpha", "beta"} {
		_, roots := df184Owner(t, s, rng, o, []byte("same"))
		x := c
		x.Endpoint += zeros3OwnerPrefix + o
		at[o] = x
		id := func(i int) string { _, id, _ := strings.Cut(roots[i], ":"); return id }
		members[o] = []ViewMember{{Name: "docs", Kind: "snapshot", Bucket: o + "-docs"}, {Name: "disk", Kind: "volume", ID: id(2)}, {Name: "conf", Kind: "tree", ID: id(3)}, {Name: "old", Kind: "snapshot", ID: id(4)}}
		var r ViewResult
		mustOK(t, viewCall(x, "POST", nil, df205Req(ViewRequest{Members: members[o]}), &r))
		views[o] = r
		if len(df205All(t, x, r.View)) != 71+1+2+71 {
			t.Fatal(len(df205All(t, x, r.View)))
		}
		if w := s.ownerOf("snapshot", r.Members[0].ID); w == nil || w.rec.Name != o {
			t.Fatal("the view's snapshot has no owner")
		}
	}
	a, bv := at["alpha"], views["beta"].View
	for i := range members["beta"] {
		if err := viewCall(a, "POST", nil, df205Req(ViewRequest{Members: members["beta"][i : i+1]}), nil); err == nil || !strings.Contains(err.Error(), "NoSuch") {
			t.Errorf("%s of another owner: %v", members["beta"][i].Name, err)
		}
	}
	for _, err := range []error{
		viewCall(a, "GET", url.Values{"view": {bv}}, nil, nil), viewCall(a, "DELETE", url.Values{"view": {bv}}, nil, nil),
		viewCall(a, "POST", nil, df205Req(ViewRequest{From: bv}), nil), viewReads(a, bv, []ViewRead{{"docs/shared", 0, 1}}, nil),
	} {
		if err == nil || !strings.Contains(err.Error(), "NoSuchView") {
			t.Errorf("another owner's view: %v", err)
		}
	}
	if r := df178Do(t, a, "GET", "/view-"+bv+"/docs/shared", nil, nil); r.status != 404 {
		t.Error(r.status)
	}
	var l []ViewRecord
	mustOK(t, viewCall(a, "GET", nil, nil, &l))
	if len(l) != 1 || l[0].View != views["alpha"].View || len(s.Views(nil)) != 2 {
		t.Errorf("%+v", l)
	}
	df205All(t, c, bv) // the store sees all

	o := s.ownerOf("bucket", "alpha-docs")
	for i := 1; ; i++ {
		_, err := s.ViewOpen(df205Req(ViewRequest{Members: members["alpha"][2:3]}), o)
		if errors.Is(err, errVolumeHandles) && i == viewsMaxOwner {
			break
		}
		mustOK(t, err)
	}
	df205Open(t, s, s.ownerOf("bucket", "beta-docs"), ViewRequest{Members: members["beta"][2:3]})
	for _, v := range s.Views(o) {
		mustOK(t, s.ViewEnd(v.View, o))
	}
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha"})
	if r := df178Do(t, c, "GET", "/view-"+bv+"/docs/shared", nil, nil); string(r.body) != "same" {
		t.Error(r.status)
	}
}

// Copies from the running server are what `capture restore` makes from the store.
func TestDF205Copy(t *testing.T) {
	rng := rand.New(rand.NewPCG(205, 6))
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	x := df179Make(t, s, rng)
	for i, n := range []int{5<<20 + 3, 0, ftReadWindow} {
		_, err := s.PutObject("b", fmt.Sprintf("app/size/%d", i), df150Bytes(rng, n), "", nil)
		mustOK(t, err)
	}
	cp := df179Take(t, s, "", x.members...)
	v := df205Open(t, s, nil, ViewRequest{Capture: cp.Series})
	x.step(t, rng)
	host := t.TempDir()
	_, err := s.CaptureRestore(cp.Series, 1, filepath.Join(host, "want"), nil, false)
	mustOK(t, err)
	r, err := viewCopy(c, v.View, filepath.Join(host, "got"), nil, false, 2)
	mustOK(t, err)
	// Objects have no mode or time of their own as files.
	got, want := df179Dir(t, filepath.Join(host, "got")), df179Dir(t, filepath.Join(host, "want"))
	delete(want, captureFile)
	delete(want, "docs/"+snapViewMeta) // the restore's own notes
	delete(want, "docs/"+snapViewMeta+"/"+snapViewCatalogName)
	for _, m := range []map[string]string{got, want} {
		for k, l := range m {
			if strings.HasPrefix(k, "docs/") && strings.HasPrefix(l, "-") {
				f := strings.Fields(l)
				m[k] = f[len(f)-1]
			}
		}
	}
	if !equalMaps(got, want) || r.Files < 45 || r.Cut != v.Cut {
		t.Fatalf("%d files, want %d; %+v", len(got), len(want), r)
	}
	if fi, err := os.Stat(filepath.Join(host, "got", "disk.img")); err != nil || fi.Size() != 3<<20 {
		t.Fatal(err)
	}
	if _, err := viewCopy(c, v.View, filepath.Join(host, "got"), nil, false, 2); err == nil {
		t.Fatal("copied over a directory")
	}
	r, err = viewCopy(c, v.View, filepath.Join(host, "conf"), []string{"conf"}, false, 2)
	if err != nil || len(df179Dir(t, filepath.Join(host, "conf"))) < 5 {
		t.Fatalf("%+v %v", r, err)
	}
	// A key that is no path is left to S3 clients, and nothing half made stays.
	_, err = s.PutObject("b", "app/../x", []byte("x"), "", nil)
	mustOK(t, err)
	bad := df205Open(t, s, nil, ViewRequest{Members: df205Members(x)})
	if _, err := viewCopy(c, bad.View, filepath.Join(host, "bad"), nil, false, 2); err == nil || !strings.Contains(err.Error(), "cannot be a file") {
		t.Fatal(err)
	}
	if l, _ := filepath.Glob(filepath.Join(host, "bad*")); len(l) != 0 {
		t.Fatal(l)
	}
	for _, x := range []struct {
		args []string
		ok   bool
	}{{[]string{"a=s3://b/p", "v=volume:" + x.vol + "@3", "t=tree:" + x.tree, "s=snapshot:" + newUUIDv7()}, true}, {[]string{"capture:" + cp.Series + "@2"}, true}, {[]string{v.View}, true},
		{[]string{"a=volume:" + x.vol + "@0"}, false}, {[]string{"a=what"}, false}, {[]string{"a"}, false}, {[]string{"capture:x"}, false}, {nil, false}} {
		var q ViewRequest
		if err := parseViewRoots(x.args, &q); (err == nil) != x.ok {
			t.Errorf("%v: %v %+v", x.args, err, q)
		}
	}
	if code, err := runCommand([]string{"sh", "-c", `test "$V" = 7 && exit 3`}, []string{"V=7"}); code != 3 || err != nil {
		t.Error(code, err)
	}
	if _, err := runCommand([]string{"no-such-program-205"}, nil); err == nil {
		t.Error("ran nothing")
	}
}

// Readers, writers, openings, ends, retention and maintenance at once: every view shows the same bytes from its first read to its last.
func TestDF205Concurrent(t *testing.T) {
	rng := rand.New(rand.NewPCG(205, 7))
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	x := df179Make(t, s, rng)
	ms := df205Members(x)
	stop := time.Now().Add(2 * time.Second)
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := 0; time.Now().Before(stop) && !t.Failed(); i++ {
				q := ViewRequest{Members: ms, MaxAge: g % 2}
				r, err := s.ViewOpen(df205Req(q), nil)
				if err != nil {
					t.Error(err)
					return
				}
				first := df205All(t, c, r.View)
				var in sync.WaitGroup
				for range 2 {
					in.Go(func() {
						if !equalMaps(df205All(t, c, r.View), first) {
							t.Errorf("view %s changed", r.View)
						}
					})
				}
				in.Wait()
				if err := s.ViewEnd(r.View, nil); err != nil {
					t.Error(err)
				}
			}
		})
	}
	for time.Now().Before(stop) {
		x.step(t, rng)
		_, err := s.VolumeRetain(x.vol, 1)
		mustOK(t, err)
		_, err = s.FileTreeRetain(x.tree, 1)
		mustOK(t, err)
		err = df205Maintain(s)
		mustOK(t, err)
	}
	wg.Wait()
	if len(df205Snaps(t, s)) != 0 || len(s.vols.readers)+len(s.snapPins) != 0 {
		t.Errorf("%v %v %v stay", df205Snaps(t, s), s.vols.readers, s.snapPins)
	}
	df145Verify(t, s)
}

// A store moves under a view's readers, who notice nothing, and takes its views along. The copy of a store's metadata leaves them out.
func TestDF205Moves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "S")
	f, c, stop := df183Serve(t, dir)
	s := f.cur.Load().store
	x := df179Make(t, s, rand.New(rand.NewPCG(205, 8)))
	var v ViewResult
	mustOK(t, viewCall(c, "POST", nil, df205Req(ViewRequest{Members: df205Members(x)}), &v))
	want := df205All(t, c, v.View)
	x.step(t, rand.New(rand.NewPCG(205, 9)))
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					if !equalMaps(df205All(t, c, v.View), want) {
						t.Error("the view changed")
						return
					}
				}
			}
		})
	}
	to := filepath.Join(t.TempDir(), "D")
	_, err := HandoffMoveLive(context.Background(), c, dir, to, handoffDrainWait, func(string) {})
	mustOK(t, err)
	df205Same(t, "after the move", df205All(t, c, v.View), want)
	close(done)
	wg.Wait()
	if at := f.cur.Load().store; at.root != to || !at.views.has(v.View, nil) || len(at.Views(nil)) != 1 {
		t.Fatalf("%s %+v", at.root, at.Views(nil))
	}
	stop()
	mustOK(t, protectInit(to, protInitOptions{M: 2}))
	if rep := df156Sync(t, to); rep.Meta == nil || !rep.Meta.Published || len(rep.Bad) > 0 {
		t.Fatalf("%+v", rep)
	}
	s = OpenStoreT(t, to)
	mustOK(t, s.ViewEnd(v.View, nil))
	if n := df205Snaps(t, s); len(n) != 0 {
		t.Fatal(n)
	}
	df145Verify(t, s)
}
