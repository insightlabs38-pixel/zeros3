//go:build f38lab

// F38 structural probe (lab only, outside ordinary test discovery). For each object history in
// F38_MANIFEST (tsv: key, vi, vN, sha, size, path) it runs the engine's own structured encoders
// version by version against a cumulative component dictionary and prices what each version adds,
// and it runs exact lab prototypes for SQLite sub-page identity. Every prototype payload is
// verified by decoding it back (inflate with the same preset dictionary) before it is counted.
//
// F38PV   per version, engine structured encoder: kind, error, recipe bytes, components, new bytes
// F38SQ   per version, SQLite arms: P0 page CAS, P1 same-page delta, P2 similar-page delta, cell reuse
// F38PS   per family totals of the above
package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func f38Deflate(b, dict []byte) int {
	var buf bytes.Buffer
	var w *flate.Writer
	if dict != nil {
		w, _ = flate.NewWriterDict(&buf, packDeflateLevel, dict)
	} else {
		w, _ = flate.NewWriter(&buf, packDeflateLevel)
	}
	w.Write(b)
	w.Close()
	// exactness oracle: inflate back with the same dictionary
	var r io.ReadCloser
	if dict != nil {
		r = flate.NewReaderDict(bytes.NewReader(buf.Bytes()), dict)
	} else {
		r = flate.NewReader(bytes.NewReader(buf.Bytes()))
	}
	got, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(got, b) {
		panic("f38Deflate: round trip differs")
	}
	return buf.Len()
}

// stored cost of a payload as the pack would keep it: raw or deflate, whichever is smaller
// f38Dump, when F38_DUMP names a file, receives every new component's raw bytes in
// first-seen order, so the novel stream can be priced by a solid coder (coder loss vs identity loss).
var (
	f38Dump     *os.File
	f38DumpLens []int
)

func f38Stored(b []byte) int { return min(len(b), f38Deflate(b, nil)) }

type f38ProbeRow struct {
	key  string
	vi   int
	path string
}

func f38ProbeRows(t *testing.T) map[string][]f38ProbeRow {
	raw, err := os.ReadFile(os.Getenv("F38_MANIFEST"))
	mustOK(t, err)
	out := map[string][]f38ProbeRow{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(l, "\t")
		vi, _ := strconv.Atoi(f[1])
		out[f[0]] = append(out[f[0]], f38ProbeRow{f[0], vi, f[5]})
	}
	for k := range out {
		slices.SortStableFunc(out[k], func(a, b f38ProbeRow) int { return a.vi - b.vi })
	}
	return out
}

