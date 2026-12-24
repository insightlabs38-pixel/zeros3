package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df178Runs checks the run arithmetic of patterns against bytes put together one by one.
func TestDF178Runs(t *testing.T) {
	rng := rand.New(rand.NewPCG(178, 1))
	for range 3000 {
		w := &ftWeave{}
		rows, need := 1+rng.Int64N(9), int64(0)
		for range 1 + rng.IntN(4) {
			l := ftLane{run: 1 + rng.Int64N(20), start: rng.Int64N(40)}
			l.stride = 1 + rng.Int64N(60)
			need = max(need, l.start+(rows-1)*l.stride+l.run)
			w.lanes = append(w.lanes, l)
		}
		for left := need; left > 0; {
			n := min(left, 1+rng.Int64N(50))
			w.src = append(w.src, ftSource{clen: n, n: n})
			left -= n
		}
		w.seal()
		s, pat := make([]byte, need), []byte(nil)
		for i := range s {
			s[i] = byte(rng.Uint32())
		}
		for r := range rows {
			for _, l := range w.lanes {
				pat = append(pat, s[l.start+r*l.stride:][:l.run]...)
			}
		}
		at := rng.Int64N(w.period)
		end := at + 1 + rng.Int64N(int64(len(pat))-at)
		got, n := make([]byte, end-at), int64(0)
		for i := range w.src {
			v := w.ends[i] - w.src[i].n
			w.runs(at, end, v, w.src[i].n, func(to, from, k int64) {
				if k <= 0 || from < 0 || from+k > w.src[i].n {
					t.Fatalf("a run of %d at %d of a source of %d", k, from, w.src[i].n)
				}
				copy(got[to:to+k], s[v+from:])
				n += k
			})
		}
		if n != end-at || !bytes.Equal(got, pat[at:end]) {
			t.Fatalf("%d of %d bytes: lanes %v, [%d, %d)", n, end-at, w.lanes, at, end)
		}
	}
}

type df178Reply struct {
	status int
	h      http.Header
	body   []byte
}

