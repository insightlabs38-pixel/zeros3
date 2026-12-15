from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) findHistoryVersion(')
j=s.index('func (s *Store) headReplicaVersion(',i)
old=s[i:j]
a='\tlist, err := s.histFind(bucket, key)'
assert old.count(a)==1
entry=old[:old.index(a)]+'\treturn s.findHistoryVersionLocked(bucket,key,version)\n}\n\n'
p=Path('ma3108/projection.inc').read_text()
assert p.count('var ma3108Projection atomic.Bool')==1
p=p.replace('var ma3108Projection atomic.Bool\n\n','').replace('ma3108Version','findEncodedHistoryVersion').replace('ma3108FindHistoryVersion','findHistoryVersionLocked')
Path(sys.argv[2]).write_text(s[:i]+p+'\n'+entry+s[j:])
