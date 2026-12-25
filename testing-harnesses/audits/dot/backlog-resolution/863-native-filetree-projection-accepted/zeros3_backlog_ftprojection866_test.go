package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type woven866Tensor struct {
	name, dtype      string
	rows, cols, elem int
	data             []byte
}

func woven866Load(t *testing.T, path string) []woven866Tensor {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < 8 {
		t.Fatal("tensor file")
	}
	n := int(binary.LittleEndian.Uint64(b))
	if n > len(b)-8 {
		t.Fatal("tensor header")
	}
	var h map[string]json.RawMessage
	if e = json.Unmarshal(b[8:8+n], &h); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for k := range h {
		if k != "__metadata__" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var out []woven866Tensor
	for _, k := range keys {
		var v struct {
			Dtype       string
			Shape       []int
			DataOffsets []int `json:"data_offsets"`
		}
		if e = json.Unmarshal(h[k], &v); e != nil {
			t.Fatal(e)
		}
		if len(v.Shape) != 2 || len(v.DataOffsets) != 2 || v.Dtype != "BF16" {
			continue
		}
		a, z := v.DataOffsets[0], v.DataOffsets[1]
		if a < 0 || z < a || z > len(b)-8-n || z-a != v.Shape[0]*v.Shape[1]*2 {
			t.Fatal("exact source tensor", k)
		}
		out = append(out, woven866Tensor{k, v.Dtype, v.Shape[0], v.Shape[1], 2, b[8+n+a : 8+n+z]})
	}
	if len(out) == 0 {
		t.Fatal("no actual BF16 tensors")
	}
	return out
}
func woven866Write(t *testing.T, dir string, tt []woven866Tensor, ranks int) map[string][]byte {
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	out := map[string][]byte{}
	for rank := 0; rank < ranks; rank++ {
		h := map[string]any{}
		meta := map[string]any{}
		var body []byte
		for _, x := range tt {
			c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
			if c0 == c1 {
				t.Fatal("empty layout")
			}
			start := len(body)
			for row := 0; row < x.rows; row++ {
				body = append(body, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
			}
			h[x.name] = map[string]any{"dtype": x.dtype, "shape": []int{x.rows, c1 - c0}, "data_offsets": []int{start, len(body)}}
			meta[x.name] = map[string]any{"saved_offsets": []int{0, c0}}
		}
		if ranks > 1 {
			m, e := json.Marshal(meta)
			if e != nil {
				t.Fatal(e)
			}
			h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(m)}
		}
		header, e := json.Marshal(h)
		if e != nil {
			t.Fatal(e)
		}
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
		b = append(b, header...)
		b = append(b, body...)
		name := fmt.Sprintf("rank-%02d.safetensors", rank)
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			t.Fatal(e)
		}
		out[name] = b
	}
	return out
}
func stockParseFTNode866(b []byte, level uint8) (*ftNode, error) {
	bad := func(why string) (*ftNode, error) { return nil, fmt.Errorf("%w: %s", errFileTreeNode, why) }
	if len(b) < ftNodeHeader || len(b) > cdcMaxChunkSize || string(b[:4]) != ftNodeMagic || b[4] != level || b[5]|b[6]|b[7] != 0 {
		return bad("header")
	}
	count := int(binary.LittleEndian.Uint32(b[8:]))
	inner := level != 0 && level != volRunLevel
	r := ftReader{b: b[ftNodeHeader:]}
	if count == 0 || count > len(r.b)/3 {
		return bad("entry count")
	}
	n := &ftNode{level: int(level), keys: make([]string, count)}
	if inner {
		n.kids = make([]volRef, count)
	} else {
		n.vals = make([][]byte, count)
	}
	var key []byte
	prev := ""
	for i := range count {
		s := int(r.uint(uint64(len(prev))))
		f := r.take(int(r.uint(9 + ftMaxName)))
		if r.bad || len(f) == 0 || s < len(prev) && f[0] <= prev[s] {
			return bad("key order") // the first differing byte must be greater; equal would share more
		}
		key = append(append(key[:0], prev[:s]...), f...)
		n.keys[i] = string(key)
		prev = n.keys[i]
		if inner {
			c := &n.kids[i]
			copy(c.sum[:], r.take(32))
			c.n, c.level = uint32(r.uint(cdcMaxChunkSize)), level-1
			if r.bad || c.n <= ftNodeHeader || len(prev) < 9 {
				return bad("child")
			}
			continue
		}
		v := r.uint(cdcMaxChunkSize)
		if v == 0 && level == volRunLevel && !r.bad {
			if len(prev) < 9 {
				return bad("deleted key")
			}
			continue
		}
		if v == 0 {
			return bad("value")
		}
		n.vals[i] = r.take(int(v - 1))
		if r.bad {
			return bad("value")
		}
		if err := ftCheckRow(prev, n.vals[i]); err != nil {
			return nil, err
		}
	}
	if len(r.b) != 0 || r.bad {
		return bad("trailing bytes")
	}
	return n.charge(), nil
}

