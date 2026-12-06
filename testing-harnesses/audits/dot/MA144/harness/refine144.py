#!/usr/bin/env python3
"""Use from the exact dual scratch experiment; bound holder and price header separately."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("const packProofScratchLimit"); b=s.index("type packHandles struct",a)
s=s[:a]+'''// Keep at most two 128 KiB scratch bodies (plus the stored header) per proof
// worker. Larger records still verify through one-shot buffers.
const packProofScratchLimit = 128 << 10

func packProofBuffer(b *[]byte, size, header int) []byte {
    payload := size-header
    if payload > packProofScratchLimit {
        return make([]byte, size)
    }
    if cap(*b) < size {
        capacity := 4096
        for capacity < payload {capacity <<= 1}
        *b = make([]byte, capacity+header)
    }
    return (*b)[:size]
}

'''+s[b:]
s=s.replace("packProofBuffer(&proof.stored, size)","packProofBuffer(&proof.stored, size, packRecordHeaderSize)")
s=s.replace("packProofBuffer(&proof.decoded, int(loc.logical))","packProofBuffer(&proof.decoded, int(loc.logical), 0)")
# Keep separate helpers and format plumbing only within proof mode.
Path(sys.argv[2]).write_text(s)
