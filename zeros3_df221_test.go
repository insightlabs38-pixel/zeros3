package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// An encoder of the REAPI messages that the cache reads, written from the .proto, not from the parser.
func df221Field(num int, b []byte) []byte {
	out := binary.AppendUvarint(nil, uint64(num<<3|2))
	return append(binary.AppendUvarint(out, uint64(len(b))), b...)
}

func df221Varint(num int, v uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(num<<3)), v)
}

func df221Digest(b []byte) []byte {
	sum := sha256.Sum256(b)
	return append(df221Field(1, []byte(hex.EncodeToString(sum[:]))), df221Varint(2, uint64(len(b)))...)
}

// df221Result is an ActionResult: output files (path to content), output directories (path to Tree blob), stdout,
// exit code and a worker name in the execution metadata.
func df221Result(files map[string][]byte, dirs map[string][]byte, stdout []byte, exit int, worker string) []byte {
	var out []byte
	for _, p := range df221Sorted((files)) {
		f := append(df221Field(1, []byte(p)), df221Field(2, df221Digest(files[p]))...)
		out = append(out, df221Field(2, append(f, df221Varint(4, 1)...))...)
	}
	for _, p := range df221Sorted((dirs)) {
		out = append(out, df221Field(3, append(df221Field(1, []byte(p)), df221Field(3, df221Digest(dirs[p]))...))...)
	}
	if exit != 0 {
		out = append(out, df221Varint(4, uint64(exit))...)
	}
	if stdout != nil {
		out = append(out, df221Field(6, df221Digest(stdout))...)
	}
	if worker != "" {
		out = append(out, df221Field(9, df221Field(1, []byte(worker)))...)
	}
	return out
}

