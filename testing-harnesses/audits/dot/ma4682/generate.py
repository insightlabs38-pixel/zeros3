"""Test-only clone of full pack verification with exact scratch sizing."""
import sys
from pathlib import Path

s=Path(sys.argv[1]).read_text()
start=s.index("func verifyPackFileSeed(")
end=s.index("\n// verifyPackExact", start)
s=s[start:end].replace("func verifyPackFileSeed(", "func verifyPackFileSizedMA4682(", 1)
old="payload := make([]byte, maxPackedChunkBytes)\n\tvar decoded []byte"
new="""var storedMax, logicalMax uint32
for _, e := range entries {
    storedMax = max(storedMax, e.stored)
    if isBlockedCodec(e.codec) || e.codec == packCodecDeflate || e.codec == packCodecPreset {
        logicalMax = max(logicalMax, e.logical)
    }
}
payload := make([]byte, storedMax)
var decoded []byte"""
if s.count(old)!=1 or s.count("e.codec != packCodecRaw && decoded == nil")!=1:
    raise SystemExit("verifier drift")
s=s.replace(old,new,1).replace("e.codec != packCodecRaw && decoded == nil","e.codec != packCodecRaw && decoded == nil && logicalMax > 0",1).replace("decoded = make([]byte, maxPackedChunkBytes)","decoded = make([]byte, logicalMax)",1)
Path(sys.argv[2]).write_text('package main\n\nimport ("bufio";"bytes";"crypto/sha256";"encoding/hex";"errors";"fmt";"io")\n\n'+s)
