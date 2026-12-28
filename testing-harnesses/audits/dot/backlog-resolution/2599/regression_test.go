package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeArrowStitch2599(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Path, SchemaSHA, MergedSHA string
		Sparse, Supported                bool
		Rows, MergedBytes, SourceBytes   int64
		DictionaryIDs                    []int64
		DictionaryMessages               int
		Files                            map[string]struct {
			SHA   string
			Bytes int64
		}
		Selected []struct {
			Chunk, Block, Rows, Bytes int
			SHA                       string
		}
	}
	var rows []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/2596/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	var dict row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2597/fixture.json")
	must(e)
	must(json.Unmarshal(b, &dict))
	for i := range rows {
		if rows[i].Name == dict.Name {
			rows[i] = dict
		}
	}
	base := "/workspace/scratch/59970b1bf780/zs-batch-arrow-native2599"
	must(os.MkdirAll(base, 0700))
	lane, e := os.MkdirTemp(base, "lane-")
	must(e)
	type receipt struct {
		Path, SHA   string
		Rows, Bytes int64
	}
	var receipts []receipt
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			for key, x := range r.Files {
				var src, dst string
				if r.Sparse {
					src = filepath.Join(r.Path, key)
					dst = "/frame/" + key
				} else {
					src = r.Path
					dst = "/frame"
				}
				b, e := os.ReadFile(src)
				must(e)
				if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
					t.Fatal("actual source pin")
				}
				must(w.MkdirAll(filepath.Dir(dst), 0700))
				f, e := w.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("source write")
				}
				must(f.Close())
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			defer rd.Close()
			stats := &b2IOStats{}
			open := func(path string) (*b2Source, error) {
				f, e := rd.Open(path)
				if e != nil {
					return nil, e
				}
				return &b2Source{r: f, size: f.Info.Size, stats: stats}, nil
			}
			name := "/frame"
			var lookup func(uint64) (*b2Source, error)
			if r.Sparse {
				name += "/chunks.b2frame"
				lookup = func(id uint64) (*b2Source, error) { return open(fmt.Sprintf("/frame/%08X.chunk", id)) }
			}
			source, e := open(name)
			must(e)
			v, e := openVLFrame2591(source, lookup)
			must(e)
			h, e := source.at(0, 94)
			must(e)
			meta, e := batchMetaBytes2593(source, h, v.header)
			must(e)
			info, e := parseBatchMeta2593(meta)
			must(e)
			if info.Serializer != "arrow" {
				t.Fatal("serializer")
			}
			schema, e := arrowSchemaMeta2598(meta)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(schema)) != r.SchemaSHA {
				t.Fatal("actual schema")
			}
			ids, e := schemaIDs2598(schema)
			must(e)
			var gotIDs []int64
			for id := range ids {
				gotIDs = append(gotIDs, id)
			}
			slices.Sort(gotIDs)
			if !slices.Equal(gotIDs, r.DictionaryIDs) {
				t.Fatal("actual dictionary ids", gotIDs, r.DictionaryIDs)
			}
			dest := filepath.Join(lane, r.Name+".arrow")
			out, e := os.Create(dest)
			must(e)
			defer out.Close()
			digest := sha256.New()
			writer := io.MultiWriter(out, digest)
			n, e := writer.Write(schema)
			must(e)
			size := int64(n)
			var actualRows int64
			dicts := 0
			last := -1
			var c *vlChunk2591
			for _, q := range r.Selected {
				if q.Chunk != last {
					c, e = v.chunk(q.Chunk)
					must(e)
					last = q.Chunk
				}
				raw, e := c.block(q.Block)
				must(e)
				if len(raw) != q.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != q.SHA {
					t.Fatal("actual encoded source block")
				}
				body, nrows, d, e := arrowBlock2598(raw, schema, ids, info.ItemsPerBlock)
				must(e)
				if nrows != int64(q.Rows) {
					t.Fatal("actual declared rows", q, nrows)
				}
				if _, _, _, e = arrowBlock2598(raw[:len(raw)-1], schema, ids, info.ItemsPerBlock); e == nil {
					t.Fatal("missing terminal")
				}
				n, e := writer.Write(body)
				must(e)
				size += int64(n)
				actualRows += nrows
				dicts += d
			}
			n, e = writer.Write([]byte{255, 255, 255, 255, 0, 0, 0, 0})
			must(e)
			size += int64(n)
			must(out.Close())
			if actualRows != r.Rows || size != r.MergedBytes || fmt.Sprintf("%x", digest.Sum(nil)) != r.MergedSHA || dicts != r.DictionaryMessages {
				t.Fatal("actual stream exact", actualRows, size, dicts)
			}
			receipts = append(receipts, receipt{dest, r.MergedSHA, r.Rows, r.MergedBytes})
			must(rd.Check())
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
			t.Logf("actual native Arrow stitch %s blocks=%d rows=%d source raw stream bytes=%d merged=%d dictionary messages=%d", r.Name, len(r.Selected), actualRows, r.SourceBytes, size, dicts)
		})
	}
	b, e = json.MarshalIndent(receipts, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	t.Logf("actual Arrow native stream export %s", lane)
}

