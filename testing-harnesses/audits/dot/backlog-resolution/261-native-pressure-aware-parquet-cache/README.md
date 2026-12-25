# Select compact Parquet derived recipes only under actual cache pressure

**Accepted independent native DF147 patch**, successor to held258, not dependent on any earlier accepted patch. Owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de/source de6605d6d733d87d1abbf3f839be305e9b36b86d. Final exact replay 8593fa615930952b31d688fb10ad1cc979539edc.

The complete validated parsed Parquet recipe remains authoritative. Compact the large ordinary segment directory into 144-byte core rows plus exact rare-layout sidecar only for a partial-first cache build of at least 1,024 rows, at most 25% optional spill, and an existing admission or capacity advantage. Read the existing cache budget under its mutex; if the wide charge would not fit the existing per-entry cap and the compact estimate does, or wide would need eviction while compact fits current spare capacity, compact is useful. Existing actual cache admission still controls insertion. If neither condition holds, preserve the ordinary wide root. No new cache limit, format, parser, validation, member identity or proof change. A whole-first cache remains wide; a broad read after a compact hit uses an ordinary request-local row array, not a second retained cache.

Eight real fixture recipes test all exact segment fields, actual complete and 64 random range bytes/statistics and small/explicit spill fallback. Two distinct actual native wide table representations are independently encoded and fully proved. Under an 8MiB real cache, both stock parsed costs exceed its existing 2MiB per-entry admission ceiling, while compact charges of 1,681,367 and 1,564,631 bytes are actually admitted. Native repeated reads retain the same derived pointer, cache accounting equals exact charged value, independent concurrent source handles read exact ranges, full read after partial matches source and leaves compact cached; whole-first and default 96MiB ample-headroom partial-first preserve the ordinary wide form. Actual native deep Verify, compiled identity and focused real cache race pass.

The compact directory reduces the two wide reference recipe charges 2,894,359→1,714,199 and 2,777,623→1,597,463 bytes. Held broad258 showed whole-after-compact has transient materialization overhead; the final automatic policy therefore selects only when existing admission or available cache bytes justify it. This is a real per-entry-cap admission/reuse proof on actual data; no claim of measured eviction improvement on a full default-size 96MiB naturally varied corpus. The spare-capacity branch is an advisory selection using the existing exact cost/budget; actual insertion and eviction are unchanged.

Reproduce with Go 1.27, exact owner+native.patch, pinned Arrow fixtures. Set ZEROS3_BACKLOG_245_ROOT/WIDE; run TestBacklogPQ258LayoutDirectory, TestBacklogPQ258NativeCache, TestDF45ProducerIdentity; focused race NativeCache. Held258 preserves the unqualified always-compact and partial-first-only comparisons. No cumulative integration.


## Independent native patch

