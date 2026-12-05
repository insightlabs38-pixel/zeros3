//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

// A large DEFLATE block can be directly translated if its *program* fits the
// reader's cap. Sparse corrections sometimes fit where dense varints cannot.
// If neither can fit, keep the split raw frames and their individual hashes.
func df2LargeFrameAlternatives(t *testing.T, base, target []byte, packets []df2Packet, tables []translateSourceBlock) ([]df2Packet, int64, int) {
	t.Helper()
	var possible bool
	for _, p := range packets {
		possible = possible || p.frame.Raw && len(p.data) == translateMaxFramePacket
	}
	if !possible {
		return packets, 0, 0
	}
	baseHeader, source, err := gf2SplitGzip(base)
	mustOK(t, err)
	targetHeader, stream, err := gf2SplitGzip(target)
	mustOK(t, err)
	basis := base[baseHeader : len(base)-8]
	body := target[targetHeader : len(target)-8]
	load := func(off, n int) ([]byte, error) { return basis[off : off+n], nil }
	const mask = (1 << 14) - 1
	catalog := gf7CatalogOf(source, mask)
	var out []df2Packet
	var saving int64
	var rescued int
	cursor := 0
	for _, b := range stream.Blocks {
		lo, hi := int(b.StartBit), int(b.EndBit)
		begin := cursor
		var before int64
		for cursor < len(packets) && packets[cursor].frame.Start < hi {
			before += packPriceLen(packets[cursor].data) + packRecordBytes
			cursor++
		}
		ordinary := packets[begin:cursor]
		if len(ordinary) > 1 && hi-lo <= translateMaxFrameBits && b.Kind != repDFStored && len(b.Tokens) > 0 {
			original, _ := gf7CompileBlock(b, catalog, source, mask)
			meta := repIRBlockMeta{Final: b.Final, Kind: b.Kind, NTokens: len(b.Tokens),
				HLIT: b.HLIT, HDIST: b.HDIST, HCLEN: b.HCLEN, CLLens: b.CLLens, CLSyms: b.CLSyms}
			want := gf7RawBlock(body, lo, hi)
			frame := translateFrame{Start: lo, End: hi, Header: meta, Sum: sha256.Sum256(want)}
			src := df2SourceTokens(t, df2Packet{original, frame}, tables, load)
			encoded, _, err := df2Corrections(original, len(b.Tokens), "relative", false, src)
			mustOK(t, err)
			encoded = append([]byte{1}, encoded...)
			after := packPriceLen(encoded) + packRecordBytes + int64(len(repIRencodeBlockMeta(nil, &meta, 0))+32)
			if len(encoded) <= translateMaxFramePacket && after < before {
				got, err := translateReplayFrameMode(encoded, frame, tables, load, translateRelativeMode)
				mustOK(t, err)
				if !bytes.Equal(got, want) {
					t.Fatal("sparse oversized-block candidate changed compressed bits")
				}
				out = append(out, df2Packet{encoded, frame})
				saving += before - after
				rescued++
				continue
			}
		}
		out = append(out, ordinary...)
	}
	if cursor != len(packets) {
		t.Fatal("oversized-frame admission did not visit all packets")
	}
	return out, saving, rescued
}

func TestDF2LargeLegalFrame(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	data := genRandomBytes(741, 300<<10)
	member := func(seed uint32) []byte {
		var raw bytes.Buffer
		raw.Write([]byte{0x1f, 0x8b, 8, 0})
		raw.Write(binary.LittleEndian.AppendUint32(nil, seed))
		raw.Write([]byte{0, 255})
		writer := repDFNewStreamWriterAt(&raw, 0)
		mustOK(t, writer.Begin(&repDFBlock{Final: true, Kind: repDFFixed}))
		for _, b := range data {
			mustOK(t, writer.Token(repDFLiteral(b)))
		}
		mustOK(t, writer.End())
		mustOK(t, writer.Finish(0, uint8((8-writer.BitPos()%8)%8)))
		result := binary.LittleEndian.AppendUint32(raw.Bytes(), crc32.ChecksumIEEE(data))
		return binary.LittleEndian.AppendUint32(result, uint32(len(data)))
	}
	base, target := df0Object{"base", member(1)}, df0Object{"target", member(2)}
	packets, _, _ := df2Packets(t, base.raw, target.raw, "distance-corrected")
	if len(packets) != 2 || !packets[0].frame.Raw || len(packets[0].data) != translateMaxFramePacket {
		t.Fatal("dense fallback did not split the large block")
	}
	l := newAuthLab(t)
	l.put(base.key, base.raw)
	l.put(target.key, target.raw)
	mustOK(t, l.s.ensureFeature(agFeature))
	df2PublishVariant(t, l, base, target, "oversized", false, true)
	sum := sha256.Sum256(target.raw)
	rec, err := l.s.authLoad(sum)
	mustOK(t, err)
	wire, err := l.s.casRead(rec.Root.Rep)
	mustOK(t, err)
	rep, err := unmarshalRep(wire, repProdLimits)
	mustOK(t, err)
	plan, err := parseDeflateTranslate(rep.Recipe)
	mustOK(t, err)
	if plan.mode != translateRelativeMode || len(plan.index.Frames) != 1 || plan.index.Frames[0].Raw {
		t.Fatal("relative candidate failed to recover a large valid compressed block")
	}
	l.verifyOK("large sparse block")
	l.exact("large sparse block")
}
