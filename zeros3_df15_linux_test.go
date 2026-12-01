//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// DF15: joint deduplication and compression granularity. The meters below
// use the native record codec (DEFLATE level 6, packPriceLen's raw rule).

const df15Window = 32 << 10 // DEFLATE history: older bytes never shape a match

type df15Count struct{ n int }

func (c *df15Count) Write(p []byte) (int, error) { c.n += len(p); return len(p), nil }

// df15Ruled applies the native 1/16 rule to a compressed length.
func df15Ruled(n, c int) int {
	if c <= n-max(1, n/16) {
		return c
	}
	return n
}

// df15DictLen is the exact length of a DEFLATE stream for b primed with the
// last df15Window bytes of dict, before the native raw rule.
func df15DictLen(dict, b []byte) int {
	if len(dict) > df15Window {
		dict = dict[len(dict)-df15Window:]
	}
	var c df15Count
	w, err := flate.NewWriterDict(&c, packPriceLevel, dict)
	if err != nil {
		panic(err)
	}
	_, _ = w.Write(b)
	_ = w.Close()
	return c.n
}

// df15Gear is native CDC v1 generalized to target 1<<logT: min T/4, max 4T,
// masks T-1 then T/2-1. logT 16 reproduces findCDCBoundary exactly.
func df15Gear(raw []byte, logT uint) []int {
	t := 1 << logT
	lo, hi := t/4, 4*t
	ms, ml := uint64(t-1), uint64(t/2-1)
	var ends []int
	for at := 0; at < len(raw); {
		d := raw[at:min(len(raw), at+hi)]
		n := len(d)
		var h uint64
		for i := range d {
			h = (h << 1) + gearTable[d[i]]
			if i+1 < lo {
				continue
			}
			if m := ms; i+1 >= t && h&ml == 0 || i+1 < t && h&m == 0 {
				n = i + 1
				break
			}
		}
		at += n
		ends = append(ends, at)
	}
	return ends
}

func df15Spans(ends []int) [][2]int {
	out := make([][2]int, len(ends))
	at := 0
	for i, e := range ends {
		out[i] = [2]int{at, e}
		at = e
	}
	return out
}

// df15Objects loads named fixtures from dir.
func df15Objects(t *testing.T, dir string, names []string) []df0Object {
	t.Helper()
	var out []df0Object
	for i, n := range names {
		raw, err := os.ReadFile(filepath.Join(dir, n))
		mustOK(t, err)
		out = append(out, df0Object{key: "version/" + string(rune('a'+i)) + "-" + n, raw: raw})
	}
	return out
}

var df15Families = map[string][]string{
	"mdn-json": {"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"},
	"m4-tar":   {"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"},
	"busybox":  {"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"},
	"m4-gzip":  {"m4-1.4.18.tar.gz", "m4-1.4.19.tar.gz", "m4-1.4.20.tar.gz"},
}

// df15Decompose measures, for one object and one segmentation, where the
// compressed bytes go: one contiguous stream, per-fragment streams that keep
// the full preceding window, independent records and grouped records.
func df15Decompose(raw []byte, spans [][2]int) map[string]any {
	whole := xdDeflateLen(raw, packPriceLevel)
	empty := xdDeflateLen(nil, packPriceLevel)
	var indep, ctx, ctxRaw, rawRecs, small int
	for _, s := range spans {
		f := raw[s[0]:s[1]]
		r := int(packPriceLen(f))
		indep += r
		if r == len(f) {
			rawRecs++
		}
		c := df15DictLen(raw[max(0, s[0]-df15Window):s[0]], f)
		ctxRaw += c
		ctx += df15Ruled(len(f), c)
		if len(f) < 4<<10 {
			small++
		}
	}
	grouped := func(k int) int {
		n := 0
		for i := 0; i < len(spans); i += k {
			j := min(len(spans), i+k)
			n += int(packPriceLen(raw[spans[i][0]:spans[j-1][1]]))
		}
		return n
	}
	// A generous emulation of the pack dictionary: one trained 32 KiB
	// dictionary per 1 MiB of consecutive fragments, used by every fragment
	// that it improves, charging its two durable copies and records.
	var dict int
	for i := 0; i < len(spans); {
		j, size := i, 0
		for j < len(spans) && (j == i || size+spans[j][1]-spans[j][0] <= 1<<20) {
			size += spans[j][1] - spans[j][0]
			j++
		}
		var recs [][]byte
		step := max(1, (j-i)/packDictRecords)
		for k := i; k < j; k += step {
			recs = append(recs, raw[spans[k][0]:spans[k][1]])
		}
		d := trainPackDict(recs)
		part := 0
		for k := i; k < j; k++ {
			f := raw[spans[k][0]:spans[k][1]]
			r := int(packPriceLen(f))
			if d != nil {
				r = min(r, df15Ruled(len(f), df15DictLen(d, f)))
			}
			part += r
		}
		if d != nil {
			part += 2*len(d) + 4 + 2*packRecordBytes
		}
		dict += part
		i = j
	}
	return map[string]any{"bytes": len(raw), "fragments": len(spans), "small_fragments": small, "whole_stream": whole,
		"ctx_streams_raw": ctxRaw, "ctx_streams": ctx, "independent": indep, "raw_records": rawRecs,
		"stream_floor": len(spans) * empty, "pack_dict_emulation": dict, "group4": grouped(4), "group16": grouped(16),
		"record_metadata": len(spans) * packRecordBytes}
}

func TestDF15Decomposition(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR to the fetched DF12 fixtures")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox", "m4-gzip"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = []string{f}
	}
	for _, fam := range fams {
		objs := df15Objects(t, dir, df15Families[fam])
		for _, logT := range []uint{18, 16, 14, 12, 10} {
			for i, o := range objs[:1] {
				start := time.Now()
				row := df15Decompose(o.raw, df15Spans(df15Gear(o.raw, logT)))
				row["family"], row["object"], row["target_log"], row["ns"] = fam, i, logT, time.Since(start).Nanoseconds()
				df0Log(t, "DF15_DECOMPOSE", row)
			}
		}
		df15History(t, fam, objs)
	}
}

// df15History compares deduplicated records at several CDC scales with the
// native delta envelope and context-preserving literal variants of it.
func df15History(t *testing.T, fam string, objs []df0Object) {
	for _, logT := range []uint{18, 16, 14, 12, 10} {
		seen := make(map[[32]byte]bool)
		var uniq, uniqRec, uniqCtx, nUniq, refs, reused int
		for _, o := range objs {
			for _, s := range df15Spans(df15Gear(o.raw, logT)) {
				f := o.raw[s[0]:s[1]]
				refs++
				id := sha256.Sum256(f)
				if seen[id] {
					reused += len(f)
					continue
				}
				seen[id] = true
				nUniq++
				uniq += len(f)
				uniqRec += int(packPriceLen(f))
				uniqCtx += df15Ruled(len(f), df15DictLen(o.raw[max(0, s[0]-df15Window):s[0]], f))
			}
		}
		df0Log(t, "DF15_DEDUP", map[string]any{"family": fam, "target_log": logT, "unique_logical": uniq, "unique_records": nUniq,
			"references": refs, "reused_bytes": reused, "unique_payload": uniqRec, "unique_payload_ctx": uniqCtx,
			"record_metadata": nUniq * packRecordBytes})
	}
	for k := 1; k < len(objs); k++ {
		base, target := objs[k-1].raw, objs[k].raw
		start := time.Now()
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		mustOK(t, err)
		ops := xdFromDw(x.Match(target))
		blob, _, err := xdEncodeOps([]xdSrc{{data: base}}, ops, target, 128<<10)
		mustOK(t, err)
		row := map[string]any{"family": fam, "target": k, "xd": len(blob), "ops": len(ops), "encode_ns": time.Since(start).Nanoseconds()}
		for _, absorb := range []int{0, 64, 512, 4096} {
			for k, v := range df15CtxDelta(target, ops, absorb) {
				row[k+"_a"+strconv.Itoa(absorb)] = v
			}
		}
		df0Log(t, "DF15_DELTA", row)
	}
}

