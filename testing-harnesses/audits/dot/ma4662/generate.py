from pathlib import Path
import re
import sys
stage,out=map(Path,sys.argv[1:])
s=stage.read_text()
i=s.index('func verifyRemoteObject(ctx ')
j=s.index('// ---- backup records',i)
v=s[i:j]
old='''			// Keep the legacy individual proof path in this bundle-only change.
			return &tailWriter{h:h, max:1<<20}'''
new='''			// Only bundles consume trailer bytes; every attempt still uses a fresh hash.
			return h'''
assert v.count(old)==1
s=s[:i]+v.replace(old,new)+s[j:]
i=s.index('type tailWriter struct {')
j=s.index('type remoteBundleTail struct',i)
s=s[:i]+s[j:]
assert not re.search(r"\btailWriter\b",s)
out.write_text(s)
