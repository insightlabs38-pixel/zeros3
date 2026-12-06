#!/usr/bin/env python3
# Convert the alternate-binary signed test to a same-connection confirmation.
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestMA185SignedPackedGet','TestMA185SignedPaired')
s=s.replace('for rep := range 7 {','for rep := range 12 {\n mode:=0;if rep>=2 {mode=(rep+(rep/2)%2)%2}\n ma185BenchmarkDrop.Store(mode==1)')
s=s.replace('fmt.Printf("MA185SIGNED %s %t %d %d %d\\n", shape, partial, rep, n, ns)','if rep>=2{fmt.Printf("MA185PAIRED %s %t %d %d %d %d\\n",shape,partial,rep,mode,n,ns)}')
assert 'MA185PAIRED' in s
print(s)
