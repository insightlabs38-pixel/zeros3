package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df198Files is the content of a layer: text of all sizes, some of it incompressible. Names in edit get other content.
func df198Files(seed uint64, n int, edit ...int) (names []string, files map[string][]byte) {
	files = map[string][]byte{}
	for i := range n {
		s := seed
		if slices.Contains(edit, i) {
			s += 1000
		}
		rng := rand.New(rand.NewPCG(s, uint64(i)))
		size := []int{0, 100, 511, 512, 900, 3000, 9000, 15 << 10, 16 << 10, 70 << 10, 300 << 10}[i%11]
		b := make([]byte, 0, size+64)
		for len(b) < size {
			if i%11 == 9 {
				b = append(b, byte(rng.Uint32()))
				continue
			}
			b = fmt.Appendf(b, "%s=%d;", []string{"alpha", "beta", "gamma", "delta"}[rng.IntN(4)], rng.IntN(50))
		}
		name := fmt.Sprintf("usr/lib/d%d/f%03d", i%5, i)
		names, files[name] = append(names, name), b[:size]
	}
	return names, files
}

func df198Tar(t testing.TB, at time.Time, names []string, files map[string][]byte, extra ...*tar.Header) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	put := func(h *tar.Header, data []byte) {
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range extra {
		put(h, nil)
	}
	for _, n := range names {
		put(&tar.Header{Name: n, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(files[n])), ModTime: at}, files[n])
	}
	w.Close()
	return b.Bytes()
}

// df198Gzip is what docker build writes for p: Go's compressor at its default level.
func df198Gzip(t *testing.T, p []byte) []byte { return df174Gzip(df174Deflate(t, dfxGo, 6, p), p) }

func df198Sum(b []byte) string { return ociDigest(sha256.Sum256(b)) }

type df198Image struct {
	manifest []byte
	config   []byte
	layers   [][]byte // as pushed
	plain    [][]byte
}

const (
	df198GzipType = "application/vnd.oci.image.layer.v1.tar+gzip"
	df198TarType  = "application/vnd.oci.image.layer.v1.tar"
)

func df198Make(t *testing.T, plain ...[]byte) (im df198Image) {
	t.Helper()
	im.plain = plain
	type desc = map[string]any
	ids, layers := []string{}, []desc{}
	for _, p := range plain {
		z := df198Gzip(t, p)
		im.layers, ids = append(im.layers, z), append(ids, df198Sum(p))
		layers = append(layers, desc{"mediaType": df198GzipType, "digest": df198Sum(z), "size": len(z)})
	}
	im.config, _ = json.Marshal(desc{"architecture": "amd64", "os": "linux", "rootfs": desc{"type": "layers", "diff_ids": ids}})
	im.manifest, _ = json.MarshalIndent(desc{"schemaVersion": 2, "mediaType": ociImageType, "layers": layers,
		"config": desc{"mediaType": "application/vnd.oci.image.config.v1+json", "digest": df198Sum(im.config), "size": len(im.config)}}, "", "   ")
	return im
}

// df198Reg is a store, its server and a registry in front of it.
type df198Reg struct {
	t    *testing.T
	s    *Store
	cfg  ociConfig
	c    *ociClient
	reg  *ociServer
	http *httptest.Server
}

func df198New(t *testing.T, edit ...func(*ociConfig)) *df198Reg {
	t.Helper()
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	root, err := s.FileTreeCreate()
	mustOK(t, err)
	r := &df198Reg{t: t, s: s, cfg: ociConfig{Peer: peer, Tree: root.Tree, Dir: t.TempDir(), CacheBytes: 64 << 20, RawReleases: 1, Log: io.Discard}}
	for _, f := range edit {
		f(&r.cfg)
	}
	r.open()
	return r
}

// open starts another process of the registry.
func (r *df198Reg) open() {
	r.t.Helper()
	var err error
	r.c, err = newOCIClient(r.cfg)
	mustOK(r.t, err)
	r.reg, err = newOCIServer(r.c, false)
	mustOK(r.t, err)
	r.http = httptest.NewServer(r.reg)
	r.t.Cleanup(r.http.Close)
}

func (r *df198Reg) do(method, path string, body []byte, kv ...string) (int, http.Header, []byte) {
	r.t.Helper()
	if !strings.HasPrefix(path, "http") {
		path = r.http.URL + path
	}
	q, err := http.NewRequest(method, path, bytes.NewReader(body))
	mustOK(r.t, err)
	for i := 0; i < len(kv); i += 2 {
		q.Header.Set(kv[i], kv[i+1])
	}
	resp, err := http.DefaultClient.Do(q)
	if err != nil {
		return -1, nil, nil
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return -1, resp.Header, data // cut short
	}
	return resp.StatusCode, resp.Header, data
}

func (r *df198Reg) want(status int, method, path string, body []byte, kv ...string) (http.Header, []byte) {
	r.t.Helper()
	got, h, data := r.do(method, path, body, kv...)
	if got != status {
		r.t.Fatalf("%s %s: %d %.300s, want %d", method, path, got, data, status)
	}
	return h, data
}

func (r *df198Reg) blob(repo string, b []byte) {
	r.t.Helper()
	if st, _, _ := r.do("HEAD", "/v2/"+repo+"/blobs/"+df198Sum(b), nil); st == 200 {
		return
	}
	h, _ := r.want(202, "POST", "/v2/"+repo+"/blobs/uploads/", nil)
	at := h.Get("Location")
	for part := range slices.Chunk(b, len(b)/2+1) {
		h, _ = r.want(202, "PATCH", r.http.URL+at, part)
		at = h.Get("Location")
	}
	r.want(201, "PUT", r.http.URL+at+"?digest="+url.QueryEscape(df198Sum(b)), nil)
}

func (r *df198Reg) push(repo, tag string, im df198Image) {
	r.t.Helper()
	for _, b := range append([][]byte{im.config}, im.layers...) {
		r.blob(repo, b)
	}
	r.want(201, "PUT", "/v2/"+repo+"/manifests/"+tag, im.manifest, "Content-Type", ociImageType)
}

func (r *df198Reg) settle() {
	r.t.Helper()
	_, err := r.c.settleAll(r.t.Context(), r.t.TempDir())
	mustOK(r.t, err)
}

// exact pulls an image and compares every byte.
func (r *df198Reg) exact(repo, ref string, im df198Image) {
	r.t.Helper()
	h, m := r.want(200, "GET", "/v2/"+repo+"/manifests/"+ref, nil)
	if !bytes.Equal(m, im.manifest) || h.Get("Docker-Content-Digest") != df198Sum(im.manifest) || h.Get("Content-Type") != ociImageType {
		r.t.Fatalf("manifest %s:%s: %v %s", repo, ref, h, m)
	}
	for i, b := range append([][]byte{im.config}, im.layers...) {
		if _, got := r.want(200, "GET", "/v2/"+repo+"/blobs/"+df198Sum(b), nil); !bytes.Equal(got, b) {
			r.t.Fatalf("%s:%s blob %d differs", repo, ref, i)
		}
	}
}

