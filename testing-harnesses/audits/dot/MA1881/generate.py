"""Test-only recovery defers parity XOR until a stripe actually needs it."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
start=s.index("func recoverPackParity(")
end=s.index("// stagePackParityOutput",start)
v=s[start:end]
old="""subtle.XORBytes(blockParity, blockParity, block)
		}
		if missing >= 0 {
			block := stripe[missing:min(missing+packParityBlock, span)]"""
new="""if ma1881Mode == 0 {
    subtle.XORBytes(blockParity, blockParity, block)
   }
		}
		if missing >= 0 {
   if ma1881Mode != 0 {
    for pos := int64(0); pos < span; pos += packParityBlock {
     if pos != missing {
      subtle.XORBytes(blockParity, blockParity, stripe[pos:min(pos+packParityBlock, span)])
     }
    }
   }
			block := stripe[missing:min(missing+packParityBlock, span)]"""
assert v.count(old)==1
v=v.replace(old,new)
p.write_text(s[:start]+"var ma1881Mode int\n\n"+v+s[end:])