type vlFrame2591 struct {
	r                    *b2Source
	lookup               func(uint64) (*b2Source, error)
	header, end, logical int64
	fixedPlain           int64
	offsets              []uint64
	limits               map[uint64]int64
	sparse               bool
}

func openVLFrame2591(r *b2Source, lookup func(uint64) (*b2Source, error)) (*vlFrame2591, error) {
	h, e := r.at(0, 94)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(h[:11], []byte{0x9e, 0xa8, 'b', '2', 'f', 'r', 'a', 'm', 'e', 0, 0xd2}) || h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size) || h[24] != 0xa4 || h[25] != 0xd3 && h[25] != 0x93 || h[29] != 0xd3 || h[38] != 0xd3 || h[47] != 0xd2 || h[52] != 0xd2 || h[57] != 0xd2 {
		return nil, fmt.Errorf("VL frame header")
	}
	hl, data := int64(binary.BigEndian.Uint32(h[11:])), binary.BigEndian.Uint64(h[39:])
	sparse := h[26] == 1
	if h[26] != 0 && !sparse || sparse != (lookup != nil) || hl < 94 || hl > r.size || !sparse && data > uint64(r.size-hl) {
		return nil, fmt.Errorf("VL frame extent")
	}
	v := &vlFrame2591{r: r, lookup: lookup, header: hl, end: hl, logical: int64(binary.BigEndian.Uint64(h[30:])), limits: map[uint64]int64{}, sparse: sparse}
	if v.logical < 0 {
		return nil, fmt.Errorf("VL logical extent")
	}
	if !sparse {
		v.end += int64(data)
	}
	if h[25] == 0x93 {
		v.fixedPlain = int64(binary.BigEndian.Uint32(h[58:]))
		if v.fixedPlain < 1 || v.fixedPlain > arrayMaxChunk || v.logical <= 0 {
			return nil, fmt.Errorf("fixed VL frame chunk geometry")
		}
	}

	tr, e := r.at(r.size-23, 23)
	if e != nil {
		return nil, e
	}
	if tr[0] != 0xce || tr[5] != 0xd8 {
		return nil, fmt.Errorf("VL trailer")
	}
	t := int64(binary.BigEndian.Uint32(tr[1:]))
	if t < 23 || t > r.size-v.end {
		return nil, fmt.Errorf("VL trailer extent")
	}
	if v.end == r.size-t {
		if data != 0 || v.logical != 0 {
			return nil, fmt.Errorf("VL empty frame extent")
		}
		return v, nil
	}
	idx, e := b2OpenChunk(r, v.end, r.size-t)
	if e != nil {
		return nil, e
	}
	if idx.n%8 != 0 || v.end+int64(idx.cb) != r.size-t {
		return nil, fmt.Errorf("VL directory extent")
	}
	raw := make([]byte, 0, idx.n)
	for k := 0; k < idx.nb; k++ {
		b, e := idx.block(k)
		if e != nil {
			return nil, e
		}
		raw = append(raw, b...)
	}
	var physical []uint64
	for i := 0; i < len(raw); i += 8 {
		off := binary.LittleEndian.Uint64(raw[i:])
		if !sparse && off >= data || sparse && off > 0xffffffff {
			return nil, fmt.Errorf("VL physical offset")
		}
		v.offsets = append(v.offsets, off)
		if _, ok := v.limits[off]; !ok {
			physical = append(physical, off)
			v.limits[off] = 0
		}
	}
	if v.fixedPlain > 0 && int64(len(v.offsets)) != 1+(v.logical-1)/v.fixedPlain {
		return nil, fmt.Errorf("fixed VL frame chunk count")
	}
	slices.Sort(physical)
	for i, off := range physical {
		if sparse {
			continue
		}
		end := v.end
		if i+1 < len(physical) {
			end = hl + int64(physical[i+1])
		}
		v.limits[off] = end
	}
	return v, nil
}

