#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func scanPackLayout('); j=s.index('\n}\n',i)+3
f=s[i:j].replace('scanPackLayout(', 'ma2845Scan(',1)
o='''		e.stored = binary.LittleEndian.Uint32(buf[40:44])
		e.logical = binary.LittleEndian.Uint32(buf[44:48])
		e.codec = buf[48]'''
n='''		lengths := binary.LittleEndian.Uint64(buf[40:48])
		flags := binary.LittleEndian.Uint32(buf[48:52])
		e.stored, e.logical, e.codec = uint32(lengths), uint32(lengths >> 32), byte(flags)'''
assert f.count(o)==1
f=f.replace(o,n,1)
o='if !allZero(buf[49:52]) {'
assert f.count(o)==1
f=f.replace(o,'if flags>>8 != 0 {',1)
Path(b).write_text('package main\nimport("io";"bufio";"encoding/binary";"hash/crc32";"fmt";"errors")\n'+f)
