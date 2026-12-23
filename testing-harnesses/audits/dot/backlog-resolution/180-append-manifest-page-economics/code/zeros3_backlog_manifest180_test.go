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

type backlog180Pages struct {
	width                                      int
	prev, held                                 map[[32]byte][]byte
	write, rootWrite, pageWrite, settled, peak int64
	misses, refs, heldRoot                     int64
}

func (p *backlog180Pages) add(t *testing.T, m manifestV1, hold bool) {
	t.Helper()
	// Explicit model representation: one immutable page per fixed-width row
	// group, exact digest and length; root holds all page digests and metadata.
	// This is a reference codec, not a format accepted by ZeroS3.
	meta := m
	meta.Chunks = nil
	hdr, e := json.Marshal(meta)
	if e != nil {
		t.Fatal(e)
	}
	root := append([]byte("Z3PGMODEL1"), binary.AppendUvarint(nil, uint64(len(hdr)))...)
	root = append(root, hdr...)
	root = binary.AppendUvarint(root, uint64(len(m.Chunks)))
	root = binary.AppendUvarint(root, uint64(p.width))
	next := map[[32]byte][]byte{}
	for i := 0; i < len(m.Chunks); i += p.width {
		rows := m.Chunks[i:min(i+p.width, len(m.Chunks))]
		page := make([]byte, 0, 8+36*len(rows))
		page = append(page, "Z3PM"...)
		page = binary.AppendUvarint(page, uint64(len(rows)))
		var pageBytes uint64
		for _, r := range rows {
			pageBytes += uint64(r.Length)
			d, e := hex.DecodeString(r.SHA256)
			if e != nil || len(d) != 32 || r.Length < 0 || r.Length > 1<<32-1 {
				t.Fatal("reference row", e)
			}
			page = append(page, d...)
			page = binary.LittleEndian.AppendUint32(page, uint32(r.Length))
		}
		sum := sha256.Sum256(page)
		root = append(root, sum[:]...)
		root = binary.LittleEndian.AppendUint64(root, pageBytes)
		if _, ok := next[sum]; !ok {
			if _, ok := p.prev[sum]; !ok {
				if _, ok := p.held[sum]; !ok {
					p.pageWrite += int64(len(page))
					p.misses++
				}
			}
			next[sum] = page
		}
		p.refs++
	}
	// Reconstruct every row independently from referenced bytes.
	raw := root[len("Z3PGMODEL1"):]
	metaLen, k := binary.Uvarint(raw)
	if k <= 0 || metaLen != uint64(len(hdr)) {
		t.Fatal("root metadata size")
	}
	raw = raw[k:]
	if !bytes.Equal(raw[:metaLen], hdr) {
		t.Fatal("root metadata bytes")
	}
	raw = raw[metaLen:]
	count, k := binary.Uvarint(raw)
	if k <= 0 || count != uint64(len(m.Chunks)) {
		t.Fatal("root rows")
	}
	raw = raw[k:]
	width, k := binary.Uvarint(raw)
	if k <= 0 || width != uint64(p.width) {
		t.Fatal("root width")
	}
	raw = raw[k:]
	if len(raw)%40 != 0 || len(raw)/40 != (len(m.Chunks)+p.width-1)/p.width {
		t.Fatal("root page list")
	}
	n := 0
	for len(raw) > 0 {
		sum := [32]byte(raw[:32])
		declaredBytes := binary.LittleEndian.Uint64(raw[32:40])
		raw = raw[40:]
		pg := next[sum]
		if sha256.Sum256(pg) != sum {
			t.Fatal("page hash mismatch")
		}
		count, k := binary.Uvarint(pg[4:])
		if k <= 0 {
			t.Fatal("bad page")
		}
		pg = pg[4+k:]
		if uint64(len(pg)) != count*36 {
			t.Fatal("page length")
		}
		var pageBytes uint64
		for i := uint64(0); i < count; i++ {
			r := m.Chunks[n]
			pageBytes += uint64(r.Length)
			if r.SHA256 != hex.EncodeToString(pg[:32]) || r.Length != int64(binary.LittleEndian.Uint32(pg[32:36])) {
				t.Fatal("row mismatch", n)
			}
			pg = pg[36:]
			n++
		}
		if pageBytes != declaredBytes {
			t.Fatal("root logical page bytes")
		}
	}
	if n != len(m.Chunks) {
		t.Fatal("row count")
	}
	p.rootWrite += int64(len(root))
	p.write = p.rootWrite + p.pageWrite
	if hold {
		p.held = next
		p.heldRoot = int64(len(root))
	}
	var live int64
	for _, pg := range next {
		live += int64(len(pg))
	}
	for sum, pg := range p.held {
		if _, exists := next[sum]; !exists {
			live += int64(len(pg))
		}
	}
	p.settled = live + int64(len(root))
	if !hold {
		p.settled += p.heldRoot
	}
	p.peak = max(p.peak, p.settled)
	p.prev = next
}
func TestBacklogManifest180(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, family := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{1 << 20, 8 << 20, 32 << 20, 64 << 20, 128 << 20} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(family), size), func(t *testing.T) {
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
				pages := []backlog180Pages{{width: 16}, {width: 64}, {width: 128}, {width: 256}}
				var native, initial, nativeHeld, nativeLast int64
				feed := func(off, n int, id string, i int) {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(n), id: id, contentType: "application/octet-stream"}, bytes.NewReader(body[off:off+n]))
					done()
					if e != nil {
						t.Fatal(e)
					}
					m, b, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					if m.TotalLength != int64(off+n) {
						t.Fatal("size mismatch")
					}
					if i == 0 {
						initial = int64(len(b))
					}
					nativeLast = int64(len(b))
					if i == 64 {
						nativeHeld = nativeLast
					}
					native += nativeLast
					for k := range pages {
						pages[k].add(t, m, i == 64)
					}
				}
				feed(0, size, "initial", 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, fmt.Sprintf("piece/%d", i), i)
					off += n
				}
				for _, p := range pages {
					t.Logf("family=%s size=%d native_write=%d native_initial=%d native_two_roots=%d page_width=%d reference_write=%d root_write=%d page_write=%d live_pages_and_latest_root=%d peak=%d page_misses=%d page_refs=%d", filepath.Base(family), size, native, initial, nativeHeld+nativeLast, p.width, p.write, p.rootWrite, p.pageWrite, p.settled, p.peak, p.misses, p.refs)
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
					t.Fatal("body mismatch", e)
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