type vlChunk2591 struct {
	r            *b2Source
	off          int64
	h            []byte
	n, cb        int
	starts, ends []int
}

func (v *vlFrame2591) chunk(j int) (*vlChunk2591, error) {
	if j < 0 || j >= len(v.offsets) {
		return nil, fmt.Errorf("VL chunk ordinal")
	}
	id := v.offsets[j]
	r, at, limit := v.r, v.header+int64(id), v.limits[id]
	if v.sparse {
		var e error
		r, e = v.lookup(id)
		if e != nil {
			return nil, e
		}
		at, limit = 0, r.size
	}
	h, e := r.at(at, 32)
	if e != nil {
		return nil, e
	}
	n, nb, cb := int(binary.LittleEndian.Uint32(h[4:])), int(binary.LittleEndian.Uint32(h[8:])), int(binary.LittleEndian.Uint32(h[12:]))
	if h[0] != 6 || h[1] != 1 || h[2]&5 != 5 || h[2]&0x10 == 0 || h[2]&0x0a != 0 || h[3] != 1 || h[30] != 1 || h[31] != 0 || h[23] != 0 || !volIsZero(h[16:22]) || !volIsZero(h[24:30]) || n < 1 || n > arrayMaxChunk || nb < 1 || nb > n || cb < 32 || nb > (cb-32)/8 || int64(cb) > limit-at || v.sparse && int64(cb) != r.size {
		return nil, fmt.Errorf("VL known chunk geometry")
	}
	if v.fixedPlain > 0 && int64(n) != min(v.fixedPlain, v.logical-int64(j)*v.fixedPlain) {
		return nil, fmt.Errorf("fixed VL logical chunk size")
	}
	table, e := r.at(at+32, 4*nb)
	if e != nil {
		return nil, e
	}
	c := &vlChunk2591{r: r, off: at, h: h, n: n, cb: cb, starts: make([]int, nb), ends: make([]int, nb)}
	order := make([]int, nb)
	for i := range order {
		c.starts[i] = int(binary.LittleEndian.Uint32(table[i*4:]))
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return c.starts[a] - c.starts[b] })
	if c.starts[order[0]] != 32+4*nb {
		return nil, fmt.Errorf("VL first block extent")
	}
	for i, k := range order {
		a, z := c.starts[k], cb
		if i+1 < nb {
			z = c.starts[order[i+1]]
		}
		if a < 32+4*nb || z <= a+4 || z > cb {
			return nil, fmt.Errorf("VL block bounds")
		}
		c.ends[k] = z
	}
	return c, nil
}
func (c *vlChunk2591) block(k int) ([]byte, error) {
	if k < 0 || k >= len(c.starts) {
		return nil, fmt.Errorf("VL selected block ordinal")
	}
	p, e := c.r.at(c.off+int64(c.starts[k]), c.ends[k]-c.starts[k])
	if e != nil {
		return nil, e
	}
	want := int(binary.LittleEndian.Uint32(p))
	p = p[4:]
	if want < 1 || want > c.n || len(p) > want {
		return nil, fmt.Errorf("VL decoded block extent")
	}
	if len(p) == want {
		return p, nil
	}
	var b []byte
	switch c.h[2] >> 5 {
	case 0:
		b = make([]byte, want)
		e = arrayDecodeBloscLZ(b, p)
	case 1:
		b, _, e = hcLz4z3Decode(p, want, hcLz4z3Limits{MaxDecoded: want})
	case 3:
		r := bytes.NewReader(p)
		var z io.ReadCloser
		z, e = zlib.NewReader(r)
		if e == nil {
			b, e = io.ReadAll(io.LimitReader(z, int64(want)+1))
			e = errors.Join(e, z.Close())
			if e == nil && r.Len() != 0 {
				e = fmt.Errorf("VL zlib tail")
			}
		}
	case 4:
		b, e = arrayUnzstd(p, int64(want))
	default:
		return nil, fmt.Errorf("VL codec outside qualified set")
	}
	if e != nil || len(b) != want {
		return nil, fmt.Errorf("VL exact block bytes %d/%d: %v", len(b), want, e)
	}
	return b, nil
}
func batchMetaBytes2593(r *b2Source, h []byte, hlen int64) ([]byte, error) {
	bad := func() ([]byte, error) { return nil, fmt.Errorf("BatchArray metalayer geometry") }
	if !bytes.Equal(h[:11], []byte{0x9e, 0xa8, 'b', '2', 'f', 'r', 'a', 'm', 'e', 0, 0xd2}) || h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size) || h[87] != 0x93 || h[88] != 0xcd || h[91] != 0xde {
		return bad()
	}

	mapEnd := int64(87 + int(binary.BigEndian.Uint16(h[89:])))
	count := int(binary.BigEndian.Uint16(h[92:]))
	if count < 1 || hlen > r.size || mapEnd < 94 || mapEnd > hlen-3 {
		return bad()
	}
	directory, e := r.at(94, int(mapEnd-94)+3)
	if e != nil {
		return nil, e
	}
	if directory[len(directory)-3] != 0xdc || int(binary.BigEndian.Uint16(directory[len(directory)-2:])) != count {
		return bad()
	}
	d := directory[:len(directory)-3]
	at := 0
	offsets := map[int64]string{}
	names := map[string]bool{}
	for j := 0; j < count; j++ {
		if at >= len(d) {
			return bad()
		}
		tag := d[at]
		at++
		var n int
		switch {
		case tag >= 0xa0 && tag <= 0xbf:
			n = int(tag & 31)
		case tag == 0xd9:
			if at >= len(d) {
				return bad()
			}
			n = int(d[at])
			at++
		case tag == 0xda:
			if len(d)-at < 2 {
				return bad()
			}
			n = int(binary.BigEndian.Uint16(d[at:]))
			at += 2
		default:
			return bad()
		}
		if n < 1 || len(d)-at < n+5 || d[at+n] != 0xd2 {
			return bad()
		}
		name := string(d[at : at+n])
		at += n + 1
		off := int64(binary.BigEndian.Uint32(d[at:]))
		at += 4
		if names[name] || off < mapEnd+3 || off >= hlen {
			return bad()
		}
		if _, ok := offsets[off]; ok {
			return bad()
		}
		names[name] = true
		offsets[off] = name
	}
	if at != len(d) {
		return bad()
	}
	pos := mapEnd + 3
	var found []byte
	for j := 0; j < count; j++ {
		name, ok := offsets[pos]
		if !ok || hlen-pos < 5 {
			return bad()
		}
		b, e := r.at(pos, 5)
		if e != nil {
			return nil, e
		}
		if b[0] != 0xc6 {
			return bad()
		}
		n := int64(binary.BigEndian.Uint32(b[1:]))
		pos += 5
		if n > hlen-pos {
			return bad()
		}
		if name == "batcharray" {
			if n == 0 || n > arrayMaxMeta {
				return bad()
			}
			found, e = r.at(pos, int(n))
			if e != nil {
				return nil, e
			}
		}
		pos += n
	}
	if pos != hlen || len(found) == 0 {
		return bad()
	}
	return found, nil
}

