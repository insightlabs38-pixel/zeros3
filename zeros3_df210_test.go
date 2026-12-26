package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func df210Sum(b []byte) string { x := sha256.Sum256(b); return hex.EncodeToString(x[:]) }

// df210RFC applies a patch without secondary compression as RFC 3284 describes it, with nothing of the engine: the code table is made
// from the RFC's text again.
func df210RFC(base, p []byte) (out []byte, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	type half struct{ op, size, mode int }
	table := [][2]half{{{'R', 0, 0}}}
	for size := range 18 {
		table = append(table, [2]half{{'A', size, 0}})
	}
	for mode := range 9 {
		table = append(table, [2]half{{'C', 0, mode}})
		for size := 4; size <= 18; size++ {
			table = append(table, [2]half{{'C', size, mode}})
		}
	}
	for mode := range 9 {
		most := 6
		if mode >= 6 {
			most = 4
		}
		for add := 1; add <= 4; add++ {
			for size := 4; size <= most; size++ {
				table = append(table, [2]half{{'A', add, 0}, {'C', size, mode}})
			}
		}
	}
	for mode := range 9 {
		table = append(table, [2]half{{'C', 4, mode}, {'A', 1, 0}})
	}
	if len(table) != 256 {
		panic("table")
	}
	num := func(b *[]byte) (v int) {
		for {
			c := (*b)[0]
			*b = (*b)[1:]
			if v = v<<7 | int(c&127); c < 128 {
				return v
			}
		}
	}
	if !bytes.Equal(p[:4], []byte{0xD6, 0xC3, 0xC4, 0}) || p[4]&^4 != 0 {
		panic("header")
	}
	ind := p[4]
	if p = p[5:]; ind != 0 {
		n := num(&p)
		p = p[n:]
	}
	for len(p) > 0 {
		win := p[0]
		p = p[1:]
		var src []byte
		if win&1 != 0 {
			n := num(&p)
			at := num(&p)
			src = base[at : at+n]
		}
		size := num(&p)
		w := p[:size]
		p = p[size:]
		n := num(&w)
		if w[0] != 0 {
			panic("compressed")
		}
		w = w[1:]
		a, b, c := num(&w), num(&w), num(&w)
		if win&4 != 0 {
			w = w[4:]
		}
		data, inst, addr := w[:a], w[a:a+b], w[a+b:]
		if len(addr) != c {
			panic("sections")
		}
		u := slices.Clone(src)
		var near [4]int
		var same [768]int
		next := 0
		for len(inst) > 0 {
			e := table[inst[0]]
			inst = inst[1:]
			for _, h := range e {
				if h.op == 0 {
					continue
				}
				size := h.size
				if size == 0 {
					size = num(&inst)
				}
				switch h.op {
				case 'A':
					u, data = append(u, data[:size]...), data[size:]
				case 'R':
					u, data = append(u, bytes.Repeat(data[:1], size)...), data[1:]
				case 'C':
					var at int
					switch {
					case h.mode == 0:
						at = num(&addr)
					case h.mode == 1:
						at = len(u) - num(&addr)
					case h.mode < 6:
						at = near[h.mode-2] + num(&addr)
					default:
						at = same[(h.mode-6)*256+int(addr[0])]
						addr = addr[1:]
					}
					near[next], next = at, (next+1)%4
					same[at%768] = at
					for i := range size {
						u = append(u, u[at+i])
					}
				}
			}
		}
		if len(u)-len(src) != n || len(data)+len(addr) != 0 {
			panic("window")
		}
		out = append(out, u[len(src):]...)
	}
	return out, nil
}

// df210Edit makes another version of b.
func df210Edit(rng *rand.Rand, b []byte) []byte {
	b = slices.Clone(b)
	for range rng.IntN(12) {
		at, n := rng.IntN(len(b)+1), 1<<rng.IntN(18)
		n = rng.IntN(n + 1)
		end := min(len(b), at+n)
		switch rng.IntN(6) {
		case 0:
			b = slices.Insert(b, at, df150Bytes(rng, n)...)
		case 1:
			b = slices.Delete(b, at, end)
		case 2:
			copy(b[at:end], df150Bytes(rng, end-at))
		case 3:
			clear(b[at:end])
		case 4: // moved from elsewhere
			from := rng.IntN(len(b) + 1)
			b = slices.Insert(b, at, slices.Clone(b[from:min(len(b), from+n)])...)
		default:
			b = slices.Insert(b, at, bytes.Repeat([]byte{byte(n)}, n)...)
		}
	}
	return b
}

func df210OK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// df210Files makes a patch of two contents held as files.
func df210Files(t testing.TB, base, to []byte, opt PatchOptions) ([]byte, PatchInfo) {
	t.Helper()
	dir := t.TempDir()
	var f [2]*os.File
	for i, b := range [][]byte{base, to} {
		if b == nil {
			continue
		}
		name := filepath.Join(dir, fmt.Sprint(i))
		df210OK(t, os.WriteFile(name, b, 0o600))
		x, err := os.Open(name)
		df210OK(t, err)
		defer x.Close()
		f[i] = x
	}
	var out bytes.Buffer
	head, info, err := patchCreateFiles(context.Background(), f[0], f[1], opt, &out)
	df210OK(t, err)
	p := append(head, out.Bytes()...)
	if int64(len(p)) != info.Patch {
		t.Fatalf("%d bytes, said %d", len(p), info.Patch)
	}
	return p, info
}

