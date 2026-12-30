import pathlib,sys,json,numpy as np,hashlib,struct
d=pathlib.Path('studies/4273/reference.py').read_text();exec(d[:d.index('rows=[]\nfor f in meta:')])
def forward(raw):
    co=raw.copy();h,w=co.shape;k=0
    while max(h,w)>1:
        ch,cw=(h+1)//2,(w+1)//2;fh,fw=h//2,w//2;shift=int(k>0)
        step=1<<(k+1);avgstep=step*2
        quantHigh=lambda x:((x+np.where(x>=0,step//2,0))//step)*step
        quantAvg=lambda x:((x+avgstep//2-(x<0))//avgstep)*avgstep
        src=co[:h,:w].copy();dest=np.empty((h,w),dtype=np.int64)
        a,b,c,e=src[:2*fh:2,:2*fw:2],src[:2*fh:2,1:2*fw:2],src[1:2*fh:2,:2*fw:2],src[1:2*fh:2,1:2*fw:2]
        dest[:fh,:fw]=quantAvg((a+b+c+e)>>shift)
        dest[ch:ch+fh,:fw]=quantHigh((c+e-a-b)>>shift)
        dest[:fh,cw:cw+fw]=quantHigh((b+e-a-c)>>shift)
        dest[ch:ch+fh,cw:cw+fw]=(a+e-b-c)>>shift
        if w%2:
            a=src[:2*fh:2,-1];c=src[1:2*fh:2,-1]
            dest[:fh,cw-1]=quantAvg((a+c)<<(1-shift));dest[ch:ch+fh,cw-1]=quantHigh((c-a)<<(1-shift))
        if h%2:
            a=src[-1,:2*fw:2];b=src[-1,1:2*fw:2]
            dest[ch-1,:fw]=quantAvg((a+b)<<(1-shift));dest[ch-1,cw:cw+fw]=quantHigh((b-a)<<(1-shift))
        if h%2 and w%2:dest[ch-1,cw-1]=quantAvg(src[-1,-1]<<(2-shift))
        co[:h,:w]=dest;h,w=ch,cw;k+=1
    return co
rows=[]
for f in meta:
 p=next(x for x in prior if x['algo']=='HCOMPRESS_1' and x['status']=='exact' and f['file']==f'{x["file"]}-{x["hdu"]}-HCOMPRESS_1.fits')
 original=(root/p['file']).read_bytes();info=next(q for q in fit['sources'] if q['name']==p['file'])['physical'][p['hdu']]
 w=info['bitpix']//8;nx,ny=info['axes'];raw=original[info['data']:info['data']+info['logical']];assert sha(raw)==p['rawSHA'];source=np.frombuffer(raw,dtype='>i'+str(w)).reshape(ny,nx)
 b=(encoded/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;tiles=[]
 for q in f['tiles']:
    i=q['row'];dx,dy=q['shape'];x,y=i%gx*tx,i//gx*ty;z=b[q['offset']:q['offset']+q['wireBytes']];assert sha(z)==q['wireSHA']
    expected,mag,counts=coefficients(z);actual=forward(source[y:y+dy,x:x+dx].astype('=i8'))
    assert np.array_equal(expected,actual),(f['file'],i,int(np.count_nonzero(expected!=actual)),int(np.abs(expected-actual).max()))
    tiles.append(dict(row=i,coeffSHA=sha(actual.astype('>i8').tobytes()),rawSHA=q['decodedSHA'],count=int(actual.size)))
 rows.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],tiles=tiles));print(f['file'],len(tiles),file=sys.stderr,flush=True)
print(json.dumps(rows,separators=(',',':')))