func df221Sorted[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// df221Directory is a Directory of files and of directories given as their encoded Directory messages.
func df221Directory(files map[string][]byte, dirs map[string][]byte) []byte {
	var out []byte
	for _, n := range df221Sorted((files)) {
		out = append(out, df221Field(1, append(df221Field(1, []byte(n)), df221Field(2, df221Digest(files[n]))...))...)
	}
	for _, n := range df221Sorted((dirs)) {
		out = append(out, df221Field(2, append(df221Field(1, []byte(n)), df221Field(2, df221Digest(dirs[n]))...))...)
	}
	return out
}

func df221Tree(root []byte, children ...[]byte) []byte {
	out := df221Field(1, root)
	for _, c := range children {
		out = append(out, df221Field(2, c)...)
	}
	return out
}

// df221Ar is a static library in GNU ar's deterministic form.
func df221Ar(members map[string][]byte) []byte {
	out := []byte("!<arch>\n")
	for _, n := range df221Sorted((members)) {
		b := members[n]
		out = append(out, fmt.Sprintf("%-16s%-12d%-6d%-6d%-8o%-10d`\n", n+"/", 0, 0, 0, 0o644, len(b))...)
		out = append(out, b...)
		if len(b)%2 == 1 {
			out = append(out, '\n')
		}
	}
	return out
}

type df221Cache struct {
	t    *testing.T
	s    *Store
	peer syncClientConfig
	tree string
}

func df221New(t *testing.T) *df221Cache {
	t.Helper()
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	resp, data, err := peer.signAndDo(context.Background(), http.MethodPost, zeros3ActionsPath+"?create=1", nil, nil)
	mustOK(t, err)
	var res ActionsCommit
	mustOK(t, json.Unmarshal(data, &res))
	if resp.StatusCode != http.StatusOK || res.Generation != 1 {
		t.Fatalf("%d %s", resp.StatusCode, data)
	}
	return &df221Cache{t: t, s: s, peer: peer, tree: res.Tree}
}

// front starts a front end; it is closed with the test.
func (c *df221Cache) front(mut func(*actionsConfig)) (*actFront, string) {
	c.t.Helper()
	cfg := actionsConfig{Peer: c.peer, Tree: c.tree, Dir: c.t.TempDir(), CacheBytes: 64 << 20, Mbit: 0, MaxBlob: 64 << 20, Log: io.Discard}
	if mut != nil {
		mut(&cfg)
	}
	f, err := newActFront(context.Background(), cfg)
	mustOK(c.t, err)
	ts := httptest.NewServer(f)
	c.t.Cleanup(func() { ts.Close(); f.close() })
	return f, ts.URL
}

func df221Do(t *testing.T, method, url string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	mustOK(t, err)
	if body == nil {
		req.Body = nil
	}
	resp, err := http.DefaultClient.Do(req)
	mustOK(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	mustOK(t, err)
	return resp.StatusCode, b
}

func df221Hex(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func df221Key(s string) string {
	k := sha256.Sum256([]byte("action " + s))
	return hex.EncodeToString(k[:])
}

func df221Put(t *testing.T, url string, blobs ...[]byte) {
	t.Helper()
	for _, b := range blobs {
		sum := sha256.Sum256(b)
		if code, msg := df221Do(t, http.MethodPut, url+"/cas/"+hex.EncodeToString(sum[:]), b); code != http.StatusOK {
			t.Fatalf("put of %d bytes: %d %s", len(b), code, msg)
		}
	}
}

func df221Verify(t *testing.T, c *df221Cache) ActionsVerify {
	t.Helper()
	_, rd, err := c.s.fileTreeAt(c.tree, 0)
	mustOK(t, err)
	defer rd.Close()
	v, err := c.s.actVerify(rd)
	mustOK(t, err)
	if !v.OK {
		t.Fatalf("verify: %+v", v)
	}
	return v
}

// TestDF221Protocol: Bazel's HTTP protocol through a front end, with an independent encoder of results: exact bytes
// back, closures that must be whole, trees of nested directories, repeated and conflicting results, wrong digests,
// a read-only and a pinned view, and a second front end that finds everything after the first is gone.
func TestDF221Protocol(t *testing.T) {
	c := df221New(t)
	_, url := c.front(nil)
	rng := rand.New(rand.NewPCG(221, 1))
	blob := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.IntN(16) + 'a')
		}
		return b
	}
	objA, objB, small, stdout := blob(300_000), blob(70_000), blob(700), []byte("compiled\n")
	lib := df221Ar(map[string][]byte{"a.o": objA, "b.o": objB, "c.o": small})
	leaf := df221Directory(map[string][]byte{"x.h": small}, nil)
	root := df221Directory(map[string][]byte{"lib.a": lib, "empty": nil}, map[string][]byte{"include": leaf})
	tree := df221Tree(root, leaf)
	res := df221Result(map[string][]byte{"out/a.o": objA, "out/b.o": objB}, map[string][]byte{"out/dist": tree}, stdout, 0, "w1")
	key := df221Key("compile")

	// A result before its blobs is refused, and nothing is offered.
	if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, res); code != http.StatusBadRequest || !strings.Contains(string(msg), "does not have") {
		t.Fatalf("%d %s", code, msg)
	}
	if code, _ := df221Do(t, http.MethodGet, url+"/ac/"+key, nil); code != http.StatusNotFound {
		t.Fatalf("an incomplete result was offered: %d", code)
	}
	// A blob under another digest is refused.
	bad := sha256.Sum256([]byte("other"))
	if code, _ := df221Do(t, http.MethodPut, url+"/cas/"+hex.EncodeToString(bad[:]), objA); code != http.StatusBadRequest {
		t.Fatalf("a blob under a wrong digest: %d", code)
	}
	df221Put(t, url, objA, objB, small, stdout, lib, tree)
	// The tree names lib.a, which is there; leaf is inside the tree, not a blob of its own.
	if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, res); code != http.StatusOK {
		t.Fatalf("%d %s", code, msg)
	}
	if code, got := df221Do(t, http.MethodGet, url+"/ac/"+key, nil); code != http.StatusOK || !bytes.Equal(got, res) {
		t.Fatalf("result: %d, %d bytes, want %d", code, len(got), len(res))
	}
	for _, b := range [][]byte{objA, objB, small, stdout, lib, tree, nil} {
		sum := sha256.Sum256(b)
		if code, got := df221Do(t, http.MethodGet, url+"/cas/"+hex.EncodeToString(sum[:]), nil); code != http.StatusOK || !bytes.Equal(got, b) {
			t.Fatalf("blob of %d bytes: %d, %d bytes", len(b), code, len(got))
		}
		if code, _ := df221Do(t, http.MethodHead, url+"/cas/"+hex.EncodeToString(sum[:]), nil); code != http.StatusOK {
			t.Fatalf("HEAD: %d", code)
		}
	}
	none := sha256.Sum256([]byte("never put"))
	if code, _ := df221Do(t, http.MethodGet, url+"/cas/"+hex.EncodeToString(none[:]), nil); code != http.StatusNotFound {
		t.Fatalf("absent blob: %d", code)
	}
	// The same result again, and one that differs only in who ran it, change nothing; other outputs are kept out.
	gen := func() uint64 {
		r, err := c.s.FileTreeRootAt(c.tree, 0)
		mustOK(t, err)
		return r.Gen
	}
	g := gen()
	df221Put(t, url, objA, lib)
	for _, again := range [][]byte{res, df221Result(map[string][]byte{"out/a.o": objA, "out/b.o": objB}, map[string][]byte{"out/dist": tree}, stdout, 0, "w2")} {
		if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, again); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
	}
	other := df221Result(map[string][]byte{"out/a.o": objB, "out/b.o": objB}, nil, stdout, 0, "w3")
	if code, _ := df221Do(t, http.MethodPut, url+"/ac/"+key, other); code != http.StatusOK {
		t.Fatalf("a conflicting result: %d", code)
	}
	if code, got := df221Do(t, http.MethodGet, url+"/ac/"+key, nil); code != http.StatusOK || !bytes.Equal(got, res) {
		t.Fatalf("the first result must stay: %d", code)
	}
	if gen() != g {
		t.Fatalf("repeated puts made generation %d after %d", gen(), g)
	}
	// Two actions with the same outputs share them; an exit code and stdout of their own.
	key2 := df221Key("same output, another key")
	res2 := df221Result(map[string][]byte{"out/a.o": objA}, nil, nil, 1, "")
	if code, _ := df221Do(t, http.MethodPut, url+"/ac/"+key2, res2); code != http.StatusOK {
		t.Fatalf("%d", code)
	}
	// The library's members are chunks of the blobs that are the same object files.
	_, rd, err := c.s.fileTreeAt(c.tree, 0)
	mustOK(t, err)
	chunks := func(sum [32]byte) map[[32]byte]bool {
		info, err := rd.Stat(actPath(actCASDir, sum))
		mustOK(t, err)
		ext, err := rd.st.view.extents(info.Ino, 0, info.Size)
		mustOK(t, err)
		out := map[[32]byte]bool{}
		for _, e := range ext {
			out[e.sum] = true
		}
		return out
	}
	inLib := chunks(sha256.Sum256(lib))
	for _, o := range [][]byte{objA, objB} {
		for sum := range chunks(sha256.Sum256(o)) {
			if !inLib[sum] {
				t.Fatalf("a chunk of an object file of %d bytes is not shared by the library", len(o))
			}
		}
	}
	rd.Close()
	v := df221Verify(t, c)
	if v.Actions != 2 || v.Blobs != 6 {
		t.Fatalf("%+v", v)
	}
	// Another front end, as after a restart of the first, finds both; a pinned one sees its generation and takes nothing.
	_, url2 := c.front(nil)
	if code, got := df221Do(t, http.MethodGet, url2+"/ac/"+key2, nil); code != http.StatusOK || !bytes.Equal(got, res2) {
		t.Fatalf("%d", code)
	}
	pinned := gen()
	_, url3 := c.front(func(cfg *actionsConfig) { cfg.Gen = pinned })
	if code, _ := df221Do(t, http.MethodPut, url3+"/ac/"+df221Key("x"), res2); code != http.StatusForbidden {
		t.Fatalf("a pinned front end took a put: %d", code)
	}
	key3 := df221Key("later")
	if code, _ := df221Do(t, http.MethodPut, url2+"/ac/"+key3, res2); code != http.StatusOK {
		t.Fatalf("%d", code)
	}
	if code, _ := df221Do(t, http.MethodGet, url3+"/ac/"+key3, nil); code != http.StatusNotFound {
		t.Fatalf("a pinned generation shows a later result: %d", code)
	}
	if code, got := df221Do(t, http.MethodGet, url3+"/cas/"+df221Hex(lib), nil); code != http.StatusOK || !bytes.Equal(got, lib) {
		t.Fatalf("%d", code)
	}
}