func TestF38Probe(t *testing.T) {
	if os.Getenv("F38_MANIFEST") == "" {
		t.Skip("set F38_MANIFEST")
	}
	rows := f38ProbeRows(t)
	if p := os.Getenv("F38_DUMP"); p != "" {
		f, err := os.Create(p)
		mustOK(t, err)
		f38Dump = f
		defer func() {
			f.Close()
			f38Dump = nil
			var sb strings.Builder
			for _, n := range f38DumpLens {
				fmt.Fprintf(&sb, "%d\n", n)
			}
			mustOK(t, os.WriteFile(p+".len", []byte(sb.String()), 0o644))
		}()
	}
	keys := slices.Sorted(func(y func(string) bool) {
		for k := range rows {
			if !y(k) {
				return
			}
		}
	})
	for _, key := range keys {
		dict := map[[32]byte]int{} // id -> stored bytes
		var prev []byte
		var tot struct{ logical, newStored, recipe int64 }
		sq := newF38SQ()
		for _, r := range rows[key] {
			b, err := os.ReadFile(r.path)
			mustOK(t, err)
			if bytes.Equal(b, prev) {
				continue
			}
			prev = b
			tot.logical += int64(len(b))
			src := bytes.NewReader(b)
			k, ok := repCandidate(src, int64(len(b)))
			var (
				recipe, comps, newComps int
				newRaw, newStored       int64
				extra                   string
			)
			t0 := time.Now()
			putc := func(id [32]byte, data []byte) {
				comps++
				if _, ok := dict[id]; ok {
					return
				}
				s := f38Stored(data)
				dict[id] = s
				newComps++
				newRaw += int64(len(data))
				newStored += int64(s)
				if f38Dump != nil {
					f38Dump.Write(data)
					f38DumpLens = append(f38DumpLens, len(data))
				}
			}
			switch {
			case !ok:
				err = fmt.Errorf("no candidate")
			case k == repKindParquet:
				lim := repStructuredParquetLimits()
				lim.Hard = true
				var rec []byte
				var st repPQStats
				var sz repPQSizes
				rec, sz, st, err = repPQEncode(src, int64(len(b)), repPQOptions{Limits: lim, Target: 4 << 10}, func(_ string, id repPQID, data []byte) error {
					putc(id, data)
					return nil
				})
				recipe = len(rec)
				why := []string{}
				for w, n := range st.OpaqueWhy {
					why = append(why, fmt.Sprintf("%s:%d", strings.ReplaceAll(w, " ", "_"), n))
				}
				extra = fmt.Sprintf("logical_chunks=%d\topaque_chunks=%d\topaque_bytes=%d\twhy=%s\tpages=%d\tcomp=%v\tdict_pred=%d\tdict_expl=%d\tlayout_std=%d\tframes=%d\theaders=%d\tlayout=%d", st.LogicalChunks, st.OpaqueChunks, st.OpaqueBytes, strings.Join(why, ","), st.Pages, st.CompPages, st.DictPredicted, st.DictExplicit, st.LayoutStd, sz.Frames, sz.Headers, sz.Layout)
			case k == repKindSST:
				lim := repStructuredSSTLimits()
				lim.Hard = true
				var rec []byte
				var st repSSStats
				var sz repSSSizes
				rec, sz, st, err = repSSEncode(src, int64(len(b)), repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: 4 << 10, Max: 64 << 10}, Limits: lim}, func(_ string, id repSSID, data []byte) error {
					putc(id, data)
					return nil
				})
				recipe = len(rec)
				extra = fmt.Sprintf("blocks=%d\texplicit=%d\tcomp=%v\tpred=%v\trecords=%d\tgroups=%d\trestart=%d\tsnappy=%d\tzstd=%d\tlz4=%d\texpl=%d\ttrailers=%d\tdecoded=%d", st.Blocks, st.ExplicitBlocks, st.CompBlocks, st.PredBlocks, st.Records, st.Groups, st.RestartInterval, sz.Snappy, sz.Zstd, sz.LZ4, sz.Explicit, sz.Trailers, st.DecodedBytes)
			case k == repKindSQLite:
				var head []byte
				head, _, err = sqliteEncode(src, int64(len(b)), func(id [32]byte, data []byte, node bool) error {
					putc(id, data)
					return nil
				})
				recipe = len(head)
				if err == nil {
					extra = sq.version(t, b)
				}
			default:
				err = fmt.Errorf("kind %d not probed", k)
			}
			el := time.Since(t0)
			es := "ok"
			if err != nil {
				es = strings.ReplaceAll(err.Error(), "\t", " ")
			}
			tot.newStored += newStored
			tot.recipe += int64(recipe)
			fmt.Printf("F38PV\t%s\tv%d\tsize=%d\tkind=%d\terr=%s\tms=%.1f\trecipe=%d\tcomps=%d\tnew=%d\tnew_raw=%d\tnew_stored=%d\t%s\n", key, r.vi, len(b), k, es, float64(el.Microseconds())/1000, recipe, comps, newComps, newRaw, newStored, extra)
		}
		fmt.Printf("F38PS\t%s\tlogical=%d\tcomponents_stored=%d\trecipes=%d\t%s\n", key, tot.logical, tot.newStored, tot.recipe, sq.total())
	}
}

// ---- SQLite sub-page identity prototypes --------------------------------------------

type f38Page struct {
	ver, pgno int
	data      []byte
	depth     int // delta chain depth of this page as stored by the P1/P2 arms (0 = full)
}

type f38SQ struct {
	n                         int
	pages                     map[[32]byte]bool  // P0 dictionary of page bodies
	cells                     map[[32]byte]bool  // cell dictionary (all versions so far)
	prevPages                 [][]byte           // previous version pages
	feat                      map[uint64][]int32 // sampled feature -> page refs (P2 index)
	pool                      [][]byte           // all distinct pages ever seen (P2 bases), by ref
	depth1, depth2            map[[32]byte]int
	p0, p1, p2, cellNew  int64
	changed, changedBytes     int64
	cellReuse, cellTotal      int64
	p2same, p2other, p2none   int64
	maxDepth1, maxDepth2      int
	candEval                  int64
	p0ms, p1ms, p2ms          float64
}

func newF38SQ() *f38SQ {
	return &f38SQ{pages: map[[32]byte]bool{}, cells: map[[32]byte]bool{}, feat: map[uint64][]int32{}, depth1: map[[32]byte]int{}, depth2: map[[32]byte]int{}}
}

