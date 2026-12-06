#!/usr/bin/env python3
import sys
from pathlib import Path
src=Path(sys.argv[1]).read_text()
i=src.index('func scanParallel159(')
j=src.index('\ntype pageScratch159',i)
p=src[i:j].strip()
p=p.replace('func scanParallel159(g *nsGen, r io.ReaderAt, body int64, width int, fuse bool) error {','func pipeline197(g *nsGen,r io.ReaderAt,body int64,width,workers,slots int,fuse bool)error{')
assert 'func pipeline197(' in p
p=p.replace('w := min(runtime.GOMAXPROCS(0), 8)','w := max(1,min(workers,8))')
p=p.replace('2*w','slots').replace('2 * w','slots')
assert p.count('slots')>2
print('package main\nimport ("bufio";"bytes";"crypto/sha256";"encoding/binary";"errors";"fmt";"hash/crc32";"io";"sync";"sync/atomic")\n'+p)
