package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// Standalone test-owned acceleration record decoder. Original output bytes
// and original command vectors are not provided. Validate the recorded
// full plaintext and output identities, and reconstruct via the unchanged
// native writer's single-final-block representation.
func replayBrWire1017(plain, frame []byte) ([]byte, error) {
	if len(frame) < 9 || !bytes.Equal(frame[:5], []byte("BRCP1")) {
		return nil, fmt.Errorf("frame header")
	}
	q, w := int(frame[5]), int(frame[6])
	prev1, prev2 := frame[7], frame[8]
	b := frame[9:]
	if q < 5 || q > 9 || w < 17 || w > 24 {
		return nil, fmt.Errorf("params")
	}
	pull := func() (uint64, error) {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, fmt.Errorf("length")
		}
		b = b[n:]
		return v, nil
	}
	hint, e := pull()
	if e != nil || hint > 0xffffffff {
		return nil, fmt.Errorf("hint")
	}
	count, e := pull()
	if e != nil || count == 0 || count > uint64(len(plain))+1 {
		return nil, fmt.Errorf("count")
	}
	n, e := pull()
	if e != nil || n != uint64(len(plain)) {
		return nil, fmt.Errorf("plain size")
	}
	outn, e := pull()
	if e != nil || outn == 0 || outn > 1<<28 || len(b) < 64 {
		return nil, fmt.Errorf("output size")
	}
	ph, oh := [32]byte(b[:32]), [32]byte(b[32:64])
	b = b[64:]
	if sha256.Sum256(plain) != ph {
		return nil, fmt.Errorf("plain identity")
	}
	cmds, e := brDecode1012(b, int(count))
	if e != nil {
		return nil, e
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: q, LgWin: w, SizeHint: uint32(hint)})
	lin := make([]byte, 2+len(plain)+16)
	lin[0], lin[1] = prev2, prev1
	copy(lin[2:], plain)
	ctxn, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(plain), q, int(hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, prev1, prev2, ctxn, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(plain), prev1, prev2, true, cmds, mb)
	out := enc.w.buf
	if enc.w.nacc != 0 || uint64(len(out)) != outn || sha256.Sum256(out) != oh {
		return nil, fmt.Errorf("output identity")
	}
	return out, nil
}
