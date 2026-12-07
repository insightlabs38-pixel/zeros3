package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"testing"
)

type lr214Layout struct{ contiguous, ordinal bool }

func lr214Encode(t *testing.T, p *deflateTranslatePlan, lane lr214Layout) []byte {
	t.Helper()
	m := p.index
	m.Frames = nil
	if lane.ordinal {
		m.Sources = nil
		m.SourceSizes = nil
	}
	head, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	var flag byte
	if lane.contiguous {
		flag |= 1
	}
	if lane.ordinal {
		flag |= 2
	}
	dst := []byte{flag}
	dst = binary.AppendUvarint(dst, uint64(len(head)))
	dst = append(dst, head...)
	dst = binary.AppendUvarint(dst, uint64(len(p.index.Sources)))
	dst = binary.AppendUvarint(dst, uint64(len(p.index.Frames)))
	for _, f := range p.index.Frames {
		if !lane.contiguous {
			dst = binary.AppendUvarint(dst, uint64(f.Start))
		}
		n := uint64(f.End-f.Start) << 1
		if f.Raw {
			n |= 1
		}
		dst = binary.AppendUvarint(dst, n)
		if !lane.ordinal {
			dst = append(dst, f.Program[:]...)
		}
		// Preserve the explicit output SHA, including for raw programs.
		dst = append(dst, f.Sum[:]...)
		if !f.Raw {
			h, e := json.Marshal(f.Header)
			if e != nil {
				t.Fatal(e)
			}
			dst = binary.AppendUvarint(dst, uint64(len(h)))
			dst = append(dst, h...)
		}
	}
	return dst
}
func lr214Decode(w []byte, members []repMember) (translateIndex, error) {
	var m translateIndex
	e := fmt.Errorf("bad LR214 index")
	if len(w) == 0 || w[0] > 3 {
		return m, e
	}
	flags := w[0]
	w = w[1:]
	get := func(max uint64) (int, bool) {
		n, k := binary.Uvarint(w)
		if k <= 0 || n > max {
			return 0, false
		}
		w = w[k:]
		return int(n), true
	}
	take := func(n int) []byte {
		if n < 1 || n > len(w) {
			return nil
		}
		b := w[:n]
		w = w[n:]
		return b
	}
	n, ok := get(1 << 22)
	if !ok || json.Unmarshal(take(n), &m) != nil {
		return m, e
	}
	if len(m.Frames) != 0 || m.DeflateLen < 1 || m.DeflateLen > bitPatchMaxObject {
		return m, e
	}
	ns, ok := get(bitPatchMaxSourceRecords)
	if !ok || ns == 0 {
		return m, e
	}
	nf, ok := get(4096)
	if !ok || nf == 0 || len(members) != ns+nf {
		return m, e
	}
	if flags&2 != 0 {
		if len(m.Sources) != 0 || len(m.SourceSizes) != 0 {
			return m, e
		}
		for _, r := range members[:ns] {
			if r.Role != repStored || r.Size < 1 || r.Size > repDirectMax {
				return m, e
			}
			m.Sources = append(m.Sources, r.SHA)
			m.SourceSizes = append(m.SourceSizes, int(r.Size))
		}
	} else if len(m.Sources) != ns || len(m.SourceSizes) != ns {
		return m, e
	}
	last := 0
	for i := 0; i < nf; i++ {
		start := last
		if flags&1 == 0 {
			v, ok := get(uint64(m.DeflateLen * 8))
			if !ok {
				return m, e
			}
			start = v
		}
		n, ok := get(2*translateMaxFrameBits + 1)
		if !ok || n>>1 < 1 || start != last || n>>1 > m.DeflateLen*8-start {
			return m, e
		}
		f := translateFrame{Start: start, End: start + (n >> 1), Raw: n&1 != 0}
		last = f.End
		if flags&2 != 0 {
			r := members[ns+i]
			if r.Role != repStored || r.Size < 1 || r.Size > repDirectMax {
				return m, e
			}
			f.Program = r.SHA
		} else {
			if copy(f.Program[:], take(32)) != 32 {
				return m, e
			}
		}
		if copy(f.Sum[:], take(32)) != 32 {
			return m, e
		}
		if !f.Raw {
			v, ok := get(1 << 18)
			if !ok || json.Unmarshal(take(v), &f.Header) != nil {
				return m, e
			}
		}
		m.Frames = append(m.Frames, f)
	}
	if len(w) != 0 || last+int(m.Pad) != m.DeflateLen*8 {
		return m, e
	}
	return m, nil
}
func TestLR214NativeRecipeDirectory(t *testing.T) {
	type cohort struct {
		p     *deflateTranslatePlan
		raw   []byte
		wire  int
		fetch func([32]byte) ([]byte, error)
		name  string
	}
	var rows []cohort
	p, raw, sz, fetch := ma428Fixture(t, true)
	rows = append(rows, cohort{p, raw, sz, fetch, "flush-random-1024"})
	data := gf2TarFixture(t, false)
	for _, mode := range []string{"direct", "token-copy", "distance-corrected", "relative"} {
		for _, flush := range []int{16 << 10, 64 << 10} {
			base := gf2GzipFixture(t, data, 5, flush, "base")
			target := gf2GzipFixture(t, data, 7, flush, "target")
			objects := map[[32]byte][]byte{}
			emit := func(b []byte) [32]byte { h := sha256.Sum256(b); objects[h] = bytes.Clone(b); return h }
			source := []repMember{{Role: repStored, SHA: emit(base), Size: int64(len(base))}}
			rec, _, _, e := compileDeflateTranslation(context.Background(), base, target, mode, source, emit)
			if e != nil {
				t.Fatal(mode, flush, e)
			}
			p, e := parseDeflateTranslate(rec)
			if e != nil {
				t.Fatal(e)
			}
			rows = append(rows, cohort{p, target, len(rec), func(h [32]byte) ([]byte, error) {
				p, ok := objects[h]
				if !ok {
					return nil, fmt.Errorf("unknown component")
				}
				return p, nil
			}, fmt.Sprintf("tar-%s-%d", mode, flush)})
		}
	}
	for _, mode := range []string{"token-copy", "distance-corrected", "relative"} {
		for _, edit := range []bool{false, true} {
			targetData := bytes.Clone(data)
			if edit {
				targetData[len(targetData)/2] ^= 1
			}
			base := gf2GzipFixture(t, data, 6, 16<<10, "base")
			target := gf2GzipFixture(t, targetData, 6, 16<<10, "target")
			objects := map[[32]byte][]byte{}
			emit := func(b []byte) [32]byte { h := sha256.Sum256(b); objects[h] = bytes.Clone(b); return h }
			source := []repMember{{Role: repStored, SHA: emit(base), Size: int64(len(base))}}
			rec, _, stats, e := compileDeflateTranslation(context.Background(), base, target, mode, source, emit)
			if e != nil {
				t.Fatal(mode, edit, e)
			}
			if !edit && mode != "relative" && stats.PlannedBlocks < 2 {
				t.Fatal("translated positive control failed", mode, stats)
			}
			p, e := parseDeflateTranslate(rec)
			if e != nil {
				t.Fatal(e)
			}
			rows = append(rows, cohort{p, target, len(rec), func(h [32]byte) ([]byte, error) {
				p, ok := objects[h]
				if !ok {
					return nil, fmt.Errorf("unknown component")
				}
				return p, nil
			}, fmt.Sprintf("matched-level-%s-edited%t", mode, edit)})
		}
	}
	for _, row := range rows {
		p, raw := row.p, row.raw
		expected, e := json.Marshal(p.index)
		if e != nil {
			t.Fatal(e)
		}
		var members []repMember
		for i, h := range p.index.Sources {
			members = append(members, repMember{Role: repStored, SHA: h, Size: int64(p.index.SourceSizes[i])})
		}
		translated := 0
		for _, f := range p.index.Frames {
			b, e := row.fetch(f.Program)
			if e != nil {
				t.Fatal(e)
			}
			members = append(members, repMember{Role: repStored, SHA: f.Program, Size: int64(len(b))})
			if !f.Raw {
				translated++
			}
		}
		for _, lane := range []struct {
			label string
			cfg   lr214Layout
		}{
			{"absolute-hashes", lr214Layout{false, false}}, {"delta-hashes", lr214Layout{true, false}}, {"delta-members", lr214Layout{true, true}},
		} {
			enc := lr214Encode(t, p, lane.cfg)
			packed := xdDeflate(enc, packPriceLevel)
			plain, e := xdInflate(packed, 4<<20)
			if e != nil {
				t.Fatal(e)
			}
			m, e := lr214Decode(plain, members)
			if e != nil {
				t.Fatal(e)
			}
			rebuilt, e := json.Marshal(m)
			if e != nil || !bytes.Equal(rebuilt, expected) {
				t.Fatal("exact native index fields mismatch", row.name, lane.label, e)
			}
			wire := append(binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset)), p.mode)
			wire = append(wire, xdDeflate(rebuilt, packPriceLevel)...)
			v, e := parseDeflateTranslate(wire)
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 17; i++ {
				a, n := 0, len(raw)
				if i != 0 {
					a = i * 9767 % len(raw)
					n = min(4096, len(raw)-a)
				}
				b, _, e := v.read(a, n, len(wire), row.fetch)
				if e != nil || !bytes.Equal(b, raw[a:a+n]) {
					t.Fatal(row.name, lane.label, i, e)
				}
			}
			if _, e = lr214Decode(plain[:len(plain)-1], members); e == nil {
				t.Fatal("truncation accepted")
			}
			if len(members) > 1 && lane.cfg.ordinal {
				if _, e = lr214Decode(plain, members[:len(members)-1]); e == nil {
					t.Fatal("missing member accepted")
				}
			}
			t.Logf("LR214 cohort=%s lane=%s frames=%d translated=%d members=%d target=%d native_json=%d compact_raw=%d native_wire=%d candidate_wire=%d delta_B=%d",
				row.name, lane.label, len(m.Frames), translated, len(members), len(raw), len(expected), len(enc), row.wire, len(packed)+5, len(packed)+5-row.wire)
		}
	}
}