// df210Apply applies a patch to a base in memory.
func df210Apply(p, base []byte, least int64) ([]byte, error) {
	f, err := openPatch(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		return nil, err
	}
	var in *composeInput
	if base != nil {
		in = &composeInput{size: int64(len(base)), open: func(off, n int64) io.ReadCloser { return io.NopCloser(bytes.NewReader(base[off : off+n])) }}
	}
	if in, err = f.input([]*composeInput{in}); err != nil {
		return nil, err
	}
	f.verify = f.adlers
	out := []byte{}
	for it := f.pieces(in, least); ; {
		l, err := it.next()
		if err != nil || len(l) == 0 {
			return out, err
		}
		for _, c := range l {
			switch {
			case c.at != int64(len(out)):
				return out, errors.New("a piece is at another place")
			case c.in != nil:
				out = append(out, base[c.off:c.off+c.n]...)
			case c.data != nil:
				out = append(out, c.data...)
			default:
				out = append(out, make([]byte, c.n)...)
			}
		}
	}
}

// TestDF210Exact: patches of random versions, in every form, give the version back, by the engine and by a decoder written from the RFC.
func TestDF210Exact(t *testing.T) {
	for seed := range uint64(12) {
		rng := rand.New(rand.NewPCG(210, seed))
		text := make([]byte, rng.IntN(300_000))
		for i := range text { // compresses, and repeats itself
			if text[i] = byte('a' + rng.IntN(4)); i > 100 && rng.IntN(20) == 0 {
				copy(text[i:], text[rng.IntN(i-50):][:min(50, len(text)-i)])
			}
		}
		base := append(append(text, make([]byte, rng.IntN(300_000))...), df150Bytes(rng, rng.IntN(300_000))...)
		to := df210Edit(rng, base)
		for i, opt := range []PatchOptions{{}, {Raw: true}, {Plain: true}} {
			for _, b := range [][]byte{base, nil} {
				p, info := df210Files(t, b, to, opt)
				got, err := df210Apply(p, b, []int64{16 << 10, 1, 1 << 40}[rng.IntN(3)])
				if err != nil || !bytes.Equal(got, to) {
					t.Fatalf("seed %d form %d: %v, %d bytes of %d", seed, i, err, len(got), len(to))
				}
				if i > 0 {
					if got, err = df210RFC(b, p); err != nil || !bytes.Equal(got, to) {
						t.Fatalf("seed %d form %d: the RFC's decoder: %v", seed, i, err)
					}
				}
				if i < 2 && info.SHA256 != df210Sum(to) {
					t.Fatal("another SHA-256")
				}
			}
		}
	}
}

// TestDF210Xdelta: patches that xdelta3 3.1.0 wrote (testdata/df210): with and without its xz compression, several windows, copies out of the
// target, no checksums.
func TestDF210Xdelta(t *testing.T) {
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("testdata", "df210", name))
		mustOK(t, err)
		return b
	}
	z, err := gzip.NewReader(bytes.NewReader(read("base.gz")))
	mustOK(t, err)
	base, err := io.ReadAll(z)
	mustOK(t, err)
	const want = "e35d8dcfd375c03515225684310722371ea70fea29096718c94cec2d7786bf54"
	for _, name := range []string{"lzma", "none", "nosum"} {
		for _, least := range []int64{1, 4096} {
			got, err := df210Apply(read(name+".vcdiff"), base, least)
			mustOK(t, err)
			if df210Sum(got) != want {
				t.Fatalf("%s: %d other bytes", name, len(got))
			}
		}
		if name == "nosum" {
			continue
		}
		bad := slices.Clone(base)
		bad[30_000]++
		if _, err := df210Apply(read(name+".vcdiff"), bad, 4096); !errors.Is(err, errComposeSum) {
			t.Fatalf("%s: another base: %v", name, err)
		}
	}
	if _, err := df210Apply(read("djw.vcdiff"), base, 1); !errors.Is(err, errPatch) || !strings.Contains(err.Error(), "-S lzma") {
		t.Fatal(err)
	}
	// xz may use a chunk without a new dictionary, one with, and stored ones in a row; the encoder's own sections meet all of these.
	rng := rand.New(rand.NewPCG(210, 99))
	var dec patchXZ
	for round := range 30 {
		var b []byte
		for range 1 + rng.IntN(6) {
			if rng.IntN(2) == 0 {
				b = append(b, df150Bytes(rng, rng.IntN(150_000))...)
			} else {
				b = append(b, bytes.Repeat([]byte("some text, "), rng.IntN(300_000/11))...)
			}
		}
		e := newLZRCEncoder()
		x := e.encodeLZMA2(nil, b)
		if round == 0 {
			x = append(slices.Clone(patchXZHead), x...)
		}
		got, err := dec.decode(x, int64(len(b)))
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("round %d: %v", round, err)
		}
	}
}

// df210Get asks for a patch as the command does.
func df210Get(t *testing.T, cfg syncClientConfig, from *ComposeSource, to ComposeSource) ([]byte, PatchInfo) {
	t.Helper()
	var out bytes.Buffer
	info, err := patchFetch(cfg, PatchRequest{From: from, To: to}, &out)
	mustOK(t, err)
	return out.Bytes(), info
}

func df210Read(t *testing.T, s *Store, src ComposeSource) []byte {
	t.Helper()
	held := &composeHeld{s, map[string]*SnapshotView{}, map[string]*VolumeReader{}, map[string]*FileTreeReader{}}
	defer held.close()
	in, _, err := held.open(&src)
	mustOK(t, err)
	r := in.open(0, in.size)
	defer r.Close()
	b, err := io.ReadAll(r)
	mustOK(t, err)
	return b
}

// df210Reopen closes a store and proves everything in it.
func df210Reopen(t *testing.T, s *Store, dir string) *Store {
	t.Helper()
	mustOK(t, s.Close())
	b4Verify(t, dir, nil)
	return df163Open(t, dir)
}

