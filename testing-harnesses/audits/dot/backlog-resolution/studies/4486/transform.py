def transform(s):
 a='FilterParameters []uint32;Chunks []HDF5LegacyChunk'
 b='FilterParameters []uint32;Filters []HDF5FilterSpec;Chunks []HDF5LegacyChunk'
 assert s.count(a)==1;s=s.replace(a,b)
 a='func BuildHDF5LegacySZIPDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,name string,maxFile,maxMeta,maxChunkBytes int64,maxNodes,maxChunks int)(*HDF5LegacyDirectory,error){'
 b=a+'\n return buildHDF5LegacyPhysicalDirectory(ctx,r,size,expected,name,maxFile,maxMeta,maxChunkBytes,maxNodes,maxChunks,true)\n}\nfunc BuildHDF5LegacyPhysicalDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,name string,maxFile,maxMeta,maxChunkBytes int64,maxNodes,maxChunks int)(*HDF5LegacyDirectory,error){return buildHDF5LegacyPhysicalDirectory(ctx,r,size,expected,name,maxFile,maxMeta,maxChunkBytes,maxNodes,maxChunks,false)}\nfunc buildHDF5LegacyPhysicalDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,name string,maxFile,maxMeta,maxChunkBytes int64,maxNodes,maxChunks int,requireSZIP bool)(*HDF5LegacyDirectory,error){'
 assert s.count(a)==1;s=s.replace(a,b)
 a='||len(dt)<8||len(filters)<16||filters[0]!=1||filters[1]!=1{return fail("layout profile")}'
 b='||len(dt)<8{return fail("layout profile")}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='fid,nlen,nv:=binary.LittleEndian.Uint16(filters[8:]),int(binary.LittleEndian.Uint16(filters[10:])),int(binary.LittleEndian.Uint16(filters[14:]));if fid!=4||nlen%8!=0||nv!=4||nlen>len(filters)-16||nv*4>len(filters)-16-nlen{return fail("filter pipeline")};params:=make([]uint32,nv);for i:=range params{params[i]=binary.LittleEndian.Uint32(filters[16+nlen+4*i:])}'
 b='specs,e:=hdf5PhysicalFilterSpecs(filters,1);if e!=nil{return nil,e};params:=hdf5SingleSZIPParams(specs);if requireSZIP&&params==nil{return fail("single SZIP filter profile")}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='FilterParameters:params,SourceSHA:expected'
 assert s.count(a)==2;s=s.replace(a,'FilterParameters:params,Filters:specs,SourceSHA:expected')
 a='||seen[key]||mask>1||sz<=0'
 assert s.count(a)==1;s=s.replace(a,'||seen[key]||!hdf5PhysicalMaskValid(mask,len(specs))||sz<=0')
 a='var params []uint32\n if f:=m[11];f!=nil{if len(f)!=24||f[0]!=2||f[1]!=1||binary.LittleEndian.Uint16(f[2:])!=4||binary.LittleEndian.Uint16(f[6:])!=4{return fail("filter pipeline")};params=make([]uint32,4);for i:=range params{params[i]=binary.LittleEndian.Uint32(f[8+4*i:])}}'
 b='specs,e:=hdf5PhysicalFilterSpecs(m[11],2);if e!=nil{return nil,e};params:=hdf5SingleSZIPParams(specs)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='||mask>1||len(p.Chunks)>=maxChunks'
 assert s.count(a)==1;s=s.replace(a,'||!hdf5PhysicalMaskValid(mask,len(specs))||len(p.Chunks)>=maxChunks')
 a='case 1:if logical!=1||l[2]!=2||len(tail)!=20||len(params)!=4{return fail("single chunk")};if e=add(0,u(tail[12:]),u(tail),binary.LittleEndian.Uint32(tail[8:]));e!=nil{return nil,e}'
 b='case 1:if logical!=1{return fail("single chunk")};if len(specs)==0{if l[2]!=0||len(tail)!=8{return fail("single raw chunk")};if e=add(0,u(tail),raw,0);e!=nil{return nil,e}}else{if l[2]!=2||len(tail)!=20{return fail("single filtered chunk")};if e=add(0,u(tail[12:]),u(tail),binary.LittleEndian.Uint32(tail[8:]));e!=nil{return nil,e}}'
 assert s.count(a)==1;s=s.replace(a,b)
 s=s.replace('len(params)!=0{return fail("implicit index")}', 'len(specs)!=0{return fail("implicit index")}')
 a='if l[2]!=0||len(tail)!=9||len(params)!=4||u(tail[1:])>math.MaxInt64{return fail("fixed array index")}'
 b='if l[2]!=0||len(tail)!=9||u(tail[1:])>math.MaxInt64{return fail("fixed array index")};client:=byte(0);if len(specs)!=0{client=1}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='head[5]!=1||head[7]!=tail[0]||head[7]>62||head[6]<13||head[6]>20'
 b='head[5]!=client||head[7]!=tail[0]||head[7]>62||client==0&&head[6]!=8||client==1&&(head[6]<13||head[6]>20)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='db[5]!=1||u(db[6:])'
 assert s.count(a)==1;s=s.replace(a,'db[5]!=client||u(db[6:])')
 a='off:=u(z);sz:=hdf5ModernU(z[8:es-4]);mask:=binary.LittleEndian.Uint32(z[es-4:]);if off==math.MaxUint64{if sz!=0||mask!=0{return fail("undefined entry")};continue};'
 b='off:=u(z);sz:=raw;mask:=uint32(0);if client==1{sz=hdf5ModernU(z[8:es-4]);mask=binary.LittleEndian.Uint32(z[es-4:])};if off==math.MaxUint64{if client==1&&(sz!=0||mask!=0){return fail("undefined entry")};continue};'
 assert s.count(a)==1;s=s.replace(a,b)
 s=s.replace('len(tail)!=13||len(params)!=4','len(tail)!=13||len(specs)==0').replace('len(tail)!=14||len(params)!=4','len(tail)!=14||len(specs)==0')
 return s
