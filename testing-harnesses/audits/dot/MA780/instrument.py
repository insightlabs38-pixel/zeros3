from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
start=s.index('func (s *Store) decodeStoredSnapshotMode(')
end=s.index('func (s *Store) publishSnapshot(',start)
inc=s[start:end]
old='''		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,'''
new='''		if ma780Observed && len(d.Entries) == cap(d.Entries) && i.rows-uint64(len(d.Entries)) <= uint64(len(d.Entries)) {
			// The surrounding check established i.rows > len(Entries).
			// The allocation can be at most twice the number of rows
			// already decoded, even if this index count is later rejected.
			grown := make([]snapshotEntryV1, len(d.Entries), int(i.rows))
			copy(grown, d.Entries)
			d.Entries = grown
		}
'''+old
assert inc.count(old)==1
p.unlink();p.write_text(s[:start]+'var ma780Observed bool\n\n'+inc.replace(old,new)+s[end:])
