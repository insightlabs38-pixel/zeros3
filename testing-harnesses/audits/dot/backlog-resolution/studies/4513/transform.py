def transform(s):
 a=s.index('func BuildHDF5ModernPhysicalDirectory');z=s.index('func ReadHDF5ModernChunkCoordinates',a);v=s[a:z]
 def rep(a,b):
  nonlocal v
  assert v.count(a)==1,(a,v.count(a));v=v.replace(a,b)
 rep(';u:=binary.LittleEndian.Uint64','')
 rep('if !bytes.Equal(b[:8],[]byte{137,72,68,70,13,10,26,10})||(b[8]!=2&&b[8]!=3)||b[9]!=8||b[10]!=8||u(b[12:])!=uint64(base)||u(b[28:])!=uint64(sourceSize)||u(b[36:])>math.MaxInt64||!hdf5ModernChecked(b){return fail("superblock")}','''w:=int(b[9]);if !bytes.Equal(b[:8],sig)||(b[8]!=2&&b[8]!=3)||(w!=4&&w!=8)||b[10]!=byte(w){return fail("superblock width")}
 u:=func(z []byte)uint64{return hdf5ModernU(z[:w])};undef:=uint64(math.MaxUint64);if w==4{undef=math.MaxUint32}
 if u(b[12:])!=uint64(base)||u(b[12+2*w:])!=uint64(sourceSize)||u(b[12+3*w:])==undef||u(b[12+3*w:])>math.MaxInt64||!hdf5ModernChecked(b[:16+4*w]){return fail("superblock")}''')
 rep('root:=int64(u(b[36:]));','root:=int64(u(b[12+3*w:]));')
 rep('len(link)<11','len(link)<3+w')
 rep('len(link)!=3+int(link[2])+8','len(link)!=3+int(link[2])+w')
 rep('len(d)<4+8*rank','len(d)<4+w*rank')
 rep('shape[i]=u(d[4+8*i:])','shape[i]=u(d[4+w*i:])')
 rep('len(d)<4+16*rank','len(d)<4+2*w*rank')
 rep('maxshape[i]=u(d[4+8*rank+8*i:])','maxshape[i]=u(d[4+w*rank+w*i:]);if maxshape[i]==undef{maxshape[i]=math.MaxUint64}')
 rep('len(tail)!=20','len(tail)!=2*w+4')
 rep('u(tail[12:]),u(tail),binary.LittleEndian.Uint32(tail[8:])','u(tail[w+4:]),u(tail),binary.LittleEndian.Uint32(tail[w:])')
 rep('len(tail)!=8||len(params)!=0','len(tail)!=w||len(params)!=0')
 rep('len(tail)!=9||len(params)!=4','len(tail)!=1+w||len(params)!=4')
 rep('h.readAt(a,28)','h.readAt(a,int64(12+2*w))')
 rep('head[6]<13||head[6]>20','int(head[6])<w+5||int(head[6])>w+12')
 rep('u(head[16:])','u(head[8+w:])') if v.count('u(head[16:])')==1 else None
 v=v.replace('u(head[16:])','u(head[8+w:])')
 rep('headerLen:=int64(14)','headerLen:=int64(6+w)')
 rep('(math.MaxInt64-18)/es','(math.MaxInt64-int64(10+w))/es')
 rep('out.IndexMetadataBytes=28+headerLen+4','out.IndexMetadataBytes=int64(12+2*w)+headerLen+4')
 rep('entries=db[14:len(db)-4]','entries=db[6+w:len(db)-4]')
 rep('db[14+j/8]','db[uint64(6+w)+j/8]')
 rep('z[8:es-4]','z[w:es-4]')
 rep('if off==math.MaxUint64','if off==undef')
 rep('case 4:\n  if l[2]!=0','case 4:\n  if w!=8{return fail("four-byte extensible index unqualified")};if l[2]!=0')
 rep('len(tail)!=14||len(params)!=4','len(tail)!=6+w||len(params)!=4')
 rep('hdf5ModernBTreeChunks(ctx,&h,a,binary','hdf5ModernBTreeChunks(ctx,&h,a,w,binary')
 s=s[:a]+v+s[z:]
 a=s.index('func hdf5ModernBTreeChunks');z=s.index('\n}',a)+2;v=s[a:z]
 rep('addr int64,expectedNode','addr int64,w int,expectedNode')
 rep('h.readAt(addr,38)','h.readAt(addr,int64(22+2*w))')
 rep('u:=binary.LittleEndian.Uint64;root:=u(head[16:]);nr:=uint64(binary.LittleEndian.Uint16(head[24:]));total:=u(head[26:])','u:=func(z []byte)uint64{return hdf5ModernU(z[:w])};root:=u(head[16:]);nr:=uint64(binary.LittleEndian.Uint16(head[16+w:]));total:=u(head[18+w:])')
 rep('rs<12+8*uint64(len(grid))+1||rs>12+8*uint64(len(grid))+8','rs<uint64(w+4)+8*uint64(len(grid))+1||rs>uint64(w+4)+8*uint64(len(grid))+8')
 rep('ps:=uint64(8+nw+tw)','ps:=uint64(w+nw+tw)')
 rep('meta:=int64(38);sizeBytes:=int(rs)-12-8*len(grid)','meta:=int64(22+2*w);sizeBytes:=int(rs)-w-4-8*len(grid)')
 rep('v[8:8+sizeBytes]','v[w:w+sizeBytes]')
 rep('v[8+sizeBytes:]','v[w+sizeBytes:]')
 rep('x:=u(v[12+sizeBytes+i*8:])','x:=binary.LittleEndian.Uint64(v[w+4+sizeBytes+i*8:])')
 rep('v[8:8+nw]','v[w:w+nw]')
 rep('v[8+nw:8+nw+tw]','v[w+nw:w+nw+tw]')
 return s[:a]+v+s[z:]
