from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func decodeMetadataPage(');j=s.index('\nconst (',i)
p=s[i:j]
x='key := append(bytes.Clone(last[:shared]), r.take(suffix)...)'
assert p.count(x)==1
p=p.replace(x,'''piece := r.take(suffix)
        key := make([]byte, shared+len(piece))
        copy(key, last[:shared])
        copy(key[shared:], piece)''')
b.write_text(s[:i]+p+s[j:])
