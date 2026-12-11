from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr473/src/zeros3.go').read_text()
read=(q/'ma1386/src/zeros3.go').read_text()

def graft(s,a,b,source_a=None):
 i,j=s.index(a),s.index(b,s.index(a))
 c=read.index(source_a or a)
 d=read.index(b,c)
 return s[:i]+read[c:d]+s[j:]
s=graft(s,'func (st *packState) readPackedRecord(','// decodePackPayload turns')
s=graft(s,'func (s *Store) ListObjectsV2(','// =============================================================================')
s=graft(s,'func (srv *Server) handleListObjectsV2(','// xmlAppendListKey appends','// Wide LIST pages can recycle')
head='groupedTimes, groupedErrors = srv.store.listBatchManifestTimes(page, h)'
assert s.count(head)==1
s=s.replace(head,head+'''
 if groupedTimes==nil&&ma1391ReadWindows.Load(){
    groupedTimes=srv.store.ma1391ManifestTimes(page,h)
 }
''')
a='createdAt, merr = groupedTimes[i], groupedErrors[i]'
assert s.count(a)==1
s=s.replace(a,'createdAt=groupedTimes[i];if groupedErrors!=nil{merr=groupedErrors[i]}')
i=s.index('// xmlAppendListKey appends')
s=s[:i]+(p/'reader.txt').read_text()+'\n'+s[i:]
(p/'src/zeros3.go').write_text(s)
