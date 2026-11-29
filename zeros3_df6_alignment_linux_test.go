//go:build linux

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

type df6BlockSpan struct {
	wireFrom, wireEnd   int
	plainFrom, plainEnd int
}

func df6Spans(t *testing.T, p df6Parsed, length int) []df6BlockSpan {
	t.Helper()
	checkpoints := p.result.Checkpoints
	if len(checkpoints) == 0 || len(p.result.Skeleton.Frames) != 1 {
		t.Fatal("DF6 alignment probe requires one complete frame")
	}
	out := make([]df6BlockSpan, len(checkpoints))
	for i, cp := range checkpoints {
		lo, end := int(cp.CompOff), length
		plainEnd := len(p.plain)
		if i+1 < len(checkpoints) {
			end = int(checkpoints[i+1].CompOff)
			plainEnd = int(checkpoints[i+1].PlainOff)
		}
		if i == 0 {
			lo = 0 // include the wire header in the first independent residual
		}
		out[i] = df6BlockSpan{lo, end, int(cp.PlainOff), plainEnd}
	}
	return out
}

// Sample content-defined anchors in decoded block intervals. Anchors
// nominate source spans; the actual COPY program verifies compressed bytes.
func df6BlockAnchors(p []byte) map[uint64]bool {
	out := make(map[uint64]bool)
	const width, multiplier = 32, 257
	var power uint64 = 1
	for range width {
		power *= multiplier
	}
	var hash uint64
	for i, b := range p {
		hash = hash*multiplier + uint64(b)
		if i >= width {
			hash -= uint64(p[i-width]) * power
		}
		if i >= width-1 && hash != 0 && hash&511 == 0 {
			out[hash] = true
			if len(out) >= 512 {
				break
			}
		}
	}
	return out
}

type df6BlockMatch struct {
	base, hits int
}

func df6Nominations(base, target df6Parsed, bs, ts []df6BlockSpan) [][]df6BlockMatch {
	index := make(map[uint64][]int)
	for i, sp := range bs {
		for hash := range df6BlockAnchors(base.plain[sp.plainFrom:sp.plainEnd]) {
			if have := index[hash]; len(have) < 4 {
				index[hash] = append(have, i)
			}
		}
	}
	out := make([][]df6BlockMatch, len(ts))
	for i, sp := range ts {
		hits := make(map[int]int)
		for hash := range df6BlockAnchors(target.plain[sp.plainFrom:sp.plainEnd]) {
			for _, b := range index[hash] {
				hits[b]++
			}
		}
		for b, n := range hits {
			out[i] = append(out[i], df6BlockMatch{b, n})
		}
		slices.SortFunc(out[i], func(a, b df6BlockMatch) int {
			return cmp.Or(cmp.Compare(b.hits, a.hits), cmp.Compare(a.base, b.base))
		})
		out[i] = out[i][:min(2, len(out[i]))]
	}
	return out
}

