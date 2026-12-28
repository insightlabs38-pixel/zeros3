import sys,pathlib,json,gzip,hashlib,struct,time,math,fractions,numpy as np
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';raw=gzip.decompress(b);assert struct.unpack('>IIII',raw[:16])==(2051,10000,28,28);x=np.frombuffer(raw,dtype='u1',offset=16).reshape(10000,784);ids=[i for i in range(512)if i%31!=30];queries=x[512:520];prior={r['mode']:r for r in json.load(open('studies/3322/out/oracle.json'))};results=[]
def dyadic(x):
 n,d=float(x).as_integer_ratio();assert d&(d-1)==0;return n,-(d.bit_length()-1)
def exact_metric(a,b):
 terms=[(dyadic(x),dyadic(y))for x,y in zip(a,b)];e=min(min(x[1],y[1])for x,y in terms);v=sum(((x[0]<<(x[1]-e))-(y[0]<<(y[1]-e)))**2 for x,y in terms);return v,2*e
for mode,table in [('u8',np.arange(256,dtype='u1')),('f16',(np.arange(256,dtype='f4')/np.float32(255)).astype('f2')),('f32',np.arange(256,dtype='f4')/np.float32(255)),('f64',np.arange(256,dtype='f8')/255.0)]:
 dy=[dyadic(v)for v in table];scale=min(e for _,e in dy);lut=[n<<(e-scale)for n,e in dy];vectors=[[lut[p]for p in x[i]]for i in ids];qv=[[lut[p]for p in r]for r in queries];start=time.process_time();maxbits=0;rank_matches=0;allrows=[];allscores=[]
 for qi,q in enumerate(qv):
  dist=[]
  for i,v in zip(ids,vectors):
   d=sum((a-b)**2 for a,b in zip(v,q));maxbits=max(maxbits,d.bit_length());dist.append((d,i))
  top=sorted(dist)[:10];allrows.append([i for _,i in top]);allscores.append([str(d) for d,_ in top]);
  # Compare the exact dyadic result against a second rational arithmetic oracle.
  for d,i in top[:1]:
   f=sum((fractions.Fraction(float(table[p]))-fractions.Fraction(float(table[r])))**2 for p,r in zip(x[i],queries[qi]));assert f==fractions.Fraction(d)*(fractions.Fraction(2)**(2*scale))
  if mode in prior and [i for _,i in top]==[r['row']for r in prior[mode]['queries'][qi]['top']]:rank_matches+=1
 results.append(dict(mode=mode,rows=len(ids),queries=len(qv),common_binary_exponent=scale,max_scaled_difference_bits=(max(lut)-min(lut)).bit_length(),max_accumulated_squared_distance_bits=maxbits,all_fit_128=maxbits<=128,rank_matches_scalar_binary64=rank_matches if mode in prior else None,cpu=time.process_time()-start,exact_top_rows=allrows,exact_top_mantissas=allscores))
# Exact control where naive binary64 squared distance loses ordering by underflow or overflow.
hi=sys.float_info.max;tiny=math.ulp(0.0);controls=[]
for name,q,a,b in [('underflow',[hi,0.0],[hi,tiny],[hi,0.0]),('overflow',[hi],[ -hi],[-hi/2]),('signed-zero',[0.0],[-0.0],[0.0])]:
 da,ea=exact_metric(q,a);db,eb=exact_metric(q,b);za=fractions.Fraction(da)*fractions.Fraction(2)**ea;zb=fractions.Fraction(db)*fractions.Fraction(2)**eb;fa=sum((x-y)*(x-y)for x,y in zip(q,a));fb=sum((x-y)*(x-y)for x,y in zip(q,b));assert (za==zb)==(name=='signed-zero');controls.append(dict(name=name,exact_compare=(za>zb)-(za<zb),naive_squared_tie=fa==fb,exact_mantissa_bits=[da.bit_length(),db.bit_length()],exponents=[ea,eb]))
ints=[]
for name,x,y in [('u64-max',[0,0],[2**64-1,2**64-1]),('i64-extreme',[-2**63,-2**63],[2**63-1,2**63-1]),('decimal-fixed',[int.from_bytes(bytes.fromhex('80000000000000000000000000000000'),'big',signed=True)],[2**127-1])]:
 d=sum((a-b)**2 for a,b in zip(x,y));ints.append(dict(name=name,exact_distance_bits=d.bit_length(),needs_promotion=d.bit_length()>128))
print(json.dumps(dict(data='Fashion-MNIST authentic 512 source / 8 held-out queries',modes=results,float_controls=controls,integer_controls=ints),indent=2))
