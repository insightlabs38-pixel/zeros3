package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"testing"
)

type ma844Piece struct {
	off, zoff, end int64
	hdr            []byte
	part           gitEntry
}
type ma844Plan struct {
	id     [32]byte
	hdr    [12]byte
	end    int64
	pieces []ma844Piece
	full   int64
}

// Test-only oracle. It consumes only an already verified native root.
// It never handles a suffix, data shaped outside the single-piece writer, or
// any serving path. These are intentional exclusions, not fallback changes.
func ma844Compile(c *repCall) (*ma844Plan, error) {
	mBytes, table, e := gitTable(c)
	if e != nil {
		return nil, e
	}
	m := repGTmreader{b: mBytes}
	if m.byte() != repGTmetaMagic {
		return nil, fmt.Errorf("not Git metadata")
	}
	alg := repGTAlgo(m.byte())
	if alg != repGTSHA1 && alg != repGTSHA256 {
		return nil, fmt.Errorf("not a Git hash width")
	}
	ver, n := m.uv(3), m.uv(1<<32)
	if m.err != nil || ver < 2 || n != uint64(len(table)) {
		return nil, fmt.Errorf("not canonical Git geometry")
	}
	g := &ma844Plan{id: c.ID, end: 12, pieces: make([]ma844Piece, 0, n)}
	copy(g.hdr[:], "PACK")
	binary.BigEndian.PutUint32(g.hdr[4:], uint32(ver))
	binary.BigEndian.PutUint32(g.hdr[8:], uint32(n))
	bodyEnd := c.Rep.Size - int64(alg.Size())
	for i, part := range table {
		flag := m.byte()
		kind, mode, zh := flag&7, (flag>>3)&1, (flag>>4)&7
		if mode != repGTModeZ || zh >= 4 && zh != 7 {
			return nil, fmt.Errorf("not canonical stored Git")
		}
		if zh == 7 {
			m.take(2)
		}
		var base []byte
		switch kind {
		case 1, 2, 3, 4:
		case repGTofsDelta:
			distance := m.uv(uint64(i))
			if distance == 0 || distance > uint64(i) {
				return nil, fmt.Errorf("unexpected OFS geometry")
			}
			base = repGTencodeOfs(nil, uint64(g.end-g.pieces[i-int(distance)].off))
		case repGTrefDelta:
			base = m.take(alg.Size())
		default:
			return nil, fmt.Errorf("unexpected Git type")
		}
		sz, parts := m.uv(1<<40), m.uv(1<<20)
		if m.err != nil || parts != 1 || part.size <= 0 || part.size > 64<<20 {
			return nil, fmt.Errorf("not a single verified part")
		}
		h := append(repGTencodeEntryHeader(nil, kind, int64(sz)), base...)
		headEnd := g.end + int64(len(h))
		if headEnd > bodyEnd || part.size > bodyEnd-headEnd {
			return nil, fmt.Errorf("unexpected Git stream extent")
		}
		g.pieces = append(g.pieces, ma844Piece{g.end, headEnd, headEnd + part.size, h, part})
		g.end = headEnd + part.size
		g.full += part.size
	}
	if m.err != nil || m.pos != len(mBytes) || g.end != bodyEnd {
		return nil, fmt.Errorf("unexpected end of Git table")
	}
	return g, nil
}
func (g *ma844Plan) sample(c *repCall, off, n int64) ([]byte, int, int64, error) {
	if c.ID != g.id || off < 0 || n <= 0 || off > g.end || n > g.end-off {
		return nil, 0, 0, fmt.Errorf("outside proven Git span")
	}
	dst := make([]byte, n)
	hi := off + n
	write := func(lo int64, p []byte) {
		a, b := max(lo, off), min(lo+int64(len(p)), hi)
		if a < b {
			copy(dst[a-off:b-off], p[a-lo:b-lo])
		}
	}
	write(0, g.hdr[:])
	count := 0
	var charged int64
	for i := sort.Search(len(g.pieces), func(i int) bool { return g.pieces[i].end > off }); i < len(g.pieces) && g.pieces[i].off < hi; i++ {
		p := g.pieces[i]
		write(p.off, p.hdr)
		if p.zoff >= hi || p.end <= off {
			continue
		}
		data, e := c.getExact(p.part.sha, p.part.size)
		if e != nil {
			return nil, 0, 0, e
		}
		write(p.zoff, data)
		count++
		charged += p.part.size
	}
	return dst, count, charged, nil
}
func TestMA844NativeProofOnlyGitSpanOracle(t *testing.T) {
	for _, name := range []string{"git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref", "git-h256-ofs", "git-h256-ref", "libarchive-h256-ofs", "libarchive-h256-ref"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("range.pack", data)
			m := l.man("range.pack")
			root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
			mustOK(t, e)
			dig := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("fixture did not use the native Git representation")
			}
			before := src.stats.LogicalBytes
			g, e := ma844Compile(c)
			mustOK(t, e)
			startup := src.stats.LogicalBytes - before
			rng := rand.New(rand.NewSource(30842))
			var requests, partReads int
			var charged int64
			for _, width := range []int64{1, 1024, 4096, 65536} {
				widthBytes := make([]int64, 0, 53)
				before := src.stats.LogicalBytes
				starts := []int64{0, 10, g.end - width, g.pieces[58].zoff - 1, g.pieces[58].end - 1}
				for range 48 {
					starts = append(starts, rng.Int63n(g.end-width+1))
				}
				for _, start := range starts {
					got, n, read, e := g.sample(c, start, width)
					mustOK(t, e)
					stock := l.read("range.pack", byteRange{start, start + width - 1})
					if !bytes.Equal(got, data[start:start+width]) || !bytes.Equal(stock, got) {
						t.Fatal("span disagreed with authority or archive")
					}
					requests++
					partReads += n
					charged += read
					widthBytes = append(widthBytes, read)
				}
				sort.Slice(widthBytes, func(i, j int) bool { return widthBytes[i] < widthBytes[j] })
				t.Logf("WINDOW %s n=%d width=%d verified_p50=%d verified_p95=%d source_bytes=%d", name, len(widthBytes), width, widthBytes[len(widthBytes)/2], widthBytes[(len(widthBytes)-1)*95/100], src.stats.LogicalBytes-before)
			}
			suffix := l.read("range.pack", byteRange{g.end - 4, int64(len(data)) - 1})
			if !bytes.Equal(suffix, data[g.end-4:]) {
				t.Fatal("stock suffix disagreed")
			}
			t.Logf("MA844 fixture=%s pack=%d rep=%x samples=%d exact_part_reads=%d exact_part_bytes=%d full_part_bytes=%d compile_source_bytes=%d suffix_existing_path=1", name, len(data), g.id, requests, partReads, charged, g.full, startup)
		})
	}
}
