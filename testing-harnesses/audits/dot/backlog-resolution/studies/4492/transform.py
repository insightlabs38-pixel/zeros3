def transform(s):
 a='case 3:if len(f.Parameters)!=0{return nil,fmt.Errorf("HDF5 standard: checksum profile")}\n default:'
 b='case 3:if len(f.Parameters)!=0{return nil,fmt.Errorf("HDF5 standard: checksum profile")}\n case 6:if _,e:=hdf5ScaleIntegerProfile(f.Parameters);e!=nil{return nil,e}\n default:'
 assert s.count(a)==1;s=s.replace(a,b)
 a='case 1:if int64(len(v))>work{return fail("artifact work")}'
 b='case 6:v,e=hdf5ScaleIntegerDecode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,nil,e}\n  case 1:if int64(len(v))>work{return fail("artifact work")}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='case 1:if len(artifact)==0||int64(len(artifact))>maxIntermediate'
 b='case 6:v,e=hdf5ScaleIntegerEncode(ctx,v,f.Parameters,min(maxIntermediate,work));if e!=nil{return nil,e}\n  case 1:if len(artifact)==0||int64(len(artifact))>maxIntermediate'
 assert s.count(a)==1;s=s.replace(a,b);return s
