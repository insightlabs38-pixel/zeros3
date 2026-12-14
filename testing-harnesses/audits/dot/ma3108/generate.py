from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) findHistoryVersion(')
j=s.index('func (s *Store) headReplicaVersion(',i)
part=s[i:j]
a='\tlist, err := s.histFind(bucket, key)'
assert part.count(a)==1
part=part.replace(a,'\tif ma3108Projection.Load(){return s.ma3108FindHistoryVersion(bucket,key,version)}\n'+a)
Path(sys.argv[2]).write_text(s[:i]+Path("ma3108/projection.inc").read_text()+'\n'+part+s[j:])
