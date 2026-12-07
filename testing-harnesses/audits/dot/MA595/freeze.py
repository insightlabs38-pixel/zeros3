from pathlib import Path
import sys
a,o=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('type digestTable struct {')
j=s.index('\n}',s.index('func (t *digestTable) grow()',i))+2
s1=s[i:j]
zone=s[s.index('// Chunk checks: newly live,'):s.index('if scan == nil {\n\t\tif bad := s.checkChunksParallel',s.index('// Chunk checks: newly live,'))]
if 'hint = g.chunks.live' in zone:
 h='if full {return total};return changed+loose+transient'
else:
 assert 'check := newDigestTable(len(fresh) + len(g.loose) + tr.chunks.len())' in zone
 h='return changed+loose+transient'
o.write_text('package main\nimport ("encoding/binary";"os";"time")\n'+s1+'\nfunc actualHint(full bool,total,changed,loose,transient int)int{'+h+'}\n')
