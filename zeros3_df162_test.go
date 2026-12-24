package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// ---- an independent reader of extent rows, and independent writers of layouts ----

// df162Expand reads a file from the rows of its generation as section 16zb documents them, byte by byte for woven ones,
// and counts those.
func df162Expand(t *testing.T, r *FileTreeReader, path string) (out []byte, woven int) {
	t.Helper()
	i, err := r.Stat(path)
	mustOK(t, err)
	out = make([]byte, i.Size)
	chunks := map[[32]byte][]byte{}
	chunk := func(sum []byte, n int) []byte {
		k := [32]byte(sum)
		if chunks[k] == nil {
			b, err := r.st.s.casRead(k)
			if err != nil || len(b) != n {
				t.Fatalf("chunk %x: %d bytes, want %d: %v", k[:6], len(b), n, err)
			}
			chunks[k] = b
		}
		return chunks[k]
	}
	it := r.st.view.iter(ftKey(i.Ino, 3))
	for it.next() && binary.BigEndian.Uint64([]byte(it.key)) == i.Ino && it.key[8] == 3 {
		end, v := int(binary.BigEndian.Uint64([]byte(it.key[9:]))), it.val
		uv := func() int { x, n := binary.Uvarint(v); v = v[n:]; return int(x) }
		switch kind := v[0]; kind {
		case 0:
			copy(out, v[1:])
		case 4:
			woven++
			v = v[1:]
			n, off := uv(), uv()
			lanes := make([][3]int, uv())
			for k := range lanes {
				lanes[k] = [3]int{uv(), uv(), uv()}
			}
			var src []byte
			for range uv() {
				sum := v[:32]
				v = v[32:]
				clen, at, m := uv(), uv(), uv()
				src = append(src, chunk(sum, clen)[at:at+m]...)
			}
			var pat []byte
			for row := 0; len(pat) < off+n; row++ {
				for _, l := range lanes {
					pat = append(pat, src[l[2]+row*l[1]:][:l[0]]...)
				}
			}
			copy(out[end-n:end], pat[off:])
		default:
			sum := v[1:33]
			v = v[33:]
			n, clen, off := uv(), uv(), uv()
			copy(out[end-n:end], chunk(sum, clen)[off:off+n])
		}
	}
	mustOK(t, it.err())
	return out, woven
}

type df162Tensor struct {
	name  string
	shape []int // two axes
	elem  int
	data  []byte
}

// box returns rows [r0, r1) and columns [c0, c1).
func (x *df162Tensor) box(r0, r1, c0, c1 int) []byte {
	var out []byte
	for r := r0; r < r1; r++ {
		out = append(out, x.data[(r*x.shape[1]+c0)*x.elem:(r*x.shape[1]+c1)*x.elem]...)
	}
	return out
}

type df162Piece struct {
	x              *df162Tensor
	r0, r1, c0, c1 int
}

func (p *df162Piece) bytes() []byte { return p.x.box(p.r0, p.r1, p.c0, p.c1) }

func df162Safetensors(t *testing.T, name string, pieces []df162Piece, sharding bool) {
	t.Helper()
	h, at, body := map[string]any{}, 0, []byte(nil)
	where := map[string]any{}
	for _, p := range pieces {
		b := p.bytes()
		h[p.x.name] = map[string]any{"dtype": map[int]string{2: "F16", 4: "F32", 8: "F64"}[p.x.elem], "shape": []int{p.r1 - p.r0, p.c1 - p.c0}, "data_offsets": []int{at, at + len(b)}}
		where[p.x.name] = map[string]any{"saved_offsets": []int{p.r0, p.c0}}
		at += len(b)
		body = append(body, b...)
	}
	if sharding {
		w, _ := json.Marshal(where)
		h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(w)}
	}
	head, err := json.Marshal(h)
	mustOK(t, err)
	mustOK(t, os.MkdirAll(filepath.Dir(name), 0o755))
	mustOK(t, os.WriteFile(name, slices.Concat(binary.LittleEndian.AppendUint64(nil, uint64(len(head))), head, body), 0o644))
}

// df162Pickle writes values as protocol 2 does; the types say what.
type (
	df162Tuple []any
	df162Dict  []any // key, value, ...
	df162Class string
	df162Obj   struct {
		class string
		state df162Dict
	}
	df162Call struct {
		fn   string
		args df162Tuple
	}
	df162Pers df162Tuple
)

func df162Pickle(b []byte, v any) []byte {
	le := binary.LittleEndian
	switch x := v.(type) {
	case nil:
		return append(b, 'N')
	case bool:
		return append(b, map[bool]byte{true: 0x88, false: 0x89}[x])
	case int:
		if x >= 0 && x < 256 {
			return append(b, 'K', byte(x))
		}
		return le.AppendUint64(append(b, 0x8a, 8), uint64(x))
	case string:
		return append(le.AppendUint32(append(b, 'X'), uint32(len(x))), x...)
	case df162Class:
		m, n, _ := strings.Cut(string(x), " ")
		return append(b, "c"+m+"\n"+n+"\n"...)
	case df162Tuple:
		b = append(b, '(')
		for _, y := range x {
			b = df162Pickle(b, y)
		}
		return append(b, 't')
	case []any:
		b = append(b, ']', '(')
		for _, y := range x {
			b = df162Pickle(b, y)
		}
		return append(b, 'e')
	case df162Dict:
		b = append(b, '}', '(')
		for _, y := range x {
			b = df162Pickle(b, y)
		}
		return append(b, 'u')
	case df162Obj:
		b = append(df162Pickle(b, df162Class(x.class)), ')', 0x81)
		return append(df162Pickle(b, x.state), 'b')
	case df162Call:
		return append(df162Pickle(df162Pickle(b, df162Class(x.fn)), x.args), 'R')
	case df162Pers:
		return append(df162Pickle(b, df162Tuple(x)), 'Q')
	}
	panic(fmt.Sprintf("%T", v))
}