// stockFTParseEdges866 lists what a node names, for reachability.
func stockFTParseEdges866(b []byte, level uint8) (p volParsed, err error) {
	n, err := stockParseFTNode866(b, level)
	if err != nil {
		return p, err
	}
	p.nodes = n.kids
	for i, v := range n.vals {
		if k := n.keys[i]; len(v) > 0 && k[8] == ftKindExtent && v[0] != ftInline {
			e, err := ftDecodeExtent(k, v)
			if err != nil {
				return p, err
			}
			e.chunks(func(sum [32]byte, n int64) { p.blocks = append(p.blocks, chunkSum{sum, n}) })
		}
	}
	return p, nil
}

func candidateParse866(b []byte, level uint8) (*ftNode, error) {
	return candidateProjection866(b, level, nil)
}

// candidateProjection866 is the one validating reader for decoded nodes and
// reachability edges. A projection only retains children and chunk edges;
// the ordinary decoded-node path owns every key and keeps the values in b.
func candidateProjection866(b []byte, level uint8, edges *volParsed) (*ftNode, error) {
	bad := func(why string) (*ftNode, error) { return nil, fmt.Errorf("%w: %s", errFileTreeNode, why) }
	if len(b) < ftNodeHeader || len(b) > cdcMaxChunkSize || string(b[:4]) != ftNodeMagic || b[4] != level || b[5]|b[6]|b[7] != 0 {
		return bad("header")
	}
	count := int(binary.LittleEndian.Uint32(b[8:]))
	inner := level != 0 && level != volRunLevel
	r := ftReader{b: b[ftNodeHeader:]}
	if count == 0 || count > len(r.b)/3 {
		return bad("entry count")
	}
	var n *ftNode
	var kids []volRef
	if inner {
		kids = make([]volRef, count)
	}
	if edges == nil {
		n = &ftNode{level: int(level), keys: make([]string, count), kids: kids}
		if !inner {
			n.vals = make([][]byte, count)
		}
	}
	var prev []byte
	for i := range count {
		p := int(r.uint(uint64(len(prev))))
		f := r.take(int(r.uint(9 + ftMaxName)))
		if r.bad || len(f) == 0 || p < len(prev) && f[0] <= prev[p] {
			return bad("key order") // first differing byte must be greater; equal would share more
		}
		prev = append(prev[:p], f...)
		var key string
		if n != nil {
			n.keys[i] = string(prev)
			key = n.keys[i]
		}
		if inner {
			c := &kids[i]
			copy(c.sum[:], r.take(32))
			c.n, c.level = uint32(r.uint(cdcMaxChunkSize)), level-1
			if r.bad || c.n <= ftNodeHeader || len(prev) < 9 {
				return bad("child")
			}
			continue
		}
		v := r.uint(cdcMaxChunkSize)
		if v == 0 && level == volRunLevel && !r.bad {
			if len(prev) < 9 {
				return bad("deleted key")
			}
			continue
		}
		if v == 0 {
			return bad("value")
		}
		data := r.take(int(v - 1))
		if r.bad {
			return bad("value")
		}
		if n != nil {
			n.vals[i] = data
		} else {
			key = string(prev)
		}
		if edges != nil && len(key) >= 9 && ftKeyIno(key) >= ftRootIno && key[8] == ftKindExtent {
			e, err := ftDecodeExtent(key, data)
			if err != nil {
				return nil, err
			}
			e.chunks(func(sum [32]byte, n int64) { edges.blocks = append(edges.blocks, chunkSum{sum, n}) })
		} else if err := ftCheckRow(key, data); err != nil {
			return nil, err
		}
	}
	if len(r.b) != 0 || r.bad {
		return bad("trailing bytes")
	}
	if edges != nil {
		edges.nodes = kids
		return nil, nil
	}
	return n.charge(), nil
}