// df221Src is an actSource of a map.
type df221Src map[actDigest][]byte

func (s df221Src) has(d actDigest) (bool, error) { _, ok := s[d]; return ok, nil }
func (s df221Src) read(d actDigest) ([]byte, error) {
	b, ok := s[d]
	if !ok {
		return nil, fmt.Errorf("absent")
	}
	return b, nil
}

func df221D(b []byte) actDigest { return actDigest{sha256.Sum256(b), int64(len(b))} }

// TestDF221Closure: what a result needs, through trees and through directory blobs, and what is malformed.
func TestDF221Closure(t *testing.T) {
	f1, f2, f3 := []byte("one"), []byte("two"), []byte("three")
	sub := df221Directory(map[string][]byte{"f3": f3}, nil)
	root := df221Directory(map[string][]byte{"f2": f2, "e": nil}, map[string][]byte{"sub": sub})
	tree := df221Tree(root, sub)
	src := df221Src{df221D(f1): f1, df221D(f2): f2, df221D(f3): f3, df221D(tree): tree, df221D(root): root, df221D(sub): sub}
	need := func(res []byte, s df221Src) ([]actDigest, []actDigest, error) {
		r, err := parseActionResult(res)
		if err != nil {
			return nil, nil, err
		}
		return actClosure(r, s)
	}
	n, miss, err := need(df221Result(map[string][]byte{"a": f1}, map[string][]byte{"d": tree}, nil, 0, "w"), src)
	if err != nil || len(miss) != 0 || len(n) != 4 { // f1, tree, f2, f3; the empty file needs nothing
		t.Fatalf("%v %v %v", n, miss, err)
	}
	gone := df221Src{df221D(f1): f1, df221D(tree): tree, df221D(f2): f2}
	if _, miss, err := need(df221Result(nil, map[string][]byte{"d": tree}, nil, 0, ""), gone); err != nil || len(miss) != 1 || miss[0] != df221D(f3) {
		t.Fatalf("%v %v", miss, err)
	}
	// An output directory given as its root Directory blob alone: the graph of directory blobs is walked.
	byRoot := df221Field(3, append(df221Field(1, []byte("d")), df221Field(5, df221Digest(root))...))
	if n, miss, err := need(byRoot, src); err != nil || len(miss) != 0 || len(n) != 4 {
		t.Fatalf("%v %v %v", n, miss, err)
	}
	both := df221Field(3, append(append(df221Field(1, []byte("d")), df221Field(3, df221Digest(tree))...), df221Field(5, df221Digest(root))...))
	if _, _, err := need(both, src); err != nil {
		t.Fatal(err)
	}
	wrong := df221Field(3, append(append(df221Field(1, []byte("d")), df221Field(3, df221Digest(tree))...), df221Field(5, df221Digest(sub))...))
	if _, _, err := need(wrong, src); err == nil {
		t.Fatal("a root that is not the tree's was taken")
	}
	lacking := df221Tree(root) // names sub, which it does not hold
	if _, _, err := need(df221Result(nil, map[string][]byte{"d": lacking}, nil, 0, ""), df221Src{df221D(lacking): lacking, df221D(f2): f2}); err == nil {
		t.Fatal("a tree without one of its directories was taken")
	}
	for name, b := range map[string][]byte{
		"upper-case hash":  df221Field(6, append(df221Field(1, []byte(strings.ToUpper(df221Hex(f1)))), df221Varint(2, 3)...)),
		"short hash":       df221Field(6, append(df221Field(1, []byte("abcd")), df221Varint(2, 1)...)),
		"empty, not empty": df221Field(6, append(df221Field(1, []byte(hex.EncodeToString(make([]byte, 32)))), df221Varint(2, 0)...)),
		"file, no digest":  df221Field(2, df221Field(1, []byte("p"))),
		"cut short":        df221Field(2, df221Digest(f1))[:5],
		"exit code bytes":  df221Field(4, []byte("x")),
	} {
		if _, err := parseActionResult(b); err == nil {
			t.Fatalf("%s: taken", name)
		}
	}
	// Execution metadata does not make results different; outputs do.
	a, _ := parseActionResult(df221Result(map[string][]byte{"a": f1}, nil, f2, 0, "w1"))
	b, _ := parseActionResult(df221Result(map[string][]byte{"a": f1}, nil, f2, 0, "w2"))
	x, _ := parseActionResult(df221Result(map[string][]byte{"a": f3}, nil, f2, 0, "w1"))
	if !bytes.Equal(a.same, b.same) || bytes.Equal(a.same, x.same) {
		t.Fatal("equivalence of results")
	}
}

