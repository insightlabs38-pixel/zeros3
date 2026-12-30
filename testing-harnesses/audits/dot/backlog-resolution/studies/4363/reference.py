import pathlib,sys,json,hashlib,struct,numpy as np,collections
root=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2])
# Independent forward math and entropy decoder functions, not their loops.
p=pathlib.Path('studies/4362/reference.py').read_text();exec(p[:p.index('rows=[]\nfor f in meta:')])
class Writer:
 def __init__(self):self.out=bytearray();self.v=0;self.n=0;self.bits=0
 def put(self,x,n):
    for j in range(n-1,-1,-1):
        self.v=(self.v<<1)|((x>>j)&1);self.n+=1;self.bits+=1
        if self.n==8:self.out.append(self.v);self.v=self.n=0
 def code(self,x):
    s=codewords[int(x)];self.put(int(s,2),len(s))
 def align(self):
    if self.n:self.put(0,8-self.n)
def masks(q):
 h,w=q.shape;p=np.zeros(((h+1)//2*2,(w+1)//2*2),dtype=np.uint8);p[:h,:w]=q
 return p[::2,::2]*8+p[::2,1::2]*4+p[1::2,::2]*2+p[1::2,1::2]
def quadrants(h,w,depths):
 hr,wc=(h+1)//2,(w+1)//2;a,b,c=depths
 return [(0,0,hr,wc,a),(0,wc,hr,w-wc,b),(hr,0,h-hr,wc,b),(hr,wc,h-hr,w-wc,c)]
def read_recipe(z):
 magic,h,w,scale,dc,a,b,c=struct.unpack('>2siiiqBBB',z[:25]);assert magic==b'\xdd\x99' and scale in (0,1)
 rd=Bits(z[25:]);modes=[]
 for y,x,dh,dw,n in quadrants(h,w,(a,b,c)):
    for bit in range(n-1,-1,-1):
        mode,_=plane(rd,dh,dw);modes.append(mode)
 return scale,(a,b,c),modes
def encode(raw,scale,depths,modes):
 h,w=raw.shape;co=forward(raw);dc=int(co[0,0]);co[0,0]=0;mag=np.abs(co);wr=Writer();j=0
 for y,x,dh,dw,n in quadrants(h,w,depths):
    q=mag[y:y+dh,x:x+dw]
    assert not q.size or int(q.max()).bit_length()<=n
    for bit in range(n-1,-1,-1):
        mode=modes[j];j+=1;wr.put(mode,4);leaf=masks(((q>>bit)&1).astype(np.uint8))
        if mode==0:
            for v in leaf.flat:wr.put(int(v),4)
        else:
            assert mode==15
            if not leaf.size:wr.code(0);continue
            levels=[leaf]
            while max(levels[-1].shape)>1:levels.append(masks((levels[-1]!=0).astype(np.uint8)))
            wr.code(levels[-1][0,0])
            for a in reversed(levels[:-1]):
                for x in a.ravel()[::-1]:
                    if x:wr.code(x)
 assert j==len(modes);wr.put(0,4);wr.align()
 for v in co.flat:
    if v:wr.put(int(v<0),1)
 wr.align();return struct.pack('>2siiiqBBB',b'\xdd\x99',h,w,scale,dc,*depths)+wr.out
def test(raw,z,row):
    scale,depths,modes=read_recipe(z);new=encode(raw,scale,depths,modes)
    assert new==z,(row,len(new),len(z),next((i for i,(x,y) in enumerate(zip(new,z)) if x!=y),None))
    packed=bytearray((len(modes)+7)//8)
    for i,v in enumerate(modes):
        if v:packed[i//8]|=1<<(i%8)
    recipe=bytes((scale,*depths))+bytes(packed)
    return dict(row=row,wireSHA=sha(z),recipeSHA=sha(recipe),recipe=recipe.hex(),wireBytes=len(z),recipeBytes=len(recipe),modeCount=len(modes),directModes=sum(v==0 for v in modes))
rows=[]
for f in meta:
 p=next(x for x in prior if x['algo']=='HCOMPRESS_1' and x['status']=='exact' and f['file']==f'{x["file"]}-{x["hdu"]}-HCOMPRESS_1.fits')
 original=(root/p['file']).read_bytes();info=next(q for q in fit['sources'] if q['name']==p['file'])['physical'][p['hdu']]
 w=info['bitpix']//8;nx,ny=info['axes'];raw=original[info['data']:info['data']+info['logical']];assert sha(raw)==p['rawSHA'];source=np.frombuffer(raw,dtype='>i'+str(w)).reshape(ny,nx)
 b=(encoded/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;tiles=[]
 for q in f['tiles']:
    i=q['row'];dx,dy=q['shape'];x,y=i%gx*tx,i//gx*ty;z=b[q['offset']:q['offset']+q['wireBytes']];assert sha(z)==q['wireSHA']
    tile=source[y:y+dy,x:x+dx].astype('=i8');tiles.append(test(tile,z,i))
 rows.append(dict(file=f['file'],tiles=tiles));print(f['file'],len(tiles),file=sys.stderr,flush=True)
for study,dirname in [('4275',sys.argv[3]),('4277',sys.argv[4]),('4278',sys.argv[5])]:
 for r in json.loads(pathlib.Path(f'studies/{study}/out/result.json').read_text()):
    z=(pathlib.Path(dirname)/r['file']).read_bytes();assert sha(z)==r['wireSHA'];dx,dy=r['shape'];w=r['width']
    if study=='4278':a=np.array([-32768] if dx*dy==1 else [-32768,-1,0,1,2,32767,12],dtype='=i8').reshape(dy,dx)
    else:
        b=(pathlib.Path(sys.argv[3])/r['file'].replace('.bin','.raw')).read_bytes()
        a=np.frombuffer(b,dtype='u1' if w==1 else '>i'+str(w)).astype('=i8').reshape(dy,dx)
    assert sha(a.astype('u1' if w==1 else '>i'+str(w)).tobytes())==r['decodedSHA']
    rows.append(dict(file=study+'/'+r['file'],tiles=[test(a,z,0)]))
print(json.dumps(dict(rows=rows,tiles=sum(len(r['tiles']) for r in rows),wireBytes=sum(q['wireBytes'] for r in rows for q in r['tiles']),recipeBytes=sum(q['recipeBytes'] for r in rows for q in r['tiles'])),separators=(',',':')))
