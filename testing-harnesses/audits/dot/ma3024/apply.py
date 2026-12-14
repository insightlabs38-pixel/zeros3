from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="onlyOne := ma3022SingleDigest.Load() && sameChunks && n >= 128"
assert s.count(m)==1
t="""onlyOne := ma3022SingleDigest.Load() && sameChunks && n >= 128 &&
		a.Chunks[0].SHA256==a.Chunks[n/2].SHA256 &&
		a.Chunks[0].SHA256==a.Chunks[n-1].SHA256"""
Path(sys.argv[2]).write_text(s.replace(m,t,1))