// TestDF221Trim: age and size bound what stays, never a blob that a staying result names.
func TestDF221Trim(t *testing.T) {
	clock := time.Now()
	ftNow = func() time.Time { return clock }
	t.Cleanup(func() { ftNow = time.Now })
	c := df221New(t)
	f, url := c.front(nil)
	shared := bytes.Repeat([]byte("shared output "), 4000)
	var keys []string
	results := map[string][]byte{}
	for i := range 6 {
		own := bytes.Repeat([]byte(fmt.Sprintf("output %d ", i)), 3000)
		df221Put(t, url, shared, own)
		key := df221Key(fmt.Sprint(i))
		res := df221Result(map[string][]byte{"s": shared, "o": own}, nil, nil, 0, "")
		if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, res); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
		keys, results[key] = append(keys, key), res
		clock = clock.Add(2 * 24 * time.Hour)
	}
	loose := []byte("a blob that no result names, put long ago")
	df221Put(t, url, loose)
	f.close()
	// Results 4 and 5 are recent; 0 is used now, so it stays too.
	f2, url2 := c.front(nil)
	if code, _ := df221Do(t, http.MethodGet, url2+"/ac/"+keys[0], nil); code != http.StatusOK {
		t.Fatal(code)
	}
	f2.close()
	clock = clock.Add(24 * time.Hour)
	res, err := c.s.actCommit(c.tree, &actSet{}, 5*24*time.Hour, 0, 0)
	if err != nil || res.TrimmedActions != 3 || res.TrimmedBlobs != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	_, url3 := c.front(nil)
	for i, key := range keys {
		code, got := df221Do(t, http.MethodGet, url3+"/ac/"+key, nil)
		if stay := i == 0 || i >= 4; stay != (code == http.StatusOK) || stay && !bytes.Equal(got, results[key]) {
			t.Fatalf("result %d: %d", i, code)
		}
	}
	df221Verify(t, c)
	// A bound of bytes drops the least recently used results until the rest fit; shared bytes count once.
	res, err = c.s.actCommit(c.tree, &actSet{}, 0, int64(len(shared))+2*int64(len(bytes.Repeat([]byte("output 0 "), 3000))), 0)
	if err != nil || res.TrimmedActions != 1 || res.TrimmedBlobs != 2 { // its own blob, and the loose one, older than an hour
		t.Fatalf("%+v %v", res, err)
	}
	v := df221Verify(t, c)
	if v.Actions != 2 || v.Blobs != 3 {
		t.Fatalf("%+v", v)
	}
}