// candidateEdges866 lists what a node names, for reachability.
func candidateEdges866(b []byte, level uint8) (p volParsed, err error) {
	if _, err := candidateProjection866(b, level, &p); err != nil {
		return volParsed{}, err
	}
	return p, nil
}

func cpu866() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type node866 struct {
	ref volRef
	b   []byte
	p   volParsed
}

func nodes866(t *testing.T, s *Store, r *FileTreeRoot) []node866 {
	t.Helper()
	seen := map[[32]byte]bool{}
	var out []node866
	var walk func(volRef)
	walk = func(ref volRef) {
		if seen[ref.sum] {
			return
		}
		seen[ref.sum] = true
		b, e := s.volLoad(ref, nil)
		if e != nil || sha256.Sum256(b) != ref.sum {
			t.Fatal("exact native node", e)
		}
		p, e := stockFTParseEdges866(b, ref.level)
		if e != nil {
			t.Fatal(e)
		}
		q, e := candidateEdges866(b, ref.level)
		if e != nil || !reflect.DeepEqual(p, q) {
			t.Fatal("edge identity", ref.level, e)
		}
		out = append(out, node866{ref, b, p})
		for _, c := range p.nodes {
			walk(c)
		}
	}
	for _, ref := range r.refs() {
		walk(ref)
	}
	return out
}
func panel866(t *testing.T, s *Store, r *FileTreeRoot, label string, wanted map[string][]byte) {
	t.Helper()
	nodes := nodes866(t, s, r)
	var total, blocks, woven int
	for _, x := range nodes {
		total += len(x.b)
		blocks += len(x.p.blocks)
		n, e := candidateParse866(x.b, x.ref.level)
		base, be := stockParseFTNode866(x.b, x.ref.level)
		if be != nil || !reflect.DeepEqual(n, base) {
			t.Fatal("ordinary decoded node identity", be)
		}
		if e != nil {
			t.Fatal(e)
		}
		for i, v := range n.vals {
			if len(v) > 0 && n.keys[i][8] == ftKindExtent && v[0] == ftWoven {
				woven++
			}
		}
	}
	t.Logf("edges866 fixture=%s nodes=%d bytes=%d block_edges=%d woven_rows=%d", label, len(nodes), total, blocks, woven)
	if len(nodes) == 0 || blocks == 0 || r.woven && woven == 0 {
		t.Fatal("insufficient real native fixture")
	}
	loops := max(300, 16000000/max(total, 1))
	if os.Getenv("ZEROS3_866_RACE_SMALL") != "" {
		loops = 1
	}
	for rep := 0; rep < 8 && (rep == 0 || os.Getenv("ZEROS3_866_RACE_SMALL") == ""); rep++ {
		for j := 0; j < 2; j++ {
			mode := (j + rep) % 2
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at, c := time.Now(), cpu866()
			var rows int
			for k := 0; k < loops; k++ {
				for _, x := range nodes {
					var p volParsed
					var e error
					if mode == 0 {
						p, e = stockFTParseEdges866(x.b, x.ref.level)
					} else {
						p, e = candidateEdges866(x.b, x.ref.level)
					}
					if e != nil {
						t.Fatal(e)
					}
					rows += len(p.nodes) + len(p.blocks)
				}
			}
			used, wall := cpu866()-c, time.Since(at)
			runtime.ReadMemStats(&b)
			t.Logf("edges866 timing fixture=%s rep=%d mode=%d loops=%d rows=%d alloc=%d cpu=%s wall=%s", label, rep, mode, loops, rows, b.TotalAlloc-a.TotalAlloc, used, wall)
		}
	}
	ordinaryLoops := max(300, 16000000/max(total, 1))
	if os.Getenv("ZEROS3_866_RACE_SMALL") != "" {
		ordinaryLoops = 1
	}
	for rep := 0; rep < 8 && (rep == 0 || os.Getenv("ZEROS3_866_RACE_SMALL") == ""); rep++ {
		for j := 0; j < 2; j++ {
			mode := (j + rep) % 2
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at, c := time.Now(), cpu866()
			var count int
			for k := 0; k < ordinaryLoops; k++ {
				for _, x := range nodes {
					var n *ftNode
					var e error
					if mode == 0 {
						n, e = stockParseFTNode866(x.b, x.ref.level)
					} else {
						n, e = candidateParse866(x.b, x.ref.level)
					}
					if e != nil {
						t.Fatal(e)
					}
					count += len(n.keys)
				}
			}
			used, wall := cpu866()-c, time.Since(at)
			runtime.ReadMemStats(&b)
			t.Logf("ordinary866 timing fixture=%s rep=%d mode=%d loops=%d rows=%d alloc=%d cpu=%s wall=%s", label, rep, mode, ordinaryLoops, count, b.TotalAlloc-a.TotalAlloc, used, wall)
		}
	}
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	for k, w := range wanted {
		f, e := rd.Open(k)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, len(w))
		n, e := f.ReadAt(b, 0)
		if n != len(w) || e != nil && e != io.EOF || !bytes.Equal(b, w) {
			t.Fatal("actual full file", k, n, e)
		}
	}
	if deep, e := s.Verify(true); e != nil || !deep.OK() {
		t.Fatal("deep", e, deep.Issues)
	}
}
func TestBacklogFTProjectionHoldout866(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_866_ROOT")
	model := woven866Load(t, os.Getenv("ZEROS3_BACKLOG_866_MODEL"))
	host := t.TempDir()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	full := filepath.Join(host, "full")
	wanted := woven866Write(t, full, model, 1)
	a, e := s.CheckpointSave(full, "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	panel866(t, s, a.Root, "Qwen-base", wanted)
	for _, rank := range []int{8, 16} {
		dir := filepath.Join(host, fmt.Sprintf("r%d", rank))
		wanted = woven866Write(t, dir, model, rank)
		b, e := s.CheckpointSave(dir, a.Root.Tree, 0, []string{volKeyOf(a.Root.Tree, a.Root.Gen)}, false, false)
		if e != nil || !b.Root.woven {
			t.Fatal("native woven", e)
		}
		panel866(t, s, b.Root, fmt.Sprintf("Qwen-rank%d", rank), wanted)
	}
	raw, e := os.ReadFile(filepath.Join(root, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	wanted = map[string][]byte{}
	for j := 0; j < 384; j++ {
		n := 4096
		if j%5 == 0 {
			n = 96
		}
		at := (j * 16381) % (len(raw) - n)
		k := fmt.Sprintf("file-%04d", j)
		wanted[k] = raw[at : at+n]
		if e = w.Apply(&FileTreeOp{Op: "write", Path: k, Data: wanted[k]}); e != nil {
			t.Fatal(e)
		}
	}
	r, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	panel866(t, s, r, "real-ELF-mixed-small-files", wanted)
}