func (r *df198Reg) files() (out []string) {
	r.t.Helper()
	rd, err := r.s.FileTreeOpenReader(r.cfg.Tree, 0)
	mustOK(r.t, err)
	defer rd.Close()
	mustOK(r.t, rd.Walk("", func(i FileTreeInfo) error {
		if i.Type == 0 {
			out = append(out, i.Path)
		}
		return nil
	}))
	mustOK(r.t, rd.Check())
	return out
}

func (r *df198Reg) has(dir string, b []byte) bool {
	p := ociPathOf(dir, df198Sum(b))
	if dir == ociLayerDir {
		p += ".tar"
	}
	return slices.Contains(r.files(), p)
}

// TestDF198Registry: two releases through the registry's HTTP interface, before and after their layers are converted. Every digest is
// answered with its bytes, the derived manifests have the same configuration, and what goes is what nothing needs.
func TestDF198Registry(t *testing.T) {
	r := df198New(t)
	at := time.Unix(1700000000, 0)
	n1, f1 := df198Files(1, 60)
	n2, f2 := df198Files(1, 60, 9, 13)
	base := df198Tar(t, at, n1[:20], f1)
	one, two := df198Make(t, base, df198Tar(t, at, n1, f1)), df198Make(t, base, df198Tar(t, at.Add(time.Hour), n2, f2))

	r.want(200, "GET", "/v2/", nil)
	r.want(404, "GET", "/v2/team/app/manifests/v1", nil)
	r.push("team/app", "v1", one)
	r.exact("team/app", "v1", one)
	if r.has(ociReplayDir, one.layers[1]) || !r.has(ociBlobDir, one.layers[1]) {
		t.Fatal("a push converts nothing itself")
	}
	// Until all layers are converted the derived manifest is the original.
	r.exact("plain/team/app", "v1", one)

	r.settle()
	if !r.has(ociReplayDir, one.layers[1]) || !r.has(ociLayerDir, one.plain[1]) || !r.has(ociBlobDir, one.layers[1]) {
		t.Fatalf("after the conversion: %v", r.files())
	}
	r.exact("team/app", "v1", one)
	r.push("team/app", "v2", two)
	if r.has(ociBlobDir, one.layers[1]) || !r.has(ociBlobDir, one.layers[0]) {
		t.Fatal("of a superseded release only the blobs of the newest stay")
	}
	sent := r.c.stats.SentBytes
	r.settle()
	if d := r.c.stats.SentBytes - sent; d > int64(len(two.plain[1]))/3 { // two files and the headers of all, whose times differ
		t.Errorf("the second release sent %d bytes of a layer of %d", d, len(two.plain[1]))
	}
	for range 2 { // from the server, from the cache
		r.exact("team/app", "v1", one)
		r.exact("team/app", df198Sum(two.manifest), two)
	}
	if r.c.stats.Rebuilt == 0 {
		t.Error("nothing was rebuilt")
	}
	z := one.layers[1]
	for _, x := range [][2]int{{0, 1}, {1000, 70000}, {len(z) - 1, len(z)}, {len(z) / 2, len(z)}} {
		h, got := r.want(206, "GET", "/v2/team/app/blobs/"+df198Sum(z), nil, "Range", fmt.Sprintf("bytes=%d-%d", x[0], x[1]-1))
		if !bytes.Equal(got, z[x[0]:x[1]]) || h.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", x[0], x[1]-1, len(z)) {
			t.Fatalf("range %v: %d bytes, %v", x, len(got), h)
		}
	}
	r.want(416, "GET", "/v2/team/app/blobs/"+df198Sum(z), nil, "Range", fmt.Sprintf("bytes=%d-", len(z)))

	// The derived manifest: uncompressed layers under their DiffIDs, the same configuration, itself found by digest.
	h, m := r.want(200, "GET", "/v2/plain/team/app/manifests/v1", nil)
	doc, err := parseOCIDoc(m, h.Get("Content-Type"))
	mustOK(t, err)
	if doc.Config.Digest != df198Sum(one.config) || len(doc.Layers) != 2 || h.Get("Docker-Content-Digest") != df198Sum(m) {
		t.Fatalf("%s", m)
	}
	for i, l := range doc.Layers {
		if _, got := r.want(200, "GET", "/v2/plain/team/app/blobs/"+l.Digest, nil); l.MediaType != df198TarType || l.Size != int64(len(got)) || !bytes.Equal(got, one.plain[i]) || df198Sum(got) != l.Digest {
			t.Fatalf("layer %d: %+v", i, l)
		}
	}
	if _, again := r.want(200, "GET", "/v2/plain/team/app/manifests/"+df198Sum(m), nil); !bytes.Equal(again, m) {
		t.Fatal("the derived manifest under its digest")
	}
	r.want(404, "GET", "/v2/team/app/manifests/"+df198Sum(m), nil)
	r.want(405, "PUT", "/v2/plain/team/app/manifests/v3", one.manifest)

	res, err := r.c.verify(t.Context(), 0)
	mustOK(t, err)
	if len(res.Bad)+len(res.Absent) > 0 || res.Manifests != 2 || res.Blobs != 5 || res.Rebuilt != 3 {
		t.Fatalf("%+v", res)
	}

	// The layer is an ordinary file of the tree, and an object under its S3 name.
	resp, got, err := r.cfg.Peer.signAndDo(t.Context(), "GET", "/tree-"+r.cfg.Tree+"/"+ociPathOf(ociLayerDir, df198Sum(one.plain[1]))+".tar", nil, nil)
	mustOK(t, err)
	if resp.StatusCode != 200 || !bytes.Equal(got, one.plain[1]) {
		t.Fatalf("under its S3 name: %d, %d bytes", resp.StatusCode, len(got))
	}

	_, body := r.want(200, "GET", "/v2/team/app/tags/list", nil)
	if string(body) != `{"name":"team/app","tags":["v1","v2"]}`+"\n" {
		t.Fatalf("%s", body)
	}
	r.want(202, "DELETE", "/v2/team/app/manifests/v1", nil)
	r.want(404, "GET", "/v2/team/app/manifests/v1", nil)
	r.want(404, "GET", "/v2/team/app/blobs/"+df198Sum(one.layers[1]), nil)
	r.exact("team/app", "v2", two)
	if r.has(ociLayerDir, one.plain[1]) || r.has(ociReplayDir, one.layers[1]) || !r.has(ociLayerDir, one.plain[0]) {
		t.Fatalf("after the removal: %v", r.files())
	}
	r.want(202, "DELETE", "/v2/team/app/manifests/"+df198Sum(two.manifest), nil)
	if got := r.files(); !slices.Equal(got, []string{"index.json", "oci-layout"}) {
		t.Fatalf("an empty registry holds %v", got)
	}
}