// df15CtxDelta prices the delta program with its literal runs compressed in
// the context of the reconstructed target. Copies shorter than absorb become
// literals. "frame" limits that context to the current 128 KiB frame, which
// keeps each frame independently decodable; "global" uses the full window.
func df15CtxDelta(target []byte, ops []xdOp, absorb int) map[string]int {
	const span = 128 << 10
	var merged []xdOp
	for _, o := range ops {
		if o.base >= 0 && o.n < int64(absorb) {
			o.base, o.lit = -1, target[o.tpos:o.tpos+o.n]
		}
		if n := len(merged); n > 0 && o.base < 0 && merged[n-1].base < 0 {
			p := &merged[n-1]
			p.n += o.n
			p.lit = target[p.tpos : p.tpos+p.n]
			continue
		}
		merged = append(merged, o)
	}
	var prog []byte
	var progLen, frame, global, runs, lit, frames int
	var spanAt, frameStart int64
	flush := func() {
		if len(prog) > 0 {
			progLen += min(len(prog), xdDeflateLen(prog, 6))
			frames++
		}
		prog = prog[:0]
	}
	for _, o := range merged {
		if o.base < 0 {
			for at := o.tpos; at < o.tpos+o.n; {
				end := min(o.tpos+o.n, at+span-(at-frameStart))
				l := target[at:end]
				runs++
				lit += len(l)
				prog = binary.AppendUvarint(append(prog, 0), uint64(len(l)))
				frame += df15Ruled(len(l), df15DictLen(target[max(frameStart, at-df15Window):at], l))
				global += df15Ruled(len(l), df15DictLen(target[max(0, at-df15Window):at], l))
				spanAt += end - at
				at = end
				if spanAt >= span {
					flush()
					frameStart, spanAt = end, 0
				}
			}
			continue
		}
		prog = binary.AppendUvarint(append(prog, 1, 0), uint64(o.off))
		prog = binary.AppendUvarint(prog, uint64(o.n))
		spanAt += o.n
		if spanAt >= span {
			flush()
			frameStart, spanAt = o.tpos+o.n, 0
		}
	}
	flush()
	return map[string]int{"prog": progLen, "lit_frame": frame, "lit_global": global, "runs": runs, "lit_bytes": lit, "frames": frames}
}

func TestDF15MemberBytes(t *testing.T) {
	n := df15MemberBytes()
	t.Logf("member bytes %d", n)
	if n < 34 || n > 40 {
		t.Fatalf("unexpected concat member size %d", n)
	}
}

func TestDF15GearMatchesNative(t *testing.T) {
	raw := make([]byte, 3<<20)
	for i := range raw {
		raw[i] = byte(df12Mix(uint64(i/3)) >> 7)
	}
	copy(raw[1<<20:], make([]byte, 600<<10)) // forced maximum cuts
	var native []int
	at := 0
	for at < len(raw) {
		at += findCDCBoundary(raw[at:], true)
		native = append(native, at)
	}
	if !slices.Equal(native, df15Gear(raw, 16)) {
		t.Fatal("generalized gear CDC differs from native CDC v1 at 64 KiB")
	}
}

// ---- Bounded exact segmentation oracle: catalog construction ----

// df15Structural returns format boundaries: JSON feature records, tar
// member headers, or nothing for other content.
func df15Structural(raw []byte) []int {
	var out []int
	if bytes.HasPrefix(raw, []byte("{")) {
		for at, k := 0, 0; ; at += k + 1 {
			k = bytes.Index(raw[at:], []byte(`{"__compat"`))
			if k < 0 {
				break
			}
			out = append(out, at+k)
		}
		return out
	}
	if len(raw) >= 512 && string(raw[257:262]) == "ustar" {
		for at := 0; at+512 <= len(raw); {
			h := raw[at : at+512]
			if h[0] == 0 {
				break
			}
			size, err := strconv.ParseInt(strings.TrimRight(strings.TrimSpace(string(h[124:136])), "\x00"), 8, 64)
			if err != nil {
				break
			}
			out = append(out, at)
			at += 512 + int((size+511)/512*512)
		}
	}
	return out
}

type df15Edge struct {
	Obj, A, B int
	C         int // content id
}

type df15Catalog struct {
	Name      string           `json:"name"`
	Lens      []int            `json:"lens"`
	Costs     []int            `json:"costs"`     // payload + record header + index entry
	Payload   []int            `json:"payload"`   // packPriceLen
	Logical   []int            `json:"logical"`   // content length
	Edges     [][4]int         `json:"edges"`     // obj, a, b, content
	Ref       int              `json:"ref"`       // root member bytes per used interval
	Baselines map[string][]int `json:"baselines"` // per-object end lists of reference segmentations
	Refs      map[string]int   `json:"reference_bytes"`
	content   map[[32]byte]int
	raws      [][]byte
}

func (c *df15Catalog) id(b []byte) int {
	h := sha256.Sum256(b)
	if i, ok := c.content[h]; ok {
		return i
	}
	i := len(c.Costs)
	c.content[h] = i
	p := int(packPriceLen(b))
	c.Payload = append(c.Payload, p)
	c.Costs = append(c.Costs, p+packRecordBytes)
	c.Logical = append(c.Logical, len(b))
	return i
}

// df15MemberBytes is the marginal root wire size of one more stored member
// of a typical record size.
func df15MemberBytes() int {
	wire := func(k int) int {
		o := &repObject{Kind: repKindConcat, Size: int64(k) * 20000}
		for i := range k {
			o.Members = append(o.Members, repMember{Role: repStored, SHA: sha256.Sum256([]byte{byte(i)}), Size: 20000})
		}
		w, err := o.marshal()
		if err != nil {
			panic(err)
		}
		return len(w)
	}
	return (wire(101) - wire(1)) / 100
}