// Structural MsgPack scanning only: never interpret extension payloads or
// instantiate serialized application objects. Selected item bytes are opaque.
type mpScan2593 struct {
	b  []byte
	at int
}

func (p *mpScan2593) take(n uint64) ([]byte, error) {
	if n > uint64(len(p.b)-p.at) {
		return nil, fmt.Errorf("MsgPack extent")
	}
	at := p.at
	p.at += int(n)
	return p.b[at:p.at], nil
}
func (p *mpScan2593) tag() (byte, error) {
	b, e := p.take(1)
	if e != nil {
		return 0, e
	}
	return b[0], nil
}
func (p *mpScan2593) uint(width int) (uint64, error) {
	b, e := p.take(uint64(width))
	if e != nil {
		return 0, e
	}
	var n uint64
	for _, x := range b {
		n = n<<8 | uint64(x)
	}
	return n, nil
}
func (p *mpScan2593) list(tag byte, mask, fix byte, w16, w32 byte) (uint64, error) {
	switch {
	case tag&mask == fix:
		return uint64(tag &^ mask), nil
	case tag == w16:
		return p.uint(2)
	case tag == w32:
		return p.uint(4)
	default:
		return 0, fmt.Errorf("MsgPack list tag")
	}
}
func (p *mpScan2593) text() (string, error) {
	t, e := p.tag()
	if e != nil {
		return "", e
	}
	var n uint64
	switch {
	case t&0xe0 == 0xa0:
		n = uint64(t & 31)
	case t == 0xd9:
		n, e = p.uint(1)
	case t == 0xda:
		n, e = p.uint(2)
	case t == 0xdb:
		n, e = p.uint(4)
	default:
		return "", fmt.Errorf("MsgPack string")
	}
	if e != nil {
		return "", e
	}
	b, e := p.take(n)
	return string(b), e
}
func (p *mpScan2593) number() (uint64, error) {
	t, e := p.tag()
	if e != nil {
		return 0, e
	}
	if t < 128 {
		return uint64(t), nil
	}
	switch t {
	case 0xcc:
		return p.uint(1)
	case 0xcd:
		return p.uint(2)
	case 0xce:
		return p.uint(4)
	case 0xcf:
		return p.uint(8)
	case 0xd0, 0xd1, 0xd2, 0xd3:
		w := 1 << (t - 0xd0)
		n, e := p.uint(w)
		if e != nil || n>>(8*w-1) != 0 {
			return 0, fmt.Errorf("MsgPack positive integer")
		}
		return n, nil
	default:
		return 0, fmt.Errorf("MsgPack positive integer")
	}
}
func (p *mpScan2593) skip(depth int) error {
	if depth >= 64 {
		return fmt.Errorf("MsgPack structural depth")
	}
	t, e := p.tag()
	if e != nil {
		return e
	}
	if t <= 0x7f || t >= 0xe0 || t == 0xc0 || t == 0xc2 || t == 0xc3 {
		return nil
	}
	var n, children uint64
	switch {
	case t&0xe0 == 0xa0:
		n = uint64(t & 31)
	case t&0xf0 == 0x90:
		children = uint64(t & 15)
	case t&0xf0 == 0x80:
		children = 2 * uint64(t&15)
	default:
		switch t {
		case 0xc4, 0xd9:
			n, e = p.uint(1)
		case 0xc5, 0xda:
			n, e = p.uint(2)
		case 0xc6, 0xdb:
			n, e = p.uint(4)
		case 0xc7:
			n, e = p.uint(1)
			n++
		case 0xc8:
			n, e = p.uint(2)
			n++
		case 0xc9:
			n, e = p.uint(4)
			n++
		case 0xca:
			n = 4
		case 0xcb:
			n = 8
		case 0xcc, 0xd0:
			n = 1
		case 0xcd, 0xd1:
			n = 2
		case 0xce, 0xd2:
			n = 4
		case 0xcf, 0xd3:
			n = 8
		case 0xd4:
			n = 2
		case 0xd5:
			n = 3
		case 0xd6:
			n = 5
		case 0xd7:
			n = 9
		case 0xd8:
			n = 17
		case 0xdc:
			children, e = p.uint(2)
		case 0xdd:
			children, e = p.uint(4)
		case 0xde:
			children, e = p.uint(2)
			children *= 2
		case 0xdf:
			children, e = p.uint(4)
			children *= 2
		default:
			return fmt.Errorf("MsgPack reserved tag")
		}
	}
	if e != nil {
		return e
	}
	if children > uint64(len(p.b)-p.at) {
		return fmt.Errorf("MsgPack children extent")
	}
	for j := uint64(0); j < children; j++ {
		if e = p.skip(depth + 1); e != nil {
			return e
		}
	}
	_, e = p.take(n)
	return e
}

