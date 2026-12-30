def transform(s):
 pairs=[
 ('func aecPredictGeometry(p AECProfile)(int64,int,uint64,error){','func aecPredictGeometry(p AECProfile,szip bool)(int64,int,uint64,error){'),
 ('(p.Block!=8&&p.Block!=16&&p.Block!=32&&p.Block!=64)','(!szip&&(p.Block!=8&&p.Block!=16&&p.Block!=32&&p.Block!=64)||szip&&(p.Block<2||p.Block>32||p.Block%2!=0))'),
 ('func DecodeExactAECProfile(ctx context.Context,wire []byte,p AECProfile,wireSHA,sampleSHA [32]byte,maxWire,maxOutput int64)([]uint32,error){','func DecodeExactAECProfile(ctx context.Context,wire []byte,p AECProfile,wireSHA,sampleSHA [32]byte,maxWire,maxOutput int64)([]uint32,error){\n return decodeExactAECProfileInternal(ctx,wire,p,wireSHA,sampleSHA,maxWire,maxOutput,false)\n}\nfunc decodeExactAECProfileInternal(ctx context.Context,wire []byte,p AECProfile,wireSHA,sampleSHA [32]byte,maxWire,maxOutput int64,szip bool)([]uint32,error){'),
 ('func EncodeExactAECProfile(ctx context.Context,codes []uint32,p AECProfile,sampleSHA,wireSHA [32]byte,wireBytes,maxWire,maxInput int64)([]byte,error){','func EncodeExactAECProfile(ctx context.Context,codes []uint32,p AECProfile,sampleSHA,wireSHA [32]byte,wireBytes,maxWire,maxInput int64)([]byte,error){\n return encodeExactAECProfileInternal(ctx,codes,p,sampleSHA,wireSHA,wireBytes,maxWire,maxInput,false)\n}\nfunc encodeExactAECProfileInternal(ctx context.Context,codes []uint32,p AECProfile,sampleSHA,wireSHA [32]byte,wireBytes,maxWire,maxInput int64,szip bool)([]byte,error){'),
 ('aecPredictGeometry(p);','aecPredictGeometry(p,szip);')]
 for a,b in pairs:
  assert s.count(a)==(2 if a=='aecPredictGeometry(p);' else 1),(a,s.count(a));s=s.replace(a,b)
 return s
