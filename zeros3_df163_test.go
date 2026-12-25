package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df163Set is a store with every kind of source, and the bytes of each as this file wrote them.
type df163Set struct {
	s    *Store
	src  []ComposeSource
	want [][]byte
}

// df163Open opens a store as a server does, for online maintenance.
func df163Open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func df163Make(t *testing.T, s *Store, rng *rand.Rand) *df163Set {
	t.Helper()
	x := &df163Set{s: s}
	add := func(src ComposeSource, b []byte) { x.src, x.want = append(x.src, src), append(x.want, b) }
	mustOK(t, s.CreateBucket("b"))
	put := func(key string, b []byte) *objectEntry {
		e, err := s.PutObject("b", key, b, "", nil)
		mustOK(t, err)
		return e
	}
	big := df150Bytes(rng, 5<<20+123)
	put("big", big)
	add(ComposeSource{Bucket: "b", Key: "big"}, big)
	for i, n := range []int{0, 1, 700, 20_000, 300_000} {
		b := df150Bytes(rng, n)
		e := put(fmt.Sprint("small", i), b)
		add(ComposeSource{Bucket: "b", Key: fmt.Sprint("small", i), ETag: e.etag}, b)
	}
	old := df150Bytes(rng, 900_000)
	v1 := put("versions", old)
	id := df140Snap(t, s, "b")
	add(ComposeSource{Snapshot: id, Key: "versions"}, old)
	now := append(df150Bytes(rng, 1000), old...)
	put("versions", now)
	add(ComposeSource{Bucket: "b", Key: "versions"}, now)
	add(ComposeSource{Bucket: "b", Key: "versions", Version: v1.manifestUUID}, old)

	vb := make([]byte, 3<<20)
	copy(vb[1<<20:], big[:1<<20])
	copy(vb[2<<20+4096*3:], df150Bytes(rng, 50_000))
	v, err := s.VolumeCreate(int64(len(vb)), VolumeGeometry{4096, 16})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	_, err = w.WriteAt(vb[1<<20:], 1<<20)
	mustOK(t, err)
	r, err := w.Commit()
	mustOK(t, err)
	_, err = w.WriteAt([]byte("later"), 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	add(ComposeSource{Volume: v.Volume, Generation: r.Gen, Commitment: hex.EncodeToString(r.commit[:])}, vb)

	ft := df150New(t, s)
	mustOK(t, ft.Mkdir("d", 0o755))
	df150Put(t, ft, "d/large", big[:2<<20])
	df150Put(t, ft, "d/inline", []byte("few bytes"))
	h := df150Open(t, ft, "d/holes")
	hb := make([]byte, 1<<20)
	copy(hb[700_000:], old[:100_000])
	mustOK(t, h.Truncate(int64(len(hb))))
	_, err = h.WriteAt(hb[700_000:800_000], 700_000)
	mustOK(t, err)
	mustOK(t, h.Close())
	tr := df150Commit(t, ft)
	df150Put(t, ft, "d/inline", []byte("other bytes"))
	df150Commit(t, ft)
	mustOK(t, ft.Close())
	for path, b := range map[string][]byte{"d/large": big[:2<<20], "d/inline": []byte("few bytes"), "d/holes": hb} {
		add(ComposeSource{Tree: tr.Tree, Generation: tr.Gen, Path: path}, b)
	}
	return x
}

// recipe makes random ranges and the bytes they mean.
func (x *df163Set) recipe(rng *rand.Rand, n int) (req ComposeRequest, want []byte) {
	req = ComposeRequest{Version: 1, Bucket: "b", Key: "out", Sources: x.src, Ranges: []ComposeRange{}}
	for range n {
		switch k := rng.IntN(10); {
		case k == 0:
			z := rng.Int64N(400_000)
			req.Ranges = append(req.Ranges, ComposeRange{Zeros: z})
			want = append(want, make([]byte, z)...)
		case k == 1:
			b := df150Bytes(rng, rng.IntN(3000))
			req.Ranges = append(req.Ranges, ComposeRange{Data: b})
			want = append(want, b...)
		default:
			i := rng.IntN(len(x.src))
			size := int64(len(x.want[i]))
			off := rng.Int64N(size + 1)
			if rng.IntN(3) == 0 {
				off = 0
			}
			r := ComposeRange{Source: &i, Offset: off}
			l := size - off
			if rng.IntN(2) == 0 {
				l = rng.Int64N(l + 1)
				r.Length = &l
				if l > 1 && rng.IntN(3) == 0 { // the same range in two that continue each other
					a, b := l/2, l-l/2
					req.Ranges = append(req.Ranges, ComposeRange{Source: &i, Offset: off, Length: &a})
					r = ComposeRange{Source: &i, Offset: off + a, Length: &b}
				}
			}
			req.Ranges = append(req.Ranges, r)
			want = append(want, x.want[i][off:off+l]...)
		}
	}
	return req, want
}

// df163AsPut proves that an object is the one a PUT of want makes: bytes, digests, ETag and the chunk list.
func df163AsPut(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	_, man, err := s.HeadObject("b", key)
	mustOK(t, err)
	got, err := df142Read(s, "b", key)
	mustOK(t, err)
	sum, md := sha256.Sum256(want), md5.Sum(want)
	if !bytes.Equal(got, want) || man.TotalLength != int64(len(want)) || man.ObjectSHA256 != hex.EncodeToString(sum[:]) || man.ETag != hex.EncodeToString(md[:]) {
		t.Fatalf("%s: %d bytes, want %d, or another digest", key, len(got), len(want))
	}
	other := newTestStore(t)
	mustOK(t, other.CreateBucket("b"))
	_, err = other.PutObject("b", "k", want, "", nil)
	mustOK(t, err)
	_, pm, err := other.HeadObject("b", "k")
	mustOK(t, err)
	if !slices.Equal(man.Chunks, pm.Chunks) {
		t.Fatalf("%s: %d chunks, a PUT of the bytes has %d, or others", key, len(man.Chunks), len(pm.Chunks))
	}
}

// Random recipes over every kind of source give the object that a PUT of the same bytes gives, also after the content
// was stored in other forms, and stay when all their sources are gone.
func TestDF163ComposeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 1))
	s := df163Open(t, t.TempDir())
	x := df163Make(t, s, rng)
	ctx := context.Background()
	reused := int64(0)
	for i := range 40 {
		if i == 20 {
			_, err := s.maintainOnline(ctx, MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
			mustOK(t, err)
		}
		req, want := x.recipe(rng, 1+rng.IntN(8))
		sum := sha256.Sum256(want)
		n := int64(len(want))
		req.SHA256, req.Size = hex.EncodeToString(sum[:]), &n
		res, err := s.Compose(ctx, req)
		mustOK(t, err)
		if res.Size != n || res.SHA256 != req.SHA256 {
			t.Fatalf("recipe %d: %+v", i, res)
		}
		reused += res.Reused
		df163AsPut(t, s, "out", want)
	}
	if reused == 0 {
		t.Fatal("no chunk was taken from a source")
	}
	// Content without cuts has chunks of the greatest length. One that begins like a source's and ends elsewhere has
	// that chunk's place and length, but not its bytes.
	same := bytes.Repeat([]byte{'a'}, 1<<20)
	_, err := s.PutObject("b", "same", same, "", nil)
	mustOK(t, err)
	zero, part := 0, int64(300<<10)
	other := bytes.Repeat([]byte{'b'}, 1<<20)
	_, err = s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "part", Sources: []ComposeSource{{Bucket: "b", Key: "same"}}, Ranges: []ComposeRange{{Source: &zero, Length: &part}, {Data: other}}})
	mustOK(t, err)
	df163AsPut(t, s, "part", append(same[:part:part], other...))
	// Without ranges: every source whole, in order.
	res, err := s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "all", Sources: x.src})
	mustOK(t, err)
	all := bytes.Join(x.want, nil)
	df163AsPut(t, s, "all", all)
	if len(res.Sources) != len(x.src) || res.Sources[0].Size != int64(len(x.want[0])) {
		t.Fatalf("sources: %+v", res.Sources)
	}
	// The sources go, and what is collected is not the object's.
	for _, src := range x.src {
		switch {
		case src.Snapshot != "":
			mustOK(t, s.deleteSnapshot(src.Snapshot))
		case src.Volume != "":
			mustOK(t, s.VolumeDelete(src.Volume))
		case src.Tree != "" && src.Path == "d/large":
			mustOK(t, s.FileTreeDelete(src.Tree))
		case src.Bucket != "" && src.Version == "":
			mustOK(t, s.DeleteObject("b", src.Key))
		}
	}
	keep := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	for range 2 {
		_, err = s.maintainOnline(ctx, MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
		mustOK(t, err)
	}
	df163AsPut(t, s, "all", all)
	df145Verify(t, s)
}