// TestDF210Surfaces: between contents of every kind of root on one server, patches made there are applied on another one, which has the base as an object, a volume
// or a file of a tree, to an object, a volume and a file. They need nothing of the first server, which is gone by then.
func TestDF210Surfaces(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 1))
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df163Make(t, s, rng)
	cfg := df145Serve(t, s)
	type made struct {
		patch    []byte
		base, to int // of x.want; base -1: none
	}
	var all []made
	for i := range x.src {
		for _, b := range []int{-1, rng.IntN(len(x.src)), rng.IntN(len(x.src))} {
			var from *ComposeSource
			if b >= 0 {
				from = &x.src[b]
			}
			p, info := df210Get(t, cfg, from, x.src[i])
			if info.SHA256 != df210Sum(x.want[i]) || info.Size != int64(len(x.want[i])) || info.To == nil {
				t.Fatalf("%+v", info)
			}
			all = append(all, made{p, b, i})
		}
	}
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(dir))

	dir = t.TempDir()
	s = df163Open(t, dir)
	cfg = df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	bases := make([][]ComposeSource, len(x.want))
	for i, b := range x.want {
		k := fmt.Sprint("base", i)
		_, err := s.PutObject("b", k, b, "", nil)
		mustOK(t, err)
		bases[i] = []ComposeSource{{Bucket: "b", Key: k}}
		r, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, bases[i][0])
		mustOK(t, err)
		bases[i] = append(bases[i], ComposeSource{Tree: r.Tree, Path: "f"})
		if len(b) > 0 {
			r, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, bases[i][0])
			mustOK(t, err)
			bases[i] = append(bases[i], ComposeSource{Volume: r.Volume})
		}
	}
	var out []ComposeSource
	var want [][]byte
	for n, m := range all {
		var src []ComposeSource
		if m.base >= 0 {
			l := bases[m.base]
			src = []ComposeSource{l[n%len(l)]}
		}
		b := x.want[m.to]
		req := ComposeRequest{Bucket: "b", Key: fmt.Sprint("out", n), Sources: src}
		switch k := n / 3 % 3; {
		case k == 1:
			req = ComposeRequest{Into: &ComposeInto{Tree: "new", Path: "g"}, Sources: src}
		case k == 2 && len(b) > 0:
			req = ComposeRequest{Into: &ComposeInto{Volume: "new"}, Sources: src}
		}
		res, err := patchSend(cfg, &req, m.patch, nil)
		if err != nil || res.Size != int64(len(b)) || res.SHA256 != df210Sum(b) {
			t.Fatalf("patch %d, %+v: %v %+v", n, m.base, err, res)
		}
		if req.Into == nil {
			df163AsPut(t, s, req.Key, b)
			out = append(out, ComposeSource{Bucket: "b", Key: req.Key})
		} else if req.Into.Tree != "" {
			out = append(out, ComposeSource{Tree: res.Tree, Path: "g"})
		} else {
			out = append(out, ComposeSource{Volume: res.Volume})
		}
		if want = append(want, b); !bytes.Equal(df210Read(t, s, out[n]), b) {
			t.Fatalf("patch %d: %+v holds other bytes", n, out[n])
		}
	}
	for i, l := range bases { // the results depend on none of the bases
		mustOK(t, s.DeleteObject("b", fmt.Sprint("base", i)))
		mustOK(t, s.FileTreeDelete(l[1].Tree))
		if len(l) > 2 {
			mustOK(t, s.VolumeDelete(l[2].Volume))
		}
	}
	df199Settle(t, s)
	s = df210Reopen(t, s, dir)
	for i := range out {
		if !bytes.Equal(df210Read(t, s, out[i]), want[i]) {
			t.Fatalf("%+v changed", out[i])
		}
	}
}

