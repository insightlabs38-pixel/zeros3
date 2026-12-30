def transform(s):
 pairs=[
 ('maxWire,maxOutput,false)','maxWire,maxOutput,false,nil)'),
 ('maxWire,maxOutput int64,szip bool)([]uint32,error){','maxWire,maxOutput int64,szip bool,record func(uint64,int,uint64)error)([]uint32,error){'),
 ('first:=p.Preprocess&&i%int64(p.RSI)==0;start:=0;run:=int64(1);var reference uint64','first:=p.Preprocess&&i%int64(p.RSI)==0;start:=0;run:=int64(1);var reference uint64;recipeLow:=-1'),
 ('low,e:=rd.read(1);if e!=nil{return nil,e};if e=readRef();','low,e:=rd.read(1);if e!=nil{return nil,e};recipeLow=int(low);if e=readRef();'),
 ('if run<=0||i%int64(p.RSI)+run>int64(p.RSI)||(i+run>blocks&&fs!=4){return fail("zero block span")}','if run<=0||i%int64(p.RSI)+run>int64(p.RSI)||(i+run>blocks&&fs!=4){return fail("zero block span")};if record!=nil{if e=record(code,recipeLow,fs);e!=nil{return nil,e}}'),
 ('  if first{prev=reference^sign;if e=emit(reference);e!=nil{return nil,e}}\n  for j:=start;','  if record!=nil{if e=record(code,recipeLow,0);e!=nil{return nil,e}}\n  if first{prev=reference^sign;if e=emit(reference);e!=nil{return nil,e}}\n  for j:=start;'),
 ('func DecodeExactHDF5SZIP(ctx context.Context,wire []byte,p HDF5SZIPProfile,wireSHA,rawSHA,codeSHA [32]byte,maxWire,maxRaw,maxWork int64)([]byte,error){','func DecodeExactHDF5SZIP(ctx context.Context,wire []byte,p HDF5SZIPProfile,wireSHA,rawSHA,codeSHA [32]byte,maxWire,maxRaw,maxWork int64)([]byte,error){\n return decodeExactHDF5SZIPRecipe(ctx,wire,p,wireSHA,rawSHA,codeSHA,maxWire,maxRaw,maxWork,nil)\n}\nfunc decodeExactHDF5SZIPRecipe(ctx context.Context,wire []byte,p HDF5SZIPProfile,wireSHA,rawSHA,codeSHA [32]byte,maxWire,maxRaw,maxWork int64,record func(uint64,int,uint64)error)([]byte,error){'),
 ('codeSHA,int64(len(payload)),maxWork,true);','codeSHA,int64(len(payload)),maxWork,true,record);')]
 for a,b in pairs:
  assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b)
 return s