type batchMetaInfo2593 struct {
	Version, ItemsPerBlock uint64
	Serializer             string
}

func parseBatchMeta2593(raw []byte) (batchMetaInfo2593, error) {
	var info batchMetaInfo2593
	p := mpScan2593{b: raw}
	t, e := p.tag()
	if e != nil {
		return info, e
	}
	n, e := p.list(t, 0xf0, 0x80, 0xde, 0xdf)
	if e != nil || n > uint64((len(raw)-p.at)/2) {
		return info, fmt.Errorf("BatchArray metadata map")
	}
	seen := map[string]bool{}
	for i := uint64(0); i < n; i++ {
		key, e := p.text()
		if e != nil || seen[key] {
			return info, fmt.Errorf("BatchArray metadata key")
		}
		seen[key] = true
		switch key {
		case "version":
			info.Version, e = p.number()
		case "serializer":
			info.Serializer, e = p.text()
		case "items_per_block":
			info.ItemsPerBlock, e = p.number()
		default:
			e = p.skip(0)
		}
		if e != nil {
			return info, e
		}
	}
	if p.at != len(raw) || info.Version != 1 || info.Serializer == "" || info.ItemsPerBlock == 0 {
		return info, fmt.Errorf("BatchArray metadata identity")
	}
	return info, nil
}
func batchItem2593(raw []byte, which int, limit uint64) ([]byte, uint64, error) {
	p := mpScan2593{b: raw}
	t, e := p.tag()
	if e != nil {
		return nil, 0, e
	}
	count, e := p.list(t, 0xf0, 0x90, 0xdc, 0xdd)
	if e != nil || count > limit || count > uint64(len(raw)-p.at) || which < 0 || uint64(which) >= count {
		return nil, 0, fmt.Errorf("BatchArray item range")
	}
	var result []byte
	for i := uint64(0); i < count; i++ {
		start := p.at
		if e = p.skip(0); e != nil {
			return nil, 0, e
		}
		if i == uint64(which) {
			result = raw[start:p.at]
		}
	}
	if p.at != len(raw) {
		return nil, 0, fmt.Errorf("BatchArray item block tail")
	}
	return bytes.Clone(result), count, nil
}