// TestDF198Kept: blobs without a recipe worth keeping stay as they came, are analyzed once, and are read exactly: other compressors,
// several members, bytes that are no gzip, a layer that is not compressed.
func TestDF198Kept(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.RawReleases = 0 })
	names, files := df198Files(3, 40)
	plain := df198Tar(t, time.Unix(1, 0), names, files)
	im := df198Make(t, plain)
	rng := rand.New(rand.NewPCG(198, 1))
	noise := make([]byte, 200<<10)
	for i := range noise {
		noise[i] = byte(rng.Uint32())
	}
	two := append(df198Gzip(t, plain[:100<<10]), df198Gzip(t, plain[100<<10:])...)
	cases := map[string]struct {
		blob   []byte
		media  string
		recipe bool
	}{
		"broken":       {append([]byte{0x1f, 0x8b, 8, 0}, noise...), df198GzipType, false},
		"cut":          {im.layers[0][:len(im.layers[0])-20], df198GzipType, false},
		"tail":         {append(bytes.Clone(im.layers[0]), noise[:50]...), df198GzipType, false},
		"trailer":      {append(bytes.Clone(im.layers[0][:len(im.layers[0])-1]), 7), df198GzipType, true}, // wrong, and rebuilt as wrong as it is
		"members":      {two, df198GzipType, true},
		"zstd":         {append([]byte{0x28, 0xb5, 0x2f, 0xfd}, noise...), "application/vnd.oci.image.layer.v1.tar+zstd", false},
		"uncompressed": {plain, df198TarType, false},
	}
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		c := cases[name]
		x := im
		x.layers = [][]byte{c.blob}
		x.manifest, _ = json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": ociImageType, "config": map[string]any{"mediaType": "x", "digest": df198Sum(im.config), "size": len(im.config)},
			"layers": []any{map[string]any{"mediaType": c.media, "digest": df198Sum(c.blob), "size": len(c.blob)}}})
		r.push("kept", name, x)
		r.settle()
		if todo, err := r.c.unsettled(t.Context()); err != nil || len(todo) > 0 {
			t.Fatalf("%s: left to do: %v %v", name, todo, err)
		}
		if r.has(ociReplayDir, c.blob) != c.recipe || r.has(ociBlobDir, c.blob) == c.recipe {
			t.Fatalf("%s: %v", name, r.files())
		}
		r.exact("kept", name, x)
	}
	res, err := r.c.verify(t.Context(), 0)
	mustOK(t, err)
	if len(res.Bad) > 0 || res.Rebuilt != 2 {
		t.Fatalf("%+v", res)
	}
}

// TestDF198Cuts: whatever the file is, its pieces give it back, from the chunks the cutter names; and a new time in every header
// changes only the chunks of headers.
func TestDF198Cuts(t *testing.T) {
	dir := t.TempDir()
	cut := func(b []byte) (ociFile, map[[32]byte]ociSrc) {
		t.Helper()
		path := filepath.Join(dir, "x")
		mustOK(t, os.WriteFile(path, b, 0o600))
		f, err := os.Open(path)
		mustOK(t, err)
		defer f.Close()
		out, src, err := ociCut(f, int64(len(b)), sha256.Sum256(b), "index.json")
		mustOK(t, err)
		got := make([]byte, 0, len(b))
		if out.how == ociInline {
			got = out.data
		}
		chunks := map[int][]byte{}
		for i, c := range out.chunks {
			x := src[c.sum]
			data, err := x.read(f)
			mustOK(t, err)
			if sha256.Sum256(data) != c.sum || int64(len(data)) != c.n || c.n > cdcMaxChunkSize {
				t.Fatalf("chunk %d", i)
			}
			chunks[i] = data
		}
		for _, p := range out.pieces {
			if p.chunk < 0 {
				got = append(got, make([]byte, p.n)...)
			} else {
				got = append(got, chunks[p.chunk][p.off:p.off+p.n]...)
			}
		}
		if !bytes.Equal(got, b) {
			t.Fatalf("%d bytes come back as %d others", len(b), len(got))
		}
		set := &ociSet{gen: 1, files: []ociFile{out}}
		back, err := parseOCISet(set.encode())
		if err != nil || !slices.Equal(back.files[0].pieces, out.pieces) || !slices.Equal(back.files[0].chunks, out.chunks) {
			t.Fatalf("message: %v", err)
		}
		return out, src
	}
	names, files := df198Files(5, 150)
	one, src := cut(df198Tar(t, time.Unix(1e9, 0), names, files))
	two, _ := cut(df198Tar(t, time.Unix(1.1e9, 0), names, files))
	fresh := int64(0)
	for _, c := range two.chunks {
		if _, ok := src[c.sum]; !ok {
			fresh += c.n
		}
	}
	if fresh == 0 || fresh > 150*1700 {
		t.Errorf("new times in %d headers cost %d of %d bytes", len(names), fresh, two.size)
	}
	if len(one.chunks) > len(names)*3/2 {
		t.Errorf("%d chunks for %d files", len(one.chunks), len(names))
	}
	names = append(names, strings.Repeat("long/", 60)+"name", "zeros")
	files[names[150]], files["zeros"] = []byte(strings.Repeat("x", 700)), make([]byte, 3<<20)
	whole := df198Tar(t, time.Unix(1e9, 5), names, files)
	rng := rand.New(rand.NewPCG(198, 2))
	for i := range 60 {
		b := bytes.Clone(whole[:rng.IntN(len(whole))])
		for range i % 7 { // sizes, checksums, magic: a reader of tar files stops or goes astray
			if len(b) > 0 {
				b[rng.IntN(len(b))] ^= byte(1 + rng.IntN(255))
				h := rng.IntN(len(b)) &^ 511 // of what may be a header
				b[min(h+rng.IntN(512), len(b)-1)] ^= byte(1 + rng.IntN(255))
			}
		}
		cut(b)
	}
	cut(nil)
	cut(make([]byte, 2<<20))
	cut(whole)
}