// df15BuildCatalog registers candidate boundaries from native CDC at
// several scales, local landmarks, structure and verified delta matches
// against every other object, then registers coarse anchor-to-anchor
// intervals and short fine intervals with their actual record costs.
func df15BuildCatalog(name string, objs [][]byte, fineSpan, coarseMax int) *df15Catalog {
	c := &df15Catalog{Name: name, content: map[[32]byte]int{}, raws: objs, Baselines: map[string][]int{}, Refs: map[string]int{}}
	c.Ref = df15MemberBytes()
	fine := make([]map[int]bool, len(objs))
	anchor := make([]map[int]bool, len(objs))
	for j, raw := range objs {
		fine[j], anchor[j] = map[int]bool{0: true, len(raw): true}, map[int]bool{0: true, len(raw): true}
		c.Lens = append(c.Lens, len(raw))
		for _, l := range []uint{10, 12} {
			for _, e := range df15Gear(raw, l) {
				fine[j][e] = true
			}
		}
		for _, l := range []uint{14, 16} {
			for _, e := range df15Gear(raw, l) {
				anchor[j][e] = true
			}
		}
		for _, e := range df12ByteEnds(raw, 512) {
			fine[j][e] = true
		}
		last := -1 << 30
		for _, e := range df15Structural(raw) {
			fine[j][e] = true
			if e-last >= 4<<10 {
				anchor[j][e], last = true, e
			}
		}
	}
	for j := range objs {
		for k := range objs {
			if j == k {
				continue
			}
			x, err := dwDcoreBuildIndex([][]byte{objs[k]}, dwDcoreDefaultParams())
			if err != nil {
				panic(err)
			}
			for _, o := range xdFromDw(x.Match(objs[j])) {
				if o.base < 0 {
					continue
				}
				for _, e := range [][2]int{{j, int(o.tpos)}, {j, int(o.tpos + o.n)}, {k, int(o.off)}, {k, int(o.off + o.n)}} {
					fine[e[0]][e[1]] = true
					if o.n >= 512 {
						anchor[e[0]][e[1]] = true
					}
				}
			}
		}
	}
	for j, raw := range objs {
		for e := range anchor[j] {
			fine[j][e] = true
		}
		fs := slices.Sorted(maps.Keys(fine[j]))
		as := slices.Sorted(maps.Keys(anchor[j]))
		seen := map[[2]int]bool{}
		add := func(a, b int) {
			if a >= b || b-a > repDirectMax || seen[[2]int{a, b}] {
				return
			}
			seen[[2]int{a, b}] = true
			c.Edges = append(c.Edges, [4]int{j, a, b, c.id(raw[a:b])})
		}
		for i, a := range as {
			for _, b := range as[i+1:] {
				if b-a > coarseMax {
					break
				}
				add(a, b)
			}
		}
		for i, a := range fs {
			for k := i + 1; k < len(fs) && k <= i+6 && fs[k]-a <= fineSpan; k++ {
				add(a, fs[k])
			}
		}
		// Every registered reference segmentation is inside the catalog.
		for name, ends := range map[string][]int{"cdc10": df15Gear(raw, 10), "cdc12": df15Gear(raw, 12), "cdc14": df15Gear(raw, 14),
			"cdc16": df15Gear(raw, 16), "cdc18": df15Gear(raw, 18)} {
			at := 0
			for _, e := range ends {
				add(at, e)
				at = e
			}
			c.Baselines[name] = append(c.Baselines[name], len(ends))
			c.Baselines[name] = append(c.Baselines[name], ends...)
		}
		c.Refs["whole_stream"] += xdDeflateLen(raw, packPriceLevel)
		if j > 0 {
			blob, _, err := xdEncode([]xdSrc{{data: objs[j-1]}}, raw, 128<<10)
			if err == nil {
				c.Refs["xd_chain"] += len(blob)
			}
		} else {
			at := 0
			for _, e := range df15Gear(raw, 16) {
				c.Refs["xd_chain"] += int(packPriceLen(raw[at:e]))
				at = e
			}
		}
	}
	return c
}

// df15Window maps one window of the first object onto each later object by
// unique 48-byte anchors at its two ends. ok is false when no anchor maps.
func df15MapWindow(objs [][]byte, p, w int) ([][]byte, bool) {
	find := func(at int) ([]int, bool) {
		for try := 0; try < 64; try++ {
			q := at + try*997
			if q+48 > len(objs[0]) {
				return nil, false
			}
			a := objs[0][q : q+48]
			if bytes.Count(objs[0], a) != 1 {
				continue
			}
			pos := []int{q}
			for _, o := range objs[1:] {
				if bytes.Count(o, a) != 1 {
					pos = nil
					break
				}
				pos = append(pos, bytes.Index(o, a))
			}
			if pos != nil {
				return pos, true
			}
		}
		return nil, false
	}
	s, ok1 := find(p)
	e, ok2 := find(p + w)
	if !ok1 || !ok2 {
		return nil, false
	}
	var out [][]byte
	for j, o := range objs {
		if e[j] <= s[j] || e[j]-s[j] > 4*w {
			return nil, false
		}
		out = append(out, o[s[j]:e[j]])
	}
	return out, true
}

// df15TarMembers returns name -> contents of regular tar members.
func df15TarMembers(raw []byte) map[string][]byte {
	out := map[string][]byte{}
	r := tar.NewReader(bytes.NewReader(raw))
	for {
		h, err := r.Next()
		if err != nil {
			return out
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return out
		}
		name := h.Name[strings.IndexByte(h.Name, '/')+1:]
		out[name] = b
	}
}

// df15Instances registers the bounded oracle collections. Windows are
// deterministic offsets; member histories are the largest members of
// the M4 tars present in all three releases within the size band.
func df15Instances(t *testing.T, dir string, w int) map[string][][]byte {
	out := map[string][][]byte{}
	load := func(fam string) [][]byte {
		var r [][]byte
		for _, o := range df15Objects(t, dir, df15Families[fam]) {
			r = append(r, o.raw)
		}
		return r
	}
	for _, fam := range []string{"mdn-json", "busybox", "m4-gzip"} {
		objs := load(fam)
		for k, f := range []float64{0.2, 0.5, 0.8} {
			p := int(f * float64(len(objs[0])))
			if win, ok := df15MapWindow(objs, p, w); ok {
				out[fmt.Sprintf("%s-w%d", fam, k)] = win
			} else if fam != "mdn-json" {
				var same [][]byte
				for _, o := range objs {
					q := int(f * float64(len(o)))
					same = append(same, o[q:min(len(o), q+w)])
				}
				out[fmt.Sprintf("%s-u%d", fam, k)] = same
			}
		}
	}
	tars := load("m4-tar")
	var ms []map[string][]byte
	for _, raw := range tars {
		ms = append(ms, df15TarMembers(raw))
	}
	type cand struct {
		name string
		size int
	}
	var cands []cand
	for name, b := range ms[0] {
		if len(b) < w/4 || len(b) > 2*w {
			continue
		}
		if _, ok := ms[1][name]; !ok {
			continue
		}
		if _, ok := ms[2][name]; ok {
			cands = append(cands, cand{name, len(b)})
		}
	}
	slices.SortFunc(cands, func(a, b cand) int { return cmp.Or(b.size-a.size, strings.Compare(a.name, b.name)) })
	for _, c := range cands[:min(4, len(cands))] {
		out["m4-member-"+strings.ReplaceAll(c.name, "/", "_")] = [][]byte{ms[0][c.name], ms[1][c.name], ms[2][c.name]}
	}
	return out
}

func TestDF15Catalog(t *testing.T) {
	dir, outDir := os.Getenv("ZEROS3_DF15_DIR"), os.Getenv("ZEROS3_DF15_OUT")
	if dir == "" || outDir == "" {
		t.Skip("set ZEROS3_DF15_DIR and ZEROS3_DF15_OUT")
	}
	w := 256 << 10
	if v := os.Getenv("ZEROS3_DF15_WINDOW"); v != "" {
		w, _ = strconv.Atoi(v)
	}
	inst := df15Instances(t, dir, w)
	for _, name := range slices.Sorted(maps.Keys(inst)) {
		if f := os.Getenv("ZEROS3_DF15_ONLY"); f != "" && !strings.Contains(name, f) {
			continue
		}
		start := time.Now()
		c := df15BuildCatalog(name, inst[name], 64<<10, 256<<10)
		raw, err := json.Marshal(c)
		mustOK(t, err)
		mustOK(t, os.WriteFile(filepath.Join(outDir, name+".json"), raw, 0o644))
		var objs [][]byte = inst[name]
		for j, o := range objs {
			mustOK(t, os.WriteFile(filepath.Join(outDir, fmt.Sprintf("%s.%d.bin", name, j)), o, 0o644))
		}
		df0Log(t, "DF15_CATALOG", map[string]any{"name": name, "lens": c.Lens, "edges": len(c.Edges), "contents": len(c.Costs),
			"build_ns": time.Since(start).Nanoseconds(), "refs": c.Refs})
	}
}

// ---- Frontier C: delta frames that keep the compression context of the
// content they reuse. ----

// df15Merge turns copies shorter than absorb into literals and joins
// adjacent literals.
func df15Merge(target []byte, ops []xdOp, absorb int64) []xdOp {
	var out []xdOp
	for _, o := range ops {
		if o.base >= 0 && o.n < absorb {
			o.base, o.lit = -1, target[o.tpos:o.tpos+o.n]
		}
		if n := len(out); n > 0 && o.base < 0 && out[n-1].base < 0 {
			p := &out[n-1]
			p.n += o.n
			p.lit = target[p.tpos : p.tpos+p.n]
			continue
		}
		out = append(out, o)
	}
	return out
}

