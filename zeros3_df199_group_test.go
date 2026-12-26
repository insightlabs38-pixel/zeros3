package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestDF199GroupLifecycle: what the four parts of the group do with each other. A registry holds an image (DF198); a bucket keeps versions for S3 clients
// (DF196); one batch over the wire (DF197) makes a tree with special files and attributes out of an old version, a layer and literals (DF199). The tree is
// copied, a layer becomes a volume and an object version. Then the versions and the image are deleted and collected, and the rest moves to
// another store. Every byte and attribute is compared.
func TestDF199GroupLifecycle(t *testing.T) {
	g1CDCSpecific(t, "deleted versions and images are collected")
	r := df198New(t)
	s, cfg := r.s, r.cfg.Peer
	names, files := df198Files(1, 60)
	im := df198Make(t, df198Tar(t, time.Unix(1700000000, 0), names, files))
	r.push("team/app", "v1", im)
	r.settle()
	layer := im.plain[0]
	from := ComposeSource{Tree: r.cfg.Tree, Path: ociPathOf(ociLayerDir, df198Sum(layer)) + ".tar"}

	rng := rand.New(rand.NewPCG(199, 20))
	lab := newDF196Lab(t, s)
	mustOK(t, s.CreateBucket("site"))
	lab.enable("site")
	one, two := string(df150Bytes(rng, 300_000)), string(df150Bytes(rng, 200_000))
	v1, v2 := lab.put("/site/page", one), lab.put("/site/page", two)
	marker := lab.del("/site/page")

	id := newUUIDv7()
	sum := sha256.Sum256(layer)
	src := fmt.Sprintf(`{"bucket":"site","key":"page","version":%q}`, v1)
	code, why, res := df197Apply(t, cfg, "create=1&tree="+id, `{"op":"mkdir","path":"app"}
{"op":"compose","path":"app/old","from":`+src+`,"mode":"0640"}
{"op":"setxattr","path":"app/old","name":"user.from","text":"version one"}
{"op":"setxattr","path":"app","name":"user.dir","text":"d"}
{"op":"mknod","path":"app/pipe","type":"fifo","mode":"0600"}
{"op":"link","path":"app/old","to":"app/same"}
{"op":"symlink","path":"app/to","target":"old"}
{"op":"compose","path":"app/layer","from":{"tree":"`+from.Tree+`","path":"`+from.Path+`"},"sha256":"`+hex.EncodeToString(sum[:])+`"}
{"op":"put","path":"app/mix","text":"head"}
{"op":"append","path":"app/mix","ranges":[{"from":`+src+`,"offset":100,"length":150000},{"zeros":10},{"data":"dGFpbA=="}]}
{"op":"setattr","path":"app","mode":"0750","mtime":"2020-01-02T03:04:05.000000006Z"}
`)
	if code != http.StatusOK || res.Status != "committed" {
		t.Fatalf("%d %s %+v", code, why, res)
	}
	mix := "head" + one[100:150_100] + strings.Repeat("\x00", 10) + "tail"
	exact := func(s *Store, id, dir string) {
		t.Helper()
		st := df150Through(t, df199Reader(t, s, id))
		for p, want := range map[string]string{"old": one, "same": one, "layer": string(layer), "mix": mix} {
			if e := st[treeJoin(dir, p)]; e.data != want {
				t.Fatalf("%s/%s has %d bytes, other than its %d", dir, p, len(e.data), len(want))
			}
		}
		if a := st[treeJoin(dir, "same")]; a.first != treeJoin(dir, "old") || a.nlink != 2 || a.mode != 0o640 {
			t.Fatalf("the link: %+v %d %o", a.first, a.nlink, a.mode)
		}
	}
	exact(s, id, "app")
	for body, want := range map[string]string{
		`{"op":"compose","path":"m","from":{"bucket":"site","key":"page","version":"` + marker + `"}}`:        "NoSuchSource",
		`{"op":"compose","path":"m","from":{"bucket":"site","key":"page"}}`:                                   "NoSuchSource",
		`{"op":"compose","path":"m","from":{"bucket":"site","key":"page","version":"` + v1 + `","etag":"0"}}`: "SourceChanged",
		`{"op":"compose","path":"m","from":{"tree":"` + id + `","tar":true}}`:                                 "InvalidArgument",
		`{"op":"compose","path":"m","ranges":[{"zeros":1}],"chunks":[{"length":1}]}`:                          "InvalidArgument",
		`{"op":"put","path":"m","ranges":[{"zeros":1}]}`:                                                      "InvalidArgument",
		`{"op":"compose","path":"m","ranges":[{"data":"eA=="}],"sha256":"` + strings.Repeat("00", 32) + `"}`:  "ResultMismatch",
		`{"op":"compose","path":"app","from":{"tree":"` + id + `"}}`:                                          "DirectoryNotEmpty",
	} {
		if code, why, _ := df197Apply(t, cfg, "tree="+id, body); why != want || df199Head(t, s, id) != 1 {
			t.Errorf("%s: %d %s, want %s", body, code, why, want)
		}
	}

	// A copy has the special file and all attributes. A file that is replaced has those of its new source only.
	made, err := df199Into(cfg, ComposeInto{Tree: "new"}, nil, ComposeSource{Tree: id, Path: "app"})
	mustOK(t, err)
	exact(s, made.Tree, "")
	whole, part := df197TreeMeta(t, s, id, 1, true), df197Meta{}
	for p, x := range whole {
		if p == "app" || strings.HasPrefix(p, "app/") {
			part[strings.TrimPrefix(strings.TrimPrefix(p, "app"), "/")] = x
		}
	}
	part.same(t, "the copied directory", df197TreeMeta(t, s, made.Tree, 1, true))
	if i, err := df199Reader(t, s, made.Tree).Stat(""); err != nil || i.Mode != 0o750 || i.Mtime.Nanosecond() != 6 {
		t.Fatalf("%+v %v", i, err)
	}
	other := newUUIDv7()
	if code, why, _ = df197Apply(t, cfg, "create=1&tree="+other, `{"op":"put","path":"a","text":"a"}{"op":"setxattr","path":"a","name":"user.x","text":"x"}{"op":"put","path":"b","text":"b"}{"op":"setxattr","path":"b","name":"user.gone","text":"x"}`); code != 200 {
		t.Fatal(code, why)
	}
	_, err = df199Into(cfg, ComposeInto{Tree: other, Path: "b"}, nil, ComposeSource{Tree: other, Path: "a"})
	mustOK(t, err)
	if m := df197TreeMeta(t, s, other, 2, true); m["a"] != m["b"] || m["a"] == m[""] {
		t.Fatalf("%q", m)
	}
	// A batch that reads the generation before lets it go.
	if code, why, res = df197Apply(t, cfg, "keep=1&tree="+other, `{"op":"compose","path":"b","from":{"tree":"`+other+`","generation":1,"path":"b"}}`); code != 200 || res.Dropped != 2 {
		t.Fatal(code, why, res)
	}

	// Out of the registry into a volume, and into a version of an object.
	vol, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, from)
	mustOK(t, err)
	obj, err := postCompose(cfg, &ComposeRequest{Version: 1, Bucket: "site", Key: "page", Sources: []ComposeSource{from}}, nil)
	mustOK(t, err)
	page := lab.page("site", url.Values{"prefix": {"page"}})
	if _, got := lab.want(200, "GET", "/site/page?versionId="+obj.VersionID, ""); got != string(layer) || len(page.Items) != 4 {
		t.Fatalf("%d bytes, %d versions and markers", len(got), len(page.Items))
	}
	lab.want(204, "DELETE", "/site/page?versionId="+v1, "")
	lab.want(204, "DELETE", "/site/page?versionId="+v2, "")
	r.want(202, "DELETE", "/v2/team/app/manifests/v1", nil)
	df199Settle(t, s)
	exact(s, id, "app")
	exact(s, made.Tree, "")

	to := df163Open(t, t.TempDir())
	peer := df145Serve(t, to)
	for _, tree := range []string{id, made.Tree} {
		_, err := transferRoot(rootTransferConfig{Source: cfg, Dest: peer, Kind: fileTreeKind, ID: tree, Workers: 2})
		mustOK(t, err)
		df197TreeMeta(t, s, tree, 1, true).same(t, "the transferred tree", df197TreeMeta(t, to, tree, 1, true))
	}
	exact(to, id, "app")
	rd, err := s.VolumeOpenReader(vol.Volume, 0)
	mustOK(t, err)
	got := make([]byte, len(layer))
	_, err = rd.ReadAt(got, 0)
	mustOK(t, err)
	mustOK(t, rd.Close())
	if !bytes.Equal(got, layer) {
		t.Fatal("the volume of a layer")
	}
	for _, s := range []*Store{s, to} {
		if v, err := s.Verify(true); err != nil || !v.OK() {
			t.Fatalf("%v %+v", err, v.Issues)
		}
	}
}
