#!/usr/bin/env python3
"""Derive a wire-preserving direct checked table expansion from pinned sources."""
from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
a=p.index("func ncNumcoreNRCDecode(")
b=p.index("\trl, k := binary.Uvarint(payload[pos:])",a)
c=p.index("\t\tt, err := ncNumcore_newTab(f)",a,b)
d=p.index("\n\t}",c,b)
p=p[:c]+'''		if err := ncNumcore_nrcFlatten(f, &flat[i]); err != nil {
			return nil, err
		}'''+p[d:]
a=p.index('func ncNumcoreNRCDecode(')
p=p[:a]+'''// Expand a checked normalized frequency list straight into the decoder's
// packed lookup words, avoiding the temporary symbol and start tables.
func ncNumcore_nrcFlatten(f []uint16, dst *[ncNumcore_ransM]uint32) error {
	pos := 0
	for sym, freq := range f {
		end := pos + int(freq)
		if end > ncNumcore_ransM {
			return ncNumcoreErrCorrupt
		}
		word := uint32(freq)<<19 | uint32(sym)
		for slot := pos; slot < end; slot++ {
			dst[slot] = word | uint32(slot-pos)<<7
		}
		pos = end
	}
	if pos == 0 {
		// Native accepts empty contexts, which can be unused in a frame.
		for slot := range dst {
			dst[slot] = uint32(slot) << 7
		}
	} else if pos != ncNumcore_ransM {
		return ncNumcoreErrCorrupt
	}
	return nil
}

'''+p[a:]
Path(sys.argv[2]).write_text(p)
