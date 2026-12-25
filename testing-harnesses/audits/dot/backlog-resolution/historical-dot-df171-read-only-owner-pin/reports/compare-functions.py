import hashlib,re,pathlib
a=pathlib.Path('/tmp/zs-base167/zeros3.go').read_text();b=pathlib.Path('/tmp/zs-base171/zeros3.go').read_text()
items=[
 'func repIRReconstructStream(', 'func concatLargeRange(', 'type storeRepSource struct {','func (src *storeRepSource) chunk(', 'func (src *storeRepSource) ReadAt(', 'func (src *storeRepSource) release(', 'func (src *storeRepSource) prefetchSums(', 'func (src *storeRepSource) prefetchEnts(', 'func packPrimary(', 'func (s *Store) packLookup(', 'func (st *packState) lookup(', 'func (r *packRunReader) read(', 'func (s *Store) readServedRange(', 'func (s *Store) openServedReaderFor(', 'func (s *Store) openBodyReaderFor(', 'func (s *Store) newRepSource(', 'func (s *Store) repOpenReader(', 'func repIRnewWindowFor(']
def get(s,head):
 i=s.find('\n'+head)
 if i<0:return None
 j=s.find('\n}',i+1)
 if j<0:return None
 return s[i+1:j+2]
print('declaration\tstatus\tDF167_sha256\tDF171_sha256')
for h in items:
 x,y=get(a,h),get(b,h)
 xx=hashlib.sha256(x.encode()).hexdigest() if x else '-';yy=hashlib.sha256(y.encode()).hexdigest() if y else '-'
 print(h,'same'if xx==yy and xx!='-'else 'changed-or-missing',xx,yy,sep='\t')
