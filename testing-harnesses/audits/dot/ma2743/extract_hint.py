from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type packIDPrefix struct {')
b=s.index('// withPackF is withPack',a)
i=s.index('func (st *packState) isGone(')
j=s.index('\n}\n',i)+3
pre='''package prefixfuzz
import (
 "encoding/binary"
 "math/bits"
)
type tier uint8
type packInfo struct { id string; tier tier }
type packState struct { packs []packInfo; gone []uint64 }
'''
Path(sys.argv[2]).write_text(pre+s[i:j]+'\n'+s[a:b])