// TestDF210InPlace: a patch of what a volume or file holds writes only what changes, also where the size changes, and a chunk that both sides
// have is not read to make it.
func TestDF210InPlace(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 2))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	a := df150Bytes(rng, 12<<20)
	clear(a[5<<20 : 8<<20])
	put := func(key string, b []byte) ComposeSource {
		_, err := s.PutObject("b", key, b, "text/x-test", map[string]string{"by": "a/b//c"})
		mustOK(t, err)
		return ComposeSource{Bucket: "b", Key: key}
	}
	src := put("v0", a)
	tr, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, src)
	mustOK(t, err)
	vo, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, src)
	mustOK(t, err)
	same := func(t *testing.T, want []byte) {
		t.Helper()
		if !bytes.Equal(df210Read(t, s, ComposeSource{Tree: tr.Tree, Path: "f"}), want) || !bytes.Equal(df210Read(t, s, ComposeSource{Volume: vo.Volume}), want) {
			t.Fatal("other bytes")
		}
	}
	for i := range 6 {
		b := slices.Clone(a)
		at := 4096 * (i%5*300 + 20)
		copy(b[at:], df150Bytes(rng, 9000))
		switch i {
		case 1:
			b = append(b, df150Bytes(rng, 5000)...)
		case 2:
			b = b[:len(b)-777_777]
		case 3:
			b = append(b, make([]byte, 1<<20)...)
		case 4:
			b = b[:3<<20]
		case 5:
			b = slices.Insert(b, 1<<20, df150Bytes(rng, 4096)...)
		}
		next := put(fmt.Sprint("v", i+1), b)
		p, info := df210Get(t, cfg, &src, next)
		if info.Read > 9<<20 || info.Hashed != 0 || info.Patch > 40<<10 {
			t.Fatalf("step %d: %+v", i, info)
		}
		f, err := openPatch(bytes.NewReader(p), int64(len(p)))
		mustOK(t, err)
		if h := f.h; h.ContentType != "text/x-test" || h.Metadata["by"] != "a/b//c" || h.Base.SHA256 != df210Sum(a) || bytes.IndexByte(p[:200], '/') >= 0 {
			t.Fatalf("%+v", h)
		}
		for _, req := range []ComposeRequest{
			{Into: &ComposeInto{Tree: tr.Tree, Path: "f"}, Sources: []ComposeSource{{Tree: tr.Tree, Path: "f"}}},
			{Into: &ComposeInto{Volume: vo.Volume}, Sources: []ComposeSource{{Volume: vo.Volume}}},
		} {
			res, err := patchSend(cfg, &req, p, nil)
			mustOK(t, err)
			if i < 4 && (res.Copied > 64<<10 || res.Stored.BlockBytes > 200<<10) {
				t.Fatalf("step %d: %+v %+v", i, res, res.Stored)
			}
		}
		same(t, b)
		a, src = b, next
	}
	// The same patch from what is there to an object: one with the content type and metadata of the first.
	x := df210Edit(rng, a)
	p, _ := df210Get(t, cfg, &src, put("x", x))
	_, err = patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "y", Sources: []ComposeSource{{Volume: vo.Volume}}}, p, nil)
	mustOK(t, err)
	o, err := patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "z", Sources: []ComposeSource{src}}, p, nil)
	mustOK(t, err)
	if o.Reused < o.Size/3 && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" { // retired manifests have no chunks to name
		t.Fatalf("of %d bytes %d are in chunks of the base", o.Size, o.Reused)
	}
	_, man, err := s.HeadObject("b", "y")
	mustOK(t, err)
	if man.ObjectSHA256 != df210Sum(x) || man.ContentType != "text/x-test" || len(man.Metadata) != 1 || man.Metadata[0].Value != "a/b//c" {
		t.Fatalf("%+v", man)
	}
	// Into a part of a volume, and into a file with other content, from another file.
	req := ComposeRequest{Into: &ComposeInto{Volume: vo.Volume, Offset: 100}, Sources: []ComposeSource{src}}
	if _, err = patchSend(cfg, &req, p, nil); err == nil {
		t.Fatal("a volume grew")
	}
	big, err := s.VolumeCreate(40<<20, VolumeGeometry{})
	mustOK(t, err)
	req.Into.Volume = big.Volume
	_, err = patchSend(cfg, &req, p, nil)
	mustOK(t, err)
	if got := df210Read(t, s, ComposeSource{Volume: big.Volume}); !bytes.Equal(got[100:][:len(x)], x) || !volIsZero(got[:100]) || !volIsZero(got[100+len(x):]) {
		t.Fatal("the part of the volume is another")
	}
	same(t, a)
	df210Reopen(t, s, dir)
}

// TestDF210Sparse: a hole that both sides have costs nothing, neither in the patch nor in what is made of it, and a new one is a hole again.
func TestDF210Sparse(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 8))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	const size = 200 << 20
	v, err := s.VolumeCreate(size, VolumeGeometry{})
	mustOK(t, err)
	want := make([]byte, size)
	w, err := s.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	write := func(at int, b []byte) {
		copy(want[at:], b)
		_, err := w.WriteAt(b, int64(at))
		mustOK(t, err)
	}
	for i := range 300 {
		write(i*600_000&^4095, df150Bytes(rng, 5000))
	}
	a, err := w.Commit()
	mustOK(t, err)
	r, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, ComposeSource{Volume: v.Volume})
	mustOK(t, err)
	write(100<<20, df150Bytes(rng, 100))
	mustOK(t, w.Discard(50<<20, 20<<20))
	clear(want[50<<20 : 70<<20])
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	p, info := df210Get(t, cfg, &ComposeSource{Volume: v.Volume, Generation: a.Gen}, ComposeSource{Volume: v.Volume})
	if len(p) > 1200 || info.Read > 3<<20 {
		t.Fatalf("%d bytes, %+v", len(p), info)
	}
	src := ComposeSource{Tree: r.Tree, Path: "f"}
	res, err := patchSend(cfg, &ComposeRequest{Into: &ComposeInto{Tree: r.Tree, Path: "f"}, Sources: []ComposeSource{src}}, p, nil)
	mustOK(t, err)
	if res.Stored.BlockBytes+res.Stored.NodeBytes > 64<<10 {
		t.Fatalf("%+v", res.Stored)
	}
	if !bytes.Equal(df210Read(t, s, src), want) {
		t.Fatal("other bytes")
	}
	rd := df199Reader(t, s, r.Tree)
	f, err := rd.Open("f")
	mustOK(t, err)
	ext, err := f.extents(50<<20, 20<<20, chunkRows)
	mustOK(t, err)
	if len(ext) != 0 {
		t.Fatalf("%d extents where there is a hole", len(ext))
	}
	df210Reopen(t, s, dir)
}