type df15FrameStat struct {
	Frames, Plain, Dict, Header int
}

// df15AlignedFrames encodes the xd program in frames of span target bytes.
// With dict, each frame's program is deflated with a window of the base
// aligned to the frame through its copies (projected from the last copy
// when it has none). The frame records the window offset (one uvarint).
func df15AlignedFrames(base, target []byte, ops []xdOp, span int64, dict int) df15FrameStat {
	return df15Frames(base, target, ops, span, 0, dict)
}

// df15Frames also closes a frame once its program reaches budget bytes
// (0: span only). Closing by program bytes prices a frame by what a range
// read inflates rather than by the target bytes it describes.
func df15Frames(base, target []byte, ops []xdOp, span int64, budget int, dict int) df15FrameStat {
	var st df15FrameStat
	var prog []byte
	var at, start int64
	shift := int64(0) // base offset minus target offset of the last copy
	var center, weight int64
	flush := func() {
		if len(prog) == 0 {
			return
		}
		st.Frames++
		p := min(len(prog), xdDeflateLen(prog, 6))
		st.Plain += p
		if dict > 0 {
			c := start + span/2 + shift
			if weight > 0 {
				c = center / weight
			}
			lo := max(0, min(int64(len(base))-int64(dict), c-int64(dict)/2))
			d := base[lo:min(int64(len(base)), lo+int64(dict))]
			st.Dict += min(p, df15DictLen(d, prog))
			st.Header += len(binary.AppendUvarint(nil, uint64(lo)))
		}
		prog, center, weight = prog[:0], 0, 0
	}
	for _, o := range ops {
		if o.base < 0 {
			for lit := o.lit; len(lit) > 0; {
				n := min(int64(len(lit)), span-(at-start))
				if budget > 0 {
					n = min(n, int64(max(1, budget-len(prog))))
				}
				prog = binary.AppendUvarint(append(prog, 0), uint64(n))
				prog = append(prog, lit[:n]...)
				lit, at = lit[n:], at+n
				if at-start >= span || budget > 0 && len(prog) >= budget {
					flush()
					start = at
				}
			}
			continue
		}
		prog = binary.AppendUvarint(append(prog, 1, 0), uint64(o.off))
		prog = binary.AppendUvarint(prog, uint64(o.n))
		shift = o.off - o.tpos
		center += (o.off + o.n/2) * o.n
		weight += o.n
		at += o.n
		if at-start >= span || budget > 0 && len(prog) >= budget {
			flush()
			start = at
		}
	}
	flush()
	return st
}

func TestDF15AlignedDelta(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox", "m4-gzip"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		objs := df15Objects(t, dir, df15Families[fam])
		for k := 1; k < len(objs); k++ {
			base, target := objs[k-1].raw, objs[k].raw
			x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
			mustOK(t, err)
			ops := xdFromDw(x.Match(target))
			blob, _, err := xdEncodeOps([]xdSrc{{data: base}}, ops, target, 128<<10)
			mustOK(t, err)
			row := map[string]any{"family": fam, "target": k, "xd": len(blob), "bytes": len(target)}
			for _, v := range []struct {
				name   string
				absorb int64
				span   int64
				dict   int
			}{{"xd128", 0, 128 << 10, 0}, {"dict128", 0, 128 << 10, 32 << 10}, {"dict32", 0, 32 << 10, 32 << 10},
				{"dict32_a64", 64, 32 << 10, 32 << 10}, {"dict16_a256", 256, 16 << 10, 32 << 10},
				{"patch16", 1 << 40, 16 << 10, 32 << 10}, {"patch8", 1 << 40, 8 << 10, 32 << 10}, {"xd512", 0, 512 << 10, 0}, {"xd32", 0, 32 << 10, 0}} {
				start := time.Now()
				st := df15AlignedFrames(base, target, df15Merge(target, ops, v.absorb), v.span, v.dict)
				size := st.Plain
				if v.dict > 0 {
					size = st.Dict + st.Header
				}
				row[v.name] = size
				row[v.name+"_frames"] = st.Frames
				row[v.name+"_ns"] = time.Since(start).Nanoseconds()
			}
			for _, budget := range []int{16 << 10, 32 << 10, 64 << 10, 128 << 10} {
				for _, maxSpan := range []int64{1 << 20, 4 << 20} {
					st := df15Frames(base, target, ops, maxSpan, budget, 0)
					name := fmt.Sprintf("prog%dk_max%dm", budget>>10, maxSpan>>20)
					row[name], row[name+"_frames"] = st.Plain, st.Frames
				}
			}
			st := df15Frames(base, target, ops, 1<<20, 64<<10, 32<<10)
			row["prog64k_max1m_dict"] = st.Dict + st.Header
			df0Log(t, "DF15_ALIGNED", row)
		}
	}
}

// df15SplitOps cuts ops at target offsets (literals split, copies split).
func df15SplitOps(ops []xdOp, cuts []int64) [][]xdOp {
	var out [][]xdOp
	var cur []xdOp
	k := 0
	for _, o := range ops {
		for k < len(cuts) && cuts[k] <= o.tpos {
			out, cur = append(out, cur), nil
			k++
		}
		for k < len(cuts) && cuts[k] < o.tpos+o.n {
			n := cuts[k] - o.tpos
			head := o
			head.n = n
			if o.base < 0 {
				head.lit = o.lit[:n]
				o.lit = o.lit[n:]
			} else {
				o.off += n
			}
			o.tpos, o.n = o.tpos+n, o.n-n
			cur = append(cur, head)
			out, cur = append(out, cur), nil
			k++
		}
		cur = append(cur, o)
	}
	return append(out, cur)
}

type df15FramePlan struct {
	Stored      int     // sum of frame payloads
	Frames      int     // frame count
	MeanInflate float64 // expected program bytes inflated by a uniform point read
	MaxProgram  int
}

// df15FrameDP chooses frame boundaries among cuts (every step target
// bytes) minimizing stored bytes + lambda * expected inflate bytes. Frames
// are independent DEFLATE streams, so both terms are exactly additive and
// the DP is exact within the candidate set and span limit.
func df15FrameDP(target []byte, ops []xdOp, step, maxSpan int64, lambda float64) df15FramePlan {
	size := int64(len(target))
	var cuts []int64
	for c := step; c < size; c += step {
		cuts = append(cuts, c)
	}
	pieces := df15SplitOps(ops, cuts) // piece i covers [i*step, (i+1)*step)
	n := len(pieces)
	type cell struct {
		cost    float64
		prev    int
		stored  int
		prog    int
		inflate float64
	}
	best := make([]cell, n+1)
	for i := range best {
		best[i].cost = 1e300
	}
	best[0].cost = 0
	maxK := int(maxSpan / step)
	for i := 0; i < n; i++ {
		if best[i].cost >= 1e300 {
			continue
		}
		var prog []byte
		for j := i + 1; j <= n && j-i <= maxK; j++ {
			prog = append(prog, df15Prog(pieces[j-1])...)
			stored := min(len(prog), xdDeflateLen(prog, 6))
			span := min(int64(j)*step, size) - int64(i)*step
			infl := float64(span) * float64(len(prog)) / float64(size)
			c := best[i].cost + float64(stored) + lambda*infl
			if c < best[j].cost {
				best[j] = cell{c, i, stored, len(prog), infl}
			}
		}
	}
	var p df15FramePlan
	for j := n; j > 0; j = best[j].prev {
		p.Stored += best[j].stored
		p.Frames++
		p.MeanInflate += best[j].inflate
		p.MaxProgram = max(p.MaxProgram, best[j].prog)
	}
	return p
}

