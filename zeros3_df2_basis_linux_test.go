//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

type df2Span struct{ lo, hi int }
type df2Reference struct {
	field    df2Span
	at, bits int
}

func df2References(p df2Packet) []df2Reference {
	if p.frame.Raw {
		return nil
	}
	var refs []df2Reference
	c := repWireReader{b: p.data}
	for left := p.frame.Header.NTokens; left > 0; {
		run := int(c.uv(uint64(left*2 + 1)))
		count := run >> 1
		if c.err != nil || count < 1 || count > left {
			panic("verified GF7 program has an invalid run")
		}
		left -= count
		if run&1 != 0 {
			c.uv(4095)
			start := c.pos
			at := int(c.uv(bitPatchMaxObject * 8))
			pos := c.pos
			bits := int(c.uv(4 << 20))
			refs = append(refs, df2Reference{df2Span{start, pos}, at, bits})
			for range count {
				c.uv(df2CorrectionMax)
			}
		} else {
			for range count {
				c.uv(1<<32 - 1)
			}
		}
	}
	if c.err != nil || c.pos != len(c.b) {
		panic("verified GF7 program has invalid fields")
	}
	return refs
}

// Repack only bytes addressed by the translated instructions. Offset rewriting
// preserves the bit phase of every source span. The ten-byte prefix and
// eight-byte trailer provide the envelope geometry the existing reader expects.
// All source token tables and result checksums remain exactly the same.
func df2CompactBasis(t *testing.T, base []byte, plan *deflateTranslatePlan, originals []df2Packet) ([]byte, []df2Packet, int, int) {
	t.Helper()
	var spans []df2Span
	references := make([][]df2Reference, len(originals))
	for i, p := range originals {
		references[i] = df2References(p)
		for _, r := range references[i] {
			spans = append(spans, df2Span{r.at / 8, (r.at + r.bits + 7) / 8})
		}
	}
	slices.SortFunc(spans, func(a, b df2Span) int { return a.lo - b.lo })
	merged := spans[:0]
	var lowerBound int
	for _, s := range spans {
		if len(merged) != 0 && merged[len(merged)-1].hi >= s.lo {
			merged[len(merged)-1].hi = max(s.hi, merged[len(merged)-1].hi)
		} else {
			merged = append(merged, s)
		}
	}
	for _, s := range merged {
		lowerBound += s.hi - s.lo
	}
	// Fill short gaps to reduce offsets and retain more adjacent bytes for
	// the native pack compressor, while preserving individual bit phases.
	spans = merged[:0]
	for _, s := range merged {
		if len(spans) != 0 && spans[len(spans)-1].hi+64 >= s.lo {
			spans[len(spans)-1].hi = max(s.hi, spans[len(spans)-1].hi)
		} else {
			spans = append(spans, s)
		}
	}
	compact := make([]byte, 10)
	offsets := make([]int, len(spans))
	for i, s := range spans {
		offsets[i] = len(compact) - 10
		compact = append(compact, base[plan.baseOffset+s.lo:plan.baseOffset+s.hi]...)
	}
	compact = append(compact, make([]byte, 8)...)
	packets := slices.Clone(originals)
	for i, p := range packets {
		if p.frame.Raw {
			continue
		}
		var out []byte
		last := 0
		for _, r := range references[i] {
			k := sort.Search(len(spans), func(j int) bool { return spans[j].hi > r.at/8 })
			if k >= len(spans) || spans[k].lo > r.at/8 || spans[k].hi < (r.at+r.bits+7)/8 {
				t.Fatal("compact basis lost an addressed span")
			}
			out = append(out, p.data[last:r.field.lo]...)
			out = binary.AppendUvarint(out, uint64(r.at+8*(offsets[k]-spans[k].lo)))
			last = r.field.hi
		}
		p.data = append(out, p.data[last:]...)
		load := func(off, n int) ([]byte, error) { return compact[10+off : 10+off+n], nil }
		got, err := translateReplayFrame(p.data, p.frame, plan.index.SourceTables, load, true)
		mustOK(t, err)
		if sha256.Sum256(got) != p.frame.Sum {
			t.Fatal("compact basis changed frame")
		}
		packets[i] = p
	}
	return compact, packets, lowerBound, len(spans)
}