// TestDF221AfterTrim: a front end that knew blobs before another client trimmed them takes them again when they are put.
func TestDF221AfterTrim(t *testing.T) {
	clock := time.Now()
	ftNow = func() time.Time { return clock }
	t.Cleanup(func() { ftNow = time.Now })
	c := df221New(t)
	_, url := c.front(nil)
	out := bytes.Repeat([]byte("trimmed output "), 4000)
	res := df221Result(map[string][]byte{"o": out}, nil, nil, 0, "")
	df221Put(t, url, out)
	if code, _ := df221Do(t, http.MethodPut, url+"/ac/"+df221Key("t"), res); code != http.StatusOK {
		t.Fatal(code)
	}
	if code, _ := df221Do(t, http.MethodGet, url+"/cas/"+df221Hex(out), nil); code != http.StatusOK {
		t.Fatal(code)
	}
	clock = clock.Add(48 * time.Hour)
	if r, err := c.s.actCommit(c.tree, &actSet{}, 24*time.Hour, 0, 0); err != nil || r.TrimmedActions != 1 || r.TrimmedBlobs != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	// It may still give the blob from chunks it keeps, proven by its digest; it must not take it for stored.
	if code, got := df221Do(t, http.MethodGet, url+"/cas/"+df221Hex(out), nil); code != http.StatusNotFound && !bytes.Equal(got, out) {
		t.Fatalf("a trimmed blob: %d", code)
	}
	df221Put(t, url, out)
	if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+df221Key("t"), res); code != http.StatusOK {
		t.Fatalf("the result again: %d %s", code, msg)
	}
	df221Verify(t, c)
}

