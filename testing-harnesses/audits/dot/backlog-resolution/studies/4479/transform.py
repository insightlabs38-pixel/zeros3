def transform(s):
 a='directRows:=uint64(2);for x:=bs;x<mx;x<<=1{directRows++};if rows>directRows{return fail("indirect heap level")}'
 b='directRows:=uint64(2);for x:=bs;x<mx;x<<=1{directRows++}'
 assert s.count(a)==1;s=s.replace(a,b)
 i=s.index(' type block struct{logical,size,physical uint64};var blocks []block')
 j=s.index(' rec,e:=index(tree,5,4);',i)
 s=s[:i]+''' want:=hdf5ModernChecksum([]byte(name))
 locate:=func(ho,sz uint64)(hdf5DenseBlock,error){return h.modernDenseLocateBlock(heap,root,rows,w,bs,directRows,offn,ho,sz)}
'''+s[j:]
 a='rec,e:=index(tree,5,4);if e!=nil{return hdf5ModernLink{},e};want:=hdf5ModernChecksum([]byte(name));'
 b='rec,e:=h.modernDenseSearchIndex(tree,5,4,idlen,uint64(want));if e!=nil{return hdf5ModernLink{},e};'
 assert s.count(a)==1;s=s.replace(a,b)
 i=s.index('matches:=0;var data []byte',s.index('rec,e:=h.modernDenseSearchIndex'))
 j=s.index('l,e:=hdf5ModernParseLink(data);',i)
 s=s[:i]+'''q,e:=locate(ho,sz);if e!=nil{return hdf5ModernLink{},e};d:=loaded[q.physical];prefix:=uint64(17+offn)
  if d==nil{if q.physical>math.MaxInt64||q.size>math.MaxInt64{return fail("heap block extent")};d,e=h.readAt(int64(q.physical),int64(q.size));if e!=nil{return hdf5ModernLink{},e};if uint64(len(d))<prefix||string(d[:4])!="FHDB"||d[4]!=0||u(d[5:])!=uint64(heap)||hdf5ModernU(d[13:13+offn])!=q.logical{return fail("direct block identity")};cs:=13+offn;proof:=binary.LittleEndian.Uint32(d[cs:]);for j:=0;j<4;j++{d[cs+j]=0};if hdf5ModernChecksum(d)!=proof{return fail("direct block checksum")};loaded[q.physical]=d};off:=ho-q.logical;data:=d[off:off+sz];'''+s[j:]
 a='r,e:=index(creation,6,8);'
 b='r,e:=h.modernDenseSearchIndex(creation,6,8,idlen,found.order);'
 assert s.count(a)==1;s=s.replace(a,b)
 return s
