from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) runPrefix(')
j=s.index('// holdPrefix',i)
v=s[i:j]
p='for {\n\t\tfor _, ref := range next.chunks {'
assert v.count(p)==1
v=v.replace(p,'''for {
		// The SHA write consumes each verified record synchronously;
		// no other reader can observe this worker's backing buffers.
		h.scratch = next.size >= 2<<20 && len(next.chunks) > 8
		if !h.scratch {
			h.buf, h.out = nil, nil
		}
		for _, ref := range next.chunks {''',1)
b.write_text(s[:i]+v+s[j:])
