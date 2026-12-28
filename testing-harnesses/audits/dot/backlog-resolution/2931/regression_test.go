package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type tileChunk2931 struct{ Offset, Wire, Logical, Size, Meta int64 }
type tileIndex2931 struct {
	r      io.ReaderAt
	Size   int64
	Chunks []tileChunk2931
	Filter byte
}

func tileRead2931(r io.ReaderAt, p []byte, off int64) error {
	n, e := r.ReadAt(p, off)
	if n != len(p) {
		if e == nil {
			e = io.ErrUnexpectedEOF
		}
		return e
	}
	if e == io.EOF {
		return nil
	}
	return e
}
func tileIndexGeneric2931(r io.ReaderAt, size, budget int64) (tileIndex2931, error) {
	var out tileIndex2931
	out.r = r
	if size < 42 || budget < 0 {
		return out, fmt.Errorf("invalid tile extent")
	}
	var header [34]byte
	if e := tileRead2931(r, header[:], 0); e != nil {
		return out, e
	}
	v := binary.LittleEndian.Uint32(header[:4])
	persist := binary.LittleEndian.Uint64(header[4:12])
	logical := binary.LittleEndian.Uint64(header[12:20])
	enc := header[29]
	p := int64(binary.LittleEndian.Uint32(header[30:34]))
	if v < 12 || v > 22 || enc != 0 || p < 8 || p > size-42 || persist != uint64(size-34-p) || logical > uint64(^uint64(0)>>1) || p > budget {
		return out, fmt.Errorf("unsupported generic tile header")
	}
	pipeline := make([]byte, int(p))
	if e := tileRead2931(r, pipeline, 34); e != nil {
		return out, e
	}
	budget -= p
	count := binary.LittleEndian.Uint32(pipeline[4:8])
	switch {
	case count == 0 && p == 8:
		out.Filter = 0
	case count == 1 && p == 18 && pipeline[8] == 1 && binary.LittleEndian.Uint32(pipeline[9:13]) == 5 && pipeline[13] == 1:
		out.Filter = 1
	default:
		return out, fmt.Errorf("unsupported generic tile filter")
	}
	var b [12]byte
	if e := tileRead2931(r, b[:8], 34+p); e != nil {
		return out, e
	}
	chunks := binary.LittleEndian.Uint64(b[:8])
	pos := 42 + p
	if chunks == 0 || chunks > uint64((size-pos)/12) || chunks > uint64(budget/40) {
		return out, fmt.Errorf("invalid generic tile chunk count or budget")
	}
	var decoded int64
	for i := uint64(0); i < chunks; i++ {
		if e := tileRead2931(r, b[:], pos); e != nil {
			return out, e
		}
		n := int64(binary.LittleEndian.Uint32(b[:4]))
		w := int64(binary.LittleEndian.Uint32(b[4:8]))
		m := int64(binary.LittleEndian.Uint32(b[8:12]))
		pos += 12
		if n == 0 || w > size-pos || m > size-pos-w || uint64(n) > logical-uint64(decoded) {
			return out, fmt.Errorf("invalid generic tile chunk geometry")
		}
		if out.Filter == 0 && (m != 0 || w != n) {
			return out, fmt.Errorf("invalid raw tile geometry")
		}
		out.Chunks = append(out.Chunks, tileChunk2931{pos, w, decoded, n, m})
		pos += m + w
		decoded += n
	}
	if pos != size || uint64(decoded) != logical {
		return out, fmt.Errorf("generic tile length mismatch")
	}
	out.Size = decoded
	return out, nil
}
func (x tileIndex2931) decode(c tileChunk2931) ([]byte, error) {
	b := make([]byte, int(c.Meta+c.Wire))
	if e := tileRead2931(x.r, b, c.Offset); e != nil {
		return nil, e
	}
	if x.Filter == 0 {
		return b, nil
	}
	if c.Meta < 8 {
		return nil, fmt.Errorf("invalid compression metadata")
	}
	m := b[:c.Meta]
	d := b[c.Meta:]
	nm := binary.LittleEndian.Uint32(m)
	nd := binary.LittleEndian.Uint32(m[4:8])
	if nm != 0 || uint64(nd)*8+8 != uint64(len(m)) {
		return nil, fmt.Errorf("unsupported compression part metadata")
	}
	out := make([]byte, 0, int(c.Size))
	for i := uint32(0); i < nd; i++ {
		off := 8 + 8*int(i)
		n := int64(binary.LittleEndian.Uint32(m[off:]))
		w := int64(binary.LittleEndian.Uint32(m[off+4:]))
		if w > int64(len(d)) || n > c.Size-int64(len(out)) {
			return nil, fmt.Errorf("invalid compressed part extent")
		}
		rd := bytes.NewReader(d[:w])
		z, e := zlib.NewReader(rd)
		if e != nil {
			return nil, e
		}
		v, e := io.ReadAll(io.LimitReader(z, n+1))
		ce := z.Close()
		if e != nil || ce != nil || int64(len(v)) != n || rd.Len() != 0 {
			return nil, fmt.Errorf("compressed tile part mismatch: %v", e)
		}
		out = append(out, v...)
		d = d[w:]
	}
	if len(d) != 0 || int64(len(out)) != c.Size {
		return nil, fmt.Errorf("tile chunk extent mismatch")
	}
	return out, nil
}
func (x tileIndex2931) selected(p []byte, off, budget int64) (int, error) {
	if off < 0 || budget < 0 {
		return 0, fmt.Errorf("invalid read")
	}
	if off >= x.Size {
		return 0, io.EOF
	}
	total := len(p)
	if int64(total) > x.Size-off {
		p = p[:x.Size-off]
	}
	done := 0
	for _, c := range x.Chunks {
		if c.Logical+c.Size <= off || c.Logical >= off+int64(len(p)) {
			continue
		}
		if c.Size > budget {
			return done, fmt.Errorf("decode budget")
		}
		budget -= c.Size
		body, e := x.decode(c)
		if e != nil {
			return done, e
		}
		lo := max(off, c.Logical)
		hi := min(off+int64(len(p)), c.Logical+c.Size)
		copy(p[lo-off:hi-off], body[lo-c.Logical:hi-c.Logical])
		done += int(hi - lo)
	}
	if done < total {
		return done, io.EOF
	}
	return done, nil
}
func TestBacklogTileDBGeneric2931(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest struct {
		Tiles []struct {
			Path, SHA     string
			Logical, Wire int64
			ChunkCount    int `json:"chunk_count"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, v := range manifest.Tiles {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path))
		must(e)
		must(w.MkdirAll("/"+filepath.ToSlash(filepath.Dir(v.Path)), 0755))
		f, e := w.OpenFile("/"+v.Path, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, v := range manifest.Tiles {
		f, e := r.Open("/" + v.Path)
		must(e)
		x, e := tileIndexGeneric2931(f, v.Wire, 1<<20)
		must(e)
		if x.Size != v.Logical || len(x.Chunks) != v.ChunkCount {
			t.Fatal("geometry", v, x.Size, len(x.Chunks))
		}
		all := make([]byte, int(x.Size))
		n, e := x.selected(all, 0, x.Size)
		must(e)
		if n != len(all) || fmt.Sprintf("%x", sha256.Sum256(all)) != v.SHA {
			t.Fatal("full SHA", v)
		}
		for _, off := range []int64{0, x.Size / 2, max(0, x.Size-17), min(65530, x.Size-1)} {
			p := make([]byte, min(int64(29), x.Size-off))
			n, e := x.selected(p, off, 2*65536)
			must(e)
			if n != len(p) || !bytes.Equal(p, all[off:off+int64(n)]) {
				t.Fatal("selected", off)
			}
		}
		if _, e = x.selected(make([]byte, 1), 0, 0); e == nil {
			t.Fatal("missing caller budget")
		}
		t.Logf("%s persisted=%d decoded=%d chunks=%d", v.Path, v.Wire, v.Logical, len(x.Chunks))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