// TestDF198Commit: the server believes no digest, no name and no chunk it has not seen, and changes nothing when it refuses.
func TestDF198Commit(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(7, 30)
	b := df198Tar(t, time.Unix(1, 0), names, files)
	path := filepath.Join(t.TempDir(), "f")
	mustOK(t, os.WriteFile(path, b, 0o600))
	f, err := os.Open(path)
	mustOK(t, err)
	defer f.Close()
	sum := sha256.Sum256(b)
	good, src, err := ociCut(f, int64(len(b)), sum, ociBlobDir+hex.EncodeToString(sum[:]))
	mustOK(t, err)
	head := func() *ociSet {
		m, err := r.c.get(t.Context(), 0, "", 0)
		mustOK(t, err)
		return &ociSet{gen: m.gen, commit: m.commit}
	}
	with := func(edit func(*ociSet, *ociFile)) (int, string) {
		set, file := head(), good
		file.chunks, file.pieces = slices.Clone(good.chunks), slices.Clone(good.pieces)
		edit(set, &file)
		set.files = append(set.files, file)
		resp, data, err := r.cfg.Peer.signAndDo(t.Context(), "POST", zeros3ImagesPath+"?tree="+r.cfg.Tree, set.encode(), nil)
		mustOK(t, err)
		var res BuildCommit
		json.Unmarshal(data, &res)
		return resp.StatusCode, res.Status
	}
	if st, res := with(func(*ociSet, *ociFile) {}); st != 200 || res != "missing" {
		t.Fatalf("without its chunks: %d %s", st, res)
	}
	mustOK(t, r.c.send(t.Context(), src, slices.Collect(maps.Keys(src)), true))
	for name, edit := range map[string]func(*ociSet, *ociFile){
		"digest":     func(_ *ociSet, f *ociFile) { f.sum[3] ^= 1; f.path = ociBlobDir + hex.EncodeToString(f.sum[:]) },
		"name":       func(_ *ociSet, f *ociFile) { f.path = ociBlobDir + strings.Repeat("0", 64) },
		"upper case": func(_ *ociSet, f *ociFile) { f.path = ociBlobDir + strings.ToUpper(hex.EncodeToString(f.sum[:])) },
		"layer name": func(_ *ociSet, f *ociFile) { f.path = ociLayerDir + hex.EncodeToString(f.sum[:]) },
		"above":      func(_ *ociSet, f *ociFile) { f.path = "../x" },
		"absolute":   func(_ *ociSet, f *ociFile) { f.path = "/x" },
		"not clean":  func(_ *ociSet, f *ociFile) { f.path = "a//x" },
		"empty":      func(_ *ociSet, f *ociFile) { f.path = "" },
		"order":      func(_ *ociSet, f *ociFile) { f.chunks[0], f.chunks[1] = f.chunks[1], f.chunks[0] },
		"twice":      func(s *ociSet, f *ociFile) { s.files = append(s.files, *f) },
		"other content": func(s *ociSet, f *ociFile) {
			s.files = append(s.files, ociFile{path: "x", how: ociInline, size: 1, data: []byte("a")})
		},
		"no content": func(_ *ociSet, f *ociFile) { f.how, f.chunks, f.pieces = ociAbsent, nil, nil },
	} {
		if st, res := with(edit); st != 400 {
			t.Errorf("%s: %d %s", name, st, res)
		}
	}
	if st, res := with(func(s *ociSet, _ *ociFile) { s.commit[0] ^= 1 }); st != 200 || res != "moved" {
		t.Errorf("from another generation: %d %s", st, res)
	}
	if got := r.files(); len(got) > 0 {
		t.Fatalf("refused commits left %v", got)
	}
	if st, res := with(func(s *ociSet, _ *ociFile) { s.remove = []string{"not/there"} }); st != 200 || res != "committed" {
		t.Fatalf("%d %s", st, res)
	}
	if m := head(); m.gen != 2 {
		t.Fatalf("generation %d", m.gen)
	}
	raw := (&ociSet{gen: 1, files: []ociFile{good}}).encode()
	for _, n := range []int{0, 7, 40, len(raw) - 1} {
		if _, err := parseOCISet(raw[:n]); err == nil {
			t.Errorf("%d bytes of a message", n)
		}
	}
	for _, q := range []string{"tree=" + r.cfg.Tree + "&generation=99", "tree=" + newUUIDv7(), "tree=" + r.cfg.Tree + "&what=1", "tree=" + r.cfg.Tree + "&head=-1"} {
		if resp, data, err := r.cfg.Peer.signAndDo(t.Context(), "GET", zeros3ImagesPath+"?"+q, nil, nil); err != nil || resp.StatusCode < 400 || resp.StatusCode >= 500 {
			t.Errorf("%s: %d %s", q, resp.StatusCode, data)
		}
	}
	// A volume of another kind of tree: files that are not made of plain ranges or are directories are not described as if they were.
	m, err := r.c.get(t.Context(), 0, "", 0, "blobs", "nothing", ociBlobDir+hex.EncodeToString(sum[:]))
	mustOK(t, err)
	if m.files[0].how != ociAbsent || m.files[1].how != ociAbsent || m.files[2].how == ociAbsent {
		t.Fatal("what is there")
	}
}

// TestDF198Damage: neither a damaged layer nor a damaged recipe ever completes an answer under the blob's digest.
func TestDF198Damage(t *testing.T) {
	names, files := df198Files(9, 60)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	for _, what := range []string{"layer", "recipe", "unit"} {
		t.Run(what, func(t *testing.T) {
			r := df198New(t, func(c *ociConfig) { c.RawReleases, c.CacheBytes = 0, 0 })
			r.push("app", "v1", im)
			r.settle()
			h := strings.TrimPrefix(df198Sum(im.layers[0]), "sha256:")
			set, err := r.c.get(t.Context(), 0, "", 0, ociReplayDir+h, ociLayerDir+strings.TrimPrefix(df198Sum(im.plain[0]), "sha256:")+".tar")
			mustOK(t, err)
			text, err := r.c.all(t.Context(), &set.files[0], 1<<30)
			mustOK(t, err)
			switch what {
			case "layer": // on the server's disk
				df181Damage(t, r.s, set.files[1].chunks[3].sum)
			default: // a recipe is only as good as whoever wrote it
				p, err := parseOCIReplay(text, false)
				mustOK(t, err)
				if what == "recipe" {
					p.members[0].trailer[1] ^= 1
				} else {
					p.members[0].units[1] = p.members[0].units[1][:1]
				}
				bad := p.encode()
				_, err = r.c.change(t.Context(), nil, func(_ *ociIndex, set *ociSet) error {
					set.files = append(set.files, ociFile{path: ociReplayDir + h, how: ociInline, sum: sha256.Sum256(bad), size: int64(len(bad)), data: bad})
					return nil
				})
				mustOK(t, err)
			}
			if st, _, got := r.do("GET", "/v2/app/blobs/sha256:"+h, nil); st == 200 || len(got) >= len(im.layers[0]) {
				t.Fatalf("a damaged %s: %d, %d of %d bytes", what, st, len(got), len(im.layers[0]))
			}
			if res, err := r.c.verify(t.Context(), 0); err != nil || len(res.Bad) != 1 {
				t.Fatalf("%+v %v", res, err)
			}
		})
	}
}