func df162Ints(v ...int) df162Call {
	var t df162Tuple
	for _, x := range v {
		t = append(t, x)
	}
	return df162Call{"torch Size", df162Tuple{t}}
}

func df162Save(t *testing.T, p *df162Piece) []byte {
	t.Helper()
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	put := func(name string, b []byte) {
		f, err := w.CreateHeader(&zip.FileHeader{Name: "archive/" + name, Method: zip.Store})
		mustOK(t, err)
		_, err = f.Write(b)
		mustOK(t, err)
	}
	r, c, st := p.r1-p.r0, p.c1-p.c0, map[int]string{2: "HalfStorage", 4: "FloatStorage", 8: "DoubleStorage"}[p.x.elem]
	put("data.pkl", append(df162Pickle([]byte{0x80, 2}, df162Call{"torch._utils _rebuild_tensor_v2", df162Tuple{df162Pers{"storage", df162Class("torch " + st), "0", "cpu", r * c}, 0,
		df162Tuple{r, c}, df162Tuple{c, 1}, false, df162Call{"collections OrderedDict", df162Tuple{}}}}), '.'))
	put("byteorder", []byte("little"))
	put("data/0", p.bytes())
	mustOK(t, w.Close())
	return z.Bytes()
}

func df162Distributed(t *testing.T, dir string, ranks [][]df162Piece) {
	t.Helper()
	mustOK(t, os.MkdirAll(dir, 0o755))
	boxes, whole := map[string][]any{}, map[string]*df162Tensor{}
	var stored df162Dict
	for r, pieces := range ranks {
		name := fmt.Sprintf("__%d_0.distcp", r)
		var file []byte
		for i := range pieces {
			p := &pieces[i]
			b := df162Save(t, p)
			at := df162Ints(p.r0, p.c0)
			whole[p.x.name] = p.x
			boxes[p.x.name] = append(boxes[p.x.name], df162Obj{"torch.distributed.checkpoint.metadata ChunkStorageMetadata", df162Dict{"offsets", at, "sizes", df162Ints(p.r1-p.r0, p.c1-p.c0)}})
			stored = append(stored, df162Obj{"torch.distributed.checkpoint.metadata MetadataIndex", df162Dict{"fqn", p.x.name, "index", r, "offset", at}},
				df162Obj{"torch.distributed.checkpoint.filesystem _StorageInfo", df162Dict{"relative_path", name, "offset", len(file), "length", len(b)}})
			file = append(file, b...)
		}
		mustOK(t, os.WriteFile(filepath.Join(dir, name), file, 0o644))
	}
	var tensors df162Dict
	for _, name := range slices.Sorted(maps.Keys(boxes)) {
		x := whole[name]
		dt := map[int]string{2: "float16", 4: "float32", 8: "float64"}[x.elem]
		tensors = append(tensors, name, df162Obj{"torch.distributed.checkpoint.metadata TensorStorageMetadata", df162Dict{
			"properties", df162Obj{"torch.distributed.checkpoint.metadata TensorProperties", df162Dict{"dtype", df162Class("torch " + dt)}}, "size", df162Ints(x.shape...), "chunks", boxes[name]}})
	}
	b := append(df162Pickle([]byte{0x80, 2}, df162Obj{"torch.distributed.checkpoint.metadata Metadata", df162Dict{"state_dict_metadata", tensors, "planner_data", nil, "storage_data", stored}}), '.')
	mustOK(t, os.WriteFile(filepath.Join(dir, ".metadata"), b, 0o644))
}

// df162Split cuts n into k parts, the first ones larger, as torch.chunk nearly does.
func df162Split(n, k, i int) (from, to int) {
	s := (n + k - 1) / k
	return min(n, i*s), min(n, (i+1)*s)
}

type df162State []*df162Tensor

func df162Make(rng *rand.Rand) (s df162State) {
	for i, x := range []struct{ r, c, e int }{{700, 300, 4}, {96, 1021, 2}, {1, 40_000, 4}, {513, 64, 8}, {12, 7, 4}, {260, 260, 2}, {3000, 33, 4}} {
		b := make([]byte, x.r*x.c*x.e)
		for j := range b {
			b[j] = byte(rng.Uint32())
		}
		s = append(s, &df162Tensor{fmt.Sprintf("layers.%d.part.weight", i), []int{x.r, x.c}, x.e, b})
	}
	return s
}

// pieces cuts tensor i along axis i%2 into n ranks, and along the other into m.
func (s df162State) pieces(n, m, rank int) (out []df162Piece) {
	for i, x := range s {
		p := df162Piece{x: x}
		a, b := rank%n, rank/n
		if i%2 == 0 {
			p.c0, p.c1 = df162Split(x.shape[1], n, a)
			p.r0, p.r1 = df162Split(x.shape[0], m, b)
		} else {
			p.r0, p.r1 = df162Split(x.shape[0], n, a)
			p.c0, p.c1 = df162Split(x.shape[1], m, b)
		}
		if p.r0 < p.r1 && p.c0 < p.c1 {
			out = append(out, p)
		}
	}
	return out
}

