from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1360/src/zeros3.go').read_text()
scratch=(q/'ma1366/src/zeros3.go').read_text()
def chunk(s,a,b):
 i=s.index(a);return s[i:s.index(b,i)]
a='func (st *packState) readPackedRecord('
b='// '
i=s.index(a)
j=s.index('\n}',i)+2
k=scratch.index(a)
z=scratch.index('func ',scratch.index('\n}',scratch.index('func (st *packState) readPackedRecordScratch(',k))+3)
# Restrict extraction to the shared reader and its wrapper.
last=scratch.index('\n}',scratch.index('func (st *packState) readPackedRecordScratch(',k))+2
s=s[:i]+scratch[k:last]+s[j:]
a='func (srv *Server) handleListObjectsV2'
b='// listBatchManifestTimes'
v=chunk(s,a,b)
old='groupedTimes, groupedErrors = srv.store.listBatchManifestTimes(page, h)'
assert v.count(old)==1
v=v.replace(old,'''mode:=ma1368ListMode.Load()
 if mode&1!=0{groupedTimes,groupedErrors=srv.store.listBatchManifestTimes(page,h)}
 var listScratch []byte
 if groupedTimes==nil&&mode&2!=0&&srv.store.listManifestScratchUseful(page){listScratch=make([]byte,4096)}''')
old='createdAt, merr = srv.store.manifestCreatedAt(obj.entry, h)'
assert v.count(old)==1
v=v.replace(old,'''if listScratch!=nil{createdAt,merr=srv.store.manifestCreatedAtScratch(obj.entry,h,listScratch)}else{
  createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)
 }''')
s=s.replace(chunk(s,a,b),v,1)
i=s.index('// xmlAppendListKey')
j=scratch.index('func (s *Store) listManifestScratchUseful(')
z=scratch.index('\n}',scratch.index('func (s *Store) manifestCreatedAtScratch(',j))+2
s=s[:i]+'var ma1368ListMode atomic.Uint32\n\n'+scratch[j:z]+'\n\n'+s[i:]
(p/'src/zeros3.go').write_text(s)