const f38MaxDepth = 4 // hop bound: a page whose base chain would exceed it is stored whole

// sampled content-defined features: 32-byte windows anchored where a gear hash hits 1/64, at most 16
func f38Features(p []byte) []uint64 {
	var out []uint64
	var h uint64
	for i := range p {
		h = (h << 1) + uint64(p[i])*0x9E3779B97F4A7C15
		if i >= 32 && h&63 == 0 {
			x := sha256.Sum256(p[i-32 : i])
			out = append(out, binary.LittleEndian.Uint64(x[:]))
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) > 16 { // keep the 16 smallest: a min-hash style sample
		out = out[:16]
	}
	return out
}

// SQLite b-tree cells of one page (exact parse per the file format; nil when not a b-tree page)
func f38Cells(p []byte, first bool, usable int) [][]byte {
	off := 0
	if first {
		off = 100
	}
	if len(p) < off+8 {
		return nil
	}
	typ := p[off]
	hdr := 8
	switch typ {
	case 2, 5:
		hdr = 12
	case 10, 13:
	default:
		return nil
	}
	n := int(binary.BigEndian.Uint16(p[off+3:]))
	if off+hdr+2*n > len(p) {
		return nil
	}
	var out [][]byte
	for i := 0; i < n; i++ {
		c := int(binary.BigEndian.Uint16(p[off+hdr+2*i:]))
		if c <= 0 || c >= len(p) {
			return nil
		}
		ln, ok := f38CellLen(p[c:], typ, usable)
		if !ok || c+ln > len(p) {
			return nil
		}
		out = append(out, p[c:c+ln])
	}
	return out
}

func f38Varint(b []byte) (uint64, int) {
	var v uint64
	for i := 0; i < 9 && i < len(b); i++ {
		if i == 8 {
			return v<<8 | uint64(b[i]), 9
		}
		v = v<<7 | uint64(b[i]&0x7f)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

func f38CellLen(c []byte, typ byte, U int) (int, bool) {
	pos := 0
	if typ == 2 || typ == 5 {
		pos = 4
	}
	if typ == 5 { // table interior: child pgno + rowid varint
		_, n := f38Varint(c[pos:])
		return pos + n, n > 0
	}
	P, n := f38Varint(c[pos:])
	if n == 0 {
		return 0, false
	}
	pos += n
	if typ == 13 {
		_, n = f38Varint(c[pos:])
		if n == 0 {
			return 0, false
		}
		pos += n
	}
	var X int
	if typ == 13 {
		X = U - 35
	} else {
		X = (U-12)*64/255 - 23
	}
	M := (U-12)*32/255 - 23
	local := int(P)
	if int(P) > X {
		K := M + (int(P)-M)%(U-4)
		if K <= X {
			local = K
		} else {
			local = M
		}
		return pos + local + 4, true
	}
	return pos + local, true
}

func (s *f38SQ) version(t *testing.T, b []byte) string {
	ps, err := sqlitePageSize(b[:100])
	mustOK(t, err)
	usable := ps - int(b[20])
	np := len(b) / ps
	var p0, p1, p2, chg, chgB, creuse, ctot, cnew int64
	cur := make([][]byte, np)
	newFeat := map[uint64][]int32{}
	t0 := time.Now()
	for i := 0; i < np; i++ {
		pg := b[i*ps : (i+1)*ps]
		cur[i] = pg
		body := pg
		if i > 0 && pg[0] == 0 {
			body = pg[4:]
		}
		id := sha256.Sum256(body)
		if s.pages[id] {
			continue
		}
		full := int64(f38Stored(body))
		p0 += full
		chg++
		chgB += int64(len(body))
		// cell identity (diagnostic upper bound on cell-level CAS)
		for _, c := range f38Cells(pg, i == 0, usable) {
			ctot += int64(len(c))
			ci := sha256.Sum256(c)
			if s.cells[ci] {
				creuse += int64(len(c))
			} else {
				cnew += int64(len(c))
				s.cells[ci] = true
			}
		}
		// P1: same page number in the previous version as preset dictionary
		c1 := full
		d1 := 0
		if i < len(s.prevPages) {
			base := s.prevPages[i]
			bd := s.depth1[sha256.Sum256(base)]
			if bd < f38MaxDepth {
				if x := int64(f38Deflate(pg, base)) + 6; x < c1 {
					c1, d1 = x, bd+1
				}
			}
		}
		s.depth1[sha256.Sum256(pg)] = d1
		s.maxDepth1 = max(s.maxDepth1, d1)
		p1 += c1
		// P2: best of {same page number, most-similar earlier page by sampled features}
		c2 := c1
		d2, how := d1, 0
		if d1 > 0 {
			how = 1
		}
		fs := f38Features(pg)
		cnt := map[int32]int{}
		for _, f := range fs {
			for _, r := range s.feat[f] {
				cnt[r]++
			}
		}
		best, bc := int32(-1), 0
		for r, c := range cnt {
			if c > bc || (c == bc && r > best) {
				best, bc = r, c
			}
		}
		if best >= 0 && bc >= 2 {
			base := s.pool[best]
			if !(i < len(s.prevPages) && bytes.Equal(base, s.prevPages[i])) {
				s.candEval++
				bd := s.depth2[sha256.Sum256(base)]
				if bd < f38MaxDepth {
					if x := int64(f38Deflate(pg, base)) + 8; x < c2 {
						c2, d2, how = x, bd+1, 2
					}
				}
			}
		}
		switch how {
		case 0:
			s.p2none++
		case 1:
			s.p2same++
		case 2:
			s.p2other++
		}
		s.depth2[sha256.Sum256(pg)] = d2
		s.maxDepth2 = max(s.maxDepth2, d2)
		p2 += c2
		ref := int32(len(s.pool))
		s.pool = append(s.pool, pg)
		for _, f := range fs {
			newFeat[f] = append(newFeat[f], ref)
		}
		s.pages[id] = true
	}
	for f, rs := range newFeat {
		s.feat[f] = append(s.feat[f], rs...)
		if len(s.feat[f]) > 8 { // bounded posting list: newest 8 (no quadratic all-pairs)
			s.feat[f] = s.feat[f][len(s.feat[f])-8:]
		}
	}
	el := float64(time.Since(t0).Microseconds()) / 1000
	s.prevPages = cur
	s.n++
	s.p0 += p0
	s.p1 += p1
	s.p2 += p2
	s.changed += chg
	s.changedBytes += chgB
	s.cellReuse += creuse
	s.cellTotal += ctot
	s.cellNew += cnew
	s.p2ms += el
	return fmt.Sprintf("pages=%d\tpage_size=%d\tchanged=%d\tP0=%d\tP1=%d\tP2=%d\tcell_bytes=%d\tcell_reused=%d\tms_arms=%.1f", np, ps, chg, p0, p1, p2, ctot, creuse, el)
}

func (s *f38SQ) total() string {
	if s.n == 0 {
		return ""
	}
	return fmt.Sprintf("SQ\tchanged_pages=%d\tchanged_bytes=%d\tP0=%d\tP1=%d\tP2=%d\tdepth1=%d\tdepth2=%d\tp2_same=%d\tp2_other=%d\tp2_none=%d\tcand_eval=%d\tcell_bytes=%d\tcell_reused=%d\tcell_new=%d\tarms_ms=%.0f",
		s.changed, s.changedBytes, s.p0, s.p1, s.p2, s.maxDepth1, s.maxDepth2, s.p2same, s.p2other, s.p2none, s.candEval, s.cellTotal, s.cellReuse, s.cellNew, s.p2ms)
}

// TestF38Construct runs the production construction path (repConstructMem, with its proof) on each
// version of F38_MANIFEST and prints the error, if any: it shows whether a structured candidate
// is even offered to the planner.
func TestF38Construct(t *testing.T) {
	if os.Getenv("F38_MANIFEST") == "" {
		t.Skip("set F38_MANIFEST")
	}
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for key, rs := range f38ProbeRows(t) {
		for _, r := range rs {
			b, err := os.ReadFile(r.path)
			mustOK(t, err)
			_, err = s.PutObject("b", key, b, "application/octet-stream", nil)
			mustOK(t, err)
			_, m, err := s.HeadObject("b", key)
			mustOK(t, err)
			mem := map[[32]byte][]byte{}
			t0 := time.Now()
			root, _, err := s.repConstructMem(m, nil, nil, 0, true, mem)
			var memB int64
			for _, d := range mem {
				memB += int64(len(d))
			}
			es := "ok"
			if err != nil {
				es = err.Error()
			}
			fmt.Printf("F38CON\t%s\tv%d\tok=%v\tms=%.0f\tmem=%d\tmem_bytes=%d\terr=%s\n", key, r.vi, root != nil, float64(time.Since(t0).Milliseconds()), len(mem), memB, es)
		}
	}
}