// The endpoint: conditions on sources, on the result and on the destination; operation IDs; refusals write nothing.
func TestDF163ComposeRequests(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 2))
	s := df163Open(t, t.TempDir())
	x := df163Make(t, s, rng)
	cfg := df145Serve(t, s)
	send := func(req ComposeRequest, h map[string]string) (int, string, ComposeResult, http.Header) {
		t.Helper()
		b, err := json.Marshal(req)
		mustOK(t, err)
		resp, data, err := cfg.signAndDo(context.Background(), http.MethodPost, zeros3ComposePath, b, h)
		mustOK(t, err)
		var res ComposeResult
		var e syncErrorBody
		json.Unmarshal(data, &res)
		json.Unmarshal(data, &e)
		return resp.StatusCode, e.Code, res, resp.Header
	}
	req, want := x.recipe(rng, 6)
	op := map[string]string{"X-Zeros3-Operation-Id": df146ID(0), "If-None-Match": "*"}
	code, why, first, _ := send(req, op)
	if code != 200 || first.Operation != "applied" {
		t.Fatalf("%d %s %+v", code, why, first)
	}
	df163AsPut(t, s, "out", want)
	// The lost reply: the same request finds what it did. Another recipe under the ID is not that operation.
	if code, _, res, _ := send(req, op); code != 200 || res.VersionID != first.VersionID || res.ETag != first.ETag || res.Operation != "replayed" {
		t.Fatalf("retry: %d %+v", code, res)
	}
	other := req
	other.Ranges = append(slices.Clone(req.Ranges), ComposeRange{Data: []byte("more")})
	if code, why, _, _ := send(other, op); code != 412 || why != "PreconditionFailed" {
		t.Fatalf("another recipe: %d %s", code, why)
	}

	five, zero, minus, far := int64(5), 0, -1, 99
	one := func(src ComposeSource, r ...ComposeRange) ComposeRequest {
		return ComposeRequest{Version: 1, Bucket: "b", Key: "out", Sources: []ComposeSource{src}, Ranges: r}
	}
	obj := ComposeSource{Bucket: "b", Key: "big"}
	vol := x.src[slices.IndexFunc(x.src, func(c ComposeSource) bool { return c.Volume != "" })]
	tree := x.src[slices.IndexFunc(x.src, func(c ComposeSource) bool { return c.Tree != "" })]
	with := func(c ComposeSource, f func(*ComposeSource)) ComposeSource { f(&c); return c }
	sized := one(obj)
	sized.Size = &five
	summed := one(obj)
	summed.SHA256 = strings.Repeat("0", 64)
	version := one(obj)
	version.Version = composeVersion + 1
	nowhere := one(obj)
	nowhere.Bucket = "none"
	for name, c := range map[string]struct {
		req  ComposeRequest
		h    map[string]string
		code int
		why  string
	}{
		"etag":         {one(with(obj, func(c *ComposeSource) { c.ETag = "00" })), nil, 412, "SourceChanged"},
		"commitment":   {one(with(vol, func(c *ComposeSource) { c.Commitment = strings.Repeat("0", 64) })), nil, 412, "SourceChanged"},
		"size":         {sized, nil, 409, "ResultMismatch"},
		"digest":       {summed, nil, 409, "ResultMismatch"},
		"if-match":     {one(obj), map[string]string{"If-Match": `"00"`}, 412, "PreconditionFailed"},
		"key":          {one(ComposeSource{Bucket: "b", Key: "none"}), nil, 404, "NoSuchSource"},
		"version":      {one(with(obj, func(c *ComposeSource) { c.Version = newUUIDv7() })), nil, 404, "NoSuchSource"},
		"bucket":       {one(ComposeSource{Bucket: "none", Key: "k"}), nil, 404, "NoSuchBucket"},
		"destination":  {nowhere, nil, 404, "NoSuchBucket"},
		"volume":       {one(ComposeSource{Volume: newUUIDv7()}), nil, 404, "NoSuchVolume"},
		"generation":   {one(with(vol, func(c *ComposeSource) { c.Generation = 77 })), nil, 404, "NoSuchVolume"},
		"path":         {one(with(tree, func(c *ComposeSource) { c.Path = "none" })), nil, 404, "NoSuchPath"},
		"snapshot":     {one(ComposeSource{Snapshot: newUUIDv7(), Key: "k"}), nil, 404, "NoSuchSource"},
		"two kinds":    {one(with(obj, func(c *ComposeSource) { c.Volume = vol.Volume })), nil, 400, "InvalidArgument"},
		"no kind":      {one(ComposeSource{Key: "k"}), nil, 400, "InvalidArgument"},
		"tar volume":   {one(with(vol, func(c *ComposeSource) { c.Tar = true })), nil, 400, "InvalidArgument"},
		"past the end": {one(obj, ComposeRange{Source: &zero, Offset: 5 << 20, Length: ptr163(int64(200))}), nil, 400, "InvalidArgument"},
		"negative":     {one(obj, ComposeRange{Source: &zero, Offset: -1}), nil, 400, "InvalidArgument"},
		"no source":    {one(obj, ComposeRange{Source: &far}), nil, 400, "InvalidArgument"},
		"source -1":    {one(obj, ComposeRange{Source: &minus}), nil, 400, "InvalidArgument"},
		"both":         {one(obj, ComposeRange{Source: &zero, Data: []byte("x")}), nil, 400, "InvalidArgument"},
		"zeros":        {one(obj, ComposeRange{Zeros: 1 << 62}, ComposeRange{Zeros: 1 << 62}, ComposeRange{Zeros: 1 << 62}), nil, 400, "EntityTooLarge"},
		"newer":        {version, nil, 400, "MalformedRequest"},
	} {
		if code, why, _, _ := send(c.req, c.h); code != c.code || why != c.why {
			t.Errorf("%s: %d %s, want %d %s", name, code, why, c.code, c.why)
		}
	}
	if resp, _, err := cfg.signAndDo(context.Background(), http.MethodPost, zeros3ComposePath, []byte(`{"compose_version":1,"bucket":"b","key":"out","sources":[],"reverse":true}`), nil); err != nil || resp.StatusCode != 400 {
		t.Errorf("an unknown field: %v %v", resp, err)
	}
	df163AsPut(t, s, "out", want)
	// Nothing at all is an empty object.
	if code, why, res, _ := send(ComposeRequest{Version: 1, Bucket: "b", Key: "empty"}, nil); code != 200 || res.Size != 0 {
		t.Fatalf("empty: %d %s %+v", code, why, res)
	}
	df163AsPut(t, s, "empty", nil)
	// The command line names sources without the request's JSON.
	for arg, want := range map[string]string{
		"s3://b/a/b":                         `{"bucket":"b","key":"a/b"} {}`,
		"s3://b/k@" + first.VersionID:        `{"bucket":"b","key":"k","version":"` + first.VersionID + `"} {}`,
		"s3://b/k@here#10+5":                 `{"bucket":"b","key":"k@here"} {"offset":10,"length":5}`,
		"volume:" + vol.Volume + "@3#7-":     `{"volume":"` + vol.Volume + `","generation":3} {"offset":7}`,
		"tree:" + tree.Tree + "/d/x":         `{"tree":"` + tree.Tree + `","path":"d/x"} {}`,
		"snapshot:" + first.VersionID + "/k": `{"key":"k","snapshot":"` + first.VersionID + `"} {}`,
	} {
		src, rng, err := parseComposeSource(arg)
		mustOK(t, err)
		a, _ := json.Marshal(src)
		b, _ := json.Marshal(rng)
		if got := string(a) + " " + string(b); got != want {
			t.Errorf("%s: %s, want %s", arg, got, want)
		}
	}
	for _, arg := range []string{"k", "s3://b/k#frag", "s3://b/k#1+x", "volume:x@y"} {
		if _, _, err := parseComposeSource(arg); err == nil {
			t.Errorf("%s was taken for a source", arg)
		}
	}
}