// layout writes the state in one of several ways and says how many bytes it has.
func (s df162State) layout(t *testing.T, dir string, kind int) string {
	t.Helper()
	name := fmt.Sprintf("layout-%d", kind)
	dir = filepath.Join(dir, name)
	mustOK(t, os.MkdirAll(dir, 0o755))
	switch kind {
	case 0: // one file
		df162Safetensors(t, filepath.Join(dir, "model.safetensors"), s.pieces(1, 1, 0), false)
	case 1: // three files, another order, an index
		p := s.pieces(1, 1, 0)
		slices.Reverse(p)
		idx := map[string]string{}
		for i := range 3 {
			f := fmt.Sprintf("model-%05d-of-00003.safetensors", i+1)
			q := p[i*len(p)/3 : (i+1)*len(p)/3]
			df162Safetensors(t, filepath.Join(dir, f), q, false)
			for _, x := range q {
				idx[x.x.name] = f
			}
		}
		b, _ := json.Marshal(map[string]any{"weight_map": idx})
		mustOK(t, os.WriteFile(filepath.Join(dir, "model.safetensors.index.json"), b, 0o644))
	case 2, 3, 4: // a file per rank, that says nothing about coordinates
		for r := range kind {
			df162Safetensors(t, filepath.Join(dir, fmt.Sprintf("mp_rank_%02d.safetensors", r)), s.pieces(kind, 1, r), false)
		}
	case 5: // 3 x 2 ranks with coordinates
		for r := range 6 {
			df162Safetensors(t, filepath.Join(dir, fmt.Sprintf("shard-%d.safetensors", r)), s.pieces(3, 2, r), true)
		}
	default: // distributed: 1 x 1, 2 x 1, 5 x 1, 2 x 2
		n, m := []int{1, 2, 5, 2}[kind-6], []int{1, 1, 1, 2}[kind-6]
		var ranks [][]df162Piece
		for r := range n * m {
			ranks = append(ranks, s.pieces(n, m, r))
		}
		df162Distributed(t, dir, ranks)
	}
	return dir
}

const df162Layouts = 10

// df162Exact compares a generation with a host directory: through the readers, through the rows, and as exported.
func df162Exact(t *testing.T, s *Store, id string, gen uint64, dir string) (woven int) {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, gen)
	mustOK(t, err)
	defer r.Close()
	mustOK(t, r.Check())
	seen := 0
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		seen++
		want, err := os.ReadFile(filepath.Join(dir, i.Path))
		mustOK(t, err)
		got, w := df162Expand(t, r, i.Path)
		if woven += w; !bytes.Equal(got, want) {
			t.Fatalf("generation %d: %s: the rows give other bytes", gen, i.Path)
		}
		f, err := r.Open(i.Path)
		mustOK(t, err)
		if got, err = io.ReadAll(io.NewSectionReader(f, 0, i.Size)); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("generation %d: %s: read: %v", gen, i.Path, err)
		}
		return nil
	}))
	host, err := ckHostFiles(dir)
	mustOK(t, err)
	if seen != len(host.names) {
		t.Fatalf("generation %d has %d files, the directory %d", gen, seen, len(host.names))
	}
	out := filepath.Join(t.TempDir(), "out")
	res, err := r.Export("", out, false)
	mustOK(t, err)
	written := int64(0)
	for _, n := range host.names {
		a, err1 := os.ReadFile(filepath.Join(dir, n))
		b, err2 := os.ReadFile(filepath.Join(out, n))
		if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
			t.Fatalf("generation %d: %s as exported: %v %v", gen, n, err1, err2)
		}
		i, err := r.Stat(n)
		mustOK(t, err)
		mustOK(t, r.st.view.ranges(i.Ino, func(e FileTreeExtent) error { written += e.Len; return nil }))
	}
	if res.Written != written {
		t.Fatalf("generation %d: %d bytes written, its extents have %d", gen, res.Written, written)
	}
	return woven
}

