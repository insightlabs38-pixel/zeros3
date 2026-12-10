from pathlib import Path
s=Path("ma754/source/zeros3.go").read_text()
a=s.index("func (s *Store) decodeStoredSnapshotMode(")
b=s.index("func (s *Store) publishSnapshot(",a)
d=s[a:b]
pin='\trows, _, err := walkMetadataTree(i.root,'
assert d.count(pin)==1
d=d.replace(pin,'''	if i.rows>0 && ma755Cap>0 {
		d.Entries=make([]snapshotEntryV1,0,min(int(i.rows),ma755Cap))
	}
'''+pin)
Path("ma755/source/zeros3.go").write_text(s[:a]+"var ma755Cap int\n\n"+d+s[b:])
