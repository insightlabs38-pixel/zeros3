package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
)

type brblock642 struct {
	start, size, quality, win int
	hint                      uint32
	last, stored              bool
	prev1, prev2              byte
	cmd                       []hcBrotliz3_command
}

var brCapture642 bool
var brBlocks642 []brblock642

func captureBr642(e *hcBrotliz3_encoder, n int, last bool) {
	if brCapture642 {
		brBlocks642 = append(brBlocks642, brblock642{e.lastFlush, n, e.quality, e.lgwin, e.hint, last, e.stored, e.prev1, e.prev2, slices.Clone(e.cmds)})
	}
}
func brRecipe642(c []hcBrotliz3_command) (raw, packed []byte, err error) {
	raw = binary.AppendUvarint(nil, uint64(len(c)))
	for _, x := range c {
		for _, v := range []uint32{x.insertLen, x.copyLen, x.distExtra, uint32(x.cmdPrefix), uint32(x.distPrefix)} {
			raw = binary.AppendUvarint(raw, uint64(v))
		}
	}
	var out bytes.Buffer
	w, e := flate.NewWriter(&out, flate.BestSpeed)
	if e != nil {
		return nil, nil, e
	}
	if _, e = w.Write(raw); e != nil {
		return nil, nil, e
	}
	if e = w.Close(); e != nil {
		return nil, nil, e
	}
	return raw, out.Bytes(), nil
}

// Decode only this test's own emitted reference representation; not a production parser.
func brCommands642(p []byte, count int) ([]hcBrotliz3_command, error) {
	r := flate.NewReader(bytes.NewReader(p))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil {
		return nil, fmt.Errorf("reference inflate: %v %v", e, ce)
	}
	at := 0
	pull := func() (uint64, bool) {
		x, n := binary.Uvarint(b[at:])
		if n <= 0 {
			return 0, false
		}
		at += n
		return x, true
	}
	n, ok := pull()
	if !ok || n != uint64(count) {
		return nil, fmt.Errorf("reference count")
	}
	out := make([]hcBrotliz3_command, count)
	for i := range out {
		var v [5]uint64
		for j := range v {
			var ok bool
			v[j], ok = pull()
			if !ok || v[j] > 0xffffffff {
				return nil, fmt.Errorf("reference command")
			}
		}
		if v[3] > 65535 || v[4] > 65535 {
			return nil, fmt.Errorf("reference prefix")
		}
		out[i] = hcBrotliz3_command{uint32(v[0]), uint32(v[1]), uint32(v[2]), uint16(v[3]), uint16(v[4])}
	}
	if at != len(b) {
		return nil, fmt.Errorf("reference tail")
	}
	return out, nil
}
func brReplay642(block brblock642, body, recipe []byte) ([]byte, error) {
	cmds, e := brCommands642(recipe, len(block.cmd))
	if e != nil {
		return nil, e
	}
	if block.start != 0 || block.size != len(body) || !block.last || block.stored {
		return nil, fmt.Errorf("reference only supports one final compressed block")
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: block.quality, LgWin: block.win, SizeHint: block.hint})
	lin := make([]byte, 2+len(body)+16)
	lin[0], lin[1] = block.prev2, block.prev1
	copy(lin[2:], body)
	n, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(body), block.quality, int(block.hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, block.prev1, block.prev2, n, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(body), block.prev1, block.prev2, true, cmds, mb)
	if enc.w.nacc != 0 {
		return nil, fmt.Errorf("reference unaligned")
	}
	return enc.w.buf, nil
}
