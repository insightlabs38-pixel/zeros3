package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type backlog188Link struct {
	sum           [32]byte
	rows, logical uint64
	level         int
}
type backlog188Forest struct {
	width                                        int
	prev, held                                   map[[32]byte][]byte
	writes, roots, nodeWrites, settled, heldRoot int64
	maxDepth                                     int
}

func (p *backlog188Forest) add(t *testing.T, m manifestV1, stable int, hold bool) {
	t.Helper()
	if stable < 0 || stable > len(m.Chunks) {
		t.Fatal("stable prefix", stable, len(m.Chunks))
	}
	next := map[[32]byte][]byte{}
	save := func(data []byte, rows, logical uint64, level int) backlog188Link {
		id := sha256.Sum256(data)
		if _, seen := next[id]; !seen {
			if _, ok := p.prev[id]; !ok {
				if _, ok := p.held[id]; !ok {
					p.nodeWrites += int64(len(data))
				}
			}
			next[id] = data
		}
		return backlog188Link{id, rows, logical, level}
	}
	leaf := func(rows []chunkRef) backlog188Link {
		b := []byte{'L'}
		b = binary.AppendUvarint(b, uint64(len(rows)))
		var total uint64
		for _, r := range rows {
			d, e := hex.DecodeString(r.SHA256)
			if e != nil || len(d) != 32 || r.Length < 0 || r.Length > 1<<32-1 {
				t.Fatal("row")
			}
			b = append(b, d...)
			b = binary.LittleEndian.AppendUint32(b, uint32(r.Length))
			total += uint64(r.Length)
		}
		return save(b, uint64(len(rows)), total, 0)
	}
	link := func(b []byte, n backlog188Link) []byte {
		b = append(b, n.sum[:]...)
		b = binary.AppendUvarint(b, n.rows)
		b = binary.AppendUvarint(b, n.logical)
		return b
	}
	branch := func(a, b backlog188Link) backlog188Link {
		if a.level != b.level {
			t.Fatal("unbalanced sealed branch")
		}
		raw := []byte{'B'}
		raw = link(raw, a)
		raw = link(raw, b)
		return save(raw, a.rows+b.rows, a.logical+b.logical, a.level+1)
	}
	// Full pages entirely below the native stable prefix are sealed and merged
	// via binary carries. Any remaining rows stay as separately named tail pages.
	sealed := stable / p.width * p.width
	var forest []backlog188Link
	for i := 0; i < sealed; i += p.width {
		n := leaf(m.Chunks[i : i+p.width])
		for len(forest) > 0 && forest[len(forest)-1].level == n.level {
			n = branch(forest[len(forest)-1], n)
			forest = forest[:len(forest)-1]
		}
		forest = append(forest, n)
	}
	for i := sealed; i < len(m.Chunks); i += p.width {
		forest = append(forest, leaf(m.Chunks[i:min(i+p.width, len(m.Chunks))]))
	}
	meta := m
	meta.Chunks = nil
	hdr, e := json.Marshal(meta)
	if e != nil {
		t.Fatal(e)
	}
	root := []byte("Z3FMODEL")
	root = binary.AppendUvarint(root, uint64(len(hdr)))
	root = append(root, hdr...)
	root = binary.AppendUvarint(root, uint64(len(forest)))
	for _, n := range forest {
		root = link(root, n)
	}
	// Independently parse root links, node digests, aggregates and every row.
	parseLink := func(data []byte) (n backlog188Link, rest []byte) {
		if len(data) < 32 {
			t.Fatal("link short")
		}
		n.sum = [32]byte(data[:32])
		data = data[32:]
		r, k := binary.Uvarint(data)
		if k <= 0 {
			t.Fatal("row count")
		}
		n.rows = r
		data = data[k:]
		l, k := binary.Uvarint(data)
		if k <= 0 {
			t.Fatal("logical count")
		}
		n.logical = l
		return n, data[k:]
	}
	at := 0
	var walk func(backlog188Link, int)
	walk = func(n backlog188Link, depth int) {
		p.maxDepth = max(p.maxDepth, depth)
		raw := next[n.sum]
		if sha256.Sum256(raw) != n.sum || len(raw) == 0 {
			t.Fatal("reference digest")
		}
		start := at
		var total uint64
		switch raw[0] {
		case 'L':
			count, k := binary.Uvarint(raw[1:])
			if k <= 0 || count != n.rows {
				t.Fatal("leaf count")
			}
			raw = raw[1+k:]
			if uint64(len(raw)) != count*36 {
				t.Fatal("leaf shape")
			}
			for range count {
				q := m.Chunks[at]
				if q.SHA256 != hex.EncodeToString(raw[:32]) || q.Length != int64(binary.LittleEndian.Uint32(raw[32:36])) {
					t.Fatal("leaf row", at)
				}
				total += uint64(q.Length)
				raw = raw[36:]
				at++
			}
		case 'B':
			a, left := parseLink(raw[1:])
			b, rest := parseLink(left)
			if len(rest) != 0 {
				t.Fatal("branch trailing")
			}
			walk(a, depth+1)
			walk(b, depth+1)
			total = a.logical + b.logical
		default:
			t.Fatal("unknown node")
		}
		if uint64(at-start) != n.rows || total != n.logical {
			t.Fatal("node aggregate")
		}
	}
	raw := root[len("Z3FMODEL"):]
	n, k := binary.Uvarint(raw)
	if k <= 0 || n != uint64(len(hdr)) {
		t.Fatal("metadata length")
	}
	raw = raw[k:]
	if !bytes.Equal(raw[:n], hdr) {
		t.Fatal("metadata")
	}
	raw = raw[n:]
	nr, k := binary.Uvarint(raw)
	if k <= 0 || nr != uint64(len(forest)) {
		t.Fatal("root count")
	}
	raw = raw[k:]
	for range nr {
		n, rest := parseLink(raw)
		raw = rest
		walk(n, 1)
	}
	if len(raw) != 0 || at != len(m.Chunks) {
		t.Fatal("root rows")
	}
	p.roots += int64(len(root))
	p.writes = p.roots + p.nodeWrites
	if hold {
		p.held = next
		p.heldRoot = int64(len(root))
	}
	p.settled = int64(len(root))
	if !hold {
		p.settled += p.heldRoot
	}
	for _, b := range next {
		p.settled += int64(len(b))
	}
	for id, b := range p.held {
		if _, ok := next[id]; !ok {
			p.settled += int64(len(b))
		}
	}
	p.prev = next
}
func TestBacklogManifest188Forest(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, fam := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, fam))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{1 << 20, 8 << 20, 32 << 20, 128 << 20} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(fam), size), func(t *testing.T) {
				const steps = 128
				body := make([]byte, size+steps*2048)
				for off := 0; off < len(body); {
					off += copy(body[off:], raw)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				models := []backlog188Forest{{width: 16}, {width: 64}, {width: 128}}
				var nativeWrite, nativeHeld, nativeLast int64
				feed := func(off, n, i int) {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(n), id: fmt.Sprint(i), contentType: "application/octet-stream"}, bytes.NewReader(body[off:off+n]))
					done()
					if e != nil {
						t.Fatal(e)
					}
					// Read current immutable manifest under exact digest; stable is the
					// actual verified in-process CDC state, not guessed from row lengths.
					m, b, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					st := s.appendStates.get(o.manifestSHA256)
					if st == nil {
						t.Fatal("state absent")
					}
					nativeLast = int64(len(b))
					nativeWrite += nativeLast
					if i == 64 {
						nativeHeld = nativeLast
					}
					for k := range models {
						models[k].add(t, m, st.stable, i == 64)
					}
				}
				feed(0, size, 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, i)
					off += n
				}
				for _, p := range models {
					t.Logf("family=%s size=%d native_write=%d native_two_roots=%d width=%d forest_write=%d root_bytes=%d node_write=%d retained=%d max_depth=%d", filepath.Base(fam), size, nativeWrite, nativeHeld+nativeLast, p.width, p.writes, p.roots, p.nodeWrites, p.settled, p.maxDepth)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", "log")
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(off))
				if e != nil || !bytes.Equal(got, body[:off]) {
					t.Fatal("native reopen", e)
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