func df2PublishVariant(t *testing.T, l *authLab, base, target df0Object, family string, compactSource, relative bool) {
	t.Helper()
	original, _, plan := df2Packets(t, base.raw, target.raw, "distance-corrected")
	index := plan.index
	selected := original
	var compact []byte
	var covered, regions int
	if compactSource {
		compact, selected, covered, regions = df2CompactBasis(t, base.raw, plan, original)
		if len(compact) >= len(base.raw) {
			compact = nil
			selected = original
		}
	}
	var parts [][]byte
	offset := plan.baseOffset
	if compact != nil {
		offset = 10
		index.BaseSize = len(compact)
		for cursor := 0; cursor < len(compact); cursor += 64 << 10 {
			parts = append(parts, compact[cursor:min(cursor+64<<10, len(compact))])
		}
	} else {
		for _, p := range gf1NativeParts(t, base.raw, l.man(base.key)) {
			parts = append(parts, p.payload)
		}
	}
	mode := byte(1)
	if relative {
		basis := base.raw
		if compact != nil {
			basis = compact
		}
		load := func(off, n int) ([]byte, error) { return basis[offset+off : offset+off+n], nil }
		alternative := slices.Clone(selected)
		var delta int64
		var rescued int
		valid := true
		for i, packet := range alternative {
			if packet.frame.Raw {
				continue
			}
			source := df2SourceTokens(t, packet, index.SourceTables, load)
			sparse, _, err := df2Corrections(packet.data, packet.frame.Header.NTokens, "relative", false, source)
			mustOK(t, err)
			sparse = append([]byte{1}, sparse...)
			dense := append([]byte{0}, packet.data...)
			if len(sparse) <= translateMaxFramePacket && packPriceLen(sparse) < packPriceLen(dense) {
				packet.data = sparse
			} else if len(dense) <= translateMaxFramePacket {
				packet.data = dense
			} else {
				valid = false
				break
			}
			delta += packPriceLen(packet.data) - packPriceLen(selected[i].data)
			got, err := translateReplayFrameMode(packet.data, packet.frame, index.SourceTables, load, translateRelativeMode)
			mustOK(t, err)
			if sha256.Sum256(got) != packet.frame.Sum {
				t.Fatal("relative correction changed compressed bytes")
			}
			alternative[i] = packet
		}
		if valid && compact == nil {
			var saved int64
			alternative, saved, rescued = df2LargeFrameAlternatives(t, base.raw, target.raw, alternative, index.SourceTables)
			delta -= saved
		}
		if valid && delta < 0 {
			mode, selected = translateRelativeMode, alternative
		}
		df0Log(t, "DF2RELATIVE", map[string]any{"family": family, "target": target.key, "mode": mode, "estimated_program_payload_change": delta, "oversized_frames_rescued": rescued})
	}
	b := l.s.newCASBatch()
	defer b.Abort()
	var members []repMember
	emit := func(data []byte) [32]byte {
		id, err := b.Add(data)
		mustOK(t, err)
		members = append(members, repMember{Role: repStored, SHA: id, Size: int64(len(data))})
		return id
	}
	index.Sources, index.SourceSizes = nil, nil
	for _, part := range parts {
		index.Sources = append(index.Sources, emit(part))
		index.SourceSizes = append(index.SourceSizes, len(part))
	}
	index.Frames = make([]translateFrame, 0, len(selected))
	for _, p := range selected {
		p.frame.Program = emit(p.data)
		index.Frames = append(index.Frames, p.frame)
	}
	wire, err := json.Marshal(index)
	mustOK(t, err)
	offsetWire := append(binary.LittleEndian.AppendUint32(nil, uint32(offset)), mode)
	rep := repObject{Kind: repKindDeflateTranslate, Recipe: append(offsetWire, xdDeflate(wire, packPriceLevel)...), Members: members, Size: int64(len(target.raw))}
	content, err := rep.marshal()
	mustOK(t, err)
	id, err := b.Add(content)
	mustOK(t, err)
	mustOK(t, b.Flush())
	sum := sha256.Sum256(target.raw)
	rec := &authRecord{SHA: sum, Size: int64(len(target.raw)), Gen: 1, Form: authFormRep, Root: &repRoot{Rep: id, ObjSHA: sum, ObjSize: int64(len(target.raw)), ManifestUUID: l.man(target.key).ManifestUUID}}
	_, _, err = l.s.authProve(rec, 8)
	mustOK(t, err)
	mustOK(t, l.s.authPublish(rec))
	if compactSource {
		df0Log(t, "DF2BASIS", map[string]any{"family": family, "target": target.key, "compacted": compact != nil, "source_bytes": len(base.raw), "compact_bytes": len(compact), "coverage_bytes": covered, "coalesced_regions": regions, "recipe_bytes": len(rep.Recipe)})
	}
}

