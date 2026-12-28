import pathlib,sys,json,zlib,hashlib,numpy as np
sys.path.insert(0,'studies/3064');from ifd import parse,sha
root=pathlib.Path(sys.argv[1]);rows=[]
for x in json.load(open('studies/3099/out/result.json'))['rows']:
 p=root/x['file'];b=p.read_bytes();assert sha(b)==x['sha'];o,big,h,ds=parse(b);d=ds[0]['tags'];v=lambda id:d[id]['values'][0];w,h=v(256),v(257);bs=x['bits']//8;assert v(278)==h and len(d[273]['values'])==1;off,n=d[273]['values'][0],d[279]['values'][0];r=zlib.decompress(b[off:off+n]);assert len(r)==w*h*bs
 if x['predictor']==3:
  raw=np.frombuffer(r,'u1').reshape(h,w*bs);a=np.cumsum(raw,axis=1,dtype='u1').reshape(h,bs,w)[:,::-1,:].transpose(0,2,1).copy().tobytes()
 else:a=np.frombuffer(r,o+'u'+str(bs)).astype('<u'+str(bs)).tobytes()
 dt='<f'+str(bs);ut='<u'+str(bs);expected=(np.arange(h*w,dtype=dt).reshape(h,w)/7).astype(dt);expected.view(ut)[0,:4]=[0,1<<(x['bits']-1),1,0x7fc00123 if bs==4 else 0x7ff8000000000123]
 if x['swapped_equal']:expected=expected.byteswap()
 assert a==expected.tobytes()
 rows.append(dict(root=root.name,file=p.name,wire_sha=x['sha'],bits=x['bits'],blocks=[dict(block=0,wire_sha=sha(b[off:off+n]),predictor_sha=sha(r),visible_sha=sha(a),physical=[h,w,1],visible=[h,w,1],band=0)],source_matches=x['source_equal']))
print(json.dumps(rows,indent=2))