// TestDF210Rows: what the rows of both sides say: chunks of which a side has a part, whose order changed, that repeat, and content that repeats from one
// place. A window never needs bytes of the base that lie further apart than patchSpan.
func TestDF210Rows(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 9))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	a := df150Bytes(rng, 6<<20)
	_, err := s.PutObject("b", "a", a, "", nil)
	mustOK(t, err)
	all := ComposeSource{Bucket: "b", Key: "a"}
	size := int64(len(a))
	zero := 0
	piece := func(off, n int64) ComposeRange { return ComposeRange{Source: &zero, Offset: off, Length: &n} }
	var mixed []ComposeRange
	for range 60 {
		n := 40_000 + rng.Int64N(200_000)
		mixed = append(mixed, piece(rng.Int64N(size-n), n))
	}
	made := map[string]ComposeSource{"object": all}
	for name, l := range map[string][]ComposeRange{"cut": {piece(100_000, size-250_000)}, "mixed": mixed, "twice": {piece(0, size), piece(0, size)}} {
		r, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, l, all)
		mustOK(t, err)
		made[name] = ComposeSource{Tree: r.Tree, Path: "f"}
		r, err = df199Into(cfg, ComposeInto{Volume: "new"}, l, all)
		mustOK(t, err)
		made[name+" volume"] = ComposeSource{Volume: r.Volume}
	}
	check := func(from, to string, most int64) {
		t.Helper()
		src := made[from]
		p, info := df210Get(t, cfg, &src, made[to])
		base, want := df210Read(t, s, src), df210Read(t, s, made[to])
		got, err := df210Apply(p, base, 1)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s to %s: %v", from, to, err)
		}
		if info.Read > most {
			t.Fatalf("%s to %s: %d bytes were read", from, to, info.Read)
		}
		f, err := openPatch(bytes.NewReader(p), int64(len(p)))
		mustOK(t, err)
		for at := f.first; at < f.n; {
			w, err := f.window(at)
			mustOK(t, err)
			if at = w.next; w.srcN > patchSpan {
				t.Fatalf("a window needs %d bytes of its base", w.srcN)
			}
		}
	}
	for from := range made {
		for to := range made {
			check(from, to, 1<<40)
		}
	}
	check("object", "cut", 3<<20)
	check("object", "twice", 1<<20)
	defer func(n int64) { patchSpan = n }(patchSpan)
	patchSpan = 1 << 20
	for from := range made {
		check(from, "mixed", 1<<40)
	}
	check("object", "twice", 1<<40)
	patchSpan = 1 << 30

	var many []byte
	for i := range 3000 {
		many = append(append(many, a[5000:5030]...), a[(i%7)*70_000:][:20]...)
		many = append(many, byte(i), byte(i>>8))
	}
	for _, opt := range []PatchOptions{{}, {Plain: true}} {
		p, _ := df210Files(t, a, many, opt)
		if got, err := df210Apply(p, a, 1); err != nil || !bytes.Equal(got, many) || opt.Plain && len(p) > 70_000 {
			t.Fatalf("%d bytes: %v", len(p), err)
		}
	}
}

// TestDF210NotInPlace: only the head of the file or volume itself is taken for what is there: not an older generation, another file with
// other content, or a head that flushed edits lie over.
func TestDF210NotInPlace(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 10))
	dir := t.TempDir()
	vol, tail := df149Tail(t, dir, 3)
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	a := df150Bytes(rng, 2<<20)
	b := slices.Clone(a)
	copy(b[1<<20:], "something else")
	c := df150Bytes(rng, 2<<20)
	for k, x := range map[string][]byte{"a": a, "b": b, "c": c} {
		_, err := s.PutObject("b", k, x, "", nil)
		mustOK(t, err)
	}
	obj := func(k string) ComposeSource { return ComposeSource{Bucket: "b", Key: k} }
	oa := obj("a")
	p, _ := df210Get(t, cfg, &oa, obj("b"))
	tr, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, oa)
	mustOK(t, err)
	vo, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, oa)
	mustOK(t, err)
	for _, x := range []ComposeInto{{Tree: tr.Tree, Path: "f"}, {Tree: tr.Tree, Path: "g"}, {Volume: vo.Volume}} {
		_, err := df199Into(cfg, x, nil, obj("c"))
		mustOK(t, err)
	}
	for _, x := range []struct {
		into ComposeInto
		base ComposeSource
	}{
		{ComposeInto{Tree: tr.Tree, Path: "f"}, ComposeSource{Tree: tr.Tree, Generation: 1, Path: "f"}},
		{ComposeInto{Volume: vo.Volume}, ComposeSource{Volume: vo.Volume, Generation: 1}},
	} {
		_, err := patchSend(cfg, &ComposeRequest{Into: &x.into, Sources: []ComposeSource{x.base}}, p, nil)
		if err != nil || !bytes.Equal(df210Read(t, s, ComposeSource{Tree: x.into.Tree, Volume: x.into.Volume, Path: x.into.Path}), b) {
			t.Fatalf("%+v: %v", x, err)
		}
	}
	bk := obj("b")
	q, _ := df210Get(t, cfg, &bk, oa)
	f := ComposeSource{Tree: tr.Tree, Path: "f"} // holds b; g holds c
	_, err = patchSend(cfg, &ComposeRequest{Into: &ComposeInto{Tree: tr.Tree, Path: "g"}, Sources: []ComposeSource{f}}, q, nil)
	mustOK(t, err)
	if !bytes.Equal(df210Read(t, s, ComposeSource{Tree: tr.Tree, Path: "g"}), a) || !bytes.Equal(df210Read(t, s, f), b) {
		t.Fatal("another file was taken for the one that is written")
	}
	// The head of vol, without the edits that were flushed after it, and what a patch makes of it.
	v := ComposeSource{Volume: vol}
	head := df210Read(t, s, v)
	if bytes.Equal(head, tail) {
		t.Fatal("no edits after the head: the test shows nothing")
	}
	next := slices.Clone(head)
	copy(next[len(next)/2:], "a patch")
	_, err = s.PutObject("b", "next", next, "", nil)
	mustOK(t, err)
	r, _ := df210Get(t, cfg, &v, obj("next"))
	_, err = patchSend(cfg, &ComposeRequest{Into: &ComposeInto{Volume: vol}, Sources: []ComposeSource{v}}, r, nil)
	mustOK(t, err)
	if !bytes.Equal(df210Read(t, s, v), next) {
		t.Fatal("flushed edits are in the result")
	}
	df210Reopen(t, s, dir)
}

