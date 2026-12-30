def transform(s):
 old='func DecodeExactAECUnsignedPredict(ctx context.Context,wire []byte,p AECUnsignedPredict,wireSHA,sampleSHA [32]byte,maxWire,maxOutput int64)([]uint32,error){'
 new=old+'\n return decodeExactAECUnsignedPredictMarks(ctx,wire,p,wireSHA,sampleSHA,maxWire,maxOutput,nil)\n}\nfunc decodeExactAECUnsignedPredictMarks(ctx context.Context,wire []byte,p AECUnsignedPredict,wireSHA,sampleSHA [32]byte,maxWire,maxOutput int64,mark func(int64,int64))([]uint32,error){'
 assert s.count(old)==1;s=s.replace(old,new)
 old='  if e:=ctx.Err();e!=nil{return nil,e};code,e:=rd.read(idBits);'
 new='  if e:=ctx.Err();e!=nil{return nil,e};if mark!=nil&&i%int64(p.RSI)==0{mark(i*int64(p.Block),rd.at)};code,e:=rd.read(idBits);'
 assert s.count(old)==1;s=s.replace(old,new)
 old=' if at<p.Count{return fail("sample coverage")};tail:=int64(len(wire))*8-rd.at;'
 new=' if at<p.Count{return fail("sample coverage")};if mark!=nil{mark(p.Count,rd.at)};tail:=int64(len(wire))*8-rd.at;'
 assert s.count(old)==1;return s.replace(old,new)