func df162Clean(t *testing.T, s *Store) {
	t.Helper()
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// TestDF162Topologies takes one state through layouts in random order, dropping the generations it came from: every one
// is exact, readable by coordinates, and costs little more than its headers.
func TestDF162Topologies(t *testing.T) {
	for seed := range uint64(3) {
		rng := rand.New(rand.NewPCG(162, seed))
		state := df162Make(rng)
		total := 0
		for _, x := range state {
			total += len(x.data)
		}
		dir, host := t.TempDir(), t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		id, dirs, woven := "", map[uint64]string{}, 0
		for n, kind := range rng.Perm(df162Layouts) {
			d := state.layout(t, host, kind)
			res, err := s.CheckpointSave(d, id, 0, nil, false, false)
			mustOK(t, err)
			id = res.Root.Tree
			dirs[res.Root.Gen] = d
			if n > 0 {
				if got := res.Commit.BlockBytes + res.Commit.NodeBytes; got > int64(total)/10 {
					t.Errorf("seed %d: layout %d after %s stored %d of %d bytes anew: %+v", seed, kind, dirs[res.Root.Gen-1], got, total, res.Stats)
				}
			}
			woven += df162Exact(t, s, id, res.Root.Gen, d)
			c, err := s.CheckpointOpen(id, 0)
			mustOK(t, err)
			for _, x := range c.Tensors() {
				i := slices.IndexFunc(state, func(y *df162Tensor) bool { return y.name == x.Name })
				if kind >= 2 && kind <= 4 {
					if x.Shape != nil && x.Parts > 1 {
						t.Fatalf("layout %d claims to know how %s fits together", kind, x.Name)
					}
					continue
				}
				y := state[i]
				var b bytes.Buffer
				mustOK(t, c.Write(&b, &x, nil, nil))
				r0, c0 := rng.IntN(y.shape[0]), rng.IntN(y.shape[1])
				r1, c1 := r0+1+rng.IntN(y.shape[0]-r0), c0+1+rng.IntN(y.shape[1]-c0)
				var part bytes.Buffer
				mustOK(t, c.Write(&part, &x, []int64{int64(r0), int64(c0)}, []int64{int64(r1), int64(c1)}))
				if !bytes.Equal(b.Bytes(), y.data) || !bytes.Equal(part.Bytes(), y.box(r0, r1, c0, c1)) {
					t.Fatalf("seed %d: layout %d: %s reads otherwise", seed, kind, x.Name)
				}
			}
			mustOK(t, c.Close())
			if n%3 == 2 { // what the layouts were derived from goes
				_, err := s.FileTreeRetain(id, 1)
				mustOK(t, err)
				for g := range dirs {
					if g != res.Root.Gen {
						delete(dirs, g)
					}
				}
				mustOK(t, s.Close())
				_, err = gcCollect(dir, true)
				mustOK(t, err)
				if s, err = OpenStore(dir); err != nil {
					t.Fatal(err)
				}
			}
		}
		for g, d := range dirs {
			df162Exact(t, s, id, g, d)
		}
		if woven == 0 {
			t.Fatal("nothing was woven")
		}
		df162Clean(t, s)
		mustOK(t, s.Close())
	}
}

// TestDF162Authentic reads what PyTorch 2.16 and safetensors wrote (code/fixture.py of DF162).
func TestDF162Authentic(t *testing.T) {
	f, err := os.Open("testdata/df162-layouts.tar.gz")
	mustOK(t, err)
	defer f.Close()
	z, err := gzip.NewReader(f)
	mustOK(t, err)
	host := t.TempDir()
	for r := tar.NewReader(z); ; {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		b, err := io.ReadAll(r)
		mustOK(t, err)
		name := filepath.Join(host, h.Name)
		mustOK(t, os.MkdirAll(filepath.Dir(name), 0o755))
		mustOK(t, os.WriteFile(name, b, 0o644))
	}
	s := OpenStoreT(t, t.TempDir())
	id := ""
	want := map[string][]byte{}
	for _, x := range []struct {
		dir           string
		tensors, part int
		format        string
	}{{"hf1", 4, 4, "safetensors"}, {"dcp2", 4, 7, "torch distributed"}, {"dcp3", 4, 10, "torch distributed"}, {"mp2", 4, 8, "safetensors"}, {"pt", 4, 4, "torch"}, {"dcphf2", 4, 7, "safetensors"}} {
		d := filepath.Join(host, x.dir)
		res, err := s.CheckpointSave(d, id, 0, nil, false, false)
		mustOK(t, err)
		if st := res.Status; !st.Complete || st.Tensors != x.tensors || st.Parts != x.part || st.Formats[x.format] == 0 {
			t.Fatalf("%s: %+v", x.dir, st)
		}
		if id != "" && (res.Stats.Referenced < 350_000 || x.dir != "pt" && res.Stats.Woven == 0) {
			t.Errorf("%s: %+v", x.dir, res.Stats)
		}
		id = res.Root.Tree
		df162Exact(t, s, id, res.Root.Gen, d)
		c, err := s.CheckpointOpen(id, 0)
		mustOK(t, err)
		for _, y := range c.Tensors() {
			name := strings.TrimPrefix(y.Name, "module.")
			if y.Shape == nil {
				continue
			}
			var b bytes.Buffer
			mustOK(t, c.Write(&b, &y, nil, nil))
			if want[name] == nil {
				want[name] = b.Bytes()
			} else if !bytes.Equal(want[name], b.Bytes()) {
				t.Fatalf("%s: %s reads otherwise", x.dir, y.Name)
			}
		}
		mustOK(t, c.Close())
	}
	df162Clean(t, s)
}

// TestDF162WovenEdits writes into, cuts, copies and reads files with woven extents beside the same files on the host.
func TestDF162WovenEdits(t *testing.T) {
	df150Small(t, 2000, 128<<10, 4000)
	rng := rand.New(rand.NewPCG(162, 9))
	dir, host := t.TempDir(), t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	state := df162Make(rng)
	res, err := s.CheckpointSave(state.layout(t, host, 0), "", 0, nil, false, false)
	mustOK(t, err)
	d := state.layout(t, host, 4)
	res, err = s.CheckpointSave(d, res.Root.Tree, 1, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	names := []string{"mp_rank_00.safetensors", "mp_rank_01.safetensors", "mp_rank_02.safetensors"}
	for round := range 6 {
		w, err := s.FileTreeOpen(id, 0)
		mustOK(t, err)
		for range 25 {
			name := names[rng.IntN(len(names))]
			h, err := w.OpenFile(name, os.O_RDWR, 0)
			mustOK(t, err)
			f, err := os.OpenFile(filepath.Join(d, name), os.O_RDWR, 0)
			mustOK(t, err)
			i, err := f.Stat()
			mustOK(t, err)
			off := rng.Int64N(i.Size())
			n := 1 + rng.Int64N([]int64{50, 5000, 90_000}[rng.IntN(3)])
			switch rng.IntN(5) {
			case 0, 1:
				b := df150Bytes(rng, int(n))
				_, err = h.WriteAt(b, off)
				mustOK(t, err)
				_, err = f.WriteAt(b, off)
				mustOK(t, err)
			case 2:
				mustOK(t, h.Punch(off, n))
				_, err = f.WriteAt(make([]byte, min(n, i.Size()-off)), off)
				mustOK(t, err)
			case 3:
				if rng.IntN(6) == 0 {
					mustOK(t, h.Truncate(off+1000))
					mustOK(t, f.Truncate(off+1000))
				}
			case 4:
				a, b := make([]byte, min(n, i.Size()-off)), make([]byte, min(n, i.Size()-off))
				_, err1 := h.ReadAt(a, off)
				_, err2 := f.ReadAt(b, off)
				if !bytes.Equal(a, b) || err1 != nil && err1 != io.EOF || err2 != nil && err2 != io.EOF {
					t.Fatalf("read %s at %d: %v %v", name, off, err1, err2)
				}
			}
			mustOK(t, h.Close())
			mustOK(t, f.Close())
		}
		if name := fmt.Sprintf("copy%d", round); true {
			mustOK(t, w.Clone(names[round%3], name))
			b, err := os.ReadFile(filepath.Join(d, names[round%3]))
			mustOK(t, err)
			mustOK(t, os.WriteFile(filepath.Join(d, name), b, 0o644))
		}
		r := df150Commit(t, w)
		mustOK(t, w.Close())
		if woven := df162Exact(t, s, id, r.Gen, d); woven == 0 && round < 3 {
			t.Fatal("no woven extent is left to test")
		}
		if round == 3 {
			_, err := s.FileTreeRetain(id, 1)
			mustOK(t, err)
			mustOK(t, s.Close())
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			s, err = OpenStore(dir)
			mustOK(t, err)
			df162Exact(t, s, id, r.Gen, d)
		}
	}
	df162Clean(t, s)
	mustOK(t, s.Close())
}

// TestDF162WeavePattern compares the pattern's reader, parts and codec with a byte loop, for lanes that overlap, stand still
// apart or cross chunks.
func TestDF162WeavePattern(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	rng := rand.New(rand.NewPCG(162, 4))
	for range 150 {
		var S []byte
		w := &ftWeave{}
		st := VolumeCommitStats{}
		k := s.newVolSink(0, &st)
		for range 1 + rng.IntN(6) {
			b := df150Bytes(rng, 1+rng.IntN(3000))
			x := ftSource{sum: sha256.Sum256(b), clen: int64(len(b))}
			x.off = rng.Int64N(x.clen)
			x.n = 1 + rng.Int64N(x.clen-x.off)
			mustOK(t, k.put(x.sum, b, false))
			w.src = append(w.src, x)
			S = append(S, b[x.off:x.off+x.n]...)
		}
		mustOK(t, k.flush())
		rows := int64(1 + rng.IntN(40))
		for range 1 + rng.IntN(4) {
			run := 1 + rng.Int64N(max(1, int64(len(S))/2))
			stride := 1 + rng.Int64N(max(1, (int64(len(S))-run)/rows))
			if run+(rows-1)*stride > int64(len(S)) {
				run, stride = 1, 1
				rows = min(rows, int64(len(S)))
			}
			w.lanes = append(w.lanes, ftLane{run, stride, rng.Int64N(int64(len(S)) - run - (rows-1)*stride + 1)})
		}
		w.seal()
		var pat []byte
		for r := range rows {
			for _, l := range w.lanes {
				pat = append(pat, S[l.start+r*l.stride:][:l.run]...)
			}
		}
		for range 8 {
			off := rng.Int64N(int64(len(pat)))
			e := ftExt{flags: ftWoven, weave: w, off: off, n: 1 + rng.Int64N(int64(len(pat))-off)}
			e.end = e.n
			want := pat[e.off : e.off+e.n]
			e.trim()
			v := e.encode()
			g, err := ftDecodeExtent(ftExtentKey(2, e.end), v)
			if err != nil || !bytes.Equal(g.encode(), v) {
				t.Fatalf("codec: %v", err)
			}
			got := make([]byte, e.n)
			mustOK(t, s.ftReadExtents(got, 0, []ftExt{g}))
			if !bytes.Equal(got, want) {
				t.Fatalf("lanes %v, %d sources, at %d: other bytes", w.lanes, len(w.src), off)
			}
			for i := range v {
				bad := slices.Clone(v)
				bad[i] ^= 1 << rng.IntN(8)
				if x, err := ftDecodeExtent(ftExtentKey(2, e.end), bad); err == nil && x.weave != nil {
					for _, l := range x.weave.lanes {
						if last := (x.off + x.n - 1) / x.weave.period; l.start+last*l.stride+l.run > x.weave.ends[len(x.weave.ends)-1] {
							t.Fatal("a pattern that leaves its sources was accepted")
						}
					}
				}
				if len(v) > 200 {
					break
				}
			}
		}
	}
}

// TestDF162FalseClaims: what files say is wrong, stale or contradictory, and every byte is kept all the same.
func TestDF162FalseClaims(t *testing.T) {
	rng := rand.New(rand.NewPCG(162, 7))
	state := df162Make(rng)
	host := t.TempDir()
	s := OpenStoreT(t, t.TempDir())
	res, err := s.CheckpointSave(state.layout(t, host, 0), "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	alter := func(what string, fn func(s df162State)) {
		t.Helper()
		x := df162State{}
		for _, y := range state {
			c := *y
			c.data = slices.Clone(y.data)
			x = append(x, &c)
		}
		fn(x)
		for _, kind := range []int{3, 7} {
			d := x.layout(t, t.TempDir(), kind)
			res, err := s.CheckpointSave(d, id, 0, nil, false, false)
			mustOK(t, err)
			df162Exact(t, s, id, res.Root.Gen, d)
			t.Logf("%s, layout %d: %+v", what, kind, res.Stats)
		}
	}
	alter("rows changed here and there", func(x df162State) {
		for i := 0; i < len(x[0].data); i += 50_000 + rng.IntN(100_000) {
			x[0].data[i] ^= 1
		}
	})
	alter("names exchanged", func(x df162State) { x[0].name, x[5].name = x[5].name, x[0].name })
	alter("another shape", func(x df162State) { x[0].shape = []int{300, 700} })
	alter("zeros", func(x df162State) { clear(x[0].data[:len(x[0].data)/2]) })
	alter("another width", func(x df162State) { x[3].elem, x[3].shape = 4, []int{513, 128} })
	alter("all new", func(x df162State) {
		for _, y := range x {
			for i := range y.data {
				y.data[i] = byte(rng.Uint32())
			}
		}
	})
	df162Clean(t, s)
}

// TestDF162Incomplete: a group with something missing is refused, or stored and reported as what it is.
func TestDF162Incomplete(t *testing.T) {
	state := df162Make(rand.New(rand.NewPCG(162, 1)))
	s := OpenStoreT(t, t.TempDir())
	for _, x := range []struct {
		name string
		kind int
		harm func(dir string) error
		says string
	}{
		{"an indexed file", 1, func(d string) error { return os.Remove(filepath.Join(d, "model-00002-of-00003.safetensors")) }, "model-00002-of-00003.safetensors, which is missing"},
		{"a numbered file", 1, func(d string) error {
			return errors.Join(os.Remove(filepath.Join(d, "model-00002-of-00003.safetensors")), os.Remove(filepath.Join(d, "model.safetensors.index.json")))
		}, "number 2 of 3 is missing"},
		{"the end of a file", 0, func(d string) error { return os.Truncate(filepath.Join(d, "model.safetensors"), 900_000) }, "model.safetensors"},
		{"a rank", 8, func(d string) error { return os.Remove(filepath.Join(d, "__3_0.distcp")) }, "__3_0.distcp, which is missing"},
		{"the end of a rank", 8, func(d string) error { return os.Truncate(filepath.Join(d, "__1_0.distcp"), 100_000) }, "__1_0.distcp: 100000 bytes"},
		{"the metadata", 8, func(d string) error { return os.Remove(filepath.Join(d, ".metadata")) }, "the save did not finish"},
		{"a shard", 5, func(d string) error { return os.Remove(filepath.Join(d, "shard-2.safetensors")) }, "its parts hold"},
	} {
		d := state.layout(t, t.TempDir(), x.kind)
		mustOK(t, x.harm(d))
		trees, _ := s.FileTrees()
		if _, err := s.CheckpointSave(d, "", 0, nil, false, false); !errors.Is(err, errCheckpointIncomplete) || !strings.Contains(err.Error(), x.says) {
			t.Fatalf("without %s: %v", x.name, err)
		}
		if now, _ := s.FileTrees(); len(now) != len(trees) {
			t.Fatalf("without %s: a refused group left a tree", x.name)
		}
		res, err := s.CheckpointSave(d, "", 0, nil, true, false)
		mustOK(t, err)
		df162Exact(t, s, res.Root.Tree, 1, d)
		c, err := s.CheckpointOpen(res.Root.Tree, 0)
		mustOK(t, err)
		if st := c.Status(); st.Complete || !strings.Contains(strings.Join(st.Problems, "\n"), x.says) {
			t.Fatalf("without %s: %+v", x.name, st)
		}
		whole, refused := 0, 0
		for _, y := range c.Tensors() {
			i := slices.IndexFunc(state, func(z *df162Tensor) bool { return z.name == y.Name })
			var b bytes.Buffer
			if err := c.Write(&b, &y, nil, nil); err == nil && bytes.Equal(b.Bytes(), state[i].data) {
				whole++
			} else if errors.Is(err, errCheckpointIncomplete) {
				refused++
			} else if err == nil && x.kind == 5 && y.Shape[1] < int64(state[i].shape[1]) {
				t.Logf("%s: its last part is missing, and no file gives the whole shape", y.Name) // the format's limit
			} else {
				t.Fatalf("without %s: %s: %v", x.name, y.Name, err)
			}
		}
		if x.name == "a rank" { // every tensor was cut both ways; what the others hold is still there
			if whole != 0 || refused != len(state) {
				t.Fatalf("without %s: %d tensors whole, %d refused", x.name, whole, refused)
			}
			y := c.Tensors()[0]
			var b bytes.Buffer
			mustOK(t, c.Write(&b, &y, []int64{340, 0}, []int64{360, 150}))
			if !bytes.Equal(b.Bytes(), state[0].box(340, 360, 0, 150)) {
				t.Fatal("a box of the parts that are there reads otherwise")
			}
		}
		mustOK(t, c.Close())
	}
}

// TestDF162Crash cuts a save at every publication step: the old group or the new one, whole.
func TestDF162Crash(t *testing.T) {
	state := df162Make(rand.New(rand.NewPCG(162, 2)))
	host := t.TempDir()
	a, b := state.layout(t, host, 0), state.layout(t, host, 9)
	for _, point := range []string{hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		for skip := range 2 {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			res, err := s.CheckpointSave(a, "", 0, nil, false, false)
			mustOK(t, err)
			id := res.Root.Tree
			crashed, n := false, 0
			func() {
				defer func() { testHook = nil; crashed = recover() != nil }()
				testHook = func(p string) {
					if p == point {
						if n++; n > skip {
							// What the writer holds uncommitted is live, the sources of its woven rows too.
							c := s.captureVolumes(nil)
							for _, x := range c.blocks {
								if _, err := s.casStat(x.sum); err != nil {
									t.Errorf("an uncommitted row names %x: %v", x.sum[:6], err)
								}
							}
							panic("cut")
						}
					}
				}
				s.CheckpointSave(b, id, 1, nil, false, false)
			}()
			if !crashed && (skip == 0 || point == hookVolumeBlocksStored) {
				t.Fatalf("%s was not reached", point)
			}
			s.Close()
			s.vols.trees, s.vols.readers = nil, nil
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			s = OpenStoreT(t, dir)
			head, err := s.FileTreeRootAt(id, 0)
			mustOK(t, err)
			df162Exact(t, s, id, 1, a)
			if isNew := !crashed || point == hookVolumeRootRenamed; isNew != (head.Gen == 2) {
				t.Fatalf("%s: the head is %d", point, head.Gen)
			} else if isNew {
				df162Exact(t, s, id, 2, b)
			}
			df162Clean(t, s)
			res, err = s.CheckpointSave(b, id, 0, nil, false, false)
			mustOK(t, err)
			df162Exact(t, s, id, res.Root.Gen, b)
		}
	}
}

// TestDF162Fences: trees without woven extents keep their root format and need no feature; with them, an older build
// refuses, and bundles and archives carry them.
func TestDF162Fences(t *testing.T) {
	state := df162Make(rand.New(rand.NewPCG(162, 3)))
	host := t.TempDir()
	a, b, c := state.layout(t, host, 0), state.layout(t, host, 3), state.layout(t, host, 7)
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	res, err := s.CheckpointSave(a, "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	version := func(r *FileTreeRoot) uint16 { return binary.LittleEndian.Uint16(r.raw[8:]) }
	if version(res.Root) != 1 || slices.Contains(s.formatSnapshot().Features, ftWeaveFeature) {
		t.Fatal("a tree without woven extents is not written as before")
	}
	res, err = s.CheckpointSave(b, id, 0, nil, false, false)
	mustOK(t, err)
	if version(res.Root) != 2 || !slices.Contains(s.formatSnapshot().Features, ftWeaveFeature) || res.Stats.Woven == 0 {
		t.Fatalf("version %d, %+v", version(res.Root), res.Stats)
	}
	if _, err := s.CheckpointSave(b, id, 1, nil, false, false); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a stale expected head: %v", err)
	}
	if old := os.Getenv("DF162_OLD_ENGINE"); old != "" {
		if out, err := exec.Command(old, "verify", "-store", dir).CombinedOutput(); err == nil || !strings.Contains(string(out), ftWeaveFeature) {
			t.Fatalf("the old engine did not refuse: %v\n%s", err, out)
		}
	}
	// A root that hides its woven extents is refused as a whole.
	r, err := s.FileTreeOpenReader(id, 2)
	mustOK(t, err)
	lie := *r.root
	lie.woven = false
	if err := (&FileTreeReader{st: r.st, root: &lie}).Check(); !errors.Is(err, errFileTreeNode) {
		t.Fatalf("check: %v", err)
	}
	mustOK(t, r.Close())

	d := OpenStoreT(t, t.TempDir())
	for _, x := range [][2]uint64{{1, 0}, {2, 1}} {
		var z bytes.Buffer
		_, err := s.FileTreeBundleExport(id, x[0], x[1], &z)
		mustOK(t, err)
		if x[1] > 0 && z.Len() > 200_000 {
			t.Errorf("the incremental bundle of a new layout has %d bytes", z.Len())
		}
		_, err = d.FileTreeBundleImport(&z, false)
		mustOK(t, err)
	}
	if !slices.Contains(d.formatSnapshot().Features, ftWeaveFeature) {
		t.Fatal("the import did not record the feature")
	}
	df162Exact(t, d, id, 2, b)
	res, err = d.CheckpointSave(c, id, 0, nil, false, false)
	mustOK(t, err)
	df162Exact(t, d, id, 3, c)
	df162Clean(t, d)

	tarName := filepath.Join(t.TempDir(), "a.tar")
	f, err := os.Create(tarName)
	mustOK(t, err)
	_, err = writeArchive(d, nil, []archiveRoot{{Kind: "tree", ID: id, Generation: 2}, {Kind: "tree", ID: id, Generation: 3}}, f, archiveOptions{codec: archGzip})
	mustOK(t, errors.Join(err, f.Close()))
	in := df158Open(t, tarName)
	df162Exact(t, in, id, 2, b)
	df162Exact(t, in, id, 3, c)
	if py, err := exec.LookPath("python3"); err != nil {
		t.Log("no python3: the archive's own reader was not run")
	} else {
		script := filepath.Join(t.TempDir(), "r.py")
		mustOK(t, os.WriteFile(script, []byte(archiveReader), 0o644))
		out := filepath.Join(t.TempDir(), "out")
		if msg, err := exec.Command(py, "-I", script, "extract", tarName, "-r", id+"@2", "-o", out).CombinedOutput(); err != nil {
			t.Fatalf("python: %v\n%s", err, msg)
		}
		host, err := ckHostFiles(b)
		mustOK(t, err)
		for _, n := range host.names {
			x, err1 := os.ReadFile(filepath.Join(b, n))
			y, err2 := os.ReadFile(filepath.Join(out, n))
			if err1 != nil || err2 != nil || !bytes.Equal(x, y) {
				t.Fatalf("python: %s: %v %v", n, err1, err2)
			}
		}
	}
}

// TestDF162Maintained: scheduled marks count the sources of woven extents exactly while layouts come and go, and online
// maintenance between saves loses none of them.
func TestDF162Maintained(t *testing.T) {
	df49Verify(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	rng := rand.New(rand.NewPCG(162, 6))
	state, host := df162Make(rng), t.TempDir()
	res, err := s.CheckpointSave(state.layout(t, host, 0), "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	dirs := map[uint64]string{1: filepath.Join(host, "layout-0")}
	df49Mark(t, s, true)
	for i := range 12 {
		if i%4 == 3 { // a part of the state moves on, so the packs hold what no head names
			x := state[rng.IntN(len(state))]
			x.data = df158Noise(rng, len(x.data))
			host = t.TempDir()
		}
		kind := rng.IntN(df162Layouts)
		d := state.layout(t, host, kind)
		res, err := s.CheckpointSave(d, id, 0, nil, false, true)
		mustOK(t, err)
		dirs[res.Root.Gen] = d
		if rng.IntN(2) == 0 {
			_, err := s.FileTreeRetain(id, 1+rng.IntN(2))
			mustOK(t, err)
			gens, err := s.FileTreeGenerations(id)
			mustOK(t, err)
			maps.DeleteFunc(dirs, func(g uint64, _ string) bool { return !slices.Contains(gens, g) })
		}
		rr, rep := df49Mark(t, s, i%5 != 4)
		if want := map[bool]string{true: "delta", false: "audit"}[i%5 != 4]; rep.GraphMark != want || !rr.OK() {
			t.Fatalf("mark %d: %q, want %q; %+v", i, rep.GraphMark, want, rr.Issues)
		}
		df150Graph(t, s, rr)
		if i%3 == 2 {
			opt := b4Opts()
			opt.RecompressRaw = true
			_, err := s.maintainOnline(context.Background(), opt)
			mustOK(t, err)
		}
		for g, d := range dirs {
			df162Exact(t, s, id, g, d)
		}
	}
	df162Clean(t, s)
}

// TestDF162Damage: a lost chunk that woven extents name is found by verify and never read as something else.
func TestDF162Damage(t *testing.T) {
	state := df162Make(rand.New(rand.NewPCG(162, 5)))
	host, dir := t.TempDir(), t.TempDir()
	a, b := state.layout(t, host, 0), state.layout(t, host, 3)
	was := volPackBytes
	volPackBytes = 1 << 20 // the state goes to a pack of its own, apart from the map
	t.Cleanup(func() { volPackBytes = was })
	s, err := OpenStore(dir)
	mustOK(t, err)
	res, err := s.CheckpointSave(a, "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	_, err = s.CheckpointSave(b, id, 0, nil, false, false)
	mustOK(t, err)
	_, err = s.FileTreeRetain(id, 1)
	mustOK(t, err)
	mustOK(t, s.Close())
	// The state's bytes are most of the largest file, whatever kind of file the store chose.
	big, size := "", int64(0)
	mustOK(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil && i.Size() > size {
				big, size = p, i.Size()
			}
		}
		return err
	}))
	raw, err := os.ReadFile(big)
	mustOK(t, err)
	at := bytes.Index(raw, state[0].data[200_000:200_032])
	if at < 0 {
		t.Fatalf("%s does not hold the tensor", big)
	}
	raw[at] ^= 0x10
	mustOK(t, os.Chmod(big, 0o644))
	mustOK(t, os.WriteFile(big, raw, 0o644))
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if res, err := s.Verify(true); err != nil || res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
	r, err := s.FileTreeOpenReader(id, 0)
	mustOK(t, err)
	defer r.Close()
	failed := 0
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		want, err := os.ReadFile(filepath.Join(b, i.Path))
		mustOK(t, err)
		f, err := r.Open(i.Path)
		mustOK(t, err)
		for off := int64(0); off < i.Size; off += 64 << 10 {
			p := make([]byte, min(64<<10, i.Size-off))
			if _, err := f.ReadAt(p, off); err != nil && err != io.EOF {
				failed++
			} else if !bytes.Equal(p, want[off:off+int64(len(p))]) {
				t.Fatalf("%s at %d: damaged bytes were returned", i.Path, off)
			}
		}
		return nil
	}))
	if failed == 0 {
		t.Fatal("no read met the damage")
	}
}