// TestDF221Writers: two front ends put overlapping results at once; every one is published whole, none twice.
func TestDF221Writers(t *testing.T) {
	c := df221New(t)
	_, url1 := c.front(nil)
	_, url2 := c.front(nil)
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for w, url := range []string{url1, url2} {
		for g := range 4 {
			wg.Go(func() {
				for i := range 12 {
					n := (g*12 + i) % 30 // half of them are put by both
					out := bytes.Repeat([]byte(fmt.Sprintf("result %d ", n)), 500+n*97)
					sum := sha256.Sum256(out)
					if code, msg := df221Do(t, http.MethodPut, url+"/cas/"+hex.EncodeToString(sum[:]), out); code != http.StatusOK {
						errs <- fmt.Sprintf("writer %d: %d %s", w, code, msg)
						return
					}
					res := df221Result(map[string][]byte{"o": out}, nil, nil, 0, fmt.Sprint("w", w))
					if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+df221Key(fmt.Sprint(n)), res); code != http.StatusOK {
						errs <- fmt.Sprintf("writer %d: %d %s", w, code, msg)
						return
					}
				}
			})
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	v := df221Verify(t, c)
	if v.Actions != 30 || v.Blobs != 30 {
		t.Fatalf("%+v", v)
	}
	for n := range 30 {
		out := bytes.Repeat([]byte(fmt.Sprintf("result %d ", n)), 500+n*97)
		code, got := df221Do(t, http.MethodGet, url2+"/ac/"+df221Key(fmt.Sprint(n)), nil)
		r, err := parseActionResult(got)
		if code != http.StatusOK || err != nil || len(r.files) != 1 || r.files[0] != df221D(out) {
			t.Fatalf("result %d: %d %v", n, code, err)
		}
	}
}

// TestDF221SameKey: results of one action that wait together go into commits one after the other, the first one wins.
func TestDF221SameKey(t *testing.T) {
	c := df221New(t)
	f, url := c.front(nil)
	a, b := bytes.Repeat([]byte("first "), 3000), bytes.Repeat([]byte("second "), 3000)
	df221Put(t, url, a, b)
	f.close() // the committer is gone: what follows waits until commitNow is called
	key, _ := actSumOf(df221Key("one action"))
	var ps []*actPending
	for i, out := range [][]byte{a, a, b} {
		ps = append(ps, &actPending{key: key, result: df221Result(map[string][]byte{"o": out}, nil, nil, 0, fmt.Sprint("w", i)), done: make(chan struct{})})
	}
	f.mu.Lock()
	f.pending = ps
	f.mu.Unlock()
	for range ps {
		f.commitNow(true)
	}
	want := []string{"added", "same", "kept"}
	for i, p := range ps {
		<-p.done
		if p.err != nil || p.out.Status != want[i] {
			t.Fatalf("result %d: %+v %v", i, p.out, p.err)
		}
	}
	_, url2 := c.front(nil)
	if code, got := df221Do(t, http.MethodGet, url2+"/ac/"+df221Key("one action"), nil); code != http.StatusOK || !bytes.Equal(got, ps[0].result) {
		t.Fatalf("%d", code)
	}
}

// TestDF221Reopen: a store closed and opened again serves the same results; a front end that stops before its
// blobs are published loses only those, and a result that needs them is refused, not offered.
func TestDF221Reopen(t *testing.T) {
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	peer := df145Serve(t, s)
	c := &df221Cache{t: t, s: s, peer: peer}
	resp, data, err := peer.signAndDo(context.Background(), http.MethodPost, zeros3ActionsPath+"?create=1", nil, nil)
	mustOK(t, err)
	var cr ActionsCommit
	mustOK(t, json.Unmarshal(data, &cr))
	if resp.StatusCode != http.StatusOK {
		t.Fatal(resp.StatusCode)
	}
	c.tree = cr.Tree
	f, url := c.front(nil)
	out := bytes.Repeat([]byte("kept output "), 9000)
	df221Put(t, url, out)
	res := df221Result(map[string][]byte{"o": out}, nil, nil, 0, "")
	if code, _ := df221Do(t, http.MethodPut, url+"/ac/"+df221Key("kept"), res); code != http.StatusOK {
		t.Fatal(code)
	}
	late := bytes.Repeat([]byte("unpublished "), 9000)
	df221Put(t, url, late)
	f.mu.Lock()
	clear(f.staged) // as if the process had been killed before its next commit
	f.mu.Unlock()
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	c.s, c.peer = s, df145Serve(t, s)
	_, url2 := c.front(nil)
	if code, got := df221Do(t, http.MethodGet, url2+"/ac/"+df221Key("kept"), nil); code != http.StatusOK || !bytes.Equal(got, res) {
		t.Fatalf("after reopen: %d", code)
	}
	if code, got := df221Do(t, http.MethodGet, url2+"/cas/"+df221Hex(out), nil); code != http.StatusOK || !bytes.Equal(got, out) {
		t.Fatalf("blob after reopen: %d", code)
	}
	if code, _ := df221Do(t, http.MethodPut, url2+"/ac/"+df221Key("late"), df221Result(map[string][]byte{"o": late}, nil, nil, 0, "")); code != http.StatusBadRequest {
		t.Fatalf("a result whose blob was never published: %d", code)
	}
	df221Verify(t, c)
}

// FuzzDF221Messages: the parsers of results, trees and messages refuse what they cannot read, and never panic.
func FuzzDF221Messages(f *testing.F) {
	f1 := []byte("x")
	root := df221Directory(map[string][]byte{"f": f1}, nil)
	f.Add(df221Result(map[string][]byte{"a": f1}, map[string][]byte{"d": df221Tree(root)}, f1, 3, "w"))
	f.Add(df221Tree(root, root))
	f.Add((&actSet{actions: []actEntry{{how: actHit, result: []byte{1, 2}}}, used: [][32]byte{{1}}}).encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if r, err := parseActionResult(b); err == nil {
			actClosure(r, df221Src{})
		}
		parseActTree(b)
		parseActDirectory(b)
		if m, err := parseActSet(b); err == nil {
			if again, err := parseActSet(m.encode()); err != nil || len(again.actions) != len(m.actions) {
				t.Fatalf("%v", err)
			}
		}
	})
}