func ptr163[T any](v T) *T { return &v }

// A tar source is the stream that the export writes, and a file of it is found again by an independent reader.
func TestDF163ComposeTar(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 3))
	s := df163Open(t, t.TempDir())
	x := df163Make(t, s, rng)
	ctx := context.Background()
	tree := x.src[len(x.src)-1]
	rd, err := s.FileTreeOpenReader(tree.Tree, tree.Generation)
	mustOK(t, err)
	defer rd.Close()
	var direct bytes.Buffer
	_, err = rd.Tar("d", &direct)
	mustOK(t, err)
	_, err = s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "tree.tar", Sources: []ComposeSource{{Tree: tree.Tree, Generation: tree.Generation, Path: "d", Tar: true}}})
	mustOK(t, err)
	df163AsPut(t, s, "tree.tar", direct.Bytes())

	snap := x.src[slices.IndexFunc(x.src, func(c ComposeSource) bool { return c.Snapshot != "" })].Snapshot
	_, err = s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "snap.tar", Sources: []ComposeSource{{Snapshot: snap, Tar: true}}})
	mustOK(t, err)
	b, err := df142Read(s, "b", "snap.tar")
	mustOK(t, err)
	found := 0
	for tr := tar.NewReader(bytes.NewReader(b)); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		if h.Name == "big" {
			got, err := io.ReadAll(tr)
			mustOK(t, err)
			if !bytes.Equal(got, x.want[0]) {
				t.Fatal("the archived object differs")
			}
			found++
		}
	}
	if found != 1 {
		t.Fatalf("found %d times", found)
	}
	zero := 0
	for _, req := range []ComposeRequest{
		{Bucket: "b", Key: "x", Sources: []ComposeSource{{Snapshot: snap, Tar: true}, {Bucket: "b", Key: "big"}}},
		{Bucket: "b", Key: "x", Sources: []ComposeSource{{Snapshot: snap, Tar: true}}, Ranges: []ComposeRange{{Source: &zero}}},
		{Bucket: "b", Key: "x", Sources: []ComposeSource{{Tree: tree.Tree, Path: "d/large", Tar: true}}},
	} {
		if _, err := s.Compose(ctx, req); err == nil {
			t.Fatal("a part of a tar was taken")
		}
	}
}