// TestDF198Resume: a conversion that is cut off anywhere leaves the image as it was, the next process finishes it, and chunks that
// were collected between their arrival and the commit are sent again.
func TestDF198Resume(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(11, 50)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files), df198Tar(t, time.Unix(2, 0), names[:30], files))
	r.push("app", "v1", im)
	good := r.cfg.Peer
	for cut := range 12 { // the connection goes away after that many requests
		var n int
		var mu sync.Mutex
		peer := df198Break(t, good, func() bool { mu.Lock(); defer mu.Unlock(); n++; return n > cut })
		r.cfg.Peer = peer
		c, err := newOCIClient(r.cfg)
		mustOK(t, err)
		if _, err := c.settleAll(t.Context(), t.TempDir()); err == nil {
			break
		}
		r.cfg.Peer = good
		r.http.Close()
		r.open()
		r.exact("app", "v1", im)
	}
	r.cfg.Peer = good
	r.http.Close()
	r.open()
	r.settle()
	for i := range im.layers {
		if !r.has(ociReplayDir, im.layers[i]) {
			t.Fatalf("layer %d is not converted", i)
		}
	}
	r.exact("app", "v1", im)

	// Collection between the upload of a blob and its manifest.
	other := df198Make(t, df198Tar(t, time.Unix(3, 0), names[:45], files))
	r.blob("app", other.config)
	r.blob("app", other.layers[0])
	_, err := r.s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
	mustOK(t, err)
	r.want(201, "PUT", "/v2/app/manifests/v2", other.manifest, "Content-Type", ociImageType)
	r.exact("app", "v2", other)
	r.settle()
	r.exact("app", "v2", other)
	r.exact("app", "v1", im)
}

// df198Break is a peer whose connection breaks as soon as stop says so.
func df198Break(t *testing.T, to syncClientConfig, stop func() bool) syncClientConfig {
	return df175Proxy(t, to, func(*http.Request) {
		if stop() {
			panic(http.ErrAbortHandler)
		}
	}, nil)
}

// TestDF198Together: releases pushed at the same time to one registry by several processes, while layers are converted and tags are
// removed, are all there and exact.
func TestDF198Together(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.Keep = 2 })
	names, files := df198Files(13, 24)
	base := df198Tar(t, time.Unix(1, 0), names, files)
	var ims []df198Image
	for i := range 6 {
		n, f := df198Files(13, 24, i, i+9)
		ims = append(ims, df198Make(t, base, df198Tar(t, time.Unix(int64(i), 0), n, f)))
	}
	var regs []*df198Reg
	for range 3 {
		x := &df198Reg{t: t, s: r.s, cfg: r.cfg}
		x.cfg.Dir = t.TempDir()
		x.open()
		regs = append(regs, x)
	}
	stop := make(chan struct{})
	var wg, bg sync.WaitGroup
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				if _, err := regs[2].c.settleAll(context.Background(), regs[2].cfg.Dir); err != nil {
					t.Errorf("settle: %v", err)
					return
				}
			}
		}
	})
	for i, im := range ims {
		wg.Go(func() {
			x := regs[i%2]
			for _, b := range append([][]byte{im.config}, im.layers...) {
				x.blob("app", b)
			}
			if st, _, body := x.do("PUT", fmt.Sprintf("/v2/app/manifests/v%d", i), im.manifest, "Content-Type", ociImageType); st != 201 {
				t.Errorf("push %d: %d %s", i, st, body)
			}
			if i%3 == 0 {
				if st, _, body := x.do("PUT", "/v2/app/manifests/gone", im.manifest); st != 201 {
					t.Errorf("tag %d: %d %s", i, st, body)
				}
			}
		})
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	if t.Failed() {
		return
	}
	regs[0].want(202, "DELETE", "/v2/app/manifests/gone", nil)
	r.settle()
	for i, im := range ims {
		regs[i%3].exact("app", fmt.Sprintf("v%d", i), im)
	}
	if res, err := r.c.verify(t.Context(), 0); err != nil || len(res.Bad)+len(res.Absent) > 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if gens, err := r.s.FileTreeGenerations(r.cfg.Tree); err != nil || len(gens) > 4 { // two, and those that a pull still held
		t.Errorf("%v %v", gens, err)
	}
}

// TestDF198Index: images for several platforms, also with some left out; parts by digest; tags that move; what prune drops.
func TestDF198Index(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(17, 40)
	a, b := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files)), df198Make(t, df198Tar(t, time.Unix(2, 0), names[5:], files))
	list := func(ds ...string) []byte {
		var ms []any
		for i, d := range ds {
			ms = append(ms, map[string]any{"mediaType": ociImageType, "digest": d, "size": 1000 + i, "platform": map[string]string{"os": "linux", "architecture": fmt.Sprint("a", i)}})
		}
		out, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": ociIndexType, "manifests": ms, "annotations": map[string]string{"k": "<v>"}})
		return out
	}
	absent := df198Sum([]byte("not pushed"))
	for _, im := range []df198Image{a, b} {
		r.push("multi", df198Sum(im.manifest), im)
	}
	ix := list(df198Sum(a.manifest), df198Sum(b.manifest), absent)
	r.want(201, "PUT", "/v2/multi/manifests/v1", ix, "Content-Type", ociIndexType)
	if _, got := r.want(200, "GET", "/v2/plain/multi/manifests/v1", nil); !bytes.Equal(got, ix) {
		t.Fatalf("the derived index while layers wait: %s", got)
	}
	full := list(df198Sum(a.manifest), df198Sum(b.manifest))
	r.want(201, "PUT", "/v2/multi/manifests/full", full, "Content-Type", ociIndexType)
	if _, got := r.want(200, "GET", "/v2/plain/multi/manifests/full", nil); !bytes.Equal(got, full) {
		t.Fatalf("the derived index while layers wait: %s", got)
	}
	r.settle()
	if _, got := r.want(200, "GET", "/v2/plain/multi/manifests/full", nil); bytes.Equal(got, full) {
		t.Fatal("the derived index afterwards")
	}
	r.want(202, "DELETE", "/v2/multi/manifests/full", nil)
	h, got := r.want(200, "GET", "/v2/multi/manifests/v1", nil)
	if !bytes.Equal(got, ix) || h.Get("Content-Type") != ociIndexType {
		t.Fatalf("%s", got)
	}
	r.exact("multi", df198Sum(a.manifest), a)
	r.exact("multi", df198Sum(b.manifest), b)
	r.want(404, "GET", "/v2/multi/manifests/"+absent, nil)
	_, got = r.want(200, "GET", "/v2/plain/multi/manifests/v1", nil)
	doc, err := parseOCIDoc(got, "")
	mustOK(t, err)
	if doc.Manifests[2].Digest != absent || !bytes.Contains(got, []byte(`"architecture":"a1"`)) {
		t.Fatalf("%s", got)
	}
	for i, im := range []df198Image{a, b} {
		_, m := r.want(200, "GET", "/v2/plain/multi/manifests/"+doc.Manifests[i].Digest, nil)
		sub, err := parseOCIDoc(m, "")
		mustOK(t, err)
		if int64(len(m)) != doc.Manifests[i].Size || sub.Layers[0].Digest != df198Sum(im.plain[0]) {
			t.Fatalf("%s", m)
		}
	}
	res, err := r.c.verify(t.Context(), 0)
	mustOK(t, err)
	if !slices.Equal(res.Absent, []string{absent}) || len(res.Bad) > 0 {
		t.Fatalf("%+v", res)
	}
	// The tag moves on: the old image stays under its digest until prune.
	r.push("multi", "v1", a)
	r.want(200, "GET", "/v2/multi/manifests/"+df198Sum(ix), nil)
	_, err = r.c.prune(t.Context())
	mustOK(t, err)
	r.want(404, "GET", "/v2/multi/manifests/"+df198Sum(ix), nil)
	r.want(404, "GET", "/v2/multi/manifests/"+df198Sum(b.manifest), nil)
	r.exact("multi", "v1", a)
	if r.has(ociLayerDir, b.plain[0]) {
		t.Error("prune left a layer")
	}
	// A digest removes the index and what only had its digest below it.
	r.push("multi", df198Sum(b.manifest), b)
	two := list(df198Sum(b.manifest))
	r.want(201, "PUT", "/v2/multi/manifests/v2", two, "Content-Type", ociIndexType)
	r.want(202, "DELETE", "/v2/multi/manifests/"+df198Sum(two), nil)
	r.want(404, "GET", "/v2/multi/manifests/"+df198Sum(b.manifest), nil)
	r.exact("multi", "v1", a)
}