// TestDF221Cuts: an archive is cut at its members, as each member is cut alone; what is not one is cut by content,
// and every cut gives the file back.
func TestDF221Cuts(t *testing.T) {
	rng := rand.New(rand.NewPCG(221, 9))
	member := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.IntN(7) + 'a')
		}
		return b
	}
	cut := func(b []byte) (ociFile, map[[32]byte]ociSrc) {
		f, err := os.CreateTemp(t.TempDir(), "blob")
		mustOK(t, err)
		_, err = f.Write(b)
		mustOK(t, err)
		file, src, err := actCut(f, int64(len(b)), sha256.Sum256(b))
		mustOK(t, err)
		// The pieces give the file back.
		var got []byte
		for _, p := range file.pieces {
			if p.chunk < 0 {
				got = append(got, make([]byte, p.n)...)
				continue
			}
			x := src[file.chunks[p.chunk].sum]
			data, err := x.read(f)
			mustOK(t, err)
			got = append(got, data[p.off:p.off+p.n]...)
		}
		if file.how == ociInline {
			got = file.data
		}
		f.Close()
		if !bytes.Equal(got, b) {
			t.Fatalf("a cut of %d bytes gives %d other bytes", len(b), len(got))
		}
		return file, src
	}
	a, b, c := member(400_000), member(9000), member(300)
	gnu := df221Ar(map[string][]byte{"a.o": a, "b.o": b, "c.o": c})
	bsd := append([]byte("!<arch>\n"), fmt.Sprintf("%-16s%-12d%-6d%-6d%-8o%-10d`\n", "#1/20", 0, 0, 0, 0o644, len(b)+20)...)
	bsd = append(append(bsd, []byte("a_long_member_name.o")...), b...)
	for name, x := range map[string]struct {
		file    []byte
		members [][]byte
	}{"gnu": {gnu, [][]byte{a, b}}, "bsd": {bsd, [][]byte{b}}} {
		lib, _ := cut(x.file)
		have := map[[32]byte]bool{}
		for _, ch := range lib.chunks {
			have[ch.sum] = true
		}
		for _, m := range x.members {
			alone, _ := cut(m)
			for _, ch := range alone.chunks {
				if !have[ch.sum] {
					t.Fatalf("%s: a member of %d bytes shares no chunk with itself alone", name, len(m))
				}
			}
		}
	}
	broken := slices.Clone(gnu)
	copy(broken[8+58:], "xx") // the first header ends wrongly: the rest is cut by content
	if lib, _ := cut(broken); len(lib.chunks) == 0 {
		t.Fatal("no chunks")
	}
	cut(member(5000))
	if small, _ := cut(member(100)); small.how != ociInline {
		t.Fatal("a small blob goes inline")
	}
}