// Checked FlatBuffers envelope traversal for known Arrow IPC messages only.
// Record bodies remain opaque; no Arrow object is instantiated by ZeroS3.
type ipcFB2598 struct{ b []byte }

func (p ipcFB2598) table(at int) (v, n, size int, e error) {
	if at < 0 || at > len(p.b)-4 {
		return 0, 0, 0, fmt.Errorf("IPC table extent")
	}
	v64 := int64(at) - int64(int32(binary.LittleEndian.Uint32(p.b[at:])))
	if v64 < 0 || v64 > int64(len(p.b)-4) {
		return 0, 0, 0, fmt.Errorf("IPC vtable extent")
	}
	v = int(v64)
	n, size = int(binary.LittleEndian.Uint16(p.b[v:])), int(binary.LittleEndian.Uint16(p.b[v+2:]))
	if n < 4 || n%2 != 0 || n > len(p.b)-v || size < 4 || size > len(p.b)-at {
		return 0, 0, 0, fmt.Errorf("IPC table bounds")
	}
	return
}
func (p ipcFB2598) field(at, id, width int) (int, bool, error) {
	v, n, size, e := p.table(at)
	if e != nil {
		return 0, false, e
	}
	if 4+2*id+2 > n {
		return 0, false, nil
	}
	off := int(binary.LittleEndian.Uint16(p.b[v+4+2*id:]))
	if off == 0 {
		return 0, false, nil
	}
	if off < 4 || width > size-off {
		return 0, false, fmt.Errorf("IPC field extent")
	}
	return at + off, true, nil
}
func (p ipcFB2598) ptr(at int) (int, error) {
	if at < 0 || at > len(p.b)-4 {
		return 0, fmt.Errorf("IPC pointer extent")
	}
	off := uint64(binary.LittleEndian.Uint32(p.b[at:]))
	if off == 0 || off > uint64(len(p.b)-at-4) {
		return 0, fmt.Errorf("IPC pointer bounds")
	}
	return at + int(off), nil
}
func (p ipcFB2598) scalar64(at, id int) (int64, error) {
	f, ok, e := p.field(at, id, 8)
	if e != nil || !ok {
		return 0, e
	}
	return int64(binary.LittleEndian.Uint64(p.b[f:])), nil
}
func (p ipcFB2598) scalar8(at, id int) (byte, error) {
	f, ok, e := p.field(at, id, 1)
	if e != nil || !ok {
		return 0, e
	}
	return p.b[f], nil
}
func (p ipcFB2598) sub(at, id int) (int, bool, error) {
	f, ok, e := p.field(at, id, 4)
	if e != nil || !ok {
		return 0, ok, e
	}
	x, e := p.ptr(f)
	return x, true, e
}
func (p ipcFB2598) vector(at, id int) (int, int, error) {
	v, ok, e := p.sub(at, id)
	if e != nil || !ok {
		return 0, 0, e
	}
	n := uint64(binary.LittleEndian.Uint32(p.b[v:]))
	if n > uint64((len(p.b)-v-4)/4) {
		return 0, 0, fmt.Errorf("IPC field vector extent")
	}
	return v + 4, int(n), nil
}

