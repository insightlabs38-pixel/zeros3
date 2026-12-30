def transform(s):
 a=s.index('func BuildHDF5ModernPhysicalDirectory');z=s.index('func ReadHDF5ModernChunkCoordinates',a);v=s[a:z]
 def rep(a,b):
  nonlocal v
  assert v.count(a)==1,(a,v.count(a));v=v.replace(a,b)
 rep('w:=int(b[9]);','w,lw:=int(b[9]),int(b[10]);')
 rep('||b[10]!=byte(w)','||(lw!=4&&lw!=8)')
 rep('undef:=uint64(math.MaxUint64);if w==4{undef=math.MaxUint32}','undef,lundef:=uint64(math.MaxUint64),uint64(math.MaxUint64);if w==4{undef=math.MaxUint32};if lw==4{lundef=math.MaxUint32};length:=func(z []byte)uint64{return hdf5ModernU(z[:lw])}')
 rep('len(d)<4+w*rank','len(d)<4+lw*rank')
 rep('shape[i]=u(d[4+w*i:])','shape[i]=length(d[4+lw*i:])')
 rep('len(d)<4+2*w*rank','len(d)<4+2*lw*rank')
 rep('maxshape[i]=u(d[4+w*rank+w*i:]);if maxshape[i]==undef','maxshape[i]=length(d[4+lw*rank+lw*i:]);if maxshape[i]==lundef')
 rep('len(tail)!=2*w+4','len(tail)!=w+lw+4')
 rep('u(tail[w+4:]),u(tail),binary.LittleEndian.Uint32(tail[w:])','u(tail[lw+4:]),length(tail),binary.LittleEndian.Uint32(tail[lw:])')
 rep('h.readAt(a,int64(12+2*w))','h.readAt(a,int64(12+w+lw))')
 rep('u(head[8:])!=logical','length(head[8:])!=logical')
 assert v.count('u(head[8+w:])')==2;v=v.replace('u(head[8+w:])','u(head[8+lw:])')
 rep('out.IndexMetadataBytes=int64(12+2*w)+headerLen+4','out.IndexMetadataBytes=int64(12+w+lw)+headerLen+4')
 rep('if w!=8{return fail("four-byte extensible index unqualified")}','if w!=8||lw!=8{return fail("non-64-bit extensible index unqualified")}')
 rep('hdf5ModernBTreeChunks(ctx,&h,a,w,binary','hdf5ModernBTreeChunks(ctx,&h,a,w,lw,binary')
 s=s[:a]+v+s[z:]
 a=s.index('func hdf5ModernBTreeChunks');z=s.index('\n}',a)+2;v=s[a:z]
 rep('addr int64,w int,expectedNode','addr int64,w,lw int,expectedNode')
 rep('h.readAt(addr,int64(22+2*w))','h.readAt(addr,int64(22+w+lw))')
 rep('total:=u(head[18+w:])','total:=hdf5ModernU(head[18+w:18+w+lw])')
 rep('meta:=int64(22+2*w)','meta:=int64(22+w+lw)')
 return s[:a]+v+s[z:]