// TestDF210Refusals: a patch that is damaged anywhere, for another base, or says too little is refused, and nothing changes.
func TestDF210Refusals(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 3))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	a := bytes.Repeat(df150Bytes(rng, 3000), 20)
	b := slices.Concat(a[:20_000], bytes.Repeat([]byte("new text "), 200), df150Bytes(rng, 100), a[20_500:], make([]byte, 5000))
	for k, v := range map[string][]byte{"a": a, "b": b, "other": a[1:], "alike": append([]byte{1}, a[1:]...)} {
		_, err := s.PutObject("b", k, v, "", nil)
		mustOK(t, err)
	}
	obj := func(k string) ComposeSource { return ComposeSource{Bucket: "b", Key: k} }
	tr, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, obj("alike"))
	mustOK(t, err)
	from := obj("a")
	good, _ := df210Get(t, cfg, &from, obj("b"))
	plain, _ := df210Files(t, a, b, PatchOptions{Plain: true})
	raw, _ := df210Files(t, a, b, PatchOptions{Raw: true})
	bare := append([]byte{0xD6, 0xC3, 0xC4, 0, 0}, raw[7+int(raw[5]&127)<<7+int(raw[6]):]...) // checksums, but no header
	size := int64(3)
	send := func(req ComposeRequest, p []byte) error {
		if req.Into == nil {
			req.Bucket, req.Key = "b", "out"
		}
		_, err := patchSend(cfg, &req, p, nil)
		return err
	}
	intoF := &ComposeInto{Tree: tr.Tree, Path: "f"}
	for i, x := range []struct {
		req  ComposeRequest
		p    []byte
		code string
	}{
		{ComposeRequest{Sources: []ComposeSource{obj("other")}}, good, "SourceChanged"},
		{ComposeRequest{Sources: []ComposeSource{obj("alike")}}, good, "SourceChanged"},
		{ComposeRequest{Sources: []ComposeSource{{Tree: tr.Tree, Path: "f"}}}, good, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{{Tree: tr.Tree, Path: "f"}}, Into: intoF}, good, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{{Tree: tr.Tree, Path: "f"}}, Into: &ComposeInto{Volume: "new"}}, good, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{obj("other")}, Into: intoF}, bare, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{obj("alike")}, Into: intoF}, bare, "ResultMismatch"},
		{ComposeRequest{}, good, "InvalidArgument"},
		{ComposeRequest{}, plain, "InvalidArgument"},
		{ComposeRequest{Sources: []ComposeSource{from}}, plain, "InvalidArgument"}, // says nothing of its result
		{ComposeRequest{Sources: []ComposeSource{obj("alike")}, SHA256: df210Sum(b)}, plain, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{from}, SHA256: df210Sum(a)}, good, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{from}, Size: &size}, good, "ResultMismatch"},
		{ComposeRequest{Sources: []ComposeSource{from, from}}, good, "InvalidArgument"},
		{ComposeRequest{Sources: []ComposeSource{from}, Ranges: []ComposeRange{{Zeros: 1}}}, good, "InvalidArgument"},
		{ComposeRequest{Sources: []ComposeSource{obj("none")}}, good, "NoSuchSource"},
		{ComposeRequest{Sources: []ComposeSource{from}}, b, "InvalidArgument"},
		{ComposeRequest{Sources: []ComposeSource{from}, Into: &ComposeInto{Tree: tr.Tree, Path: "f", Expect: 9}}, good, "VolumeConflict"},
		{ComposeRequest{Sources: []ComposeSource{from}, Into: &ComposeInto{Tree: tr.Tree, Path: "f", Create: true}}, good, "PathExists"},
	} {
		if err := send(x.req, x.p); err == nil {
			t.Fatalf("request %d was carried out", i)
		} else if t.Logf("%d: %v", i, err); !strings.Contains(err.Error(), x.code) {
			t.Fatalf("request %d: %v, want %s", i, err, x.code)
		}
	}
	for _, q := range []PatchRequest{{To: obj("none")}, {To: ComposeSource{Tree: tr.Tree}}, {To: ComposeSource{Tree: tr.Tree, Tar: true}}, {From: &ComposeSource{}, To: from}} {
		var out bytes.Buffer
		if _, err := patchFetch(cfg, q, &out); err == nil || out.Len() > 0 {
			t.Fatalf("%+v: %v", q, err)
		}
	}
	// Every byte changed, and every length: refused, or the right bytes after all. Never others.
	for _, p := range [][]byte{good, raw, bare} {
		for i := range p {
			x := slices.Clone(p)
			x[i] ^= byte(1 + rng.IntN(255))
			for _, x := range [][]byte{x, p[:i]} {
				got, err := df210Apply(x, a, 4096)
				if err != nil || bytes.Equal(got, b) {
					continue
				}
				f, _ := openPatch(bytes.NewReader(x), int64(len(x)))
				if f.h != nil && f.h.SHA256 != df210Sum(got) || f.h == nil && !f.adlers || len(x) < len(p) && f.h == nil {
					continue // the caller refuses it: it compares the SHA-256, asks for one, or takes the shorter patch for what it is
				}
				t.Fatalf("byte %d: other bytes are taken for the result", i)
			}
		}
	}
	for i := 0; i < len(good); i += 1 + len(good)/40 { // some of them through the server
		x := slices.Clone(good)
		x[i] ^= 0x41
		if err := send(ComposeRequest{Sources: []ComposeSource{from}}, x); err == nil {
			got, gerr := df142Read(s, "b", "out")
			mustOK(t, gerr)
			if !bytes.Equal(got, b) {
				t.Fatalf("byte %d: another object", i)
			}
			mustOK(t, s.DeleteObject("b", "out"))
		}
	}
	if _, _, err := s.HeadObject("b", "out"); !errors.Is(err, errNoSuchKey) || df199Head(t, s, tr.Tree) != 1 {
		t.Fatalf("something was published: %v", err)
	}
	if err := send(ComposeRequest{Sources: []ComposeSource{from}, Into: intoF}, bare); err != nil { // by its checksums
		t.Fatal(err)
	}
	if err := send(ComposeRequest{Sources: []ComposeSource{from}, SHA256: df210Sum(b)}, plain); err != nil {
		t.Fatal(err)
	}
	if l, err := os.ReadDir(filepath.Join(dir, "tmp")); err != nil || slices.ContainsFunc(l, func(e fs.DirEntry) bool { return strings.HasPrefix(e.Name(), "patch-") }) {
		t.Fatal("a spool is left", err)
	}
	df210Reopen(t, s, dir)
}

