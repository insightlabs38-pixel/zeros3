import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='return s.checkShallowPackedRows(tbl)'
b='return s.checkShallowPackedRows(keys, lengths)'
assert s.count(a)==1
s=s.replace(a,b)
i=s.index('func (s *Store) checkShallowPackedRows(');j=s.index('\n}',i)+2
q=s[i:j]
assert q.count('tbl *digestTable')==1
q=q.replace('tbl *digestTable','keys [][32]byte, lengths []int64').replace('tbl.len()','len(keys)').replace('tbl.keys[','keys[').replace('tbl.lens[','lengths[')
p.write_text(s[:i]+q+s[j:])
