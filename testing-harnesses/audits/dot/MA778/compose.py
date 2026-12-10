from pathlib import Path
def src(x):
 return Path(x).read_text()
base=src('ma764/source/zeros3.go')
result=base
def cut(s,start,end):
 a=s.index(start);b=s.index(end,a+len(start))
 return s[a:b]
def apply(old_file,new_file,start,end):
 global result
 old=cut(src(old_file),start,end)
 inc=cut(result,start,end)
 new=cut(src(new_file),start,end)
 assert inc==old and new!=old,start
 result=result.replace(inc,new,1)
apply('ma754/source/zeros3.go','ma766/qual/zeros3.go','func (s *Store) readSnapshot(id string)','// deleteSnapshot')
apply('ma764/source/zeros3.go','ma771/qual/zeros3.go','func (g *nsGen) decodeObject(','func (d *nsDict) appendHistory(')
apply('ma764/source/zeros3.go','ma771/qual/zeros3.go','func decodeMetadataPage(','const (\n\tmetadataArchiveName')
apply('df63/zeros3.go','ma775/qual/zeros3.go','func verifyMetadataArchive(','func (s *Store) verifyMetadataPages(')
assert 'func (s *Store) publishSnapshotDeferred(' not in result
Path('ma778/source/zeros3.go').write_text(result)
