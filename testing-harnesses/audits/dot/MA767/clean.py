from pathlib import Path
import sys
src,dest=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index('func (s *Store) publishSnapshot(d snapshotDescriptorV1)')
b=s.index('func (s *Store) publishSnapshotDeferred(',a)
assert 'snapshotPortableSource' in s
dest.write_text(s[:a]+s[b:].replace('func (s *Store) publishSnapshotDeferred(', 'func (s *Store) publishSnapshot(',1))
