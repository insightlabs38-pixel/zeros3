from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go'
s=p.read_text(); i=s.index('func (s *Store) readSnapshotFrameStat('); j=s.index('// deleteSnapshot',i); old=s[i:j]
new=old.replace('readSnapshotFrameStat(id string)', 'readSnapshotMode(id string, wantPortable, wantStat bool)').replace('fi, err := os.Stat(path)','var fi os.FileInfo\n\tvar err error\n\tif wantStat {\n\t\tfi, err = os.Stat(path)\n\t}').replace('s.decodeStoredSnapshot(data, nil)','s.decodeStoredSnapshotMode(data, nil, wantPortable)')
assert new!=old
p.unlink(); p.write_text(s[:j]+new+s[j:])
