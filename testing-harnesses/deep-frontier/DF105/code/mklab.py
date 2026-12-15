#!/usr/bin/env python3
# mklab.py <zeros3.go>: DF105 lab seam, applied to a disposable copy of the engine.
# Every X.Sync() -> df105Sync(X) (caller-attributed count, optional modelled flush);
# root commit group size and leader cycle; segment batch members.
import re, sys
p = sys.argv[1]; s = open(p).read()
n0 = s.count('.Sync()')
s, n = re.subn(r'\b([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\.Sync\(\)', r'df105Sync(\1)', s)
assert n == n0, (n, n0)
def rep(old, new):
    global s
    assert s.count(old) == 1, old[:70]
    s = s.replace(old, new)
rep("\t} else {\n\t\tq.q = nil\n\t}\n\tq.mu.Unlock()\n\tdefer func() {\n\t\tp := recover()",
    "\t} else {\n\t\tq.q = nil\n\t}\n\tq.mu.Unlock()\n\tdf105Phase(6, time.Duration(len(batch)))\n\tdf105tl := time.Now()\n\tdefer func() { df105Phase(7, time.Since(df105tl)) }()\n\tdefer func() {\n\t\tp := recover()")
open(p, 'w').write(s); print("ok", n)