// A source that changes or goes away during the request does not change the result, and a cut before the commit
// leaves the destination as it was.
func TestDF163ComposeUnderChange(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 4))
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	x := df163Make(t, s, rng)
	ctx := context.Background()
	mustOK(t, s.CreateBucket("c"))
	defer func() { testHook = nil }()
	tree := x.src[len(x.src)-1]
	fired := false
	testHook = func(p string) {
		if p != hookBeforeChunkWrite || fired {
			return
		}
		fired = true
		testHook = nil
		_, err := s.PutObject("b", "versions", []byte("new"), "", nil)
		mustOK(t, err)
		mustOK(t, s.DeleteObject("b", "big"))
		if err := s.FileTreeDelete(tree.Tree); !errors.Is(err, errVolumeBusy) {
			t.Errorf("a tree that is being read was deleted: %v", err)
		}
	}
	_, err := s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "out", Sources: x.src})
	mustOK(t, err)
	if !fired {
		t.Fatal("nothing was stored")
	}
	want := bytes.Join(x.want, nil)
	df163AsPut(t, s, "out", want)
	func() {
		defer func() {
			if recover() == nil {
				t.Error("no cut")
			}
		}()
		testHook = func(p string) {
			if p == hookComposeStored {
				panic(simulatedCrash{point: p})
			}
		}
		n := 0
		s.Compose(ctx, ComposeRequest{Bucket: "b", Key: "out", Sources: x.src[1:2], Ranges: []ComposeRange{{Source: &n}, {Data: []byte("cut")}}})
	}()
	testHook = nil
	s2 := OpenStoreT(t, dir)
	df163AsPut(t, s2, "out", want)
	df145Verify(t, s2)
}