func TestDF2CompactBasis(t *testing.T) {
	df44FlateSmallRecords(t) // DF44: the fixture's blocks translate only at compress/flate's small-record prices
	base := gf2GzipFixture(t, gf2TarFixture(t, false), 1, 65<<10, "old.tar")
	target := gf2GzipFixture(t, gf2TarFixture(t, true), 9, 83<<10, "new.tar")
	packets, _, plan := df2Packets(t, base, target, "distance-corrected")
	compact, rewritten, covered, _ := df2CompactBasis(t, base, plan, packets)
	if covered == 0 || len(compact) >= len(base) {
		t.Fatalf("fixture did not compact usable reference bytes: %d %d %d", covered, len(compact), len(base))
	}
	load := func(off, n int) ([]byte, error) { return compact[10+off : 10+off+n], nil }
	for j, p := range rewritten {
		got, err := translateReplayFrame(p.data, p.frame, plan.index.SourceTables, load, true)
		mustOK(t, err)
		want := gf7RawBlock(target[plan.index.HeaderLen:len(target)-8], p.frame.Start, p.frame.End)
		if !bytes.Equal(got, want) {
			t.Fatalf("frame %d differs", j)
		}
	}
}

func TestDF2CompactAuthorityEdges(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	df44FlateSmallRecords(t) // DF44: the fixture's blocks translate only at compress/flate's small-record prices
	payload := gf2TarFixture(t, false)
	baseRaw := gf2GzipFixture(t, payload, 1, 65<<10, "base.tar")
	buf := gf2GzipFixture(t, payload, 9, 83<<10, "target.tar")
	oldHeader, err := gzipHeaderLen(buf)
	mustOK(t, err)
	header := slices.Clone(buf[:10])
	// FEXTRA, FNAME, FCOMMENT and FHCRC, plus FTEXT.
	header[3] = 31
	header = binary.LittleEndian.AppendUint16(header, 7)
	header = append(header, 'D', 'F', 3, 0, 2, 5, 8)
	header = append(header, "archive.tar\x00comment\x00"...)
	header = binary.LittleEndian.AppendUint16(header, uint16(crc32.ChecksumIEEE(header)))
	targetRaw := append(header, buf[oldHeader:]...)
	original, err := gzip.NewReader(bytes.NewReader(targetRaw))
	mustOK(t, err)
	inflated, err := io.ReadAll(original)
	mustOK(t, err)
	mustOK(t, original.Close())
	if !bytes.Equal(inflated, payload) {
		t.Fatal("test member is not valid gzip")
	}
	for _, cut := range []int{9, len(header) - 1, len(targetRaw) - 1} {
		if _, _, err := gf2SplitGzip(targetRaw[:cut]); err == nil {
			t.Fatalf("accepted truncated source at %d", cut)
		}
	}
	base, target := df0Object{"base", baseRaw}, df0Object{"target", targetRaw}
	l := newAuthLab(t)
	l.put(base.key, base.raw)
	l.put(target.key, target.raw)
	mustOK(t, l.s.ensureFeature(agFeature))
	df2PublishVariant(t, l, base, target, "qualification", true, true)
	mustOK(t, l.s.DeleteObject("b", base.key))
	delete(l.want, base.key)
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	l.close()
	l.open()
	l.exact("compact authority reopen and GC")
	l.verifyOK("compact authority reopen and GC")
	got := gf2SignedReader(t, l)(target.key, 0, 0)
	if !bytes.Equal(got, target.raw) {
		t.Fatal("signed replay changed uncommon gzip bytes")
	}
	s := sha256.Sum256(target.raw)
	meta, err := l.s.authLoad(s)
	mustOK(t, err)
	wire, err := l.s.casRead(meta.Root.Rep)
	mustOK(t, err)
	rep, err := unmarshalRep(wire, repProdLimits)
	mustOK(t, err)
	plan, err := parseDeflateTranslate(rep.Recipe)
	mustOK(t, err)
	if plan.index.BaseSize >= len(base.raw) || plan.mode != translateRelativeMode {
		t.Fatal("fixture did not exercise compact basis and relative replay together")
	}
	if len(plan.index.Frames) < 2 || slices.IndexFunc(plan.index.Frames, func(f translateFrame) bool { return f.Start%8 != 0 }) < 0 {
		t.Fatal("fixture requires a non-byte-aligned frame boundary")
	}
	for _, isSource := range []bool{false, true} {
		_, _, err := plan.read(0, len(target.raw), len(rep.Recipe), func(id [32]byte) ([]byte, error) {
			if isSource && slices.Contains(plan.index.Sources, id) {
				return nil, io.ErrUnexpectedEOF
			}
			p, err := l.s.casRead(id)
			if !isSource && !slices.Contains(plan.index.Sources, id) && err == nil {
				p = slices.Clone(p)
				p[0] ^= 1
			}
			return p, err
		})
		if err == nil {
			t.Fatalf("accepted damaged component (missing source=%t)", isSource)
		}
	}
	var closure bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(s, &closure))
	peer := newAuthLab(t)
	mustOK(t, peer.s.ImportAuthorityClosure(&closure))
	peer.put(target.key, target.raw)
	peer.exact("compact authority transfer")
	peer.verifyOK("compact authority transfer")
	_, repair := fb16TestServer(t, peer, "df2-relative-repair", true, false)
	repair.Key = target.key
	victim := plan.index.Sources[0]
	reach, err := l.s.reachabilityScan(false, nil)
	mustOK(t, err)
	_, err = l.s.compactLive(reach.liveSet(), compactOptions{TargetBytes: 1 << 20, MinBytes: 1})
	mustOK(t, err)
	location, found := l.s.packLookup(victim)
	if !found {
		t.Fatal("compacted source was not packed")
	}
	pack := l.s.packSnap().packs[location.pack]
	to := tierCold
	if pack.tier == tierCold {
		to = tierHot
	}
	mustOK(t, l.s.movePack(pack.id, pack.tier, to))
	mustOK(t, l.s.reloadPacks())
	l.s.purgeReadCaches()
	l.exact("relative output after pack relocation")
	removeChunkAnyLayout(t, l.s, victim)
	l.close()
	l.open()
	verified, err := l.s.Verify(true)
	mustOK(t, err)
	if verified.OK() {
		t.Fatal("missing compact source passed deep verification")
	}
	mustOK(t, l.s.recoverAuthorityFromPeer("b", target.key, "", repair))
	l.close()
	l.open()
	l.exact("relative output after signed leaf repair")
	l.verifyOK("relative output after signed leaf repair")
}

