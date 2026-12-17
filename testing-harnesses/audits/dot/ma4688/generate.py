"""Right-size full-verifier scratch; no change to the proof or diagnostics."""
import sys
from pathlib import Path

s=Path(sys.argv[1]).read_text()
a=s.index("func verifyPackFileSeed(")
z=s.index("\n// verifyPackExact",a)
v=s[a:z]
old="payload := make([]byte, maxPackedChunkBytes)\n\tvar decoded []byte"
new="""// Layout validation already checked every logical and stored length.
    var storedMax, logicalMax uint32
    for _, e := range entries {
        storedMax = max(storedMax, e.stored)
        if isBlockedCodec(e.codec) || e.codec == packCodecDeflate || e.codec == packCodecPreset {
            logicalMax = max(logicalMax, e.logical)
        }
    }
    payload := make([]byte, storedMax)
    var decoded []byte"""
if any(v.count(x)!=1 for x in (old,"e.codec != packCodecRaw && decoded == nil","decoded = make([]byte, maxPackedChunkBytes)")):
    raise SystemExit("unexpected verification source")
v=v.replace(old,new).replace("e.codec != packCodecRaw && decoded == nil","e.codec != packCodecRaw && decoded == nil && logicalMax > 0").replace("decoded = make([]byte, maxPackedChunkBytes)","decoded = make([]byte, logicalMax)")
Path(sys.argv[2]).write_text(s[:a]+v+s[z:])
