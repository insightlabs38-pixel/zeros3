"""Exact refactor of independently qualified unsigned AEC codec into profile-aware shared engine."""
def transform(s):
 pairs=[
 ('// DecodeExactAECUnsignedPredict decodes','// DecodeExactAECProfile decodes'),
 ('// EncodeExactAECUnsignedPredict derives','// EncodeExactAECProfile derives'),
 ('func aecPredictGeometry(p AECUnsignedPredict)', 'func aecPredictGeometry(p AECProfile)'),
 ('p.RSI<1||p.RSI>4096{return 0,0,0,fmt.Errorf("AEC: profile")}', 'p.RSI<1||p.RSI>4096||p.Restricted&&p.Width>4{return 0,0,0,fmt.Errorf("AEC: profile")}'),
 ('bits:=3;if p.Width>16{bits=5}else if p.Width>8{bits=4};return','bits:=3;if p.Width>16{bits=5}else if p.Width>8{bits=4}else if p.Restricted{bits=2;if p.Width<=2{bits=1}};return'),
 ('func DecodeExactAECUnsignedPredict(ctx context.Context,wire []byte,p AECUnsignedPredict,','func DecodeExactAECProfile(ctx context.Context,wire []byte,p AECProfile,'),
 ('func EncodeExactAECUnsignedPredict(ctx context.Context,codes []uint32,p AECUnsignedPredict,','func EncodeExactAECProfile(ctx context.Context,codes []uint32,p AECProfile,'),
 ('rawID:=(uint64(1)<<uint(idBits))-1\n for i:=int64(0);i<blocks;{','rawID:=(uint64(1)<<uint(idBits))-1;sign:=uint64(0);if p.Signed&&p.Preprocess{sign=uint64(1)<<uint(p.Width-1)}\n for i:=int64(0);i<blocks;{'),
 ('first:=i%int64(p.RSI)==0;start:=0','first:=p.Preprocess&&i%int64(p.RSI)==0;start:=0'),
 ('if first{prev=reference;if e=emit(prev);e!=nil{return nil,e}}','if first{prev=reference^sign;if e=emit(reference);e!=nil{return nil,e}}'),
 ('if e=emit(prev);e!=nil{return nil,e}}\n    i+=run;continue','v:=uint64(0);if p.Preprocess{v=prev^sign};if e=emit(v);e!=nil{return nil,e}}\n    i+=run;continue'),
 ('for j:=start;j<p.Block;j++{prev,e=aecPredInverse(prev,mapped[j],limit);if e!=nil{return nil,e};if e=emit(prev);e!=nil{return nil,e}}','for j:=start;j<p.Block;j++{v:=mapped[j];if p.Preprocess{prev,e=aecPredInverse(prev,v,limit);if e!=nil{return nil,e};v=prev^sign};if e=emit(v);e!=nil{return nil,e}}'),
 ('mapBlock:=func(i int64,m []uint64)(uint64,int,bool){off:=i*int64(p.Block);start:=0;var prev,ref uint64;if i%int64(p.RSI)==0{ref=value(off);prev=ref;start=1;m[0]=0}else{prev=value(off-1)};zero:=true','sign:=uint64(0);if p.Signed&&p.Preprocess{sign=uint64(1)<<uint(p.Width-1)}\n mapBlock:=func(i int64,m []uint64)(uint64,int,bool){off:=i*int64(p.Block);start:=0;var prev,ref uint64;if p.Preprocess&&i%int64(p.RSI)==0{ref=value(off);prev=ref^sign;start=1;m[0]=0}else if p.Preprocess{prev=value(off-1)^sign};zero:=true'),
 ('for j:=start;j<p.Block;j++{v:=value(off+int64(j));m[j]=aecPredForward(prev,v,limit);prev=v;zero=zero&&m[j]==0}','for j:=start;j<p.Block;j++{v:=value(off+int64(j));if p.Preprocess{m[j]=aecPredForward(prev,v^sign,limit);prev=v^sign}else{m[j]=v};zero=zero&&m[j]==0}'),
 ]
 for a,b in pairs:
  if a.startswith('if first{prev=reference;'):assert s.count(a)==2,a
  else:assert s.count(a)==1,a
  s=s.replace(a,b)
 return s