func df6AlignedCandidate(t *testing.T, ctx context.Context, baseMan, targetMan manifestV1, base, target []byte) (*compiledAuthCandidate, map[string]int64, error) {
	t.Helper()
	c, err := prepareCompiledAuthority(ctx, baseMan, targetMan, base, target, "bitpatch")
	if err != nil {
		return nil, nil, err
	}
	b, err := prepareZstdWindowProjection(ctx, base)
	if err != nil {
		return nil, nil, err
	}
	p, err := prepareZstdWindowProjection(ctx, target)
	if err != nil {
		return nil, nil, err
	}
	basis, body := df6Parse(t, b.wire, true), df6Parse(t, p.wire, true)
	bs, ts := df6Spans(t, basis, len(base)), df6Spans(t, body, len(target))
	votes := df6Nominations(basis, body, bs, ts)
	stats := map[string]int64{"base_blocks": int64(len(bs)), "target_blocks": int64(len(ts))}
	for _, v := range votes {
		if len(v) > 0 {
			stats["anchored_blocks"]++
		}
	}
	rep, err := unmarshalRep(c.records[c.root.Rep], repProdLimits)
	if err != nil {
		return nil, nil, err
	}
	nsource, _ := binary.Uvarint(rep.Recipe)
	keep := make(map[[32]byte][]byte)
	for _, member := range rep.Members[:int(nsource)] {
		keep[member.SHA] = c.records[member.SHA]
	}
	cfg := gf2MatchConfig{alignments: 8, stride: 2, minimum: 8, extendBack: true, relative: true}
	for at := 0; at < len(target); at += bitPatchFrameSize {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		end := min(len(target), at+bitPatchFrameSize)
		sourceBlocks := make(map[int]bool)
		for i, span := range ts {
			if at >= span.wireEnd || end <= span.wireFrom {
				continue
			}
			for _, vote := range votes[i] {
				sourceBlocks[vote.base] = true
			}
		}
		m := &rep.Members[int(nsource)+at/bitPatchFrameSize]
		old := c.records[m.SHA]
		oldPrice := packPriceLen(old)
		keep[m.SHA] = old
		stats["original_packed_program_bytes"] += oldPrice
		if len(sourceBlocks) == 0 {
			stats["selected_packed_program_bytes"] += oldPrice
			continue
		}
		index := make(gf2Index)
		for _, i := range slices.Sorted(maps.Keys(sourceBlocks)) {
			gf2IndexSourceRange(index, base, bs[i].wireFrom, bs[i].wireEnd, cfg)
		}
		prog, work := gf2FrameProgram(base, target[at:end], index, cfg)
		price := packPriceLen(prog)
		if price < oldPrice {
			proof, err := bitPatchApplyFrame(prog, end-at, len(base), func(off, n int) ([]byte, error) {
				return base[off : off+n], nil
			})
			if err != nil || !bytes.Equal(proof, target[at:end]) {
				return nil, nil, fmt.Errorf("anchored compressed program disagrees at %d: %v", at, err)
			}
			m.SHA = sha256.Sum256(prog)
			m.Size = int64(len(prog))
			keep[m.SHA] = prog
			stats["frames_won"]++
			stats["anchored_copy_bytes"] += work.copied
			stats["bit_shifted_bytes"] += work.shifted
			stats["selected_packed_program_bytes"] += price
		} else {
			stats["selected_packed_program_bytes"] += oldPrice
		}
	}
	wire, err := rep.marshal()
	if err != nil {
		return nil, nil, err
	}
	c.root.Rep = sha256.Sum256(wire)
	used := map[[32]byte][]byte{c.root.Rep: wire}
	for _, member := range rep.Members {
		used[member.SHA] = keep[member.SHA]
	}
	c.records = used
	c.frames, err = profileCompiledAuthority(ctx, rep, func(id [32]byte) ([]byte, error) {
		if d, ok := used[id]; ok {
			return d, nil
		}
		return nil, errRepMismatch
	})
	return c, stats, err
}

func TestDF6AnchoredWireCandidates(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	dev := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		t.Run(family, func(t *testing.T) {
			var data [][]byte
			l := newAuthLab(t)
			for i, f := range dev[family] {
				raw := f.read(t, root)
				data = append(data, raw)
				l.put(fmt.Sprintf("version/%02d", i), raw)
			}
			mustOK(t, l.s.ensureFeature(agFeature))
			for i := 1; i < len(data); i++ {
				key := fmt.Sprintf("version/%02d", i)
				cpu, t0 := fb13CPU(), time.Now()
				c, stats, err := df6AlignedCandidate(t, t.Context(), l.man("version/00"), l.man(key), data[0], data[i])
				if errors.Is(err, errRepUnsupported) {
					df0Log(t, "DF6WIRE_REFUSED", map[string]any{"family": family, "key": key, "error": err.Error()})
					continue
				}
				mustOK(t, err)
				stats["elapsed_ns"] = time.Since(t0).Nanoseconds()
				stats["CPU_ns"] = (fb13CPU() - cpu).Nanoseconds()
				mustOK(t, l.s.stageCompiledAuthority(t.Context(), c, 0))
				rec := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
				_, _, err = l.s.authProve(rec, 0)
				mustOK(t, err)
				mustOK(t, l.s.authPublish(rec))
				df0Log(t, "DF6WIRE", map[string]any{"family": family, "key": key, "measurement": stats})
			}
			_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, err)
			l.offline(func() {})
			l.exact("DF6 anchored native wires after compaction")
			l.verifyOK("DF6 anchored verified closure")
		})
	}
}