// TestDF221Broken: a tree written by other means (an import, an edit) can hold a result whose blob is missing and a blob
// under a wrong name: lookups do not offer the one, verify names both.
func TestDF221Broken(t *testing.T) {
	c := df221New(t)
	f, url := c.front(nil)
	out := bytes.Repeat([]byte("present "), 1000)
	df221Put(t, url, out)
	f.close()
	gone := []byte("never stored")
	whole, broken := df221Key("whole"), df221Key("broken")
	tr, err := c.s.FileTreeOpen(c.tree, 0)
	mustOK(t, err)
	wk, _ := actSumOf(whole)
	bk, _ := actSumOf(broken)
	wrong := sha256.Sum256([]byte("a name"))
	files := []ociFile{
		{path: actPath(actACDir, wk), how: ociInline, data: df221Result(map[string][]byte{"o": out}, nil, nil, 0, "")},
		{path: actPath(actACDir, bk), how: ociInline, data: df221Result(map[string][]byte{"o": out, "p": gone}, nil, nil, 0, "")},
		{path: actPath(actCASDir, wrong), how: ociInline, data: []byte("other bytes")},
	}
	for i := range files {
		files[i].size = int64(len(files[i].data))
		mustOK(t, tr.MkdirAll(path.Dir(files[i].path), 0o755))
	}
	mustOK(t, tr.write(func() error { return tr.ociApply(&ociSet{files: files}, make([][]ftExt, len(files))) }))
	_, err = tr.Commit()
	mustOK(t, err)
	tr.Close()
	_, url2 := c.front(nil)
	if code, _ := df221Do(t, http.MethodGet, url2+"/ac/"+whole, nil); code != http.StatusOK {
		t.Fatalf("whole: %d", code)
	}
	if code, _ := df221Do(t, http.MethodGet, url2+"/ac/"+broken, nil); code != http.StatusNotFound {
		t.Fatalf("a result whose blob is missing was offered: %d", code)
	}
	_, rd, err := c.s.fileTreeAt(c.tree, 0)
	mustOK(t, err)
	v, err := c.s.actVerify(rd)
	rd.Close()
	mustOK(t, err)
	if v.OK || len(v.Broken) != 1 || v.Broken[0] != broken || len(v.Bad) != 1 {
		t.Fatalf("%+v", v)
	}
}
