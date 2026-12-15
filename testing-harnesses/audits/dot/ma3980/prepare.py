from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA3972SignedProjectionScopes','TestMA3980SignedProjectionScopes').replace('MA3972 exact','MA3980 exact')
s=s.replace(' "runtime"\n','').replace(' "sync/atomic"\n','').replace(' "time"\n','')
s=s.replace('var ma3960Mode atomic.Int32\n','').replace(' defer ma3960Mode.Store(0)\n','')
i=s.index(' for round:=0;round<9;round++{')
j=s.index(' ma3960Mode.Store(1);reset();run(cfg,1)',i)
s=s[:i]+' reset();run(cfg,1);run(cfg,1)'+s[j+len(' ma3960Mode.Store(1);reset();run(cfg,1)'):]
s=s.replace('ma3960Sparse','sparseHashes')
assert 'ma3960Mode' not in s and 'atomic' not in s
b.write_text(s)
