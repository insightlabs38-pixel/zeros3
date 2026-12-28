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
	"sort"
	"strings"
	"testing"
	"time"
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

type tileMetadataRow2934 struct {
	Key           string
	Deleted       bool
	Dtype         byte
	Count         uint32
	Bytes, Offset int64
}
type tileHeaderReader2934 struct {
	Index         tileIndex2931
	last          int
	body          []byte
	Decoded, Wire int64
	Chunks        int
}

func (r *tileHeaderReader2934) exact(p []byte, off int64) error {
	if off < 0 || int64(len(p)) > r.Index.Size-off {
		return io.ErrUnexpectedEOF
	}
	for len(p) > 0 {
		i := sort.Search(len(r.Index.Chunks), func(i int) bool { c := r.Index.Chunks[i]; return c.Logical+c.Size > off })
		if i == len(r.Index.Chunks) {
			return io.ErrUnexpectedEOF
		}
		c := r.Index.Chunks[i]
		if r.body == nil || r.last != i {
			b, e := r.Index.decode(c)
			if e != nil {
				return e
			}
			r.body = b
			r.last = i
			r.Decoded += c.Size
			r.Wire += c.Wire + c.Meta
			r.Chunks++
		}
		n := copy(p, r.body[off-c.Logical:])
		p = p[n:]
		off += int64(n)
	}
	return nil
}
func tileTypeWidth2934(t byte) (int64, bool) {
	switch t {
	case 0, 2, 9, 14, 16:
		return 4, true
	case 1, 3, 10:
		return 8, true
	case 4, 5, 6, 11, 12, 40, 41:
		return 1, true
	case 7, 8, 13, 15:
		return 2, true
	default:
		if t >= 18 && t <= 39 {
			return 8, true
		}
		return 0, false
	}
}
func tileMetadataIndex2934(r *tileHeaderReader2934, maxKeys, maxKeyBytes int64) ([]tileMetadataRow2934, error) {
	var out []tileMetadataRow2934
	var buf [5]byte
	pos := int64(0)
	for pos < r.Index.Size {
		if int64(len(out)) >= maxKeys {
			return nil, fmt.Errorf("key count budget")
		}
		if e := r.exact(buf[:4], pos); e != nil {
			return nil, e
		}
		pos += 4
		n := int64(binary.LittleEndian.Uint32(buf[:4]))
		if n > maxKeyBytes || n > r.Index.Size-pos {
			return nil, fmt.Errorf("key byte budget")
		}
		maxKeyBytes -= n
		k := make([]byte, int(n))
		if e := r.exact(k, pos); e != nil {
			return nil, e
		}
		pos += n
		if e := r.exact(buf[:1], pos); e != nil {
			return nil, e
		}
		pos++
		d := buf[0]
		row := tileMetadataRow2934{Key: string(k)}
		if d == 1 {
			row.Deleted = true
			out = append(out, row)
			continue
		}
		if d != 0 {
			return nil, fmt.Errorf("unknown metadata record")
		}
		if e := r.exact(buf[:5], pos); e != nil {
			return nil, e
		}
		pos += 5
		row.Dtype = buf[0]
		row.Count = binary.LittleEndian.Uint32(buf[1:])
		width, ok := tileTypeWidth2934(row.Dtype)
		if !ok {
			return nil, fmt.Errorf("unsupported metadata value kind")
		}
		row.Bytes = width * int64(row.Count)
		row.Offset = pos
		if row.Bytes > r.Index.Size-pos {
			return nil, io.ErrUnexpectedEOF
		}
		pos += row.Bytes
		out = append(out, row)
	}
	return out, nil
}

func TestBacklogTileDBMetadataScale2942(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		File          string
		SelectedCount int    `json:"selected_count"`
		CanonicalSHA  string `json:"canonical_sha"`
		Physical      struct {
			Wire, Logical             int64
			Chunks, Rows, IndexChunks int
			IndexDecoded              int64 `json:"index_decoded"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2941/out/oracle.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, v := range manifest {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File))
		must(e)
		f, e := w.OpenFile("/"+v.File, os.O_CREATE|os.O_WRONLY, 0600)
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
	for _, v := range manifest {
		f, e := r.Open("/" + v.File)
		must(e)
		x, e := tileIndexGeneric2931(f, v.Physical.Wire, 1<<20)
		must(e)
		h := tileHeaderReader2934{Index: x, last: -1}
		rows, e := tileMetadataIndex2934(&h, 10000, 1<<20)
		must(e)
		if len(rows) != v.Physical.Rows || h.Decoded != v.Physical.IndexDecoded {
			t.Fatal("header control", v, len(rows), h.Decoded)
		}
		choose := func(row tileMetadataRow2934) bool {
			return !row.Deleted && (strings.HasPrefix(row.Key, "small-key-") || strings.HasPrefix(row.Key, "mixed-key-") || strings.HasPrefix(row.Key, "__np_flat_large-map-") || strings.HasPrefix(row.Key, "__np_flat_mixed-map-"))
		}
		// One selected pass uses each intersected physical chunk a single time.
		// Comparison is an actual per-value read from same immutable FileTree.
		baseline := map[string]string{}
		start := time.Now()
		for _, row := range rows {
			if !choose(row) {
				continue
			}
			b := make([]byte, row.Bytes)
			n, e := x.selected(b, row.Offset, x.Size)
			must(e)
			if n != len(b) {
				t.Fatal(n)
			}
			baseline[row.Key] = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		stock := time.Since(start)
		next := tileHeaderReader2934{Index: x, last: -1}
		actual := map[string]string{}
		start = time.Now()
		for _, row := range rows {
			if !choose(row) {
				continue
			}
			b := make([]byte, row.Bytes)
			must(next.exact(b, row.Offset))
			actual[row.Key] = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		batch := time.Since(start)
		a, e := json.Marshal(actual)
		must(e)
		b, e := json.Marshal(baseline)
		must(e)
		if len(actual) != v.SelectedCount || !bytes.Equal(a, b) || fmt.Sprintf("%x", sha256.Sum256(a)) != v.CanonicalSHA {
			t.Fatal("selected oracle", v)
		}
		t.Logf("%s keys=%d header-decoded=%d/%d header-chunks=%d/%d selected=%d batched-decoded=%d chunks=%d selected-stock-ms=%.3f batch-ms=%.3f", v.File, len(rows), h.Decoded, x.Size, h.Chunks, len(x.Chunks), len(actual), next.Decoded, next.Chunks, float64(stock.Microseconds())/1000, float64(batch.Microseconds())/1000)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