// df15PlanOf evaluates a frame rule with the same metrics.
func df15PlanOf(target []byte, ops []xdOp, span int64, budget int) df15FramePlan {
	var p df15FramePlan
	size := float64(len(target))
	var cur []xdOp
	var at, start int64
	flush := func() {
		if len(cur) == 0 {
			return
		}
		prog := df15Prog(cur)
		p.Stored += min(len(prog), xdDeflateLen(prog, 6))
		p.Frames++
		p.MeanInflate += float64(at-start) * float64(len(prog)) / size
		p.MaxProgram = max(p.MaxProgram, len(prog))
		cur, start = nil, at
	}
	plen := 0
	for _, o := range ops {
		for o.n > 0 {
			n := o.n
			if o.base < 0 {
				n = min(n, span-(at-start))
				if budget > 0 {
					n = min(n, int64(max(1, budget-plen)))
				}
			}
			head := o
			head.n = n
			if o.base < 0 {
				head.lit, o.lit = o.lit[:n], o.lit[n:]
				plen += len(binary.AppendUvarint(nil, uint64(n))) + 1 + int(n)
			} else {
				o.off += n
				plen += 2 + len(binary.AppendUvarint(nil, uint64(head.off))) + len(binary.AppendUvarint(nil, uint64(n)))
			}
			o.tpos, o.n = o.tpos+n, o.n-n
			cur = append(cur, head)
			at += n
			if at-start >= span || budget > 0 && plen >= budget {
				flush()
				plen = 0
			}
		}
	}
	flush()
	return p
}

func TestDF15FramePlans(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		objs := df15Objects(t, dir, df15Families[fam])
		for k := 1; k < len(objs); k++ {
			base, target := objs[k-1].raw, objs[k].raw
			x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
			mustOK(t, err)
			ops := xdFromDw(x.Match(target))
			emit := func(rule string, p df15FramePlan, ns int64) {
				df0Log(t, "DF15_FRAMES", map[string]any{"family": fam, "target": k, "rule": rule, "stored": p.Stored, "frames": p.Frames,
					"mean_inflate": int(p.MeanInflate), "max_program": p.MaxProgram, "ns": ns})
			}
			for _, span := range []int64{32 << 10, 128 << 10, 512 << 10, 1 << 20, 4 << 20} {
				start := time.Now()
				emit(fmt.Sprintf("span%dk", span>>10), df15PlanOf(target, ops, span, 0), time.Since(start).Nanoseconds())
			}
			for _, b := range []int{16 << 10, 32 << 10, 64 << 10, 128 << 10} {
				start := time.Now()
				emit(fmt.Sprintf("program%dk", b>>10), df15PlanOf(target, ops, 4<<20, b), time.Since(start).Nanoseconds())
			}
			for _, lambda := range []float64{0, 0.25, 1, 4} {
				start := time.Now()
				emit(fmt.Sprintf("dp%g", lambda), df15FrameDP(target, ops, 32<<10, 1<<20, lambda), time.Since(start).Nanoseconds())
			}
		}
	}
}

// ---- Frontier D: a compact predictor of the cost of a boundary ----

// df15Cross returns, for every gap b, the bytes of a greedy 32 KiB-window
// LZ parse whose match lies at or after b but copies from before b: the
// context a record starting at b loses. One pass, O(n) time and memory.
func df15Cross(raw []byte) []int32 {
	diff := make([]int32, len(raw)+2)
	var head [1 << 16]int32
	for i := range head {
		head[i] = -1
	}
	h4 := func(i int) int { return int((binary.LittleEndian.Uint32(raw[i:]) * 2654435761) >> 16) }
	for i := 0; i+4 <= len(raw); {
		h := h4(i)
		c := int(head[h])
		head[h] = int32(i)
		n := 0
		if c >= 0 && i-c <= df15Window {
			for n < 258 && i+n < len(raw) && raw[c+n] == raw[i+n] {
				n++
			}
		}
		if n < 4 {
			i++
			continue
		}
		// The match loses its source for every gap b with c < b <= i.
		diff[c+1] += int32(n)
		diff[i+1] -= int32(n)
		for k := i + 1; k < i+n && k+4 <= len(raw); k++ {
			head[h4(k)] = int32(k)
		}
		i += n
	}
	out := make([]int32, len(raw)+1)
	var run int32
	for b := 0; b <= len(raw); b++ {
		run += diff[b]
		out[b] = run
	}
	return out
}

// df15Fit is least squares y = a*x + c.
func df15Fit(x, y []float64) (a, c float64) {
	var sx, sy, sxx, sxy float64
	for i := range x {
		sx, sy, sxx, sxy = sx+x[i], sy+y[i], sxx+x[i]*x[i], sxy+x[i]*y[i]
	}
	n := float64(len(x))
	a = (n*sxy - sx*sy) / (n*sxx - sx*sx)
	return a, (sy - a*sx) / n
}

func df15Rank(v []float64) []float64 {
	idx := make([]int, len(v))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int { return cmp.Compare(v[a], v[b]) })
	r := make([]float64, len(v))
	for k, i := range idx {
		r[i] = float64(k)
	}
	return r
}

func df15Corr(x, y []float64) float64 {
	var mx, my float64
	for i := range x {
		mx, my = mx+x[i], my+y[i]
	}
	mx, my = mx/float64(len(x)), my/float64(len(y))
	var sxy, sxx, syy float64
	for i := range x {
		sxy += (x[i] - mx) * (y[i] - my)
		sxx += (x[i] - mx) * (x[i] - mx)
		syy += (y[i] - my) * (y[i] - my)
	}
	return sxy / math.Sqrt(sxx*syy)
}

// df15Penalties returns, for each interior boundary of ends, the actual
// split penalty C(a,b)+C(b,c)-C(a,c) and the crossing mass at b.
func df15Penalties(raw []byte, ends []int, cross []int32) (truth, mass []float64) {
	spans := df15Spans(ends)
	cost := make([]int, len(spans))
	for i, s := range spans {
		cost[i] = int(packPriceLen(raw[s[0]:s[1]]))
	}
	for i := 0; i+1 < len(spans); i++ {
		joined := int(packPriceLen(raw[spans[i][0]:spans[i+1][1]]))
		truth = append(truth, float64(cost[i]+cost[i+1]-joined))
		mass = append(mass, float64(cross[spans[i][1]]))
	}
	return
}

// Snapped records may exceed the native maximum by T/4.
// df15Snap moves each CDC boundary at scale logT to a content-defined
// candidate from scale logT-3 within +-T/4 that minimizes score. With
// exact set, the choices are made jointly by a chain DP over actual record
// costs instead (exact within the candidate sets, since records are
// independent streams and so additive).
func df15Snap(raw []byte, logT uint, score func(int) float64, exact bool) []int {
	t := 1 << logT
	base := df15Gear(raw, logT)
	fine := df15Gear(raw, logT-3)
	var sets [][]int
	for _, b := range base[:len(base)-1] {
		var set []int
		lo := sort.SearchInts(fine, b-t/4)
		for _, f := range fine[lo:] {
			if f > b+t/4 {
				break
			}
			set = append(set, f)
		}
		if !slices.Contains(set, b) {
			set = append(set, b)
		}
		sets = append(sets, set)
	}
	sets = append(sets, []int{len(raw)})
	if !exact {
		out := make([]int, 0, len(sets))
		last := 0
		for _, set := range sets {
			best, bs := -1, math.Inf(1)
			for _, c := range set {
				if c <= last || c-last > 4*t+t/4 {
					continue
				}
				if s := score(c); s < bs || c == len(raw) {
					best, bs = c, s
				}
			}
			if best < 0 {
				best = min(len(raw), last+4*t) // forced cut, as native CDC
			}
			out = append(out, best)
			last = best
		}
		return out
	}
	type cell struct{ cost, prev int }
	prev := map[int]cell{0: {}}
	var layers []map[int]cell
	for _, set := range sets {
		cur := map[int]cell{}
		for _, c := range set {
			for p, pc := range prev {
				if p >= c || c-p > 4*t+t/4 {
					continue
				}
				v := pc.cost + int(packPriceLen(raw[p:c]))
				if old, ok := cur[c]; !ok || v < old.cost {
					cur[c] = cell{v, p}
				}
			}
		}
		if len(cur) == 0 {
			cur = prev // every candidate collided; skip this boundary
		}
		layers = append(layers, cur)
		prev = cur
	}
	out := []int{len(raw)}
	at := len(raw)
	for i := len(layers) - 1; i > 0; i-- {
		p := layers[i][at].prev
		if p == 0 {
			break
		}
		if _, ok := layers[i-1][p]; !ok {
			continue
		}
		out = append(out, p)
		at = p
	}
	slices.Reverse(out)
	return out
}

