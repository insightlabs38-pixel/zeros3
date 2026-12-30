def transform(s):
 a='type ntfsSelectedAttr struct{typ uint32;name string;flags uint16;resident bool;'
 b='type ntfsSelectedAttr struct{typ uint32;name string;flags,aid uint16;resident bool;'
 assert s.count(a)==1;s=s.replace(a,b)
 a='a:=ntfsSelectedAttr{typ:typ,name:name,flags:flags,resident:nr==0,valueOffset:-1}'
 b='a:=ntfsSelectedAttr{typ:typ,name:name,flags:flags,aid:binary.LittleEndian.Uint16(v[14:]),resident:nr==0,valueOffset:-1}'
 assert s.count(a)==1;s=s.replace(a,b)
 a=s.index('func BuildNTFSSelectedDirectory');z=s.index('// ReadNTFSSelectedRange',a);t=s[a:z];i=t.index('proof,e:=ntfsSelectedDigest');j=t.index(' type cached struct',i)
 body=t[i:j]
 # The exact existing source and metadata bootstrap becomes a reusable private
 # helper. Retain original full source, budget and fixup checks.
 helper='''func ntfsSelectedOpenMFT(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxAttrs,maxRuns int)(*NTFSSelectedDirectory,error){
 fail:=func(s string)(*NTFSSelectedDirectory,error){return nil,fmt.Errorf("NTFS selected: %s",s)}
 if size<1024||size>maxSource||maxMeta<0||maxAttrs<=0||maxRuns<=0||expected==([32]byte{}){return fail("source or metadata budget")};'''+body+'''d.MetadataBytes=n.read;return d,nil
}
'''
 t=t[:i]+'''d,e:=ntfsSelectedOpenMFT(ctx,r,size,expected,maxSource,maxMeta,maxAttrs,maxRuns);if e!=nil{return nil,e};n:=&ntfsReadBounds{ctx:ctx,r:r,size:size,budget:maxMeta-d.MetadataBytes};recordBytes,cluster:=d.RecordBytes,d.ClusterBytes;u:=binary.LittleEndian.Uint64
'''+t[j:]
 t=t.replace('len(mft.runs)','len(d.MFTRuns)').replace('mft.size','d.MFTSize').replace('mft.runs','d.MFTRuns').replace('d.MetadataBytes=n.read;return d,nil','d.MetadataBytes+=n.read;return d,nil')
 return s[:a]+helper+t+s[z:]
