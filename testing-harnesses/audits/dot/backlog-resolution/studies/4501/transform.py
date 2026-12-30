def transform(s):
 a='case 6:if _,e:=hdf5ScaleIntegerProfile(f.Parameters);e!=nil{return nil,e}'
 b='case 5:if _,e:=hdf5AtomicNBitProfile(f.Parameters);e!=nil{return nil,e}\n case 6:if _,e:=hdf5ScaleIntegerProfile(f.Parameters);e!=nil{return nil,e}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='case 6:v,e=hdf5ScaleIntegerDecode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,nil,e}'
 b='case 5:v,e=hdf5AtomicNBitDecode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,nil,e}\n  '+a
 assert s.count(a)==1;s=s.replace(a,b)
 a='case 6:v,e=hdf5ScaleIntegerEncode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,e}'
 b='case 5:v,e=hdf5AtomicNBitEncode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,e}\n  '+a
 assert s.count(a)==1;s=s.replace(a,b);return s