// TestDF210Receipt: a repeated request with an operation ID is not carried out twice, and one with another patch is another operation.
func TestDF210Receipt(t *testing.T) {
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	p, _ := df210Files(t, nil, []byte("one content"), PatchOptions{})
	q, _ := df210Files(t, nil, []byte("two content"), PatchOptions{})
	h := map[string]string{operationIDHeader: newUUIDv7()}
	a, err := patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, p, h)
	mustOK(t, err)
	b, err := patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, p, h)
	mustOK(t, err)
	if a.VersionID != b.VersionID || a.Operation == b.Operation {
		t.Fatalf("%+v %+v", a, b)
	}
	c, err := patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, q, h)
	mustOK(t, err)
	if c.VersionID == a.VersionID || c.SHA256 != df210Sum([]byte("two content")) {
		t.Fatalf("%+v is taken for %+v", c, a)
	}
	if _, err = patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, q, map[string]string{"If-None-Match": "*"}); err == nil || !strings.Contains(err.Error(), "PreconditionFailed") {
		t.Fatal(err)
	}
}

// TestDF210Owner: below an owner's address a patch reads and writes that owner's roots only.
func TestDF210Owner(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 5))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	b := df150Bytes(rng, 100_000)
	for _, k := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(k))
		_, err := s.PutObject(k, "k", b, "", nil)
		mustOK(t, err)
	}
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	cfg.Endpoint += zeros3OwnerPrefix + "team"
	mine, theirs := ComposeSource{Bucket: "mine", Key: "k"}, ComposeSource{Bucket: "other", Key: "k"}
	p, _ := df210Get(t, cfg, &mine, mine)
	for _, q := range []PatchRequest{{To: theirs}, {From: &theirs, To: mine}} {
		_, err := patchFetch(cfg, q, io.Discard)
		df199Refused(t, err, "NoSuchSource")
	}
	_, err := patchSend(cfg, &ComposeRequest{Bucket: "mine", Key: "l", Sources: []ComposeSource{theirs}}, p, nil)
	df199Refused(t, err, "NoSuchSource")
	if _, err = patchSend(cfg, &ComposeRequest{Bucket: "other", Key: "l", Sources: []ComposeSource{mine}}, p, nil); err == nil {
		t.Fatal("another owner's bucket was written")
	}
	r, err := patchSend(cfg, &ComposeRequest{Into: &ComposeInto{Volume: "new"}, Sources: []ComposeSource{mine}}, p, nil)
	mustOK(t, err)
	if s.ownerOf("volume", r.Volume) == nil {
		t.Fatal("a new root has no owner")
	}
}

// TestDF210Optimized: patches between versions that the store keeps as deltas, without chunks of their own, are made from their rows
// without reading what is equal, and beside passes that delete what nothing names every acknowledged result is exact.
func TestDF210Optimized(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 6))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	base := make([]byte, 4<<20)
	for i := range base {
		base[i] = byte(rng.Uint32() % 7)
	}
	v := [][]byte{base}
	for i := range 5 {
		n := slices.Clone(v[i])
		copy(n[rng.IntN(len(n)-100):], df150Bytes(rng, 100))
		v = append(v, n)
	}
	key := func(i int) ComposeSource { return ComposeSource{Bucket: "b", Key: fmt.Sprint("v", i)} }
	for i := range v {
		_, err := s.PutObject("b", key(i).Key, v[i], "", nil)
		mustOK(t, err)
	}
	_, err := s.AuthorityOptimize(context.Background(), OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, AllowDelta: true, AllowRep: true, Apply: true}})
	mustOK(t, err)
	df199Settle(t, s)
	var patches [][]byte
	for i := range 5 {
		from := key(i)
		p, info := df210Get(t, cfg, &from, key(i+1))
		if info.Read > 2<<20 || info.Patch > 2000 {
			t.Fatalf("%+v", info)
		}
		patches = append(patches, p)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				if _, err := s.maintainOnline(context.Background(), b4Opts()); err != nil {
					t.Error(err)
					return
				}
			}
		}
	})
	want := map[string][]byte{}
	var mu sync.Mutex
	var clients sync.WaitGroup
	for c := range 3 {
		clients.Go(func() {
			at := key(0)
			for i, p := range patches {
				req := ComposeRequest{Bucket: "b", Key: fmt.Sprintf("c%d-%d", c, i), Sources: []ComposeSource{at}}
				if c == 2 {
					if req = (ComposeRequest{Into: &ComposeInto{Tree: "new", Path: "f"}, Sources: req.Sources}); i > 0 {
						req.Into.Tree = at.Tree
					}
				}
				res, err := patchSend(cfg, &req, p, nil)
				if err != nil {
					t.Error(err)
					return
				}
				if c == 2 {
					at = ComposeSource{Tree: res.Tree, Path: "f"}
					continue
				}
				if i > 0 {
					if err := s.DeleteObject("b", at.Key); err != nil {
						t.Error(err)
					}
				}
				at = ComposeSource{Bucket: "b", Key: req.Key}
			}
			b, err := patchSend(cfg, &ComposeRequest{Bucket: "b", Key: fmt.Sprint("end", c), Sources: []ComposeSource{at}, SHA256: df210Sum(v[5])}, df210Full(v[5]), nil)
			if err != nil || b.SHA256 != df210Sum(v[5]) {
				t.Error(err)
			}
			mu.Lock()
			want[fmt.Sprint("end", c)] = v[5]
			mu.Unlock()
		})
	}
	clients.Wait()
	close(stop)
	wg.Wait()
	s = df210Reopen(t, s, dir)
	for k, b := range want {
		if got, err := df142Read(s, "b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s: %v", k, err)
		}
	}
}