// TestDF198Protocol: what clients rely on in answers to requests that fail, and in uploads that go another way.
func TestDF198Protocol(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(19, 12)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	z, d := im.layers[0], df198Sum(im.layers[0])
	code := func(status int, want, method, path string, body []byte, kv ...string) {
		t.Helper()
		_, b := r.want(status, method, path, body, kv...)
		var e struct{ Errors []struct{ Code string } }
		if json.Unmarshal(b, &e); len(e.Errors) != 1 || e.Errors[0].Code != want {
			t.Errorf("%s %s: %s, want %s", method, path, b, want)
		}
	}
	code(400, "NAME_INVALID", "GET", "/v2/Upper/manifests/v1", nil)
	code(400, "MANIFEST_INVALID", "GET", "/v2/a/manifests/-x", nil)
	code(400, "DIGEST_INVALID", "GET", "/v2/a/blobs/sha256:12", nil)
	code(404, "BLOB_UNKNOWN", "GET", "/v2/a/blobs/"+d, nil)
	code(404, "NAME_UNKNOWN", "GET", "/v2/a/tags/list", nil)
	code(404, "BLOB_UPLOAD_UNKNOWN", "PATCH", "/v2/a/blobs/uploads/nothing", z)
	code(400, "MANIFEST_BLOB_UNKNOWN", "PUT", "/v2/a/manifests/v1", im.manifest)
	code(400, "MANIFEST_INVALID", "PUT", "/v2/a/manifests/v1", []byte(`{"schemaVersion":1}`))
	code(400, "MANIFEST_INVALID", "PUT", "/v2/a/manifests/"+d, im.manifest)
	code(400, "DIGEST_INVALID", "POST", "/v2/a/blobs/uploads/?digest="+df198Sum(nil), z)
	r.want(201, "POST", "/v2/a/blobs/uploads/?digest="+d, z) // in one request
	r.want(200, "HEAD", "/v2/b/blobs/"+d, nil)
	r.want(201, "POST", "/v2/b/blobs/uploads/?mount="+d+"&from=a", nil)
	r.want(202, "POST", "/v2/b/blobs/uploads/?mount="+df198Sum(nil)+"&from=a", nil)
	h, _ := r.want(202, "POST", "/v2/a/blobs/uploads/", nil)
	at := h.Get("Location")
	r.want(202, "PATCH", at, im.config[:10], "Content-Range", "0-9")
	code(416, "BLOB_UPLOAD_INVALID", "PATCH", at, im.config[5:], "Content-Range", "5-9")
	if h, _ := r.want(204, "GET", at, nil); h.Get("Range") != "0-9" {
		t.Errorf("%v", h)
	}
	code(404, "BLOB_UPLOAD_UNKNOWN", "GET", strings.Replace(at, "/a/", "/b/", 1), nil)
	r.want(201, "PUT", at+"?digest="+df198Sum(im.config), im.config[10:])
	h, _ = r.want(202, "POST", "/v2/a/blobs/uploads/", nil)
	r.want(204, "DELETE", h.Get("Location"), nil)
	code(404, "BLOB_UPLOAD_UNKNOWN", "PUT", h.Get("Location")+"?digest="+d, z)
	for _, tag := range []string{"c", "a", "b"} {
		r.want(201, "PUT", "/v2/x/blobs/manifests/"+tag, im.manifest)
	}
	h, body := r.want(200, "GET", "/v2/x/blobs/tags/list?n=2", nil)
	if string(body) != `{"name":"x/blobs","tags":["a","b"]}`+"\n" || h.Get("Link") != `</v2/x/blobs/tags/list?n=2&last=b>; rel="next"` {
		t.Errorf("%s %v", body, h)
	}
	if _, body = r.want(200, "GET", "/v2/x/blobs/tags/list?n=2&last=b", nil); string(body) != `{"name":"x/blobs","tags":["c"]}`+"\n" {
		t.Errorf("%s", body)
	}
	if _, body = r.want(200, "GET", "/v2/_catalog", nil); string(body) != `{"repositories":["x/blobs"]}`+"\n" {
		t.Errorf("%s", body)
	}
	r.exact("x/blobs", "b", im)
	r.reg.ReadOnly = true
	code(405, "UNSUPPORTED", "DELETE", "/v2/x/blobs/manifests/b", nil)
	r.exact("x/blobs", "b", im)
	if left, _ := filepath.Glob(filepath.Join(r.reg.dir, "*")); len(left) != 2 { // an upload that nobody ended, and the layer that waits for its conversion
		t.Errorf("uploads left %v", left)
	}
}

