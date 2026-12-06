from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
a=s.index('const (\n\tpdMinMatch')
b=s.index('// lzrcWorthTrying',a)
t=re.sub(r'\bpd(?=[A-Z])','stockPD',s[a:b])
t=t.replace('newPDContext','newStockPDContext')
Path(sys.argv[2]).write_text('package main\nimport ("encoding/binary";"math/bits";"slices";"sync")\n'+t)