func df178Do(t *testing.T, c syncClientConfig, method, path string, body []byte, h map[string]string) df178Reply {
	t.Helper()
	resp, err := c.signAndDoStream(context.Background(), method, path, body, h)
	mustOK(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	mustOK(t, err)
	return df178Reply{resp.StatusCode, resp.Header, b}
}

var df178Vary = regexp.MustCompile(`<LastModified>[^<]*</LastModified>|<ETag>[^<]*</ETag>|<Name>[^<]*</Name>|<Resource>[^<]*</Resource>|<RequestId>[^<]*</RequestId>`)

// TestDF178Names holds the S3 names of a generation against a bucket with the same files: both answer alike to lists, HEAD,
// GET, ranges and conditions, and nothing can be written.
func TestDF178Names(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	mustOK(t, s.CreateBucket("real"))
	rng := rand.New(rand.NewPCG(178, 2))
	w := df150New(t, s)
	files := map[string][]byte{}
	put := func(name string, n int) {
		files[name] = df150Bytes(rng, n)
		mustOK(t, w.MkdirAll(filepath.Dir(name), 0o755))
		df150Put(t, w, name, files[name])
		_, err := s.PutObject("real", name, files[name], "", nil)
		mustOK(t, err)
	}
	for i, name := range []string{"a", "a.b", "a-b", "b/x", "b/y/z", "b/y0", "b.c/d", "b0", "c/ä €", "c/&<>", "c/%41", "c/+ ", "empty", "z/z/z/z"} {
		put(name, []int{0, 100, 5000, 300_000}[i%4])
	}
	put("big", 9<<20+17)
	mustOK(t, w.Mkdir("hollow", 0o755))
	mustOK(t, w.Mkdir("hollow/more", 0o755))
	mustOK(t, w.Symlink("a", "link"))
	first := df150Commit(t, w)
	pinned, head := "/"+treeBucketName(first.Tree, first.Gen), "/tree-"+first.Tree

	list := func(bucket, q string) string {
		r := df178Do(t, c, "GET", bucket+"?"+q, nil, nil)
		if r.status != 200 {
			t.Fatalf("list %s: %d %s", q, r.status, r.body)
		}
		return df178Vary.ReplaceAllString(string(r.body), "")
	}
	for _, prefix := range []string{"", "a", "b", "b/", "b/y", "b/y/", "c/", "h", "l", "zz", "big"} {
		for _, delim := range []string{"", "/", ".", "y"} {
			for _, most := range []string{"1000", "3", "1", "0"} {
				token := ""
				for {
					q := url.Values{"list-type": {"2"}, "prefix": {prefix}, "delimiter": {delim}, "max-keys": {most}, "encoding-type": {"url"}}
					if token != "" {
						q.Set("continuation-token", token)
					}
					x := strings.ReplaceAll(q.Encode(), "+", "%20")
					want := list("/real", x)
					if got := list(pinned, x); got != want {
						t.Fatalf("prefix %q delimiter %q most %s:\n%s\nwant\n%s", prefix, delim, most, got, want)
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
	for name, b := range files {
		p := (&url.URL{Path: "/" + name}).EscapedPath()
		for _, rg := range []string{"", "bytes=0-7", "bytes=10-", "bytes=-9", fmt.Sprintf("bytes=%d-%d", len(b)/3, len(b)/2), fmt.Sprintf("bytes=%d-", len(b)), "bytes=0-99999999", "bytes=1-2,4-5"} {
			h := map[string]string{}
			if rg != "" {
				h["Range"] = rg
			}
			for _, m := range []string{"GET", "HEAD"} {
				got, want := df178Do(t, c, m, pinned+p, nil, h), df178Do(t, c, m, "/real"+p, nil, h)
				if got.status != want.status || !bytes.Equal(df178Vary.ReplaceAll(got.body, nil), df178Vary.ReplaceAll(want.body, nil)) ||
					want.status < 400 && got.h.Get("Content-Length") != want.h.Get("Content-Length") || got.h.Get("Content-Range") != want.h.Get("Content-Range") {
					t.Fatalf("%s %s %q: %d %v, a bucket says %d %v", m, name, rg, got.status, got.h, want.status, want.h)
				}
			}
		}
	}
	r := df178Do(t, c, "HEAD", pinned+"/big", nil, nil)
	tag := r.h.Get("Etag")
	for h, want := range map[string]int{"If-Match": 200, "If-None-Match": 304} {
		if got := df178Do(t, c, "GET", pinned+"/big", nil, map[string]string{h: tag}).status; got != want {
			t.Errorf("%s: %d", h, got)
		}
	}
	if got := df178Do(t, c, "GET", pinned+"/big", nil, map[string]string{"If-Match": `"x"`}).status; got != 412 {
		t.Errorf("another ETag: %d", got)
	}

	// What is not there, and what may not be.
	for path, want := range map[string]int{"/hollow": 404, "/hollow/": 404, "/link": 404, "/a/": 404, "/a/b": 404, "//a": 404, "/b//x": 404, "/b/../a": 404, "/" + strings.Repeat("n", 300): 404, "?uploads": 501, "?location": 200} {
		if got := df178Do(t, c, "GET", pinned+path, nil, nil); got.status != want {
			t.Errorf("GET %s: %d %s", path, got.status, got.body)
		}
	}
	for _, x := range [][2]string{{"PUT", "/a"}, {"DELETE", "/a"}, {"POST", "/a?uploads"}, {"PUT", ""}, {"DELETE", ""}, {"POST", "?delete"}} {
		for _, b := range []string{pinned, head} {
			if got := df178Do(t, c, x[0], b+x[1], nil, nil); got.status != 403 {
				t.Errorf("%s %s: %d %s", x[0], x[1], got.status, got.body)
			}
		}
	}
	if b := df178Do(t, c, "GET", "/", nil, nil).body; bytes.Contains(b, []byte("tree-")) {
		t.Errorf("ListBuckets names a generation: %s", b)
	}
	for _, b := range []string{treeBucketName(first.Tree, 99), "tree-" + newUUIDv7(), "tree-" + first.Tree + "-01", "tree-" + first.Tree + "-0", "tree-" + first.Tree + "x", "tree-x"} {
		if got := df178Do(t, c, "GET", "/"+b+"/a", nil, nil); got.status != 404 || !bytes.Contains(got.body, []byte("NoSuchBucket")) {
			t.Errorf("%s: %d %s", b, got.status, got.body)
		}
	}

	// The head moves, a generation does not.
	df150Put(t, w, "a.b", []byte("new"))
	df150Commit(t, w)
	if a, b := df178Do(t, c, "GET", head+"/a.b", nil, nil), df178Do(t, c, "GET", pinned+"/a.b", nil, nil); string(a.body) != "new" || !bytes.Equal(b.body, files["a.b"]) || a.h.Get("Etag") == b.h.Get("Etag") {
		t.Errorf("head %q, generation %q", a.body, b.body)
	}
	// A bucket of that name goes first.
	mustOK(t, s.CreateBucket(head[1:]))
	if got := df178Do(t, c, "GET", head+"/a", nil, nil); got.status != 404 || !bytes.Contains(got.body, []byte("NoSuchKey")) {
		t.Errorf("a real bucket: %d %s", got.status, got.body)
	}
	if got := df178Do(t, c, "PUT", head+"/a", []byte("mine"), nil); got.status != 200 {
		t.Errorf("a real bucket: %d %s", got.status, got.body)
	}
}

// TestDF178AbsoluteForm: a request line may hold the whole URL (RFC 9112, 3.2.2); the signature covers its path.
func TestDF178AbsoluteForm(t *testing.T) {
	for in, want := range map[string][2]string{
		"/b/k?x=1": {"/b/k", "x=1"}, "http://h:1/b/k?x=1": {"/b/k", "x=1"}, "HTTPS://h": {"/", ""}, "http://h?x=http://y/": {"/", "x=http://y/"},
		"/http://h/k": {"/http://h/k", ""}, "ftp://h/k": {"ftp://h/k", ""}, "/k?u=http://h/z": {"/k", "u=http://h/z"},
	} {
		if p, q := splitRawRequestURI(in); p != want[0] || q != want[1] {
			t.Errorf("%s: %q %q", in, p, q)
		}
	}
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	_, err := s.PutObject("b", "k", []byte("content"), "", nil)
	mustOK(t, err)
	u, err := url.Parse(c.Endpoint)
	mustOK(t, err)
	req, err := http.NewRequest("GET", c.Endpoint+"/b/k", nil)
	mustOK(t, err)
	signTestRequest(t, req, testSigner{c.Creds.AccessKeyID, c.Creds.SecretAccessKey, c.Region}, "/b/k", "", nil, time.Now(), nil)
	ask := func(target string) string {
		conn, err := net.Dial("tcp", u.Host)
		mustOK(t, err)
		defer conn.Close()
		fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n", target, u.Host)
		req.Header.Write(conn)
		io.WriteString(conn, "\r\n")
		b, err := io.ReadAll(conn)
		mustOK(t, err)
		return string(b)
	}
	if got := ask(c.Endpoint + "/b/k"); !strings.HasPrefix(got, "HTTP/1.1 200") || !strings.HasSuffix(got, "content") {
		t.Errorf("absolute form: %s", got)
	}
	if got := ask(c.Endpoint + "/b/other"); !strings.HasPrefix(got, "HTTP/1.1 403") {
		t.Errorf("another path under this signature: %s", got)
	}
}

// TestDF178Boxes asks a server for random boxes of every layout and holds them against the state.
func TestDF178Boxes(t *testing.T) {
	rng := rand.New(rand.NewPCG(178, 3))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	host, id := t.TempDir(), ""
	for n, kind := range []int{0, 5, 8, 9, 1} {
		res, err := s.CheckpointSave(state.layout(t, host, kind), id, 0, nil, false, false)
		mustOK(t, err)
		id = res.Root.Tree
		d, err := describeCheckpoint(c, id, 0, true)
		mustOK(t, err)
		if !d.Status.Complete || len(d.Tensors) != len(state) || d.Generation != uint64(n+1) {
			t.Fatalf("layout %d: %+v", kind, d)
		}
		for range 6 {
			var req CheckpointRequest
			want := map[string][]byte{}
			shape := map[string][]int{}
			for i := range 1 + rng.IntN(12) {
				x := state[rng.IntN(len(state))]
				r0, c0 := rng.IntN(x.shape[0]), rng.IntN(x.shape[1])
				r1, c1 := r0+rng.IntN(x.shape[0]-r0+1), c0+rng.IntN(x.shape[1]-c0+1)
				b := CheckpointBox{Name: x.name, As: fmt.Sprintf("box %d", i), From: []int64{int64(r0), int64(c0)}, To: []int64{int64(r1), int64(c1)}}
				if rng.IntN(4) == 0 {
					b.From, b.To, r0, c0, r1, c1 = nil, nil, 0, 0, x.shape[0], x.shape[1]
				}
				req.Tensors = append(req.Tensors, b)
				want[b.As], shape[b.As] = x.box(r0, r1, c0, c1), []int{r1 - r0, c1 - c0}
			}
			var out bytes.Buffer
			mustOK(t, fetchCheckpoint(c, id, uint64(n+1), &req, &out))
			df178Safetensors(t, out.Bytes(), want, shape)
		}
	}
	// By name, without the names of boxes; and what cannot be answered.
	var out bytes.Buffer
	mustOK(t, fetchCheckpoint(c, id, 0, &CheckpointRequest{Match: `^layers\.[02]\.`}, &out))
	want := map[string][]byte{state[0].name: state[0].data, state[2].name: state[2].data}
	df178Safetensors(t, out.Bytes(), want, map[string][]int{state[0].name: state[0].shape, state[2].name: state[2].shape})
	name := state[0].name
	for _, x := range []CheckpointRequest{
		{Tensors: []CheckpointBox{{Name: "none"}}},
		{Tensors: []CheckpointBox{{Name: name, From: []int64{0}, To: []int64{1}}}},
		{Tensors: []CheckpointBox{{Name: name, From: []int64{0, 0}}}},
		{Tensors: []CheckpointBox{{Name: name, From: []int64{0, -1}, To: []int64{1, 1}}}},
		{Tensors: []CheckpointBox{{Name: name, From: []int64{2, 0}, To: []int64{1, 1}}}},
		{Tensors: []CheckpointBox{{Name: name, From: []int64{0, 0}, To: []int64{1, 1 << 40}}}},
		{Tensors: []CheckpointBox{{Name: name}, {Name: name}}},
		{Tensors: []CheckpointBox{{Name: name, Format: "torch"}}},
		{Match: "("},
	} {
		var no *peerRefusal
		if err := fetchCheckpoint(c, id, 0, &x, io.Discard); !errors.As(err, &no) || no.status != 400 {
			t.Errorf("%+v: %v", x, err)
		}
	}
	for _, x := range [][2]string{{"GET", "tree=" + newUUIDv7()}, {"GET", "tree=" + id + "&generation=77"}, {"DELETE", "tree=" + id}} {
		if got := df178Do(t, c, x[0], zeros3CheckpointPath+"?"+x[1], nil, nil).status; got != 404 {
			t.Errorf("%v: %d", x, got)
		}
	}
	if n := len(s.ckLayouts.kept); n != ckLayoutsKept {
		t.Errorf("%d layouts are kept", n)
	}
	if n := len(s.vols.readers); n != 0 {
		t.Errorf("%d generations are still held", n)
	}
}

// df178Safetensors reads a file by the format's text.
func df178Safetensors(t *testing.T, b []byte, want map[string][]byte, shape map[string][]int) {
	t.Helper()
	n := int(binary.LittleEndian.Uint64(b))
	var h map[string]struct {
		DType string `json:"dtype"`
		Shape []int  `json:"shape"`
		At    [2]int `json:"data_offsets"`
	}
	mustOK(t, json.Unmarshal(b[8:8+n], &h))
	b = b[8+n:]
	total := 0
	for k, w := range want {
		x := h[k]
		if total += x.At[1] - x.At[0]; !bytes.Equal(b[x.At[0]:x.At[1]], w) || !slices.Equal(x.Shape, shape[k]) {
			t.Fatalf("%s: %+v, want %d bytes of shape %v", k, x, len(w), shape[k])
		}
	}
	if len(h) != len(want) || total != len(b) {
		t.Fatalf("%d tensors in %d bytes, want %d", len(h), len(b), len(want))
	}
}

// df178Same compares directories in content, kinds, modes, links and times.
func df178Same(t *testing.T, got, want string, sel func(string) bool) {
	t.Helper()
	w := df150Host(t, want)
	if sel != nil {
		maps.DeleteFunc(w, func(p string, e df150Entry) bool { return e.typ != fs.ModeDir && !sel(p) })
	}
	if d := w.diff(df150Host(t, got)); d != "" {
		t.Fatalf("%s is not %s:\n%s", got, want, d)
	}
	for p, e := range w {
		if e.typ != fs.ModeSymlink {
			a, err1 := os.Stat(filepath.Join(got, p))
			b, err2 := os.Stat(filepath.Join(want, p))
			if err1 != nil || err2 != nil || !a.ModTime().Equal(b.ModTime()) {
				t.Fatalf("%s: time %v, want %v (%v %v)", p, a.ModTime(), b.ModTime(), err1, err2)
			}
		}
	}
}

// df178Alone checks that a restore left nothing beside its result.
func df178Alone(t *testing.T, dir string) {
	t.Helper()
	in, err := os.ReadDir(dir)
	mustOK(t, err)
	for _, e := range in {
		if strings.HasPrefix(e.Name(), ".zeros3-") {
			t.Fatalf("%s was left behind", e.Name())
		}
	}
}

type df178Run struct {
	t             *testing.T
	s             *Store
	c             syncClientConfig
	online        bool
	mbit, workers int
}

func (r *df178Run) restore(cfg treeRestoreConfig) (TreeRestoreResult, error) {
	r.t.Helper()
	if r.online {
		cfg.Source = &treePeer{cfg: r.c, workers: cmp.Or(r.workers, 4), mbit: r.mbit}
	} else {
		cfg.Source = &treeStore{s: r.s}
	}
	defer cfg.Source.close()
	return restoreTree(context.Background(), cfg)
}

func (r *df178Run) ok(cfg treeRestoreConfig) TreeRestoreResult {
	r.t.Helper()
	res, err := r.restore(cfg)
	mustOK(r.t, err)
	return res
}

// TestDF178Restore restores layouts of one state from nothing, from every other layout, over one another, and after losses
// and damage: the directory is always the generation, sources stay as they are, and what the host has is not fetched.
func TestDF178Restore(t *testing.T) {
	for _, online := range []bool{true, false} {
		t.Run(fmt.Sprintf("online=%v", online), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(178, 4))
			state := df162Make(rng)
			total := int64(0)
			for _, x := range state {
				total += int64(len(x.data))
			}
			s := df163Open(t, t.TempDir())
			r := &df178Run{t, s, df145Serve(t, s), online, 0, 0}
			host, work, id := t.TempDir(), t.TempDir(), ""
			var dirs []string
			for _, kind := range []int{0, 4, 9, 8} {
				d := state.layout(t, host, kind)
				res, err := s.CheckpointSave(d, id, 0, nil, false, false)
				mustOK(t, err)
				id, dirs = res.Root.Tree, append(dirs, d)
			}
			cfg := func(gen int, out string) treeRestoreConfig {
				return treeRestoreConfig{Tree: id, Gen: uint64(gen + 1), Out: filepath.Join(work, out)}
			}
			for g, d := range dirs { // from nothing
				x := cfg(g, fmt.Sprintf("plain%d", g))
				if res := r.ok(x); res.Local+res.Unchanged+res.Unproven != 0 || res.Generation != uint64(g+1) {
					t.Fatalf("%+v", res)
				}
				df178Same(t, x.Out, d, nil)
			}
			edges := total / 4 // chunks are large against these tensors
			for from := range dirs {
				for to := range dirs {
					func() {
						have := TreeHave{Dir: filepath.Join(work, fmt.Sprintf("plain%d", from))}
						was := df150Host(t, have.Dir)
						if rng.IntN(2) == 0 { // named, where the directory does not say it itself
							mustOK(t, syscall.Removexattr(have.Dir, rsOrigin))
							defer syscall.Setxattr(have.Dir, rsOrigin, []byte(volKeyOf(id, uint64(from+1))), 0)
							have.Tree, have.Gen = id, uint64(from+1)
						}
						x := cfg(to, fmt.Sprintf("from%dto%d", from, to))
						x.Have = []TreeHave{have}
						res := r.ok(x)
						if res.Fetched+res.Ranges > edges {
							t.Errorf("%d to %d: %d of %d bytes were fetched: %+v", from, to, res.Fetched+res.Ranges, total, res)
						}
						df178Same(t, x.Out, dirs[to], nil)
						if d := was.diff(df150Host(t, have.Dir)); d != "" {
							t.Fatalf("a source changed:\n%s", d)
						}
					}()
				}
			}
			// One directory through all of them, and once more to where it is.
			out := ""
			for _, to := range []int{1, 2, 2, 0, 3, 1} {
				x := cfg(to, "moving")
				x.Update, x.Delete, out = true, true, x.Out
				res := r.ok(x)
				df178Same(t, x.Out, dirs[to], nil)
				if res = r.ok(x); res.Written != 0 || res.Unchanged != res.Files {
					t.Errorf("nothing changed: %+v", res)
				}
				df178Same(t, x.Out, dirs[to], nil)
			}
			// A rank is lost, another is damaged, and one is short.
			names := df178Names(t, out)
			for n, hurt := range []func(p string){
				func(p string) { mustOK(t, os.Remove(p)) },
				func(p string) {
					b, err := os.ReadFile(p)
					mustOK(t, err)
					b[len(b)/2] ^= 1
					mustOK(t, os.WriteFile(p, b, 0o644))
				},
				func(p string) { i, err := os.Stat(p); mustOK(t, err); mustOK(t, os.Truncate(p, i.Size()/2)) },
			} {
				hurt(filepath.Join(out, names[n]))
				x := cfg(1, "moving")
				x.Update = true
				res := r.ok(x)
				df178Same(t, x.Out, dirs[1], nil)
				if res.Unchanged != res.Files-1 || res.Unproven != 0 || res.Written > df178Size(t, dirs[1], names[n])*5/4 {
					t.Errorf("case %d: %+v", n, res)
				}
			}
			// The ranks of one host.
			sel := func(p string) bool { return p == names[2] }
			x := cfg(1, "one")
			x.Files = sel
			r.ok(x)
			df178Same(t, x.Out, dirs[1], sel)
			x.Update = true
			if res := r.ok(x); res.Unchanged != 1 && res.Unproven == 0 {
				t.Errorf("%+v", res)
			}
			df178Same(t, x.Out, dirs[1], sel)
			// Refusals leave everything as it was.
			was := df150Host(t, out)
			for _, y := range []treeRestoreConfig{
				{Tree: id, Gen: 2, Out: out},
				{Tree: id, Gen: 1, Out: out, Update: true},
				{Tree: id, Gen: 1, Out: filepath.Join(out, names[0]), Update: true},
				{Tree: id, Gen: 9, Out: out, Update: true},
				{Tree: newUUIDv7(), Out: out, Update: true},
				{Tree: id, Gen: 2, Out: out, Update: true, Have: []TreeHave{{Dir: filepath.Join(work, "none")}}},
				{Tree: id, Gen: 1, Out: out, Update: true, Delete: true, Check: func(string) error { return errCheckpointIncomplete }},
			} {
				if _, err := r.restore(y); err == nil {
					t.Errorf("%+v was accepted", y)
				}
			}
			if d := was.diff(df150Host(t, out)); d != "" {
				t.Fatalf("a refusal changed the directory:\n%s", d)
			}
			df178Alone(t, work)
			if n := len(s.vols.readers); n != 0 {
				t.Errorf("%d generations are still held", n)
			}
		})
	}
}

func df178Names(t *testing.T, dir string) []string {
	f, err := ckHostFiles(dir)
	mustOK(t, err)
	return f.names
}

func df178Size(t *testing.T, dir, name string) int64 {
	i, err := os.Stat(filepath.Join(dir, name))
	mustOK(t, err)
	return i.Size()
}

// TestDF178Ordinary restores trees of ordinary files over earlier states of themselves: links, holes, modes, inline content.
func TestDF178Ordinary(t *testing.T) {
	rng := rand.New(rand.NewPCG(178, 5))
	src, work := t.TempDir(), t.TempDir()
	at := func(p string) string { return filepath.Join(src, p) }
	mustOK(t, os.MkdirAll(at("d/e/f"), 0o755))
	mustOK(t, os.Mkdir(at("empty"), 0o700))
	write := func(p string, n int) { mustOK(t, os.WriteFile(at(p), df150Bytes(rng, n), 0o644)) }
	for i := range 40 {
		write(fmt.Sprintf("d/f%d", i), []int{0, 200, 9000, 400_000}[i%4])
	}
	write("d/e/f/deep", 70_000)
	mustOK(t, os.Link(at("d/f3"), at("d/e/hard")))
	mustOK(t, os.Symlink("../d/f3", at("d/soft")))
	sparse, err := os.Create(at("d/sparse"))
	mustOK(t, err)
	_, err = sparse.WriteAt(df150Bytes(rng, 100_000), 5<<20)
	mustOK(t, err)
	mustOK(t, sparse.Truncate(9<<20))
	mustOK(t, sparse.Close())
	mustOK(t, os.Chmod(at("d/f7"), 0o500))
	mustOK(t, os.Chmod(at("d/f11"), 0o640))

	s := df163Open(t, t.TempDir())
	r := &df178Run{t, s, df145Serve(t, s), true, 0, 0}
	w := df150New(t, s)
	sync := func() uint64 {
		_, err := w.SyncDir(src, "", FileTreeSyncOptions{Checksum: true})
		mustOK(t, err)
		return df150Commit(t, w).Gen
	}
	keep := func(gen uint64) string { // the source at this time
		d := filepath.Join(work, fmt.Sprintf("want%d", gen))
		rd, err := s.FileTreeOpenReader(w.id, gen)
		mustOK(t, err)
		defer rd.Close()
		_, err = rd.Export("", d, false)
		mustOK(t, err)
		return d
	}
	g1 := sync()
	want1 := keep(g1)
	df178Same(t, want1, src, nil)
	out := filepath.Join(work, "out")
	cfg := treeRestoreConfig{Tree: w.id, Gen: g1, Out: out}
	r.ok(cfg)
	df178Same(t, out, want1, nil)
	cfg.Update, cfg.Delete = true, true
	for step := range 5 {
		switch step {
		case 0: // content that moves
			b, err := os.ReadFile(at("d/f3"))
			mustOK(t, err)
			mustOK(t, os.WriteFile(at("moved"), slices.Concat(df150Bytes(rng, 777), b), 0o600))
			mustOK(t, os.Rename(at("d/f7"), at("d/e/f/g")))
		case 1: // only attributes, of a file with two names too
			mustOK(t, os.Chmod(at("d/f3"), 0o600))
			mustOK(t, os.Chtimes(at("d/f19"), time.Time{}, time.Unix(1e9, 5)))
		case 2: // a file becomes a directory, and the reverse; a hole is filled; a link points elsewhere
			mustOK(t, os.Remove(at("d/f15")))
			mustOK(t, os.Mkdir(at("d/f15"), 0o755))
			write("d/f15/x", 100_000)
			mustOK(t, os.Remove(at("empty")))
			write("empty", 5)
			f, err := os.OpenFile(at("d/sparse"), os.O_WRONLY, 0)
			mustOK(t, err)
			_, err = f.WriteAt([]byte("here"), 1<<20)
			mustOK(t, errors.Join(err, f.Close()))
			mustOK(t, os.Remove(at("d/soft")))
			mustOK(t, os.Symlink("f0", at("d/soft")))
		case 3: // names shared before are files of their own
			b, err := os.ReadFile(at("d/f3"))
			mustOK(t, err)
			mustOK(t, os.Remove(at("d/e/hard")))
			mustOK(t, os.WriteFile(at("d/e/hard"), b, 0o644))
		case 4:
			for i := range 30 {
				os.Remove(at(fmt.Sprintf("d/f%d", i)))
			}
		}
		cfg.Gen = sync()
		want := keep(cfg.Gen)
		res := r.ok(cfg)
		df178Same(t, out, want, nil)
		if res.Unchanged < res.Files-5 || res.Fetched > 600_000 {
			t.Errorf("step %d: %+v", step, res)
		}
		var st syscall.Stat_t
		mustOK(t, syscall.Stat(filepath.Join(out, "d/sparse"), &st))
		if st.Blocks*512 > 4<<20 {
			t.Errorf("step %d: the holes are written: %d", step, st.Blocks*512)
		}
	}
	// Back, with what the host has of other content only.
	cfg.Gen = g1
	r.ok(cfg)
	df178Same(t, out, want1, nil)
	df178Alone(t, work)
}

// TestDF178Cuts stops restores at their steps and in the middle of transfers. The directory is the old one or the new one, and
// the next run finishes with what the cut one had.
func TestDF178Cuts(t *testing.T) {
	rng := rand.New(rand.NewPCG(178, 6))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	direct := df145Serve(t, s)
	host, id := t.TempDir(), ""
	var dirs []string
	for _, kind := range []int{0, 4} {
		d := state.layout(t, host, kind)
		res, err := s.CheckpointSave(d, id, 0, nil, false, false)
		mustOK(t, err)
		id, dirs = res.Root.Tree, append(dirs, d)
	}
	for _, point := range []string{hookRestoreReady, hookRestorePublished} {
		for _, update := range []bool{false, true} {
			work := t.TempDir()
			r := &df178Run{t, s, direct, true, 0, 0}
			cfg := treeRestoreConfig{Tree: id, Gen: 1, Out: filepath.Join(work, "out")}
			if update {
				r.ok(cfg)
				cfg.Update, cfg.Delete = true, true
			}
			cfg.Gen = 2
			func() {
				defer func() { testHook = nil; recover() }()
				testHook = func(p string) {
					if p == point {
						panic("cut")
					}
				}
				r.restore(cfg)
				t.Fatalf("%s was not reached", point)
			}()
			switch {
			case point == hookRestorePublished:
				got, want := df150Host(t, cfg.Out), df150Host(t, dirs[1])
				for p, e := range want {
					if got[p].data != e.data {
						t.Fatalf("%s: after its publication %s differs", point, p)
					}
				}
			case update:
				df178Same(t, cfg.Out, dirs[0], nil)
			default:
				if _, err := os.Lstat(cfg.Out); !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("%s: the directory is there: %v", point, err)
				}
			}
			cfg.Update, cfg.Delete = true, true
			res := r.ok(cfg)
			df178Same(t, cfg.Out, dirs[1], nil)
			if point == hookRestoreReady && (res.Unchanged != res.Files || !res.Resumed) {
				t.Errorf("%s, update %v: %+v", point, update, res)
			}
			df178Alone(t, work)
		}
	}

	// The server goes away after some of the content.
	work := t.TempDir()
	var left atomic.Int64
	left.Store(1300 << 10)
	flaky := df175Proxy(t, direct, nil, func(r *http.Request, data []byte) []byte {
		if strings.Contains(r.URL.Path, "fetch") {
			if left.Add(-int64(len(data))) < 0 && len(data) > 100<<10 {
				panic(http.ErrAbortHandler)
			}
		}
		return data
	})
	delay := peerRetryDelay
	peerRetryDelay = time.Millisecond
	batch := treeFetchBytes
	treeFetchBytes = 512 << 10
	defer func() { peerRetryDelay, treeFetchBytes = delay, batch }()
	cfg := treeRestoreConfig{Tree: id, Gen: 1, Out: filepath.Join(work, "out")}
	if _, err := (&df178Run{t, s, flaky, true, 0, 1}).restore(cfg); err == nil {
		t.Fatal("the cut was not noticed")
	}
	if _, err := os.Lstat(cfg.Out); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a part was published: %v", err)
	}
	res := (&df178Run{t, s, direct, true, 0, 0}).ok(cfg)
	df178Same(t, cfg.Out, dirs[0], nil)
	if !res.Resumed || res.Local < 512<<10 {
		t.Errorf("the next run did not use what was there: %+v", res)
	}
	df178Alone(t, work)
}

// TestDF178Peers: servers that lie, and those that have no names for generations.
func TestDF178Peers(t *testing.T) {
	rng := rand.New(rand.NewPCG(178, 7))
	x := &df162Tensor{"w", []int{4096, 1024}, 4, make([]byte, 16<<20)} // ranks take 512 bytes of a row of 4 KiB
	for i := range x.data {
		x.data[i] = byte(rng.Uint32())
	}
	state := df162State{x}
	s := df163Open(t, t.TempDir())
	direct := df145Serve(t, s)
	host := t.TempDir()
	whole := state.layout(t, host, 0)
	ranks := filepath.Join(host, "ranks")
	for i := range 8 {
		df162Safetensors(t, filepath.Join(ranks, fmt.Sprintf("rank_%d.safetensors", i)), state.pieces(8, 1, i), true)
	}
	res, err := s.CheckpointSave(whole, "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	_, err = s.CheckpointSave(ranks, id, 0, nil, false, false)
	mustOK(t, err)
	small := int64(len(x.data)) / 4

	for _, c := range []struct {
		name   string
		change func(r *http.Request, data []byte) []byte
		ranges bool // whether ranges can be used
	}{
		{"honest", nil, true},
		{"no names", func(r *http.Request, data []byte) []byte {
			if strings.HasPrefix(r.URL.Path, "/tree-") {
				panic(http.ErrAbortHandler)
			}
			return data
		}, false},
		{"wrong ranges", func(r *http.Request, data []byte) []byte { // the chunks with the wrong bytes come whole
			if strings.HasPrefix(r.URL.Path, "/tree-") {
				data[len(data)/2] ^= 1
			}
			return data
		}, true},
	} {
		peer := df175Proxy(t, direct, nil, c.change)
		r := &df178Run{t, s, peer, true, 0, 0}
		work := t.TempDir()
		cfg := treeRestoreConfig{Tree: id, Out: filepath.Join(work, "out"), Update: true}
		r.ok(cfg)
		mustOK(t, os.Remove(filepath.Join(cfg.Out, "rank_3.safetensors")))
		got := r.ok(cfg) // the others prove what came
		df178Same(t, cfg.Out, ranks, nil)
		if (got.Fetched+got.Ranges < small) != c.ranges || got.Unproven != 0 || got.Unchanged != 7 {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
	sel := func(p string) bool { return strings.HasPrefix(p, "rank_3") }
	cfg := treeRestoreConfig{Tree: id, Out: filepath.Join(t.TempDir(), "out"), Files: sel}
	got := (&df178Run{t, s, direct, true, 0, 0}).ok(cfg)
	df178Same(t, cfg.Out, ranks, sel)
	if got.Fetched+got.Ranges > small || got.Unproven == 0 {
		t.Errorf("one rank: %+v", got)
	}

	// Chunks and the map of a generation are not believed.
	for _, what := range []string{"fetch", "root"} {
		peer := df175Proxy(t, direct, nil, func(r *http.Request, data []byte) []byte {
			if strings.Contains(r.URL.Path, what) && len(data) > 100 {
				data[len(data)-40] ^= 1
			}
			return data
		})
		cfg := treeRestoreConfig{Tree: id, Out: filepath.Join(t.TempDir(), "out")}
		if _, err := (&df178Run{t, s, peer, true, 0, 0}).restore(cfg); err == nil {
			t.Errorf("a wrong %s was accepted", what)
		}
		df178Alone(t, filepath.Dir(cfg.Out))
	}

	// Nor is a map whose digests are right and whose rows are not a tree.
	root, err := s.FileTreeRootAt(id, 0)
	mustOK(t, err)
	odd := *root.adopt()
	odd.Tree = newUUIDv7()
	odd.Counts.Files++
	mustOK(t, s.ftPublish(&odd, nil))
	cfg = treeRestoreConfig{Tree: odd.Tree, Out: filepath.Join(t.TempDir(), "out")}
	if _, err := (&df178Run{t, s, direct, true, 0, 0}).restore(cfg); !errors.Is(err, errFileTreeRoot) {
		t.Errorf("a wrong map: %v", err)
	}

	// The generation cannot go while it is read.
	tried := atomic.Int64{}
	busy := df175Proxy(t, direct, func(r *http.Request) {
		if strings.Contains(r.URL.Path, "fetch") && tried.Add(1) > 0 {
			if err := s.FileTreeDeleteGeneration(id, 1); err == nil {
				t.Error("a generation was deleted under a restore")
			}
		}
	}, nil)
	cfg = treeRestoreConfig{Tree: id, Gen: 1, Out: filepath.Join(t.TempDir(), "out")}
	(&df178Run{t, s, busy, true, 0, 0}).ok(cfg)
	if df178Same(t, cfg.Out, whole, nil); tried.Load() == 0 {
		t.Error("nothing was tried")
	}

	// A file system without shared mappings.
	mapped := rsMap
	rsMap = func(*os.File, int64) ([]byte, error) { return nil, syscall.ENODEV }
	defer func() { rsMap = mapped }()
	cfg = treeRestoreConfig{Tree: id, Out: filepath.Join(t.TempDir(), "out")}
	(&df178Run{t, s, direct, true, 0, 0}).ok(cfg)
	df178Same(t, cfg.Out, ranks, nil)
}

// TestDF178Commands: the commands say the same of a store and of the server that has it.
func TestDF178Commands(t *testing.T) {
	state := df162Make(rand.New(rand.NewPCG(178, 8)))
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	host, work := t.TempDir(), t.TempDir()
	ranks := state.layout(t, host, 5)
	res, err := s.CheckpointSave(ranks, "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	boxes := filepath.Join(work, "boxes.json")
	mustOK(t, os.WriteFile(boxes, []byte(fmt.Sprintf(`[{"name": %q, "from": [3, 0], "to": [90, 200]}, {"name": %q, "as": "x"}]`, state[0].name, state[1].name)), 0o644))
	both := func(cmd string, a checkpointArgs, args ...string) (out [2][]byte) {
		t.Helper()
		for i := range out {
			var b bytes.Buffer
			if a := a; i == 0 {
				if a.out != "" {
					a.out += "-store"
				}
				mustOK(t, s.checkpointCommand(cmd, args, a, &b))
			} else {
				if a.out != "" {
					a.out += "-server"
				}
				mustOK(t, remoteCheckpointCommand(c, cmd, args, a, 2, 0, &b))
			}
			out[i] = b.Bytes()
		}
		return out
	}
	equal := func(what string, x [2][]byte, want []byte) {
		t.Helper()
		if len(x[0]) == 0 || !bytes.Equal(x[0], x[1]) || want != nil && !bytes.Equal(x[0], want) {
			t.Fatalf("%s: %d and %d bytes, want %d", what, len(x[0]), len(x[1]), len(want))
		}
	}
	files := func(p string) (x [2][]byte) {
		for i, e := range []string{"-store", "-server"} {
			b, err := os.ReadFile(filepath.Join(work, p+e))
			mustOK(t, err)
			x[i] = b
		}
		return x
	}
	equal("tensors", both("tensors", checkpointArgs{}, id), nil)
	equal("cat", both("cat", checkpointArgs{slice: "5:300,10:20"}, id, state[0].name), state[0].box(5, 300, 10, 20))
	equal("cat", both("cat", checkpointArgs{}, id, state[2].name), state[2].data)
	both("extract", checkpointArgs{out: filepath.Join(work, "all"), match: "part"}, id)
	equal("extract", files("all"), nil)
	both("extract", checkpointArgs{out: filepath.Join(work, "boxes"), boxes: boxes}, id)
	x := files("boxes")
	equal("boxes", x, nil)
	df178Safetensors(t, x[0], map[string][]byte{state[0].name: state[0].box(3, 90, 0, 200), "x": state[1].data}, map[string][]int{state[0].name: {87, 200}, "x": state[1].shape})
	for _, a := range []checkpointArgs{{}, {update: true}, {update: true, files: "shard-[12]", remove: true}} {
		a.out = filepath.Join(work, "restored")
		both("restore", a, id)
		var sel func(string) bool
		if a.files != "" {
			sel = regexp.MustCompile(a.files).MatchString
		}
		df178Same(t, a.out+"-store", ranks, sel)
		df178Same(t, a.out+"-server", ranks, sel)
	}
	// An incomplete group needs -partial, wherever that is noticed.
	mustOK(t, os.Remove(filepath.Join(ranks, "shard-3.safetensors")))
	res, err = s.CheckpointSave(ranks, "", 0, nil, true, false)
	mustOK(t, err)
	a := checkpointArgs{out: filepath.Join(work, "partial")}
	if err := remoteCheckpointCommand(c, "restore", []string{res.Root.Tree}, a, 2, 0, io.Discard); !errors.Is(err, errCheckpointIncomplete) {
		t.Fatalf("an incomplete group: %v", err)
	}
	a.partial = true // what the refused run fetched serves this one
	var b bytes.Buffer
	mustOK(t, remoteCheckpointCommand(c, "restore", []string{res.Root.Tree}, a, 2, 0, &b))
	var got TreeRestoreResult
	if mustOK(t, json.Unmarshal(b.Bytes(), &got)); !got.Resumed || got.Unchanged != got.Files {
		t.Errorf("%+v", got)
	}
	df178Same(t, a.out, ranks, nil)
	df178Alone(t, work)
}
