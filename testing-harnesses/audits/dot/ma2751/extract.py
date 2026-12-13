from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
out='''package sealbench
import (
 "encoding/binary"
 "hash/crc32"
)
const agFrameMagic="ZRF1"
const agFrameOver=13
const agSealFrame=byte(3)
const agTrailerLen=12
const agTrailMagic="ZRGE"
var castagnoliTable=crc32.MakeTable(crc32.Castagnoli)
type agLoc struct { seq uint64; off,n int64; kind byte }
type agEnt struct { sha [32]byte; loc agLoc }
'''
for p in ('func agSealPayload(','func agFrame('):
 a=s.index(p);b=s.index('\n}\n',a)+3
 out+=s[a:b]+'\n'
Path(sys.argv[2]).write_text(out)
