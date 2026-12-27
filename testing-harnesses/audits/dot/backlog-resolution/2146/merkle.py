"""Layout-independent sparse semantic Merkle root reference; not native SHA replacement."""
from pathlib import Path
import bisect,hashlib,json,math,struct,time,shutil
import numpy as np,zarr
from scipy.io import netcdf_file

PAGE=65536
def H(b):return hashlib.sha256(b).digest()
def leaf(b):assert len(b)==PAGE;return H(b'Z3SM1L'+b)
def branch(a,b):return H(b'Z3SM1B'+a+b)
def header(shape,dtype,n):
    v=json.dumps([list(shape),dtype,int(n),PAGE],separators=(',',':')).encode()
    return b'Z3SM1R'+struct.pack('<I',len(v))+v
class Tree:
    def __init__(self,shape,dtype,fill,changed):
        self.shape=tuple(shape);self.dtype=np.dtype(dtype).newbyteorder('<');self.n=math.prod(shape)*self.dtype.itemsize
        self.header=header(shape,self.dtype.str,self.n);self.count=(self.n+PAGE-1)//PAGE
        self.level=max(0,(self.count-1).bit_length()) if self.count else 0
        unit=np.asarray(fill,dtype=self.dtype).tobytes();assert PAGE%len(unit)==0
        self.fill=unit*(PAGE//len(unit))
        self.changed={i:bytes(b) for i,b in changed.items() if bytes(b)!=self.default_page(i)}
        assert all(0<=i<self.count for i in self.changed)
        self.keys=sorted(self.changed)
        self.full=[leaf(self.fill)];self.empty=[H(b'Z3SM1E')]
        for _ in range(self.level):self.full.append(branch(self.full[-1],self.full[-1]));self.empty.append(branch(self.empty[-1],self.empty[-1]))
        self.memo={};self.visits=0
    def default_page(self,i):
        n=max(0,min(PAGE,self.n-i*PAGE))
        return self.fill[:n]+bytes(PAGE-n)
    def node(self,l,i):
        key=(l,i)
        if key in self.memo:return self.memo[key]
        self.visits+=1;lo=i<<l;hi=(i+1)<<l
        if lo>=self.count:return self.empty[l]
        at=bisect.bisect_left(self.keys,lo)
        if hi<=self.n//PAGE and (at==len(self.keys) or self.keys[at]>=hi):return self.full[l]
        if l==0:r=leaf(self.changed.get(i,self.default_page(i)))
        else:r=branch(self.node(l-1,i*2),self.node(l-1,i*2+1))
        self.memo[key]=r;return r
    def root(self):return H(self.header+self.node(self.level,0))
    def proof(self,i):
        assert 0<=i<self.count
        return [self.node(l,(i>>l)^1) for l in range(self.level)]
    def verify(self,i,b,proof):
        if i<0 or i>=self.count or len(proof)!=self.level or len(b)!=PAGE:return False
        r=leaf(b)
        for l,sib in enumerate(proof):r=branch(sib,r) if (i>>l)&1 else branch(r,sib)
        return H(self.header+r)==self.root()
def dense(shape,dtype,raw):
    dtype=np.dtype(dtype).newbyteorder('<');n=math.prod(shape)*dtype.itemsize;assert n==len(raw)
    leaves=[leaf(raw[i:i+PAGE].ljust(PAGE,b'\0')) for i in range(0,n,PAGE)]
    power=1<<(len(leaves)-1).bit_length() if leaves else 1
    leaves.extend([H(b'Z3SM1E')]*(power-len(leaves)))
    while len(leaves)>1:leaves=[branch(leaves[i],leaves[i+1]) for i in range(0,len(leaves),2)]
    return H(header(shape,dtype.str,n)+leaves[0])
def sparse_pages(a,root):
    shape=tuple(map(int,a.shape));dt=np.dtype(a.dtype).newbyteorder('<');w=dt.itemsize
    fill=np.asarray(a.fill_value,dtype=dt).tobytes();default=fill*(PAGE//w)
    strides=[];n=1
    for x in reversed(shape):strides.insert(0,n);n*=x
    total=n*w;pages={};physical=0;decoded=0
    chunks=tuple(map(int,a.shards or a.chunks))
    def write(off,b):
        while b:
            k,pos=divmod(off,PAGE);take=min(len(b),PAGE-pos)
            if k not in pages:
                valid=min(PAGE,total-k*PAGE);pages[k]=bytearray(default[:valid]+bytes(PAGE-valid))
            pages[k][pos:pos+take]=b[:take];off+=take;b=b[take:]
    for f in root.rglob('*'):
        if not f.is_file() or f.name=='zarr.json':continue
        key=str(f.relative_to(root))
        # Actual external default v3 hierarchical chunk keys.
        q=key.split('/')
        if q[0]!='c' or len(q)!=len(shape)+1 or not all(x.isdigit() for x in q[1:]):raise ValueError(key)
        coords=tuple(map(int,q[1:]));lo=tuple(x*y for x,y in zip(coords,chunks));hi=tuple(min(l+c,s) for l,c,s in zip(lo,chunks,shape))
        if not all(l<h for l,h in zip(lo,hi)):raise ValueError('unexpected out-of-grid source cell')
        cell=np.ascontiguousarray(a[tuple(slice(l,h) for l,h in zip(lo,hi))],dtype=dt);physical+=1;decoded+=cell.nbytes
        for idx in np.ndindex(cell.shape[:-1]):
            off=(sum((l+i)*s for l,i,s in zip(lo[:-1],idx,strides[:-1]))+lo[-1])*w
            write(off,np.ascontiguousarray(cell[idx],dtype=dt).tobytes())
    return pages,physical,decoded
def point_oracle(shape,dtype,fill,points):
    dt=np.dtype(dtype).newbyteorder('<');w=dt.itemsize;n=math.prod(shape)*w
    unit=np.asarray(fill,dtype=dt).tobytes();default=unit*(PAGE//w);pages={}
    for (x,y),data in points:
        for (i,j),v in np.ndenumerate(data):
            off=((x+i)*shape[1]+y+j)*w;k,pos=divmod(off,PAGE)
            if k not in pages:
                valid=min(PAGE,n-k*PAGE);pages[k]=bytearray(default[:valid]+bytes(PAGE-valid))
            pages[k][pos:pos+w]=np.asarray(v,dtype=dt).tobytes()
    return pages

def study():
    base=Path('/tmp/zs-resume/studies');d=base/'2146';raw=base/'2093/air_temperature.nc'
    assert hashlib.sha256(raw.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
    with netcdf_file(raw,'r',mmap=False) as f:
        weather=np.ascontiguousarray(f.variables['air'].data[:513],dtype='<i2');points=np.ascontiguousarray(f.variables['air'].data[:10],dtype='<i2').reshape(-1)
    out=[]
    plain=d/'plain';shard=d/'sharded'
    for p in (plain,shard):
        if p.exists():shutil.rmtree(p)
    zarr.create_array(str(plain),data=weather,chunks=(17,10,13),zarr_format=3,compressors=[zarr.codecs.ZstdCodec(level=1)])
    shutil.copytree(base/'2095/weather/weather-sharded',shard)
    for stage in ('original','updated'):
        roots=[]
        for p in (plain,shard):
            a=zarr.open_array(str(p),mode='r+')
            if stage=='updated':a[17:19,2:4,3:5]=np.arange(8,dtype='<i2').reshape(2,2,2)+700
            t=time.monotonic();pages,physical,decoded=sparse_pages(a,p);tree=Tree(a.shape,a.dtype,a.fill_value,pages);root=tree.root();wall=time.monotonic()-t
            data=np.ascontiguousarray(a[...],dtype='<i2').tobytes();assert root==dense(a.shape,a.dtype,data)
            idx=0;page=data[:PAGE].ljust(PAGE,b'\0');proof=tree.proof(idx);assert tree.verify(idx,page,proof) and not tree.verify(idx,bytes([page[0]^1])+page[1:],proof)
            q=dict(case=p.name,stage=stage,logical_bytes=len(data),decoded_bytes=decoded,physical_cells=physical,pages=tree.count,changed= len(tree.changed),node_visits=tree.visits,root=root.hex(),sha256=hashlib.sha256(data).hexdigest(),seconds=wall)
            out.append(q);roots.append(root);print(json.dumps(q),flush=True)
        assert roots[0]==roots[1]
    huge=base/'2143/actual/huge';a=zarr.open_array(str(huge),mode='r')
    t=time.monotonic();pages,physical,decoded=sparse_pages(a,huge);tree=Tree(a.shape,a.dtype,a.fill_value,pages);root=tree.root();wall=time.monotonic()-t
    fixed=[(0,0),((1<<24)-8,500),((1<<25)-8,1000)]
    oracle=point_oracle(a.shape,a.dtype,a.fill_value,[(p,points[i*16:(i+1)*16].reshape(4,4)) for i,p in enumerate(fixed)])
    other=Tree(a.shape,a.dtype,a.fill_value,oracle);assert root==other.root() and tree.changed==other.changed
    for i in list(tree.changed)+[1,tree.count-1]:
        pg=tree.changed.get(i,tree.default_page(i));proof=tree.proof(i);assert tree.verify(i,pg,proof) and not tree.verify(i,bytes([pg[0]^1])+pg[1:],proof)
    q=dict(case='huge',stage='actual sparse',logical_bytes=tree.n,decoded_bytes=decoded,physical_cells=physical,pages=tree.count,changed=len(tree.changed),node_visits=tree.visits,root=root.hex(),seconds=wall)
    out.append(q);print(json.dumps(q),flush=True)
    # Independent zero and partially filled one-page edge controls.
    for shape in [(0,4),(1,3),(32769,)]:
        raw=np.full(shape,-999,dtype='<i2').tobytes();tr=Tree(shape,'<i2',-999,{});assert tr.root()==dense(shape,'<i2',raw)
    (d/'results.json').write_text(json.dumps(out,indent=2))
if __name__=='__main__':study()
