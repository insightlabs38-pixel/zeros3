"""Port of the byte-exact historical MA55 tomb.patch, plus a tile-size control."""
from pathlib import Path
import sys
src,stream=map(Path,sys.argv[1:3])
s=src.read_text()
t=stream.read_text()
marker="func readAuthSimilarityTombstones("
a=t.index(marker)
b=t.index("func reuseAuthSimilarityCatalog(",a)
alt=t[a:b].replace(marker,"func ma1900ReadAuthSimilarityTombstones(")
old="buf := make([]byte, min(size, 16<<10))"
assert alt.count(old)==1
alt=alt.replace(old,"""tile:=16<<10
 if ma1900Mode==5 {tile=64<<10}
 buf := make([]byte, min(size, tile))""")
a=s.index(marker)
idx=s.index("\n",a)
s=s[:idx]+"""
 if ma1900Mode>=4{return ma1900ReadAuthSimilarityTombstones(dir,report)}
"""+s[idx:]
a=s.index("func reuseAuthSimilarityCatalog(")
src.write_text(s[:a]+alt+s[a:])
