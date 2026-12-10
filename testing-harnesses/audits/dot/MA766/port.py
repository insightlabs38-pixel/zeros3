from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index('func (s *Store) readSnapshot(');j=s.index('// deleteSnapshot',i)
old=s[i:j]
new=old.replace('s.readSnapshotFrameStat(id)','s.readSnapshotFrameStat(id, false)',2)
new=new.replace('s.readSnapshotFrameStat(id)\n\treturn d, data','s.readSnapshotFrameStat(id, true)\n\treturn d, data')
new=new.replace('readSnapshotFrameStat(id string)','readSnapshotFrameStat(id string, wantPortable bool)').replace('s.decodeStoredSnapshot(data, nil)','s.decodeStoredSnapshotMode(data, nil, wantPortable)')
assert new.count('readSnapshotFrameStat(id, false)')==2 and new.count('readSnapshotFrameStat(id, true)')==1
p.write_text(s[:i]+new+s[j:])