// df210Full is a patch by hand that copies all of a base of this content.
func df210Full(b []byte) []byte {
	p := []byte{0xD6, 0xC3, 0xC4, 0, 0, vcdSource}
	p = append(vcdAppend(p, int64(len(b))), 0)
	inst := vcdAppend([]byte{19}, int64(len(b)))
	head := append(vcdAppend(nil, int64(len(b))), 0, 0, byte(len(inst)), 1)
	return append(append(vcdAppend(p, int64(len(head)+len(inst)+1)), head...), append(inst, 0)...)
}

// TestDF210Files: files on the client's side, holes, and what is left when it fails.
func TestDF210Files(t *testing.T) {
	rng := rand.New(rand.NewPCG(210, 7))
	dir := t.TempDir()
	name := func(x string) string { return filepath.Join(dir, x) }
	a := df150Bytes(rng, 3<<20)
	b := slices.Concat(a[:1<<20], make([]byte, 30<<20), a[1<<20:])
	mustOK(t, os.WriteFile(name("a"), a, 0o600))
	p, info := df210Files(t, a, b, PatchOptions{})
	if info.Read > 2<<20 || len(p) > 1000 {
		t.Fatalf("%+v", info)
	}
	f, err := openPatch(bytes.NewReader(p), int64(len(p)))
	mustOK(t, err)
	base, err := os.Open(name("a"))
	mustOK(t, err)
	defer base.Close()
	sum, err := patchApplyFile(f, base, "", name("b"))
	mustOK(t, err)
	if got, err := os.ReadFile(name("b")); err != nil || !bytes.Equal(got, b) || sum != df210Sum(b) {
		t.Fatal("other bytes", err)
	}
	if _, err := patchApplyFile(f, base, df210Sum(a), name("c")); !errors.Is(err, errComposeSum) {
		t.Fatal(err)
	}
	if _, err := patchApplyFile(f, nil, "", name("c")); !errors.Is(err, errPatch) {
		t.Fatal(err)
	}
	if l, err := os.ReadDir(dir); err != nil || len(l) != 2 {
		t.Fatal(l, err)
	}
	// Content that moved, and changed a little on its way, is found at its old place.
	c := slices.Concat(a[:1<<20], make([]byte, 1<<20), a[2<<20:], a[1<<20:2<<20])
	for i := len(c) - 1<<20; i < len(c); i += 9000 {
		c[i]++
	}
	if p, info = df210Files(t, a, c, PatchOptions{}); len(p) > 3000 {
		t.Fatalf("%d bytes, %+v", len(p), info)
	}
	if got, err := df210Apply(p, a, 1); err != nil || !bytes.Equal(got, c) {
		t.Fatal("other bytes", err)
	}
	// A patch that is longer than what a spool keeps in memory.
	long := df150Bytes(rng, patchSpoolMem+1<<20)
	p, _ = df210Files(t, nil, long, PatchOptions{})
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	_, err = patchSend(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, p, nil)
	mustOK(t, err)
	q, _ := df210Get(t, cfg, nil, ComposeSource{Bucket: "b", Key: "k"})
	if got, err := df210Apply(q, nil, 1); err != nil || !bytes.Equal(got, long) {
		t.Fatal("other bytes", err)
	}
	if l, err := os.ReadDir(filepath.Join(s.root, "tmp")); err != nil || slices.ContainsFunc(l, func(e fs.DirEntry) bool { return strings.HasPrefix(e.Name(), "patch-") }) {
		t.Fatal("a spool is left", err)
	}
}

// FuzzDF210Patch: no input makes the reader fail otherwise than by an error, or give more than it says.
func FuzzDF210Patch(f *testing.F) {
	base := bytes.Repeat([]byte("0123456789abcdef"), 300)
	to := slices.Concat(base[:1000], []byte(strings.Repeat("something else ", 40)), base[1500:], make([]byte, 100))
	for _, o := range []PatchOptions{{}, {Raw: true}, {Plain: true}} {
		p, _ := df210Files(f, base, to, o)
		f.Add(p)
	}
	for _, n := range []string{"lzma", "none"} {
		b, err := os.ReadFile(filepath.Join("testdata", "df210", n+".vcdiff"))
		df210OK(f, err)
		f.Add(b)
	}
	f.Add(binary.BigEndian.AppendUint32(slices.Clone(patchXZHead), 1))
	f.Fuzz(func(t *testing.T, p []byte) {
		x, err := openPatch(bytes.NewReader(p), int64(len(p)))
		if err != nil || x.total > 1<<22 {
			return
		}
		got, err := df210Apply(p, base, 64)
		if err == nil && int64(len(got)) != x.total {
			t.Fatalf("%d bytes, its windows say %d", len(got), x.total)
		}
	})
}