```diff
--- a/zeros3.go
+++ b/zeros3.go
@@ -164,7 +164,7 @@
 //   164981    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
 //   167202    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
 //   170868    CLI dispatch, HTTP server/startup, and main
-//   191554    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
+//   191716    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -135530,7 +135530,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "ecfc94e9094844cd030ccf1f83e0eeaf2515e0a886655310ea1a65f3bc0bac1d"
 
 // END rgProducerSource
 
@@ -176378,7 +176378,8 @@
 	if si < 0 {
 		return nil, nil
 	}
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	cs := &d.cols[s.Col]
 	if cs.dictSeg == si {
 		return cs.dict, nil
@@ -176444,7 +176445,8 @@
 // Port source: zeros3-z3/parquetz3/decode.go
 // pagePrep reconstructs a page up to its compression: the levels and values the compressor replays.
 func (d *repPQdecoder) pagePrep(si int) (*repPQpageJob, error) {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	if d.activeCol != s.Col {
 		if d.activeCol >= 0 {
 			prev := &d.cols[d.activeCol]
@@ -176514,13 +176516,14 @@
 		}
 		d.stats.Pages++
 	}
-	return &repPQpageJob{s: s, rec: rec, levels: levels, values: values}, nil
+	return &repPQpageJob{pg: s.Page, hdr: s.Hdr, rec: rec, levels: levels, values: values}, nil
 }
 
 // repPQpageJob is a page whose values are known and whose compression is still to be replayed: the replay
 // is independent of every other page, so a read may run several at once.
 type repPQpageJob struct {
-	s      *repPQSeg
+	pg     *repPQPage
+	hdr    []byte
 	rec    repPQCompRec
 	levels []byte
 	values []byte
@@ -176538,8 +176541,8 @@
 
 // repPQpageFinish replays the page's compression and prepends its header.
 func repPQpageFinish(cp *repPQCompressor, j *repPQpageJob) ([]byte, error) {
-	s, rec, levels, values := j.s, j.rec, j.levels, j.values
-	pg := s.Page
+	rec, levels, values := j.rec, j.levels, j.values
+	pg := j.pg
 	var err error
 	var payload []byte
 	if pg.Type == repPQPageDataV2 {
@@ -176560,13 +176563,14 @@
 	if int64(len(payload)) != int64(pg.Comp) {
 		return nil, repPQrecipeErr("page payload is %d bytes, its header says %d", len(payload), pg.Comp)
 	}
-	return append(append(make([]byte, 0, len(s.Hdr)+len(payload)), s.Hdr...), payload...), nil
+	return append(append(make([]byte, 0, len(j.hdr)+len(payload)), j.hdr...), payload...), nil
 }
 
 // Port source: zeros3-z3/parquetz3/decode.go
 // seg rebuilds the bytes of one segment.
 func (d *repPQdecoder) seg(si int) ([]byte, error) {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	switch s.Kind {
 	case repPQSegFrame:
 		return s.Frame, nil
@@ -176659,13 +176663,22 @@
 	if off < 0 || n < 0 || off > rec.Size || n > rec.Size-off {
 		return repPQRangeStats{}, repPQrecipeErr("range [%d,+%d) outside the %d byte file", off, n, rec.Size)
 	}
+	if rec.compact != nil && n >= rec.Size/2 {
+		expanded := *rec
+		expanded.Segs = make([]repPQSeg, rec.segCount())
+		for i := range expanded.Segs {
+			expanded.Segs[i] = rec.compact.at(i)
+		}
+		expanded.compact = nil
+		rec = &expanded
+	}
 	d := repPQnewDecoder(rec, get, lim)
 	end := off + n
 	// first overlapping segment by binary search over the derived offsets
-	lo, hi := 0, len(rec.Segs)
+	lo, hi := 0, rec.segCount()
 	for lo < hi {
 		m := (lo + hi) / 2
-		if rec.Segs[m].Off+rec.Segs[m].Total <= off {
+		if rec.segEnd(m) <= off {
 			lo = m + 1
 		} else {
 			hi = m
@@ -176703,8 +176716,9 @@
 		}
 		return first
 	}
-	for si := lo; si < len(rec.Segs) && rec.Segs[si].Off < end; si++ {
-		s := &rec.Segs[si]
+	for si := lo; si < rec.segCount() && rec.segOff(si) < end; si++ {
+		var scratch repPQSeg
+		s := rec.segAt(si, &scratch)
 		if s.Total == 0 {
 			continue
 		}
@@ -177043,7 +177057,8 @@
 // rebuilt, and the compressed section is replayed from the last block starting at or before a (a range that
 // starts before the first checkpoint replays the whole page).
 func (d *repPQdecoder) zstdRange(si int, a, z int64, w io.Writer) error {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	j, err := d.pagePrep(si)
 	if err != nil {
 		return err
@@ -177162,7 +177177,8 @@
 
 // grow reads values until the dictionary holds entries entries or the stream position reaches upto, or it is whole.
 func (b *repPQdictBuild) grow(dec *repPQdecoder, entries int, upto uint64) error {
-	s := &dec.rec.Segs[b.seg]
+	var scratch repPQSeg
+	s := dec.rec.segAt(b.seg, &scratch)
 	whole := int(s.Page.NumValues)
 	if !b.seen {
 		cs := &dec.cols[s.Col]
@@ -177205,7 +177221,8 @@
 
 // segRange writes bytes [a, z) of a segment with a fragment directory, encoding only the fragments they touch.
 func (d *repPQdecoder) segRange(si int, a, z int64, w io.Writer) error {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	pg := s.Page
 	col := &d.rec.Cols[s.Col]
 	body, _, _ := repPQfragShape(s, col.Phys)
@@ -177271,7 +177288,8 @@
 
 // pageLevels rebuilds a data page's encoded definition levels (V1: with the length prefix).
 func (d *repPQdecoder) pageLevels(si int) ([]byte, error) {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	cs := &d.cols[s.Col]
 	col := &d.rec.Cols[s.Col]
 	if col.MaxDef == 0 {
@@ -177312,7 +177330,8 @@
 // bodyWindow returns body bytes [bs, be) of a segment's compressed body (fragment k). A PLAIN body is built from its
 // checkpoint; any other body is rebuilt whole once per read and sliced.
 func (d *repPQdecoder) bodyWindow(si, k int, bs, be int64) ([]byte, error) {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	if s.Ckpt == nil {
 		if d.fullSeg != si {
 			j, err := d.pagePrep(si)
@@ -177413,7 +177432,8 @@
 
 // dictBuild returns the column's dictionary builder for dictionary segment si (a predicted dictionary).
 func (d *repPQdecoder) dictBuild(si int) (*repPQdictBuild, error) {
-	s := &d.rec.Segs[si]
+	var scratch repPQSeg
+	s := d.rec.segAt(si, &scratch)
 	cs := &d.cols[s.Col]
 	if cs.build == nil || cs.build.seg != si {
 		if s.DictExplicit {
@@ -179500,10 +179520,138 @@
 	Size    int64
 	Cols    []repPQColRec
 	Segs    []repPQSeg
+	compact *repPQSegIndex // internal cache only; not serialized
 	Digests []repPQID
 	Ver     byte // the version byte it was parsed from (never serialized)
 }
 
+type repPQSegCore struct {
+	Frame, Hdr                                []byte
+	Page                                      *repPQPage
+	Len, Off, Total                           int64
+	VPos, LPos                                uint64
+	Member, Col, CompMember, Present, DictSeg int
+	Extra                                     uint32
+	Kind, Comp                                uint8
+	DictExplicit, Stream                      bool
+}
+type repPQSegExtra struct {
+	Lay   repPQlayout
+	Frags []uint32
+	Ckpt  []repPQckpt
+	ZCk   []repZSCheckpoint
+}
+type repPQSegIndex struct {
+	base  []repPQSegCore
+	extra []repPQSegExtra
+}
+
+func repPQSegHasExtra(s *repPQSeg) bool {
+	l := &s.Lay
+	return l.Delta != nil || l.LvlExpl || l.LvlHdrs != nil || l.LvlPad != nil || l.ValExpl || l.ValWidth || l.ValBW != 0 || l.ValHdrs != nil || l.ValPad != nil || l.RepExpl || l.RepHdrs != nil || l.RepPad != nil || s.Frags != nil || s.Ckpt != nil || s.ZCk != nil
+}
+func repPQCompactSegs(rec *repPQRecipe) *repPQSegIndex {
+	n := 0
+	for i := range rec.Segs {
+		if repPQSegHasExtra(&rec.Segs[i]) {
+			n++
+		}
+	}
+	x := &repPQSegIndex{base: make([]repPQSegCore, len(rec.Segs)), extra: make([]repPQSegExtra, 0, n)}
+	for i, s := range rec.Segs {
+		c := repPQSegCore{Frame: s.Frame, Hdr: s.Hdr, Page: s.Page, Len: s.Len, Off: s.Off, Total: s.Total, VPos: s.VPos, LPos: s.LPos, Member: s.Member, Col: s.Col, CompMember: s.CompMember, Present: s.Present, DictSeg: s.DictSeg, Kind: s.Kind, Comp: s.Comp, DictExplicit: s.DictExplicit, Stream: s.Stream}
+		if repPQSegHasExtra(&s) {
+			x.extra = append(x.extra, repPQSegExtra{s.Lay, s.Frags, s.Ckpt, s.ZCk})
+			c.Extra = uint32(len(x.extra))
+		}
+		x.base[i] = c
+	}
+	return x
+}
+func (x *repPQSegIndex) at(i int) repPQSeg {
+	c := x.base[i]
+	s := repPQSeg{Frame: c.Frame, Hdr: c.Hdr, Page: c.Page, Len: c.Len, Off: c.Off, Total: c.Total, VPos: c.VPos, LPos: c.LPos, Member: c.Member, Col: c.Col, CompMember: c.CompMember, Present: c.Present, DictSeg: c.DictSeg, Kind: c.Kind, Comp: c.Comp, DictExplicit: c.DictExplicit, Stream: c.Stream}
+	if c.Extra != 0 {
+		e := &x.extra[c.Extra-1]
+		s.Lay, s.Frags, s.Ckpt, s.ZCk = e.Lay, e.Frags, e.Ckpt, e.ZCk
+	}
+	return s
+}
+
+// segAt returns an existing immutable row or materializes a compact row in request-owned scratch.
+func (r *repPQRecipe) segAt(i int, scratch *repPQSeg) *repPQSeg {
+	if r.compact == nil {
+		return &r.Segs[i]
+	}
+	*scratch = r.compact.at(i)
+	return scratch
+}
+func (r *repPQRecipe) segCount() int {
+	if r.compact != nil {
+		return len(r.compact.base)
+	}
+	return len(r.Segs)
+}
+func (r *repPQRecipe) segOff(i int) int64 {
+	if r.compact != nil {
+		return r.compact.base[i].Off
+	}
+	return r.Segs[i].Off
+}
+func (r *repPQRecipe) segEnd(i int) int64 {
+	if r.compact != nil {
+		v := &r.compact.base[i]
+		return v.Off + v.Total
+	}
+	v := &r.Segs[i]
+	return v.Off + v.Total
+}
+
+// compactForCache changes only the retained, fully parsed internal reader state.
+// Keep small or spill-heavy recipes on their existing layout.
+func (r *repPQRecipe) compactUseful(cache *repReadCache, stock int64) bool {
+	if len(r.Segs) < 1024 {
+		return false
+	}
+	spill := 0
+	for i := range r.Segs {
+		if repPQSegHasExtra(&r.Segs[i]) {
+			spill++
+			if spill > len(r.Segs)/4 {
+				return false
+			}
+		}
+	}
+	projected := stock - repPQsegRetained*int64(len(r.Segs)) + 64 + 160*int64(len(r.Segs)) + 288*int64(spill)
+	cache.mu.Lock()
+	defer cache.mu.Unlock()
+	if projected > cache.max/4 {
+		return false
+	}
+	if stock > cache.max/4 {
+		return true
+	}
+	spare := cache.max - cache.cost
+	return stock > spare && projected <= spare
+}
+
+func (r *repPQRecipe) compactForCache() {
+	if len(r.Segs) < 1024 {
+		return
+	}
+	n := 0
+	for i := range r.Segs {
+		if repPQSegHasExtra(&r.Segs[i]) {
+			n++
+			if n > len(r.Segs)/4 {
+				return
+			}
+		}
+	}
+	r.compact = repPQCompactSegs(r)
+	r.Segs = nil
+}
+
 // Port source: zeros3-z3/parquetz3/recipe.go
 // Sizes breaks the serialized recipe head down by purpose (bytes).
 type repPQSizes struct {
@@ -181987,12 +182135,20 @@
 // (DF112 repDerivedOf; DF112+DF113 integration): the parse was about 22% of a warm 4 KiB read. The recipe is
 // immutable once parsed: decoders and Expand only read it, so concurrent readers share one value.
 func repSCparquetParsed(c *repCall) (*repPQRecipe, error) {
+	return repSCparquetParsedMode(c, false)
+}
+func repSCparquetParsedMode(c *repCall, partial bool) (*repPQRecipe, error) {
 	return repDerivedOf(c, func() (*repPQRecipe, int64, error) {
 		parsed, err := repSCparquetParse(c, false, 0, 0)
 		if err != nil {
 			return nil, 0, err
 		}
-		return parsed, parsed.retained(len(c.Rep.Recipe)), nil
+		stock := parsed.retained(len(c.Rep.Recipe))
+		if partial && c.env.Cache != nil && parsed.compactUseful(c.env.Cache, stock) {
+			parsed.compactForCache()
+			return parsed, parsed.retained(len(c.Rep.Recipe)), nil
+		}
+		return parsed, stock, nil
 	})
 }
 
@@ -182033,9 +182189,15 @@
 		c := &r.Cols[i]
 		t += repPQcolRetained + repPQnodeRetained*int64(len(c.V.nodes)+len(c.L.nodes)+len(c.Vm)+len(c.Lm))
 	}
-	for i := range r.Segs {
-		s := &r.Segs[i]
-		t += repPQsegRetained + 4*int64(len(s.Frags)) + 8*int64(len(s.Ckpt))
+	if r.compact != nil {
+		t += 64 + 160*int64(cap(r.compact.base)) + 288*int64(cap(r.compact.extra))
+	} else {
+		t += repPQsegRetained * int64(len(r.Segs))
+	}
+	for i := 0; i < r.segCount(); i++ {
+		var scratch repPQSeg
+		s := r.segAt(i, &scratch)
+		t += 4*int64(len(s.Frags)) + 8*int64(len(s.Ckpt))
 		if s.Page != nil {
 			t += repPQpageRetained
 		}
@@ -182090,7 +182252,7 @@
 	if c.env.Cache == nil && off >= 0 && n > 0 && off <= c.Rep.Size && n <= c.Rep.Size-off && (off != 0 || n != c.Rep.Size) {
 		rec, err = repSCparquetParse(c, true, off, off+n)
 	} else {
-		rec, err = repSCparquetParsed(c)
+		rec, err = repSCparquetParsedMode(c, off >= 0 && n > 0 && off <= c.Rep.Size && n <= c.Rep.Size-off && (off != 0 || n != c.Rep.Size))
 	}
 	if err != nil {
 		return repPQRangeStats{}, err
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 44b17ccee0fe37f629ede16c4cff71d75b7cf24961aab5d041e518f0a574ca83, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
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
ZW50aXR5LXVwZGF0ZS50eHRQSwECFAMUAAAACACve5ld1myHI/kQAACEMgAADAAAAAAAAAAAAAAA
gAHhCwAAbmF0aXZlLnBhdGNoUEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAAAAAAAAAAAA
AIABBB0AAHBhbmVsLmV4aXRQSwECFAMUAAAACACve5ldMKNhM1kMAADfagAACQAAAAAAAAAAAAAA
gAEwHQAAcGFuZWwudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAA8AAAAAAAAAAAAAAIAB
sCkAAHJhY2UtYnVpbGQuZXhpdFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAOAAAAAAAAAAAA
AACAAeEpAAByYWNlLWJ1aWxkLnR4dFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAPAAAAAAAA
AAAAAACAAQ8qAAByYWNlLXBhbmVsLmV4aXRQSwECFAMUAAAACACve5ldKXzMxcgAAABdAgAADgAA
AAAAAAAAAAAAgAFAKgAAcmFjZS1wYW5lbC50eHRQSwECFAMUAAAACACve5ldS0ZTs0EAAABBAAAA
CgAAAAAAAAAAAAAAgAE0KwAAcmVwbGF5LnR4dFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAO
AAAAAAAAAAAAAACAAZ0rAABzb3VyY2UtbWFwLnR4dFBLAQIUAxQAAAAIAK97mV1ShSjeAiAAAIpq
AAAfAAAAAAAAAAAAAACAAcsrAAB6ZXJvczNfYmFja2xvZ19pZGVudGl0eV90ZXN0LmdvUEsBAhQD
FAAAAAgAr3uZXR+dVh1tBQAAEhAAACIAAAAAAAAAAAAAAIABCkwAAHplcm9zM19iYWNrbG9nX3Bx
MjU4X2NhY2hlX3Rlc3QuZ29QSwECFAMUAAAACACve5ldGlYLLfAFAADJDwAAHAAAAAAAAAAAAAAA
gAG3UQAAemVyb3MzX2JhY2tsb2dfcHEyNThfdGVzdC5nb1BLAQIUAxQAAAAIAK97mV1+mQlSvgYA
ABsRAAAeAAAAAAAAAAAAAACAAeFXAAB6ZXJvczNfYmFja2xvZ19zZWFsMTk5X3Rlc3QuZ29QSwUG
AAAAABMAEwCoBAAA214AAAAA
```