func df15Payload(raw []byte, ends []int) (n int) {
	for _, s := range df15Spans(ends) {
		n += int(packPriceLen(raw[s[0]:s[1]]))
	}
	return
}

func TestDF15ContextModel(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	type sample struct {
		fam        string
		logT       uint
		truth, mas []float64
	}
	var all []sample
	cross := map[string][]int32{}
	objs := map[string][]df0Object{}
	for _, fam := range []string{"mdn-json", "m4-tar", "busybox", "m4-gzip"} {
		objs[fam] = df15Objects(t, dir, df15Families[fam])
		start := time.Now()
		cross[fam] = df15Cross(objs[fam][0].raw)
		df0Log(t, "DF15_MODEL_BUILD", map[string]any{"family": fam, "bytes": len(objs[fam][0].raw), "ns": time.Since(start).Nanoseconds()})
		for _, logT := range []uint{12, 14, 16} {
			tr, m := df15Penalties(objs[fam][0].raw, df15Gear(objs[fam][0].raw, logT), cross[fam])
			all = append(all, sample{fam, logT, tr, m})
		}
	}
	// Fit on MDN at 16 KiB; every other cell is held out.
	var a, c float64
	for _, s := range all {
		if s.fam == "mdn-json" && s.logT == 14 {
			a, c = df15Fit(s.mas, s.truth)
		}
	}
	for _, s := range all {
		var mae, sum float64
		pred := make([]float64, len(s.mas))
		for i := range s.mas {
			pred[i] = a*s.mas[i] + c
			mae += math.Abs(pred[i] - s.truth[i])
			sum += s.truth[i]
		}
		row := map[string]any{"family": s.fam, "target_log": s.logT, "boundaries": len(s.truth), "slope": a, "intercept": c,
			"mean_truth": sum / float64(len(s.truth)), "mae": mae / float64(len(s.truth)), "train": s.fam == "mdn-json" && s.logT == 14}
		if len(s.truth) > 2 {
			if p, r := df15Corr(pred, s.truth), df15Corr(df15Rank(pred), df15Rank(s.truth)); !math.IsNaN(p) && !math.IsNaN(r) {
				row["pearson"], row["spearman"] = p, r
			}
		}
		df0Log(t, "DF15_MODEL", row)
	}
	// Boundary selection at matched record count: native, model-snapped,
	// actual-penalty snapped (exact chain DP), and the full-context bound.
	for _, fam := range []string{"mdn-json", "m4-tar", "busybox"} {
		raw := objs[fam][0].raw
		cr := cross[fam]
		for _, logT := range []uint{14, 16} {
			native := df15Gear(raw, logT)
			start := time.Now()
			model := df15Snap(raw, logT, func(b int) float64 { return float64(cr[b]) }, false)
			modelNS := time.Since(start).Nanoseconds()
			start = time.Now()
			exact := df15Snap(raw, logT, nil, true)
			exactNS := time.Since(start).Nanoseconds()
			ctx := 0
			for _, s := range df15Spans(native) {
				ctx += df15Ruled(s[1]-s[0], df15DictLen(raw[max(0, s[0]-df15Window):s[0]], raw[s[0]:s[1]]))
			}
			row := map[string]any{"family": fam, "target_log": logT, "native": df15Payload(raw, native), "native_records": len(native),
				"model": df15Payload(raw, model), "model_records": len(model), "model_ns": modelNS,
				"exact": df15Payload(raw, exact), "exact_records": len(exact), "exact_ns": exactNS, "context_bound": ctx}
			// Dedup across the history under each rule.
			for name, rule := range map[string]func([]byte) []int{
				"native": func(r []byte) []int { return df15Gear(r, logT) },
				"model": func(r []byte) []int {
					cx := df15Cross(r)
					return df15Snap(r, logT, func(b int) float64 { return float64(cx[b]) }, false)
				}} {
				seen := map[[32]byte]bool{}
				total := 0
				for _, o := range objs[fam] {
					for _, s := range df15Spans(rule(o.raw)) {
						id := sha256.Sum256(o.raw[s[0]:s[1]])
						if !seen[id] {
							seen[id] = true
							total += int(packPriceLen(o.raw[s[0]:s[1]])) + packRecordBytes
						}
					}
				}
				row["history_"+name] = total
			}
			df0Log(t, "DF15_SNAP", row)
		}
	}
}

// ---- Native lifecycle lanes ----

// df15FrameProgram sets the program-budget frame policy. It exists only in
// builds with DF15/framing.patch applied and -tags df15framing: the frozen
// confirmation rejected native retention of that rule.
var df15FrameProgram func(*AuthPolicy, int64)

func df15NeedFraming(t *testing.T) func(*AuthPolicy, int64) {
	t.Helper()
	if df15FrameProgram == nil {
		t.Skip("program-budget lanes need DF15/framing.patch and -tags df15framing")
	}
	return df15FrameProgram
}

// df15Merged joins consecutive native CDC chunks while a record stays at
// most limit bytes: the largest records a pack can compress.
func df15Merged(ends []int, limit int) []int {
	var out []int
	start := 0
	for i, e := range ends {
		if i+1 < len(ends) && ends[i+1]-start <= limit {
			continue
		}
		out = append(out, e)
		start = e
	}
	return out
}

// df15Leaves installs a flat concat of stored leaves at the given ends.
func df15Leaves(t *testing.T, ctx context.Context, l *authLab, family, lane string, objects []df0Object, ends func(int, []byte) []int) {
	t.Helper()
	start := fb13CPU()
	var candidates []*compiledAuthCandidate
	unique := map[[32]byte]int{}
	for i, o := range objects {
		var pieces []*df12Piece
		at := 0
		for _, e := range ends(i, o.raw) {
			pieces = append(pieces, df12Leaf(o.raw[at:e]))
			at = e
		}
		c, err := df12Candidate(l.man(o.key), o.raw, pieces)
		mustOK(t, err)
		candidates = append(candidates, c)
		for id, data := range c.records {
			unique[id] = len(data)
		}
	}
	logical := 0
	for _, n := range unique {
		logical += n
	}
	df0Log(t, "DF15_COMPILE", map[string]any{"family": family, "lane": lane, "cpu_ns": (fb13CPU() - start).Nanoseconds(),
		"unique_records": len(unique), "logical_record_bytes": logical})
	recs, stage, err := df9StageProve(ctx, l, candidates)
	mustOK(t, err)
	for _, rec := range recs {
		mustOK(t, l.s.authPublish(rec))
	}
	df0Log(t, "DF15_STAGE", map[string]any{"family": family, "lane": lane, "stage_ns": stage.StageCPU.Nanoseconds(), "proof_ns": stage.ProofCPU.Nanoseconds()})
}

func df15DeltaPolicy() OptimizePolicy {
	p := df3Policy("archive-joint-read")
	p.AuthPolicy.AllowRep, p.AuthPolicy.CodecReplay = false, false
	p.Canonical, p.Splice, p.Executables, p.SparseFiles = false, false, false, false
	return p
}