// TestDF162PickleBomb: a short pickle of shared lists spells 8^40 values; reading it takes no time worth mentioning.
func TestDF162PickleBomb(t *testing.T) {
	b := []byte{0x80, 2, ']'}
	for i := range 40 {
		b = append(b, 'q', byte(i), '0', ']', '(') // remember the list so far; a new one holds it eight times
		for range 8 {
			b = append(b, 'h', byte(i))
		}
		b = append(b, 'e')
	}
	b = append(b, '.')
	if v, err := ckUnpickle(b); err != nil || len(ckItems(v)) != 8 {
		t.Fatalf("the pickle does not say what the test means: %v", err)
	}
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "archive/data.pkl", Method: zip.Store})
	mustOK(t, err)
	_, err = f.Write(b)
	mustOK(t, errors.Join(err, w.Close()))
	at := time.Now()
	if out, _, err := ckTorch(bytes.NewReader(z.Bytes()), 0, int64(z.Len())); err != nil || len(out) != 0 {
		t.Fatalf("%d tensors, %v", len(out), err)
	}
	if d := time.Since(at); d > 5*time.Second {
		t.Fatalf("%v", d)
	}
}

func FuzzDF162Declarations(f *testing.F) {
	t := &testing.T{} // for the helpers below; none of them fails here
	x := &df162Tensor{"a.b.weight", []int{4, 5}, 4, make([]byte, 80)}
	f.Add(df162Save(t, &df162Piece{x, 0, 4, 0, 5}))
	f.Add(append(df162Pickle([]byte{0x80, 2}, df162Dict{"a", []any{1, "x", nil, true}, 3, df162Tuple{}}), '.'))
	d := f.TempDir()
	df162Distributed(t, d, [][]df162Piece{{{x, 0, 4, 0, 2}}, {{x, 0, 4, 2, 5}}})
	b, err := os.ReadFile(filepath.Join(d, ".metadata"))
	mustOK(t, err)
	f.Add(b)
	df162Safetensors(t, filepath.Join(d, "x.safetensors"), []df162Piece{{x, 1, 4, 0, 5}}, true)
	b, err = os.ReadFile(filepath.Join(d, "x.safetensors"))
	mustOK(t, err)
	f.Add(b)
	w := (&ftWeave{lanes: []ftLane{{3, 9, 1}, {2, 9, 5}}, src: []ftSource{{clen: 100, off: 3, n: 60}}}).seal()
	f.Add(w.encode(20, 2))
	f.Fuzz(func(t *testing.T, b []byte) {
		if w, n, off, err := ftDecodeWeave(b); err == nil {
			for _, l := range w.lanes {
				if last := (off + n - 1) / w.period; l.start+last*l.stride+l.run > w.ends[len(w.ends)-1] {
					t.Fatal("outside the sources")
				}
			}
			e := ftExt{end: n, n: n, off: off, flags: ftWoven, weave: w}
			if e.trim(); e.off >= e.weave.period {
				t.Fatal("trim")
			}
			if _, _, _, err := ftDecodeWeave(e.encode()); err != nil {
				t.Fatalf("a trimmed extent is refused: %v", err)
			}
		}
		files := map[string][]byte{".metadata": b, "a.safetensors": b, "b.pt": b, "__0_0.distcp": b, "x.index.json": b}
		fs := &ckFiles{names: slices.Sorted(maps.Keys(files)), size: map[string]int64{}, open: func(n string) (ckFileReader, error) {
			return df162Bytes{bytes.NewReader(files[n])}, nil
		}}
		for n := range files {
			fs.size[n] = int64(len(b))
		}
		l, err := ckScan(fs)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range l.parts {
			if p.off < 0 || p.n < 0 || p.off+p.n > int64(len(b)) || p.n != ckBytes(p.shape, p.elem) {
				t.Fatalf("a part outside its file: %+v", p)
			}
			ckPlacements([]*ckPart{p})
		}
	})
}

type df162Bytes struct{ *bytes.Reader }

func (df162Bytes) Close() error { return nil }