// df163Lack is what to lacks of the chunks that a full bundle of the root holds: the least a transfer can send.
func df163Lack(t *testing.T, from, to *Store, k *rootKind, id string, gen uint64) (chunks int, size int64) {
	t.Helper()
	r, err := from.typedRoot(k, id, gen)
	mustOK(t, err)
	var plan []bundleChunkDesc
	if k == volumeKind {
		plan, err = from.volNeeds(r.vol, nil)
	} else {
		plan, err = from.ftNeeds(r.tree, nil)
	}
	mustOK(t, err)
	for _, c := range plan {
		if _, err := to.casStatOrVirtual(c.sha); err != nil {
			chunks, size = chunks+1, size+int64(c.length)
		}
	}
	return chunks, size
}

// Generations of volumes and trees arrive exactly, against nothing, an older generation, or an object with the same
// content, and never more is sent than what the destination lacks. The copy does not need the source.
func TestDF163Transfer(t *testing.T) {
	for _, small := range []bool{false, true} {
		t.Run(fmt.Sprint(small), func(t *testing.T) {
			if small { // split nodes, patches and runs in small volumes
				df140Small(t, 64, 64<<10, 32)
				df148Small(t, 8, 2, 4)
				df150Small(t, 4<<10, 64<<10, 1<<10)
				most := rootMissingMax
				rootMissingMax = 8 // answers are cut at every place
				t.Cleanup(func() { rootMissingMax = most })
			}
			rng := rand.New(rand.NewPCG(163, 5))
			a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
			ca, cb := df145Serve(t, a), df145Serve(t, b)
			send := func(k *rootKind, id string, gen uint64, asNew bool) RootTransferResult {
				t.Helper()
				chunks, size := df163Lack(t, a, b, k, id, gen)
				res, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Kind: k, ID: id, Generation: gen, AsNew: asNew, Workers: 4})
				mustOK(t, err)
				if res.Chunks != chunks || res.Bytes != size {
					t.Fatalf("sent %d chunks (%d bytes), the destination lacked %d (%d)", res.Chunks, res.Bytes, chunks, size)
				}
				return res
			}

			// A tree, whose content the destination has as objects.
			mustOK(t, b.CreateBucket("b"))
			w := df150New(t, a)
			want := map[uint64]df150State{}
			commit := func() uint64 {
				r := df150Commit(t, w)
				rd, err := a.FileTreeOpenReader(r.Tree, r.Gen)
				mustOK(t, err)
				defer rd.Close()
				want[r.Gen] = df150Through(t, rd)
				return r.Gen
			}
			mustOK(t, w.Mkdir("d", 0o755))
			held := int64(0)
			for i := range 60 {
				body := df150Bytes(rng, 5000+i*9000)
				df150Put(t, w, fmt.Sprintf("d/f%02d", i), body)
				if i%2 == 0 {
					_, err := b.PutObject("b", fmt.Sprint(i), body, "", nil)
					mustOK(t, err)
					held += int64(len(body))
				}
			}
			mustOK(t, w.Link("d/f01", "again"))
			g1 := commit()
			tree := w.Head().Tree
			var logical int64
			for i := range 60 {
				logical += int64(5000 + i*9000)
			}
			if res := send(fileTreeKind, tree, g1, false); res.Status != "imported" || res.Bytes > logical-held+logical/20 {
				t.Fatalf("%d bytes were sent of %d, of which the destination held %d: %+v", res.Bytes, logical, held, res)
			}
			df150Exact(t, b, tree, g1, want[g1])
			for range 5 {
				df150Put(t, w, fmt.Sprintf("d/f%02d", rng.IntN(60)), df150Bytes(rng, 30_000))
				mustOK(t, w.RemoveAll(fmt.Sprintf("d/f%02d", 10+rng.IntN(50))))
				commit()
			}
			g := commit()
			res := send(fileTreeKind, tree, 0, false)
			if res.Base != g1 || res.Generation != g || res.Bytes > 400_000 {
				t.Fatalf("%+v", res)
			}
			df150Exact(t, b, tree, g, want[g])
			if res := send(fileTreeKind, tree, g, false); res.Status != "present" || res.Chunks != 0 {
				t.Fatalf("again: %+v", res)
			}
			fork := send(fileTreeKind, tree, g1, true)
			if fork.ID == tree || fork.Generation != 1 || fork.Chunks != 0 {
				t.Fatalf("as new: %+v", fork)
			}
			df150Exact(t, b, fork.ID, 1, want[g1])

			// A volume through random generations.
			m := df140Model{data: make([]byte, 3<<20), alloc: make([]byte, 3<<20/4096), bs: 4096}
			v, err := a.VolumeCreate(3<<20, VolumeGeometry{4096, 16})
			mustOK(t, err)
			vw, err := a.VolumeOpenWriter(v.Volume, 0)
			mustOK(t, err)
			for round := range 12 {
				for range 1 + rng.IntN(12) {
					df140Step(t, vw, &m, rng, 4<<20)
				}
				r, err := vw.Commit()
				mustOK(t, err)
				if round%3 == 2 {
					continue // the destination misses some
				}
				if res := send(volumeKind, v.Volume, r.Gen, false); res.Generation != r.Gen {
					t.Fatalf("round %d: %+v", round, res)
				}
				df140Check(t, b, v.Volume, r.Gen, m, rng)
			}
			mustOK(t, vw.Close())

			mustOK(t, a.Close())
			for range 2 {
				_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
				mustOK(t, err)
			}
			df150Exact(t, b, tree, g, want[g])
			df145Verify(t, b)
		})
	}
}