// TestDF198Files: the files of an image are what a runtime would unpack, and one is read without the others.
func TestDF198Files(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.CacheBytes = 0 })
	names, files := df198Files(21, 80)
	dir := func(n string) *tar.Header { return &tar.Header{Name: n, Typeflag: tar.TypeDir, Mode: 0o755} }
	link := func(typ byte, n, to string) *tar.Header { return &tar.Header{Name: n, Typeflag: typ, Linkname: to} }
	gone := func(n string) *tar.Header { return &tar.Header{Name: n, Typeflag: tar.TypeReg} }
	lower := df198Tar(t, time.Unix(1, 0), names, files, dir("usr/"), dir("usr/lib/"), dir("opt/"), link(tar.TypeSymlink, "lib", "usr/lib"))
	upper := df198Tar(t, time.Unix(1, 0), []string{"usr/lib/d1/f001"}, map[string][]byte{"usr/lib/d1/f001": []byte("newer")},
		gone("usr/lib/d2/.wh..wh..opq"), gone("usr/lib/d3/.wh.f003"), gone(".wh.opt"), link(tar.TypeLink, "hard", "usr/lib/d0/f010"), link(tar.TypeSymlink, "a", "b"), link(tar.TypeSymlink, "b", "a"))
	im := df198Make(t, lower, upper)
	r.push("app", "v1", im)
	r.settle()
	var out bytes.Buffer
	mustOK(t, r.c.command(t.Context(), "cat", []string{"app:v1", "/lib/d1/f001", "hard", "lib/../lib/d4/f009"}, 0, &out))
	if want := slices.Concat([]byte("newer"), files["usr/lib/d0/f010"], files["usr/lib/d4/f009"]); !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("%d bytes, want %d", out.Len(), len(want))
	}
	c, err := newOCIClient(r.cfg)
	mustOK(t, err)
	mustOK(t, c.command(t.Context(), "cat", []string{"app:v1", "usr/lib/d0/f020"}, 0, io.Discard))
	if n := c.stats.FetchedBytes; n > int64(len(lower))/2 {
		t.Errorf("one file of %d bytes cost %d of %d", len(files["usr/lib/d0/f020"]), n, len(lower))
	}
	for path, want := range map[string]error{"usr/lib/d2/f002": fs.ErrNotExist, "usr/lib/d3/f003": fs.ErrNotExist, "opt": fs.ErrNotExist} {
		if err := r.c.command(t.Context(), "cat", []string{"app:v1", path}, 0, io.Discard); !errors.Is(err, want) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if err := r.c.command(t.Context(), "cat", []string{"app:v1", "a"}, 0, io.Discard); err == nil {
		t.Error("a loop of links")
	}
	out.Reset()
	mustOK(t, r.c.command(t.Context(), "ls", []string{"app:v1"}, 0, &out))
	// All files but those of d2 and one; d0 to d4, usr, usr/lib, lib, a, b, hard. The tar files have entries for usr and usr/lib only.
	if n := strings.Count(out.String(), "\n"); n != 80-16-1+2+1+3 {
		t.Errorf("%d lines\n%s", n, out.String())
	}
}

// TestDF198Layout: images go in and out as OCI image layouts, with their digests, and a damaged one is refused.
func TestDF198Layout(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.Settle = true })
	names, files := df198Files(23, 30)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	dir := t.TempDir()
	blobs := filepath.Join(dir, "blobs/sha256")
	mustOK(t, os.MkdirAll(blobs, 0o755))
	for _, b := range [][]byte{im.manifest, im.config, im.layers[0]} {
		mustOK(t, os.WriteFile(filepath.Join(blobs, strings.TrimPrefix(df198Sum(b), "sha256:")), b, 0o644))
	}
	ix := ociIndex{Entries: []ociDesc{{MediaType: ociImageType, Digest: df198Sum(im.manifest), Size: int64(len(im.manifest)), Annotations: map[string]string{ociRefName: "v1"}}}}
	mustOK(t, os.WriteFile(filepath.Join(dir, "index.json"), ix.encode(), 0o644))
	var out bytes.Buffer
	mustOK(t, r.c.command(t.Context(), "push", []string{dir, "app"}, 0, &out))
	if out.String() != "app:v1@"+df198Sum(im.manifest)+"\n" || !r.has(ociReplayDir, im.layers[0]) {
		t.Fatalf("%s", out.String())
	}
	mustOK(t, r.c.command(t.Context(), "push", []string{dir, "app:v2"}, 0, io.Discard))
	r.exact("app", "v1", im)
	to := t.TempDir()
	for range 2 {
		mustOK(t, r.c.command(t.Context(), "pull", []string{"app:v2", to}, 0, io.Discard))
	}
	for _, b := range [][]byte{im.manifest, im.config, im.layers[0]} {
		if got, err := os.ReadFile(filepath.Join(to, "blobs/sha256", strings.TrimPrefix(df198Sum(b), "sha256:"))); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("pulled: %v", err)
		}
	}
	plain := t.TempDir()
	mustOK(t, r.c.command(t.Context(), "pull", []string{"plain/app:v2", plain}, 0, io.Discard))
	if b, err := os.ReadFile(filepath.Join(plain, "blobs/sha256", strings.TrimPrefix(df198Sum(im.plain[0]), "sha256:"))); err != nil || !bytes.Equal(b, im.plain[0]) {
		t.Fatalf("the uncompressed layer: %v", err)
	}
	mustOK(t, r.c.command(t.Context(), "rm", []string{"app:v1", "app:v2"}, 0, io.Discard))
	mustOK(t, os.WriteFile(filepath.Join(blobs, strings.TrimPrefix(df198Sum(im.layers[0]), "sha256:")), im.layers[0][1:], 0o644))
	if err := r.c.command(t.Context(), "push", []string{dir, "app"}, 0, io.Discard); !errors.Is(err, errRepMismatch) {
		t.Fatalf("a damaged layout: %v", err)
	}
	if err := r.c.command(t.Context(), "push", []string{dir, "plain/app:v1"}, 0, io.Discard); err == nil {
		t.Fatal("a push of derived manifests")
	}
}

func FuzzDF198Set(f *testing.F) {
	c := chunkSum{sha256.Sum256([]byte("a")), 1000}
	f.Add((&ociSet{gen: 3, remove: []string{"a/b"}, files: []ociFile{{path: "x", how: ociInline, size: 2, data: []byte("ab")}, {path: "y", how: ociChunks, size: 700,
		chunks: []chunkSum{c}, pieces: []ociPiece{{0, 0, 100}, {-1, 0, 500}, {0, 50, 100}}}}}).encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 32 { // so that what follows the frame is reached
			sum := sha256.Sum256(b[:len(b)-32])
			copy(b[len(b)-32:], sum[:])
		}
		m, err := parseOCISet(b)
		if err != nil {
			return
		}
		for _, x := range m.files {
			n := int64(0)
			for _, p := range x.pieces {
				if n += p.n; p.chunk >= 0 && (p.off < 0 || p.off+p.n > x.chunks[p.chunk].n) {
					t.Fatal("a piece outside of its chunk")
				}
			}
			if x.how == ociChunks && n != x.size {
				t.Fatal("pieces and size")
			}
		}
		if again, err := parseOCISet(m.encode()); err != nil || !bytes.Equal(again.encode(), m.encode()) {
			t.Fatal("not stable")
		}
	})
}

func FuzzDF198Replay(f *testing.F) {
	p := bytes.Repeat([]byte("abcdefgh hgfedcba "), 3000)
	raw := []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0xff, 1, 4, 0, 0xfb, 0xff, 'a', 'b', 'c', 'd', 1, 2, 3, 4, 5, 6, 7, 8}
	x, err := ociAnalyze(bytes.NewReader(raw), int64(len(raw)), io.Discard, 1)
	if err == nil && x != nil {
		f.Add(x.encode())
	}
	f.Add((&ociReplay{plain: 4, blob: 27, members: []ociMember{{plain: 4, header: raw[:10], trailer: raw[19:], skel: []byte{1, 2}, units: [][]byte{{1}}}}}).encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := parseOCIReplay(b, false)
		if err != nil {
			return
		}
		if again, err := parseOCIReplay(r.encode(), false); err != nil || len(again.members) != len(r.members) {
			t.Fatal("not stable")
		}
		var out ociLimited
		r.rebuild(&out, bytes.NewReader(p), 1)
	})
}

