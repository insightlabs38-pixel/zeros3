def transform(s):
 a='h:=hdf5LegacyReader{ctx:ctx,r:r,size:size,budget:maxMeta};b,e:=h.readAt(0,48);if e!=nil{return nil,e};u:=binary.LittleEndian.Uint64'
 b='''sourceSize:=size;h:=hdf5LegacyReader{ctx:ctx,r:r,size:size,budget:maxMeta};b,e:=h.readAt(0,48);if e!=nil{return nil,e};u:=binary.LittleEndian.Uint64
 sig:=[]byte{137,72,68,70,13,10,26,10};base:=int64(0)
 if !bytes.Equal(b[:8],sig){for at:=int64(512);at<=sourceSize-48;{z,e:=h.readAt(at,48);if e!=nil{return nil,e};if bytes.Equal(z[:8],sig){base=at;b=z;break};if at>(sourceSize-48)/2{break};at*=2};if base==0{return fail("superblock signature")}}
 if base>0{size=sourceSize-base;r=io.NewSectionReader(r,base,size);h.r=r;h.size=size}
'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='u(b[12:])!=0||u(b[28:])!=uint64(size)'
 b='u(b[12:])!=uint64(base)||u(b[28:])!=uint64(sourceSize)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='SourceSHA:expected,SourceBytes:size}'
 b='SourceSHA:expected,SourceBytes:sourceSize}'
 # only modern directory constructor matches this exact suffix.
 assert s.count(a)==1;s=s.replace(a,b)
 a='p.MetadataBytes=h.read;return out,nil'
 b='''p.MetadataBytes=h.read
 if base!=0{p.RootGroup+=base;p.ObjectHeader+=base;if p.ChunkTree>0{p.ChunkTree+=base};if out.IndexAddress>=0{out.IndexAddress+=base};for i:=range p.Chunks{p.Chunks[i].Offset+=base}}
 return out,nil'''
 assert s.count(a)==1;s=s.replace(a,b)
 return s