// What must be refused, and what may go wrong in between: a head of another history, a writer, pending edits, chunks
// that disappear between the rounds, a damaged root, a generation that goes away.
func TestDF163TransferRefusals(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 6))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	ca := df145Serve(t, a)
	srv, signer := newTestServerAndSignerFor(t, b)
	between := func() {}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasPrefix(r.RequestURI, zeros3RootPath) {
			between()
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	cb := ca
	cb.Endpoint, cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	send := func(vol string, gen uint64) (RootTransferResult, error) {
		return transferRoot(rootTransferConfig{Source: ca, Dest: cb, Kind: volumeKind, ID: vol, Generation: gen, Workers: 2})
	}
	refused := func(what string, err error, part string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), part) {
			t.Fatalf("%s: %v, want %q", what, err, part)
		}
	}
	data := df150Bytes(rng, 2<<20)
	v, err := a.VolumeImport(bytes.NewReader(data), int64(len(data)), VolumeGeometry{4096, 16})
	mustOK(t, err)

	// Maintenance at the destination takes what arrived so far, once. The next answer names it again.
	rounds := 0
	between = func() {
		if rounds++; rounds == 3 {
			_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			mustOK(t, err)
			_, err = b.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			mustOK(t, err)
		}
	}
	res, err := send(v.Volume, 0)
	mustOK(t, err)
	if res.Status != "imported" || rounds < 4 {
		t.Fatalf("%+v after %d rounds", res, rounds)
	}
	if got := df149Read(t, b, v.Volume, 1); !bytes.Equal(got, data) {
		t.Fatal("the volume differs")
	}

	// The source's generation is held for the transfer, and free after it.
	w, err := a.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	for i := range 3 {
		_, err = w.WriteAt(df150Bytes(rng, 40_000), int64(i)*100_000)
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
	}
	mustOK(t, w.Close())
	between = func() {
		if err := a.VolumeDeleteGeneration(v.Volume, 3); !errors.Is(err, errVolumeBusy) {
			t.Errorf("a generation in transfer was deleted: %v", err)
		}
		between = func() {}
	}
	_, err = send(v.Volume, 3)
	mustOK(t, err)
	mustOK(t, a.VolumeDeleteGeneration(v.Volume, 3))
	// Generation 4 names 3 as its parent, which is enough (DF181). With 4 gone, too, nothing shows that 5 comes from 3.
	w, err = a.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	_, err = w.WriteAt([]byte("five"), 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, errors.Join(err, w.Close()))
	mustOK(t, a.VolumeDeleteGeneration(v.Volume, 4))
	_, err = send(v.Volume, 5)
	refused("base gone at the source", err, "no longer has generation 3")

	// An open writer or its flushed edits at the destination.
	w, err = a.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	mustOK(t, w.Close())
	f, err := b.VolumeFork(v.Volume, 0)
	mustOK(t, err)
	res, err = transferRoot(rootTransferConfig{Source: cb, Dest: ca, Kind: volumeKind, ID: f.Volume, Workers: 2})
	mustOK(t, err)
	fw, err := a.VolumeOpenWriter(f.Volume, 0)
	mustOK(t, err)
	_, err = fw.WriteAt([]byte("next"), 0)
	mustOK(t, err)
	_, err = fw.Commit()
	mustOK(t, err)
	mustOK(t, fw.Close())
	bw, err := b.VolumeOpenWriter(f.Volume, 0)
	mustOK(t, err)
	_, err = send(f.Volume, 0)
	refused("writer", err, "VolumeBusy")
	_, err = bw.WriteAt([]byte("elsewhere"), 0)
	mustOK(t, err)
	_, err = bw.Commit()
	mustOK(t, err)
	mustOK(t, bw.Close())
	_, err = send(f.Volume, 0)
	refused("two histories", err, "VolumeConflict")
	fw, err = a.VolumeOpenWriter(f.Volume, 0)
	mustOK(t, err)
	_, err = fw.WriteAt([]byte("third"), 0)
	mustOK(t, err)
	_, err = fw.Commit()
	mustOK(t, err)
	mustOK(t, fw.Close())
	_, err = send(f.Volume, 0)
	refused("another base", err, "differs from the source's")

	// A root that is damaged, or claims what is not so.
	r, err := a.VolumeRootAt(f.Volume, 0)
	mustOK(t, err)
	bad := bytes.Clone(r.raw)
	bad[60] ^= 1
	for _, body := range [][]byte{bad, nil, r.raw[:20], []byte(ftRootMagic)} {
		if _, err := b.RootImport(body, 0, [32]byte{}, "", ""); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("a damaged root: %v", err)
		}
	}
	if _, err := rootCall(cb, http.MethodPost, url.Values{"base": {"1"}, "base_commitment": {"xy"}}, r.raw, nil); err == nil {
		t.Fatal("a malformed base was taken")
	}
	// A client that says every time that everything was looked at gets no generation before it is complete.
	c := OpenStoreT(t, t.TempDir())
	big, err := a.VolumeRootAt(v.Volume, 0)
	mustOK(t, err)
	for round := 0; ; round++ {
		o, err := c.RootImport(big.raw, 0, [32]byte{}, "", "0-"+strings.Repeat("f", 64))
		mustOK(t, err)
		if o.Status != "missing" {
			break
		}
		for _, d := range o.Missing {
			sum, err := decodeHexSHA256(d.SHA256)
			mustOK(t, err)
			b, err := a.casRead(sum)
			mustOK(t, err)
			_, err = c.casWriteSum(sum, b)
			mustOK(t, err)
		}
	}
	if !bytes.Equal(df149Read(t, c, v.Volume, 0), df149Read(t, a, v.Volume, 0)) {
		t.Fatal("the volume differs")
	}
	for _, from := range []string{"x", "0-", "300-" + strings.Repeat("0", 64)} {
		if _, err := c.RootImport(big.raw, 0, [32]byte{}, "", from); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("from=%s: %v", from, err)
		}
	}
	// A node that the destination has with damage is an error, not something to publish over.
	d, err := b.VolumeRootAt(v.Volume, 0)
	mustOK(t, err)
	df140Damage(t, b, d.refs()[0].sum)
	b.vols.cache = volCache{}
	if _, err := b.RootImport(d.raw, 0, [32]byte{}, newUUIDv7(), ""); err == nil {
		t.Fatal("a root over a damaged node was published")
	}
	// A repeated request for a new ID finds its own work.
	as := newUUIDv7()
	one, err := a.RootImport(r.raw, 0, [32]byte{}, as, "")
	mustOK(t, err)
	time.Sleep(time.Millisecond)
	two, err := a.RootImport(r.raw, 0, [32]byte{}, as, "")
	mustOK(t, err)
	if one.Status != "imported" || two.Status != "present" || one.Commitment != two.Commitment {
		t.Fatalf("%+v then %+v", one, two)
	}
	left, err := filepath.Glob(filepath.Join(b.root, "staging", "*"))
	mustOK(t, err)
	if len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
}

