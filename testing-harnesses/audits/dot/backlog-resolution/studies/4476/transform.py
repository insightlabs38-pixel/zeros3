def transform(s):
 a='func(h *hdf5LegacyReader) modernMessages(off int64)(map[byte][]byte,error){'
 i=s.index(a);j=s.index('// BuildHDF5ModernPhysicalDirectory',i)
 # Existing unique dataset-message consumer kept as a narrow wrapper.
 s=s[:i]+'''func(h *hdf5LegacyReader) modernMessages(off int64)(map[byte][]byte,error){
 multi,e:=h.modernMessagesMulti(off);if e!=nil{return nil,e};out:=make(map[byte][]byte,len(multi));for k,v:=range multi{if len(v)!=1{return nil,fmt.Errorf("HDF5 modern: duplicate dataset message")};out[k]=v[0]};return out,nil
}
'''+s[j:]
 a='name==""||strings.Contains(name,"/")||expected==([32]byte{})'
 # Preserve the separate legacy API unchanged; this occurs in both.
 assert s.count(a)==2;i=s.index('// BuildHDF5ModernPhysicalDirectory');s=s[:i]+s[i:].replace(a,'name==""||expected==([32]byte{})',1)
 a='h:=hdf5LegacyReader{ctx:ctx,r:r,size:size,budget:maxMeta};'
 assert s.count(a)==1;s=s.replace(a,'h:=hdf5LegacyReader{ctx:ctx,r:r,size:size,budget:maxMeta,maxNodes:maxPages};')
 a='root:=int64(u(b[36:]));rm,e:=h.modernMessages(root);if e!=nil{return nil,e};link:=rm[6];if len(link)<11||link[0]!=1||link[1]!=0||len(link)!=3+int(link[2])+8||string(link[3:3+int(link[2])])!=name||u(link[3+int(link[2]):])>math.MaxInt64{return fail("root compact link")}\n ds:=int64(u(link[3+int(link[2]):]));m,e:=h.modernMessages(ds);'
 b='root:=int64(u(b[36:]));ds,e:=h.modernResolvePath(root,name);if e!=nil{return nil,e};m,e:=h.modernMessages(ds);'
 assert s.count(a)==1;s=s.replace(a,b)
 return s
