import pathlib,sys,json,hashlib,zlib,numpy as np
sys.path.insert(0,'studies/3064');from ifd import parse,sha
root=pathlib.Path(sys.argv[1]);oracle={x['file']:x for x in json.load(open('studies/3076/out/result.json'))};out=[]
for f in sorted(root.glob('*.tif')):
 b=f.read_bytes();assert sha(b)==oracle[f.name]['wire_sha'];order,big,head,ifs=parse(b);drows=[]
 for d in ifs:
  t=d['tags'];val=lambda k,default=None:t[k]['values'][0] if k in t else default;w,h=val(256),val(257);tiled=322 in t;bw,bh=(val(322),val(323)) if tiled else (w,val(278));samples=val(277);kind=val(254,0);compression=val(259);pred=val(317,1);planar=val(284,1);mask=kind&4!=0;assert compression==8 and ((mask and planar==1 and samples==1) or (not mask and planar==2 and samples==2));cols=(w+bw-1)//bw;rows=(h+bh-1)//bh;per=cols*rows;offset=t[324 if tiled else 273]['values'];counts=t[325 if tiled else 279]['values'];assert len(offset)==len(counts)==per*(samples if planar==2 else 1);arr=np.zeros((samples,h,w),dtype='u1' if mask else '<i2');blocks=[]
  for j,(a,n) in enumerate(zip(offset,counts)):
   assert n>0 and a>0 and a+n<=len(b);payload=b[a:a+n];raw=zlib.decompress(payload);band=j//per if planar==2 else 0;y,x=divmod(j%per,cols);rh,rw=min(bh,h-y*bh),min(bw,w-x*bw);ph=bh if tiled else rh;pw=bw;expected=((pw+7)//8)*ph if mask else pw*ph*2;assert len(raw)==expected
   if mask:tile=np.unpackbits(np.frombuffer(raw,dtype='u1').reshape(ph,(pw+7)//8),axis=1,bitorder='big')[:,:pw]*255
   else:
    q=np.frombuffer(raw,dtype=order+'u2').reshape(ph,pw);tile=np.cumsum(q,axis=1,dtype=np.uint16).view('i2') if pred==2 else q.astype('<u2').view('<i2')
   visible=tile[:rh,:rw];arr[band,y*bh:y*bh+rh,x*bw:x*bw+rw]=visible;blocks.append(dict(block=j,band=band,x=x,y=y,byte_range=[a,a+n],compressed_sha=sha(payload),decoded_sha=sha(raw),visible_sha=sha(visible.tobytes()),visible_shape=[rh,rw,1],physical_shape=[ph,pw]))
  expected=oracle[f.name]['mask_sha' if mask else 'data_sha'];assert sha(arr.tobytes())==expected;drows.append(dict(ifd=d['offset'],kind=kind,width=w,height=h,block_width=bw,block_height=bh,samples=samples,planar=planar,tiled=tiled,compression=compression,predictor=pred,logical_sha=expected,blocks=blocks))
 out.append(dict(file=f.name,order=order,bigtiff=big,wire_sha=sha(b),ifds=drows))
print(json.dumps(out,indent=2))