// ociLimited is a writer that stops a recipe which writes without end.
type ociLimited struct{ n int }

func (l *ociLimited) Write(p []byte) (int, error) {
	if l.n += len(p); l.n > 16<<20 {
		return 0, errRepLimit
	}
	return len(p), nil
}

// TestDF198Moves: a registry is a tree like any other: a bundle takes it to another store, and there it is the same registry.
func TestDF198Moves(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.RawReleases = 0 })
	names, files := df198Files(29, 40)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	r.push("app", "v1", im)
	r.settle()
	var b bytes.Buffer
	_, err := r.s.FileTreeBundleExport(r.cfg.Tree, 0, 0, &b)
	mustOK(t, err)
	to := df198New(t)
	_, err = to.s.FileTreeBundleImport(&b, false)
	mustOK(t, err)
	to.cfg.Tree = r.cfg.Tree
	to.http.Close()
	to.open()
	to.exact("app", "v1", im)
	next := df198Make(t, df198Tar(t, time.Unix(2, 0), names, files))
	to.push("app", "v2", next)
	to.settle()
	to.exact("app", "v2", next)
	to.exact("app", "v1", im)
}

// TestDF198Held: a pull that has begun ends exactly though its image is removed, its generation deleted and the store collected; and a damaged
// local cache costs a fetch, not the pull.
func TestDF198Held(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.RawReleases, c.Keep = 0, 1 })
	names, files := df198Files(31, 50)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	r.push("app", "v1", im)
	r.settle()
	r.exact("app", "v1", im)
	n := 0
	mustOK(t, filepath.WalkDir(filepath.Join(r.cfg.Dir, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if n++; n%2 == 0 {
			b[len(b)/2] ^= 1
		} else {
			b = b[:len(b)-1]
		}
		return os.WriteFile(path, b, 0o644)
	}))
	if n < 5 {
		t.Fatalf("%d chunks in the cache", n)
	}
	r.exact("app", "v1", im)

	r.cfg.CacheBytes, r.cfg.Dir = 0, t.TempDir()
	c, err := newOCIClient(r.cfg)
	mustOK(t, err)
	sum, _ := parseOCIDigest(df198Sum(im.layers[0]))
	b, err := c.blob(t.Context(), 0, sum, false)
	mustOK(t, err)
	r.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	r.push("other", "v1", df198Make(t, []byte("x")))
	for range 2 {
		_, err = r.s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
		mustOK(t, err)
	}
	if gens, err := r.s.FileTreeGenerations(r.cfg.Tree); err != nil || len(gens) != 2 {
		t.Fatalf("%v %v: the head, and the one that is being read", gens, err)
	}
	var got bytes.Buffer
	mustOK(t, b.write(t.Context(), 0, b.size, &got))
	if !bytes.Equal(got.Bytes(), im.layers[0]) {
		t.Fatal("a pull that was under way")
	}
	b.close()
	if _, err := c.blob(t.Context(), 0, sum, false); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("after the removal: %v", err)
	}
	r.want(202, "DELETE", "/v2/other/manifests/v1", nil)
	if gens, err := r.s.FileTreeGenerations(r.cfg.Tree); err != nil || len(gens) != 1 {
		t.Fatalf("%v %v", gens, err)
	}
}

// TestDF198SharedLayer: two blobs of one layer, compressed at different times, need it independently of each other.
func TestDF198SharedLayer(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.RawReleases = 0 })
	names, files := df198Files(37, 30)
	one := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	two := one
	z := bytes.Clone(one.layers[0])
	z[4] = 9 // the time in the header
	two.layers = [][]byte{z}
	two.manifest = bytes.Replace(one.manifest, []byte(df198Sum(one.layers[0])), []byte(df198Sum(z)), 1)
	r.push("app", "v1", one)
	r.settle()
	r.push("app", "v2", two)
	r.settle()
	if !r.has(ociReplayDir, one.layers[0]) || !r.has(ociReplayDir, z) {
		t.Fatalf("%v", r.files())
	}
	r.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	r.want(404, "GET", "/v2/app/blobs/"+df198Sum(one.layers[0]), nil)
	r.exact("app", "v2", two)
	r.want(202, "DELETE", "/v2/app/manifests/v2", nil)
	if r.has(ociLayerDir, one.plain[0]) {
		t.Error("a layer that nothing needs")
	}
}

// TestDF198GenerationGone: with one generation kept, another client's change deletes the generation that a pull, a push, a listing or a check
// is about to read. None of them fails.
func TestDF198GenerationGone(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.Keep = 1 })
	names, files := df198Files(41, 30)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	r.push("app", "v1", im)
	other := r.c
	var mu sync.Mutex
	left, made := 0, 0
	r.cfg.Peer = df175Proxy(t, r.cfg.Peer, func(q *http.Request) {
		if g := q.URL.Query().Get("generation"); q.Method != http.MethodGet || q.URL.Path != zeros3ImagesPath || g == "" || g == "0" {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if left == 0 {
			return
		}
		left, made = left-1, made+1
		data := fmt.Appendf(nil, "%d", made)
		if _, err := other.change(context.Background(), nil, func(_ *ociIndex, set *ociSet) error {
			set.files = append(set.files, ociFile{path: "noise", how: ociInline, sum: sha256.Sum256(data), size: int64(len(data)), data: data})
			return nil
		}); err != nil {
			t.Error(err)
		}
	}, nil)
	next := df198Make(t, df198Tar(t, time.Unix(2, 0), names, files))
	for name, f := range map[string]func(){
		"pull":   func() { r.exact("app", "v1", im) },
		"push":   func() { r.push("app", "v2", next) },
		"settle": func() { r.settle() },
		"verify": func() {
			if res, err := r.c.verify(t.Context(), 0); err != nil || len(res.Bad) > 0 {
				t.Errorf("%+v %v", res, err)
			}
		},
		"ls": func() { mustOK(t, r.c.command(t.Context(), "ls", []string{"app:v1"}, 0, io.Discard)) },
	} {
		r.http.Close()
		r.open() // it has read nothing yet
		mu.Lock()
		left = 3
		was := made
		mu.Unlock()
		f()
		mu.Lock()
		if made == was {
			t.Errorf("%s: nothing was deleted", name)
		}
		left = 0
		mu.Unlock()
	}
	r.exact("app", "v2", next)
}

// TestDF198SentAgain: chunks that the server no longer has when the manifest comes are sent again from the uploaded file.
func TestDF198SentAgain(t *testing.T) {
	r, to := df198New(t), df198New(t)
	names, files := df198Files(43, 30)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	r.blob("app", im.layers[0])
	r.blob("app", im.config)
	to.c.staged = r.c.staged // as if this store had dropped them
	to.want(201, "PUT", "/v2/app/manifests/v1", im.manifest)
	to.exact("app", "v1", im)
}