// df15Native runs each lane through DF8's lifecycle: visible, snapshot,
// pruned survivors, with signed whole and range reads.
func df15Native(t *testing.T, family string, objects []df0Object, lanes []string, segs map[string][][]int) {
	t.Helper()
	for _, lane := range lanes {
		t.Run(lane, func(t *testing.T) {
			mode := "custom-detached"
			var install func(context.Context, *authLab)
			optimize := func(p OptimizePolicy) func(context.Context, *authLab) {
				return func(_ context.Context, l *authLab) {
					df3OptimizeWithin(t, l, family, lane, "visible", p, 6*time.Minute)
				}
			}
			switch {
			case lane == "cdc":
				mode = "cdc"
			case lane == "delta":
				install = optimize(df15DeltaPolicy())
			case lane == "delta-span512":
				p := df15DeltaPolicy()
				p.AuthPolicy.FrameSpan = 512 << 10
				install = optimize(p)
			case lane == "delta-program64":
				p := df15DeltaPolicy()
				df15NeedFraming(t)(&p.AuthPolicy, 64<<10)
				install = optimize(p)
			case lane == "mixed":
				install = optimize(df3Policy("joint-read"))
			case lane == "mixed-program64":
				p := df3Policy("joint-read")
				df15NeedFraming(t)(&p.AuthPolicy, 64<<10)
				install = optimize(p)
			case lane == "coarse18":
				// Records above repDirectMax stay raw outside packs: an invalid compression lane, kept as evidence.
				install = func(ctx context.Context, l *authLab) {
					df15Leaves(t, ctx, l, family, lane, objects, func(_ int, raw []byte) []int { return df15Gear(raw, 18) })
				}
			case lane == "merge256":
				install = func(ctx context.Context, l *authLab) {
					df15Leaves(t, ctx, l, family, lane, objects, func(_ int, raw []byte) []int { return df15Merged(df15Gear(raw, 16), repDirectMax) })
				}
			case segs != nil && segs[lane] != nil:
				install = func(ctx context.Context, l *authLab) {
					df15Leaves(t, ctx, l, family, lane, objects, func(i int, _ []byte) []int { return segs[lane][i] })
				}
			default:
				t.Fatal("unexpected DF15 lane " + lane)
			}
			t.Setenv("ZEROS3_DF8_HEAP", "1")
			t.Setenv("ZEROS3_DF9_READ_TRACE", "1")
			if os.Getenv("ZEROS3_DF15_COLD") == "1" {
				t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
			}
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			stop, peak := make(chan struct{}), make(chan uint64, 1)
			go df4HeapPeak(stop, peak)
			defer func() {
				close(stop)
				df0Log(t, "DF15_PEAK", map[string]any{"family": family, "lane": lane, "heap_start": m.HeapAlloc, "heap_peak": <-peak})
			}()
			start := time.Now()
			df8NativeHistoryWithMode(t, family, lane, mode, objects, install)
			df0Log(t, "DF15_LANE", map[string]any{"family": family, "lane": lane, "elapsed_ns": time.Since(start).Nanoseconds()})
		})
	}
}

// TestDF15NativeDevelopment runs the development panel; ZEROS3_DF15_LANES
// and ZEROS3_DF15_FAMILY narrow it.
func TestDF15NativeDevelopment(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	lanes := []string{"cdc", "delta", "delta-span512", "delta-program64", "mixed", "mixed-program64", "merge256"}
	if v := os.Getenv("ZEROS3_DF15_LANES"); v != "" {
		lanes = strings.Split(v, ",")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox", "m4-gzip"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		t.Run(fam, func(t *testing.T) {
			df15Native(t, fam, df15Objects(t, dir, df15Families[fam]), lanes, nil)
		})
	}
}

// TestDF15RetentionGranularity bounds what referencing subranges of base
// records (instead of whole base bodies) could free once only the newest
// version survives: the base payload its copies touch at each granularity.
func TestDF15RetentionGranularity(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox", "m4-gzip"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		objs := df15Objects(t, dir, df15Families[fam])
		base, target := objs[len(objs)-2].raw, objs[len(objs)-1].raw
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		mustOK(t, err)
		ops := xdFromDw(x.Match(target))
		covered := make([]bool, len(base))
		copied := 0
		for _, o := range ops {
			if o.base >= 0 {
				copied += int(o.n)
				for i := o.off; i < o.off+o.n; i++ {
					covered[i] = true
				}
			}
		}
		row := map[string]any{"family": fam, "base_bytes": len(base), "copied_bytes": copied}
		n := 0
		for _, c := range covered {
			if c {
				n++
			}
		}
		row["base_bytes_referenced"] = n
		for _, logT := range []uint{12, 14, 16} {
			touched, all, payload, kept := 0, 0, 0, 0
			for _, s := range df15Spans(df15Gear(base, logT)) {
				p := int(packPriceLen(base[s[0]:s[1]]))
				all++
				payload += p
				if slices.Contains(covered[s[0]:s[1]], true) {
					touched++
					kept += p
				}
			}
			row[fmt.Sprintf("records_%d", logT)], row[fmt.Sprintf("touched_%d", logT)] = all, touched
			row[fmt.Sprintf("payload_%d", logT)], row[fmt.Sprintf("touched_payload_%d", logT)] = payload, kept
		}
		df0Log(t, "DF15_RETENTION", row)
	}
}

// TestDF15OracleNative places oracle and reference segmentations of each
// solved catalog instance natively, next to CDC and native delta.
func TestDF15OracleNative(t *testing.T) {
	dir, sols := os.Getenv("ZEROS3_DF15_CATALOGS"), os.Getenv("ZEROS3_DF15_SOLUTIONS")
	if dir == "" || sols == "" {
		t.Skip("set ZEROS3_DF15_CATALOGS and ZEROS3_DF15_SOLUTIONS")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	files, err := filepath.Glob(filepath.Join(sols, "*.sol.json"))
	mustOK(t, err)
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".sol.json")
		if only := os.Getenv("ZEROS3_DF15_ONLY"); only != "" && !strings.Contains(name, only) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(f)
			mustOK(t, err)
			var sol map[string][][]int
			mustOK(t, json.Unmarshal(raw, &sol))
			var objects []df0Object
			for j := 0; ; j++ {
				b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%s.%d.bin", name, j)))
				if err != nil {
					break
				}
				objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", j), raw: b})
			}
			segs := map[string][][]int{}
			lanes := []string{"cdc", "delta"}
			for _, k := range []string{"milp", "dp_alone", "dp_forward", "cdc16"} {
				if sol[k] != nil {
					segs["seg-"+k] = sol[k]
					lanes = append(lanes, "seg-"+k)
				}
			}
			df15Native(t, name, objects, lanes, segs)
		})
	}
}

var df15Confirm = []struct {
	family string
	names  []string
}{
	{"emoji-json", []string{"emoji-16.0.3.json", "emoji-17.0.0.json", "emoji-18.0.0.json"}},
	{"grep-tar", []string{"grep-3.9.tar", "grep-3.10.tar", "grep-3.11.tar"}},
	{"sqlite-so", []string{"libsqlite3-3.34.1.so", "libsqlite3-3.40.1.so", "libsqlite3-3.46.1.so"}},
	{"emoji-db", []string{"emoji-16.0.3.db", "emoji-17.0.0.db", "emoji-18.0.0.db"}},
	{"rfc-docs", []string{"rfc9110.txt", "rfc9111.txt", "rfc9112.txt", "rfc9113.txt", "rfc9114.txt"}},
	{"pythia-ckpt", []string{"pythia-14m-step141000.safetensors", "pythia-14m-step142000.safetensors", "pythia-14m-step143000.safetensors"}},
	{"grep-xz", []string{"grep-3.9.tar.xz", "grep-3.10.tar.xz", "grep-3.11.tar.xz"}},
}

