import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('tree    *FileTreeReader\n\tsources []io.ReaderAt','tree    *FileTreeReader\n ownsTree bool\n\tsources []io.ReaderAt')
head='func (s *Store) FileTreeOpenCompositeBytes(ctx context.Context, id string, gen uint64, path string, root, manifestSHA, outputSHA [32]byte, outputSize int64, lim CompositeByteLimits) (v *CompositeByteView, err error) {'
rep(head,head+'''
 return s.fileTreeOpenCompositeBytesShared(ctx,id,gen,path,root,manifestSHA,outputSHA,outputSize,lim,nil,nil)
}
func (s *Store) fileTreeOpenCompositeBytesShared(ctx context.Context, id string, gen uint64, path string, root, manifestSHA, outputSHA [32]byte, outputSize int64, lim CompositeByteLimits, shared *FileTreeReader, cache *compositeFamilyCache) (v *CompositeByteView, err error) {''')
rep('''rd, e := s.FileTreeOpenReader(id, gen)
	if e != nil {
		return nil, e
	}
	view := &CompositeByteView{tree: rd, size: outputSize}''','''rd:=shared
 var e error
 if rd==nil {rd,e=s.FileTreeOpenReader(id,gen);if e!=nil{return nil,e}}
 view:=&CompositeByteView{tree:rd,ownsTree:shared==nil,size:outputSize}''')
rep('var totalSources, total int64\n\tused := make([]bool, len(m.Sources))','''if cache!=nil {
  if len(m.Sources)>cache.limits.SourceReferences-cache.stats.SourceReferences{return fail("family source references")}
  cache.stats.SourceReferences+=len(m.Sources)
 }
 var totalSources,total int64
 used := make([]bool,len(m.Sources))''')
rep('''case "raw":
			r, e := rd.Open(q.Path)
			if e != nil {
				return nil, e
			}
			if r.Info.Size != q.Size {
				return fail("raw source extent")
			}
			if e = fastaViewWire(ctx, r, q.SHA); e != nil {
				return nil, e
			}
			source = r''','''case "raw":
   if cache!=nil {if r,ok:=cache.raw[q];ok{source=r;cache.stats.RawProofHits++;break}
    if q.Size>cache.limits.RawVerifiedBytes-cache.stats.RawProofBytes{return fail("family raw proof bytes")}
   }
   r,e:=rd.Open(q.Path)
   if e!=nil{return nil,e}
   if r.Info.Size!=q.Size{return fail("raw source extent")}
   if e=fastaViewWire(ctx,r,q.SHA);e!=nil{return nil,e}
   if cache!=nil {cache.raw[q]=r;cache.stats.RawProofs++;cache.stats.RawProofBytes+=q.Size}
   source=r''')
rep('''if e := v.tree.Close(); e != nil && err == nil {
		err = e
	}
	v.fasta = nil''','''if v.ownsTree {if e:=v.tree.Close();e!=nil&&err==nil{err=e}}
 v.fasta = nil''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
