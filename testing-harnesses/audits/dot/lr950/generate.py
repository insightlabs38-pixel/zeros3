from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index('func decodeMetadataPage(')
end=s.index('\nconst (',start)
x='key := append(bytes.Clone(last[:shared]), r.take(suffix)...)'
piece='''piece := r.take(suffix)
        var key []byte
        if lr950Mode == 0 {
            key = append(bytes.Clone(last[:shared]), piece...)
        } else {
            key = make([]byte, shared+len(piece))
            copy(key, last[:shared])
            copy(key[shared:], piece)
        }'''
assert s[start:end].count(x)==1
b.write_text(s[:start]+s[start:end].replace(x,piece)+s[end:])