// Content that compresses to a fraction arrives over a compressing link: the receiver sizes what it stages by the
// content, not by the request. Both the transfer and a namespace replication send such streams.
func TestDF163CompressedStream(t *testing.T) {
	probe := nativeWireProbe
	nativeWireProbe = func(fn func()) time.Duration { fn(); return 0 }
	t.Cleanup(func() { nativeWireProbe = probe })
	a, b := OpenStoreT(t, t.TempDir()), OpenStoreT(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	data := make([]byte, 24<<20)
	for i := 0; i < len(data); i += 4096 { // every block another one, and all of them easy
		copy(data[i:], strings.Repeat(fmt.Sprintf("block %08d ", i), 300)[:4096])
	}
	v, err := a.VolumeImport(bytes.NewReader(data), int64(len(data)), VolumeGeometry{4096, 64})
	mustOK(t, err)
	res, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Kind: volumeKind, ID: v.Volume, Workers: 4, WireMbit: 10})
	mustOK(t, err)
	if res.Bytes < int64(len(data)) || res.Wire > res.Bytes/4 {
		t.Fatalf("%+v", res)
	}
	if !bytes.Equal(df149Read(t, b, v.Volume, 1), data) {
		t.Fatal("the volume differs")
	}
	mustOK(t, a.CreateBucket("b"))
	mustOK(t, b.CreateBucket("b"))
	_, err = a.PutObject("b", "text", bytes.ReplaceAll(data[:12<<20], []byte("block"), []byte("other")), "", nil)
	mustOK(t, err)
	out, err := replicateNamespace(namespaceReplicateConfig{Source: ca, Dest: cb, Out: io.Discard, Workers: 4, NativeBatch: true, NativeWireMbit: 10})
	mustOK(t, err)
	if !out.OK() || out.Replicated != 1 || out.NativeWireBytes == 0 {
		t.Fatalf("%+v", out)
	}
	got, err := df142Read(b, "b", "text")
	mustOK(t, err)
	if want, err := df142Read(a, "b", "text"); err != nil || !bytes.Equal(got, want) {
		t.Fatal("the object differs")
	}
}