func TestDF2RelativeAuthorityNegotiation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF0_INPUT")
	if root == "" {
		t.Skip("requires the pinned curl pair")
	}
	pair := df2Inputs(t, "curl", root, "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz")
	l := newAuthLab(t)
	base, target := pair[0], pair[1]
	l.put(base.key, base.raw)
	l.put(target.key, target.raw)
	mustOK(t, l.s.ensureFeature(agFeature))
	df2PublishVariant(t, l, base, target, "curl", false, true)
	if !slices.Contains(l.s.formatSnapshot().Features, deflateTranslateRelativeFeature) {
		t.Fatal("relative authority did not fence old implementations")
	}
	id := sha256.Sum256(target.raw)
	legacy := l.s.AuthorityCaps()
	legacy.Features = slices.DeleteFunc(legacy.Features, func(s string) bool { return s == deflateTranslateRelativeFeature })
	var transfer bytes.Buffer
	if err := l.s.ExportAuthorityClosureFor(id, legacy, nil, &transfer); !errors.Is(err, errAuthTransferUnsupported) || transfer.Len() != 0 {
		t.Fatalf("relative authority was offered as legacy-compatible: %v", err)
	}
	if old := os.Getenv("ZEROS3_DF2_LEGACY"); old != "" {
		l.close()
		out, stderr, status := runZeros3CLI(t, old, "verify", "-store", l.dir, "-deep")
		if status == 0 || !strings.Contains(out+stderr, deflateTranslateRelativeFeature) {
			t.Fatalf("prior GF7 reader did not refuse relative authority: %d %s %s", status, out, stderr)
		}
		l.open()
	}
	mustOK(t, l.s.ExportAuthorityClosure(id, &transfer))
	peer := newAuthLab(t)
	mustOK(t, peer.s.ImportAuthorityClosure(&transfer))
	peer.put(target.key, target.raw)
	got := gf2SignedReader(t, peer)(target.key, 0, 0)
	if !bytes.Equal(got, target.raw) {
		t.Fatal("relative authority transfer changed exact signed output")
	}
	peer.verifyOK("relative authority transfer")
	_, err := peer.s.AuthorityRevertAll()
	mustOK(t, err)
	if slices.Contains(peer.s.formatSnapshot().Features, deflateTranslateRelativeFeature) {
		t.Fatal("relative feature survived a full authority revert")
	}
}
