package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestDF2RelativeDistanceCodes(t *testing.T) {
	for code, first := range repDFdistBase {
		for extra := 0; extra < 1<<repDFdistExtr[code]; extra++ {
			tok := repDFMatch(266, 1, code, uint32(extra))
			if got := translateMatchAtDistance(tok, first+extra); got != tok {
				t.Fatalf("distance %d decoded as token %x, want %x", first+extra, got, tok)
			}
		}
	}
}

func TestDF2RelativeFrames(t *testing.T) {
	repDFinitFixed()
	source := []repDFToken{
		repDFMatch(257, 0, 0, 0), repDFMatch(257, 0, 0, 0),
		repDFLiteral('a'), repDFMatch(257, 0, 29, 8191), repDFMatch(257, 0, 0, 0),
	}
	target := []repDFToken{
		repDFMatch(257, 0, 29, 8191), repDFMatch(257, 0, 29, 8191),
		repDFLiteral('a'), repDFMatch(257, 0, 0, 0), repDFMatch(257, 0, 0, 0),
	}
	encode := func(tokens []repDFToken, phase int) ([]byte, int) {
		var out bytes.Buffer
		w := repDFNewStreamWriterAt(&out, int64(phase))
		mustOK(t, w.Begin(&repDFBlock{Final: true, Kind: repDFFixed}))
		for _, tok := range tokens {
			mustOK(t, w.Token(tok))
		}
		n := int(w.BitPos())
		mustOK(t, w.End())
		end := int(w.BitPos())
		mustOK(t, w.Finish(0, uint8((8-end%8)%8)))
		return out.Bytes(), n
	}
	base, end := encode(source, 0)
	for phase := range 8 {
		want, _ := encode(target, phase)
		var targetBits = phase + 3 + int(repDFfixedLitL[256])
		for _, tok := range target {
			targetBits += gf7TokenBits(tok, repDFfixedLitL, repDFfixedDstL)
		}
		f := translateFrame{Start: phase, End: targetBits, Header: repIRBlockMeta{Final: true, Kind: repDFFixed, NTokens: len(target)}}
		head := []byte{1, byte(2*len(target) + 1), 0, 3}
		head = binary.AppendUvarint(head, uint64(end-3))
		wire := append(bytes.Clone(head), 3, 0)
		wire = binary.AppendVarint(wire, 32767)
		wire = append(wire, 0, 0, 1)
		wire = binary.AppendVarint(wire, -65534)
		load := func(off, n int) ([]byte, error) { return base[off : off+n], nil }
		tables := []translateSourceBlock{{repDFfixedLitL, repDFfixedDstL}}
		got, err := translateReplayFrameMode(wire, f, tables, load, translateRelativeMode)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("relative mode changed fixed bits at phase %d", phase)
		}
		cases := [][]byte{
			append(bytes.Clone(head), 6),       // too many events
			append(bytes.Clone(head), 3, 3, 0), // gap leaves no room for the events
			append(bytes.Clone(head), 1, 0, 0), // correction to the same distance
			append(bytes.Clone(head), 1, 2, 1), // correction on a literal
			append(append(bytes.Clone(head), 1, 0), binary.AppendVarint(nil, 32768)...),
			append(bytes.Clone(wire), 0), // trailing payload
		}
		for k, invalid := range cases {
			if _, err := translateReplayFrameMode(invalid, f, tables, load, translateRelativeMode); err == nil {
				t.Fatalf("accepted malformed case %d", k)
			}
		}
		for n := range len(wire) {
			if _, err := translateReplayFrameMode(wire[:n], f, tables, load, translateRelativeMode); err == nil {
				t.Fatalf("accepted relative packet truncated at %d", n)
			}
		}
	}
}

func FuzzDF2RelativeFrame(f *testing.F) {
	f.Add([]byte{1, 11, 0, 0, 12, 1, 3, 6}, uint16(45))
	f.Add([]byte{0, 2, 32}, uint16(18))
	f.Add([]byte{1, 2, 32}, uint16(18))
	repDFinitFixed()
	f.Fuzz(func(t *testing.T, data []byte, width uint16) {
		if len(data) > 4096 {
			t.Skip()
		}
		end := int(width)%32768 + 4
		frame := translateFrame{Start: 3, End: end, Header: repIRBlockMeta{Final: true, Kind: repDFFixed, NTokens: 5}}
		tables := []translateSourceBlock{{repDFfixedLitL, repDFfixedDstL}}
		got, err := translateReplayFrameMode(data, frame, tables, func(off, n int) ([]byte, error) {
			if off < 0 || n < 1 || off+n > 256 {
				return nil, errDeflateTranslate
			}
			return make([]byte, n), nil
		}, translateRelativeMode)
		if err == nil && (len(got) != (end+7)/8 || got[0]&7 != 0) {
			t.Fatal("relative replay escaped fixed-bit geometry")
		}
	})
}