// TestDF15Confirmation runs the frozen protocol (FROZEN.md) on one
// independently fetched acquisition.
func TestDF15Confirmation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF15_CONFIRM")
	if root == "" {
		t.Skip("set ZEROS3_DF15_CONFIRM to a verified fetch.py output")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	t.Setenv("ZEROS3_DF15_COLD", "1")
	lanes := []string{"cdc", "delta", "delta-span512", "delta-program64", "mixed", "mixed-program64", "merge256"}
	series := slices.Clone(df15Confirm)
	reverse := os.Getenv("ZEROS3_DF15_REVERSE") == "1"
	if reverse {
		slices.Reverse(series)
		slices.Reverse(lanes)
	}
	for _, panel := range series {
		if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" && !slices.Contains(strings.Split(f, ","), panel.family) {
			continue
		}
		t.Run(panel.family, func(t *testing.T) {
			objects := df12Inputs(t, root, panel.names)
			df15Native(t, panel.family, objects, lanes, nil)
		})
	}
}

// ---- Synthetic diagnostics: each isolates one mechanism for the oracle ----

func df15Text(r *rand.Rand, n int) []byte {
	words := strings.Fields("the of and storage record version boundary compress window segment chunk delta reuse pack index object region content stream byte history match literal frame value field support release")
	var b bytes.Buffer
	for b.Len() < n {
		b.WriteString(words[r.IntN(len(words))])
		if r.IntN(9) == 0 {
			fmt.Fprintf(&b, " %d", r.IntN(1000))
		}
		b.WriteByte(" \n,."[r.IntN(4)])
	}
	return b.Bytes()[:n]
}

func df15Random(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

func df15Synthetic() map[string][][]byte {
	r := rand.New(rand.NewPCG(15, 2026))
	out := map[string][][]byte{}
	text := df15Text(r, 192<<10)
	edited := slices.Concat(text[:70000], []byte("EDIT"), text[70010:])
	out["syn-compressible-edit"] = [][]byte{text, edited}
	islands := [][]byte{df15Random(r, 8<<10), df15Random(r, 8<<10), df15Random(r, 8<<10)}
	var objs [][]byte
	for k := range 3 {
		var o []byte
		for i := range 3 {
			o = append(o, df15Text(r, 24<<10)...)
			o = append(o, islands[(i+k)%3]...)
		}
		objs = append(objs, o)
	}
	out["syn-entropy-islands"] = objs
	rep := df15Text(r, 20<<10)
	a := slices.Concat(df15Text(r, 40<<10), rep, df15Text(r, 60<<10))
	b := slices.Concat(df15Text(r, 13<<10), rep, df15Text(r, 9<<10), rep[5000:], df15Text(r, 30<<10))
	out["syn-cross-boundary"] = [][]byte{a, b}
	v1 := slices.Clone(text)
	for range 50 {
		at := r.IntN(len(v1) - 200)
		if r.IntN(2) == 0 {
			v1 = slices.Insert(v1, at, df15Text(r, 1+r.IntN(100))...)
		} else {
			v1 = slices.Delete(v1, at, at+1+r.IntN(100))
		}
	}
	out["syn-insert-delete"] = [][]byte{text, v1}
	blocks := make([][]byte, 8)
	for i := range blocks {
		blocks[i] = text[i*(16<<10) : (i+1)*(16<<10)]
	}
	perm := r.Perm(8)
	var moved []byte
	for _, p := range perm {
		moved = append(moved, blocks[p]...)
	}
	out["syn-reordered"] = [][]byte{text[:128<<10], moved}
	part := slices.Clone(text[30000:150000])
	for i := 0; i < len(part); i += 2048 {
		part[i] ^= 0x20
	}
	out["syn-partial-shared"] = [][]byte{text, slices.Concat(df15Text(r, 20<<10), part)}
	pool := make([][]byte, 12)
	for i := range pool {
		pool[i] = df15Random(r, 32<<10)
	}
	objs = nil
	for range 6 {
		var o []byte
		for _, p := range r.Perm(12)[:6] {
			o = append(o, pool[p]...)
		}
		objs = append(objs, o)
	}
	out["syn-complementary"] = objs
	x, y, z := df15Text(r, 48<<10), df15Text(r, 48<<10), df15Text(r, 48<<10)
	out["syn-conflicting"] = [][]byte{slices.Concat(x, y), slices.Concat(y[:40<<10], z), slices.Concat(y[20<<10:], z[:30<<10], x[:10<<10])}
	out["syn-unrelated-random"] = [][]byte{df15Random(r, 128<<10), df15Random(r, 128<<10), df15Random(r, 128<<10)}
	per := make([]byte, 192<<10)
	for i := range per {
		per[i] = byte(i % 17)
	}
	out["syn-periodic"] = [][]byte{per, slices.Concat(per[:99999], []byte{1, 2, 250}, per[99999:])}
	return out
}

func TestDF15SyntheticCatalog(t *testing.T) {
	outDir := os.Getenv("ZEROS3_DF15_OUT")
	if outDir == "" {
		t.Skip("set ZEROS3_DF15_OUT")
	}
	inst := df15Synthetic()
	for _, name := range slices.Sorted(maps.Keys(inst)) {
		c := df15BuildCatalog(name, inst[name], 64<<10, 256<<10)
		raw, err := json.Marshal(c)
		mustOK(t, err)
		mustOK(t, os.WriteFile(filepath.Join(outDir, name+".json"), raw, 0o644))
		for j, o := range inst[name] {
			mustOK(t, os.WriteFile(filepath.Join(outDir, fmt.Sprintf("%s.%d.bin", name, j)), o, 0o644))
		}
		df0Log(t, "DF15_CATALOG", map[string]any{"name": name, "lens": c.Lens, "edges": len(c.Edges), "contents": len(c.Costs), "refs": c.Refs})
	}
}

// TestDF15Replan retires every version but the newest, then measures the
// survivor as retained and after the optimizer actively replans it.
func TestDF15Replan(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF15_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF15_DIR")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	fams := []string{"mdn-json", "m4-tar"}
	if f := os.Getenv("ZEROS3_DF15_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		objects := df15Objects(t, dir, df15Families[fam])
		for _, lane := range []string{"delta", "delta-program64"} {
			t.Run(fam+"/"+lane, func(t *testing.T) {
				p := df15DeltaPolicy()
				if lane == "delta-program64" {
					df15NeedFraming(t)(&p.AuthPolicy, 64<<10)
				}
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				mustOK(t, l.s.ensureFeature(agFeature))
				for _, o := range objects {
					l.put(o.key, o.raw)
				}
				df3OptimizeWithin(t, l, fam, lane, "visible", p, 6*time.Minute)
				ctx := t.Context()
				alloc := func(state string, cpu time.Duration) {
					l.offline(func() {})
					l.verifyOK("DF15 replan " + state)
					total, packs, _ := fb13Allocation(t, l.dir)
					rec, err := l.s.authLoad(sha256.Sum256(objects[len(objects)-1].raw))
					mustOK(t, err)
					form := "cdc"
					if rec != nil {
						form = authFormName(rec.Form)
					}
					df0Log(t, "DF15_REPLAN", map[string]any{"family": fam, "lane": lane, "state": state, "alloc": total, "packs": packs, "form": form, "cpu_ns": cpu.Nanoseconds()})
				}
				alloc("visible", 0)
				for _, o := range objects[:len(objects)-1] {
					mustOK(t, l.s.DeleteObject("b", o.key))
					delete(l.want, o.key)
				}
				l.offline(func() {
					_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
					mustOK(t, err)
				})
				_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
				mustOK(t, err)
				alloc("retained", 0)
				start := fb13CPU()
				df3OptimizeWithin(t, l, fam, lane, "replan", p, 6*time.Minute)
				alloc("replanned", fb13CPU()-start)
				l.exact("DF15 replanned survivor")
			})
		}
	}
}
