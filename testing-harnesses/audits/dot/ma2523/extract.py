from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
x=s.index('type nativeStreamRecord struct'); y=s.index('func encodeNativeStreamPlan(',x)
q.write_text('package main\nimport("sync";"context";"errors";"slices";"time")\n'+s[x:y])