type ipcMessage2598 struct {
	fb          ipcFB2598
	kind        byte
	header, end int
	body        int64
}

func message2598(raw []byte, at int) (ipcMessage2598, error) {
	var m ipcMessage2598
	if at < 0 || at > len(raw)-8 || binary.LittleEndian.Uint32(raw[at:]) != 0xffffffff {
		return m, fmt.Errorf("IPC continuation")
	}
	size := uint64(binary.LittleEndian.Uint32(raw[at+4:]))
	if size == 0 {
		m.end = at + 8
		return m, nil
	}
	if size > uint64(len(raw)-at-8) || size < 4 {
		return m, fmt.Errorf("IPC metadata extent")
	}
	stop := at + 8 + int(size)
	p := ipcFB2598{raw[at+8 : stop]}
	root, e := p.ptr(0)
	if e != nil {
		return m, e
	}
	kind, e := p.scalar8(root, 1)
	if e != nil || kind == 0 {
		return m, fmt.Errorf("IPC header type")
	}
	header, ok, e := p.sub(root, 2)
	if e != nil || !ok {
		return m, fmt.Errorf("IPC header table")
	}
	if _, _, _, e = p.table(header); e != nil {
		return m, e
	}
	body, e := p.scalar64(root, 3)
	if e != nil || body < 0 || body > int64(len(raw)-stop) {
		return m, fmt.Errorf("IPC message body extent")
	}
	return ipcMessage2598{p, kind, header, stop + int(body), body}, nil
}
func schemaIDs2598(schema []byte) (map[int64]bool, error) {
	m, e := message2598(schema, 0)
	if e != nil || m.kind != 1 || m.end != len(schema) || m.body != 0 {
		return nil, fmt.Errorf("IPC schema envelope")
	}
	ids := map[int64]bool{}
	seen := map[int]bool{}
	var fields func(int, int, int) error
	fields = func(t, id, depth int) error {
		if depth >= 64 {
			return fmt.Errorf("IPC schema nesting")
		}
		v, n, e := m.fb.vector(t, id)
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			f, e := m.fb.ptr(v + 4*i)
			if e != nil {
				return e
			}
			if seen[f] {
				continue
			}
			seen[f] = true
			dict, ok, e := m.fb.sub(f, 4)
			if e != nil {
				return e
			}
			if ok {
				id, e := m.fb.scalar64(dict, 0)
				if e != nil {
					return e
				}
				ids[id] = true
			}
			if e = fields(f, 5, depth+1); e != nil {
				return e
			}
		}
		return nil
	}
	return ids, fields(m.header, 1, 0)
}
func arrowBlock2598(raw, schema []byte, ids map[int64]bool, limit uint64) ([]byte, int64, int, error) {
	if !bytes.HasPrefix(raw, schema) {
		return nil, 0, 0, fmt.Errorf("IPC block schema differs")
	}
	seen := map[int64]bool{}
	at := len(schema)
	var rows int64
	records, dicts := 0, 0
	for at < len(raw) {
		m, e := message2598(raw, at)
		if e != nil {
			return nil, 0, 0, e
		}
		if m.kind == 0 {
			if m.end != len(raw) || records == 0 || len(seen) != len(ids) || uint64(rows) > limit {
				return nil, 0, 0, fmt.Errorf("IPC block closure")
			}
			return raw[len(schema):at], rows, dicts, nil
		}
		switch m.kind {
		case 2:
			id, e := m.fb.scalar64(m.header, 0)
			if e != nil || !ids[id] || seen[id] || records != 0 {
				return nil, 0, 0, fmt.Errorf("IPC dictionary replacement state")
			}
			delta, e := m.fb.scalar8(m.header, 2)
			if e != nil || delta != 0 {
				return nil, 0, 0, fmt.Errorf("IPC dictionary delta outside qualified variant")
			}
			batch, ok, e := m.fb.sub(m.header, 1)
			if e != nil || !ok {
				return nil, 0, 0, fmt.Errorf("IPC dictionary record batch")
			}
			n, e := m.fb.scalar64(batch, 0)
			if e != nil || n < 0 {
				return nil, 0, 0, fmt.Errorf("IPC dictionary row extent")
			}
			seen[id] = true
			dicts++
		case 3:
			if len(seen) != len(ids) {
				return nil, 0, 0, fmt.Errorf("IPC missing block dictionary state")
			}
			n, e := m.fb.scalar64(m.header, 0)
			if e != nil || n < 0 || n > math.MaxInt64-rows {
				return nil, 0, 0, fmt.Errorf("IPC record rows")
			}
			rows += n
			records++
		default:
			return nil, 0, 0, fmt.Errorf("IPC unsupported block message")
		}
		at = m.end
	}
	return nil, 0, 0, fmt.Errorf("IPC missing terminal")
}
func arrowSchemaMeta2598(raw []byte) ([]byte, error) {
	p := mpScan2593{b: raw}
	t, e := p.tag()
	if e != nil {
		return nil, e
	}
	n, e := p.list(t, 0xf0, 0x80, 0xde, 0xdf)
	if e != nil {
		return nil, e
	}
	var schema []byte
	for i := uint64(0); i < n; i++ {
		k, e := p.text()
		if e != nil {
			return nil, e
		}
		if k != "arrow_schema" {
			if e = p.skip(0); e != nil {
				return nil, e
			}
			continue
		}
		t, e := p.tag()
		if e != nil {
			return nil, e
		}
		var size uint64
		switch t {
		case 0xc4:
			size, e = p.uint(1)
		case 0xc5:
			size, e = p.uint(2)
		case 0xc6:
			size, e = p.uint(4)
		default:
			return nil, fmt.Errorf("Arrow schema binary metadata")
		}
		if e != nil {
			return nil, e
		}
		schema, e = p.take(size)
		if e != nil {
			return nil, e
		}
	}
	if p.at != len(raw) || len(schema) == 0 {
		return nil, fmt.Errorf("complete Arrow schema metadata")
	}
	return schema, nil
}
