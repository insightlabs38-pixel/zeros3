import pathlib,sys
# Reuse the independent wire interpreter, without its producer loop.
p=pathlib.Path('studies/4273/reference.py').read_text()
exec(p[:p.index('rows=[]\nfor f in meta:')])
def roundstep(v,step):
 if step==1:return v.copy()
 return ((v+step//2-(v<0))//step)*step
def inverse(co):
 a=co.copy();h,w=a.shape;levels=[(h,w)]
 while max(levels[-1])>1:
  u,v=levels[-1];levels.append(((u+1)//2,(v+1)//2))
 depth=len(levels)-1
 a[0,0]=roundstep(np.asarray(a[0,0]),1<<(depth+1))
 for k,(nr,nc) in zip(range(depth-1,-1,-1),reversed(levels[:-1])):
  cr,cc=(nr+1)//2,(nc+1)//2;fr,fc=nr//2,nc//2
  unit=1<<k;phase=unit*2;den=4 if k==0 else 2
  z=np.empty((nr,nc),dtype=np.int64)
  av=a[:fr,:fc].copy();vr=roundstep(a[cr:cr+fr,:fc],phase);vc=roundstep(a[:fr,cc:cc+fc],phase);diag=roundstep(a[cr:cr+fr,cc:cc+fc],unit)
  low=diag&unit;vr+=np.where(vr<0,low,-low);vc+=np.where(vc<0,low,-low)
  parity=(diag^vr^vc)&phase
  av+=np.where((av<0)&(low==0),parity,low-parity)
  z[:2*fr:2,:2*fc:2]=(av-vr-vc+diag)//den
  z[1:2*fr:2,:2*fc:2]=(av+vr-vc-diag)//den
  z[:2*fr:2,1:2*fc:2]=(av-vr+vc-diag)//den
  z[1:2*fr:2,1:2*fc:2]=(av+vr+vc+diag)//den
  if nc%2:
   av=a[:fr,cc-1].copy();v=roundstep(a[cr:cr+fr,cc-1],phase);parity=v&phase;av+=np.where(av<0,parity,-parity);z[:2*fr:2,-1]=(av-v)//den;z[1:2*fr:2,-1]=(av+v)//den
  if nr%2:
   av=a[cr-1,:fc].copy();v=roundstep(a[cr-1,cc:cc+fc],phase);parity=v&phase;av+=np.where(av<0,parity,-parity);z[-1,:2*fc:2]=(av-v)//den;z[-1,1:2*fc:2]=(av+v)//den
  if nr%2 and nc%2:z[-1,-1]=a[cr-1,cc-1]//den
  a[:nr,:nc]=z
 return a
witness=json.loads(pathlib.Path('studies/4273/out/result.json').read_text());rows=[]
for f,cf in zip(meta,witness):
 p=next(x for x in prior if x['algo']=='HCOMPRESS_1' and x['status']=='exact' and f["file"]==f'{x["file"]}-{x["hdu"]}-HCOMPRESS_1.fits')
 original=(root/p['file']).read_bytes();info=next(q for q in fit['sources'] if q['name']==p['file'])['physical'][p['hdu']]
 w=info['bitpix']//8;nx,ny=info['axes'];raw=original[info['data']:info['data']+info['logical']];assert sha(raw)==p['rawSHA'];source=np.frombuffer(raw,dtype='>i'+str(w)).reshape(ny,nx)
 b=(encoded/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;tiles=[];restored=np.empty_like(source)
 for q,cq in zip(f['tiles'],cf['tiles']):
  i=q['row'];dx,dy=q['shape'];x,y=i%gx*tx,i//gx*ty;z=b[q['offset']:q['offset']+q['wireBytes']];assert sha(z)==q['wireSHA']
  co,mag,_=coefficients(z);assert sha(co.astype('>i8').tobytes())==cq['coeffSHA']
  r=inverse(co);target=source[y:y+dy,x:x+dx].astype('=i8');assert np.array_equal(r,target),(f['file'],i,int(np.count_nonzero(r!=target)),int(np.abs(r-target).max()))
  rb=r.astype('>i'+str(w));assert sha(rb.tobytes())==q['decodedSHA'];restored[y:y+dy,x:x+dx]=rb
  tiles.append(dict(row=i,rawSHA=q['decodedSHA'],count=q['count']))
 assert sha(restored.tobytes())==f['rawSHA']
 rows.append(dict(file=f['file'],rawSHA=f['rawSHA'],tiles=tiles))
 print(f['file'],len(tiles),file=sys.stderr)
print(json.dumps(rows,separators=(',',':')))
