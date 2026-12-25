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
	"testing"
)

func brCompact1012(c []hcBrotliz3_command, column bool, level int) ([]byte, error) {
	vals := make([][4]uint32, len(c))
	delta := false
	for i, x := range c {
		lenDelta := int32(x.copyLenCode()) - int32(x.copyLength())
		delta = delta || lenDelta != 0
		vals[i] = [4]uint32{x.insertLen, x.copyLength(), uint32(lenDelta<<1) ^ uint32(lenDelta>>31), x.restoreDistanceCode()}
	}
	raw := binary.AppendUvarint(nil, uint64(len(c)))
	var flags byte
	if column {
		flags |= 1
	}
	if delta {
		flags |= 2
	}
	raw = append(raw, flags)
	put := func(i, j int) { raw = binary.AppendUvarint(raw, uint64(vals[i][j])) }
	if column {
		for j := 0; j < 4; j++ {
			if j == 2 && !delta {
				continue
			}
			for i := range vals {
				put(i, j)
			}
		}
	} else {
		for i := range vals {
			for j := 0; j < 4; j++ {
				if j == 2 && !delta {
					continue
				}
				put(i, j)
			}
		}
	}
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, level)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(raw); e != nil {
		w.Close()
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func brDecode1012(p []byte, count int) ([]hcBrotliz3_command, error) {
	r := flate.NewReader(bytes.NewReader(p))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil {
		return nil, fmt.Errorf("inflate")
	}
	pull := func() (uint64, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, false
		}
		b = b[n:]
		return v, true
	}
	n, ok := pull()
	if !ok || n != uint64(count) || len(b) == 0 {
		return nil, fmt.Errorf("count")
	}
	f := b[0]
	b = b[1:]
	if f&^byte(3) != 0 {
		return nil, fmt.Errorf("flags")
	}
	vals := make([][4]uint32, count)
	get := func(i, j int) bool {
		v, ok := pull()
		if !ok || v > 0xffffffff {
			return false
		}
		vals[i][j] = uint32(v)
		return true
	}
	if f&1 != 0 {
		for j := 0; j < 4; j++ {
			if j == 2 && f&2 == 0 {
				continue
			}
			for i := range vals {
				if !get(i, j) {
					return nil, fmt.Errorf("column")
				}
			}
		}
	} else {
		for i := range vals {
			for j := 0; j < 4; j++ {
				if j == 2 && f&2 == 0 {
					continue
				}
				if !get(i, j) {
					return nil, fmt.Errorf("row")
				}
			}
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("tail")
	}
	out := make([]hcBrotliz3_command, count)
	for i, v := range vals {
		if v[1] == 0 {
			out[i].initInsert(v[0])
		} else {
			delta := int32(v[2]>>1) ^ -int32(v[2]&1)
			out[i].init(v[0], v[1], delta, v[3])
		}
	}
	return out, nil
}
func brReplayCompact1012(block brblock642, plain, p []byte) ([]byte, error) {
	cmds, e := brDecode1012(p, len(block.cmd))
	if e != nil {
		return nil, e
	}
	if !slices.Equal(cmds, block.cmd) {
		return nil, fmt.Errorf("command representation not exact")
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: block.quality, LgWin: block.win, SizeHint: block.hint})
	lin := make([]byte, 2+len(plain)+16)
	lin[0], lin[1] = block.prev2, block.prev1
	copy(lin[2:], plain)
	n, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(plain), block.quality, int(block.hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, block.prev1, block.prev2, n, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(plain), block.prev1, block.prev2, true, cmds, mb)
	if enc.w.nacc != 0 {
		return nil, fmt.Errorf("unaligned")
	}
	return enc.w.buf, nil
}

// Test-only concrete framing includes both identities and producer params.
func frameBr1014(block brblock642, plain, original, recipe []byte) []byte {
	f := []byte("BRCP1")
	f = append(f, byte(block.quality), byte(block.win), block.prev1, block.prev2)
	f = binary.AppendUvarint(f, uint64(block.hint))
	f = binary.AppendUvarint(f, uint64(len(block.cmd)))
	f = binary.AppendUvarint(f, uint64(len(plain)))
	f = binary.AppendUvarint(f, uint64(len(original)))
	p, o := sha256.Sum256(plain), sha256.Sum256(original)
	f = append(f, p[:]...)
	f = append(f, o[:]...)
	return append(f, recipe...)
}
func decodeFrameBr1014(block brblock642, plain, original, frame []byte) ([]byte, error) {
	hdr := frameBr1014(block, plain, original, nil)
	if !bytes.HasPrefix(frame, hdr) {
		return nil, fmt.Errorf("frame identity")
	}
	return brReplayCompact1012(block, plain, frame[len(hdr):])
}
func actualBrPack1014(t *testing.T, bodies [][]byte, native bool) (int64, int, error) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		return 0, 0, e
	}
	defer s.Close()
	comp := newPackCompressor()
	comp.native = native
	b, e := s.newPackBuilder(tierCold, comp, len(bodies))
	if e != nil {
		return 0, 0, e
	}
	defer b.Abort()
	seen := map[[32]byte][]byte{}
	for _, v := range bodies {
		sum := sha256.Sum256(v)
		if old, ok := seen[sum]; ok {
			if !bytes.Equal(old, v) {
				return 0, 0, fmt.Errorf("identity")
			}
			continue
		}
		seen[sum] = v
		b.Add(sum, v)
	}
	path, entries, e := b.Finish()
	if e != nil {
		return 0, 0, e
	}
	defer os.Remove(path)
	_, actual, e := verifyPackFileWhile(path, func(r packEntry, logical, _ []byte) bool { return bytes.Equal(logical, seen[r.sha]) })
	if e != nil || len(entries) != len(actual) || len(actual) != len(seen) {
		return 0, 0, fmt.Errorf("actual pack proof %v", e)
	}
	st, e := os.Stat(path)
	if e != nil {
		return 0, 0, e
	}
	return st.Size(), len(entries), nil
}
