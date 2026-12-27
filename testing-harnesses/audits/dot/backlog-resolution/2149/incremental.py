"""Incremental versioned Merkle reference from actual edited Zarr stores."""
import bisect,hashlib,json,math,shutil,time
from pathlib import Path
import numpy as np,zarr
from merkle import Tree,leaf,branch,H,PAGE,sparse_pages

class DigestTree:
    def __init__(self,tree):
        self.base=tree
        self.digests={i:leaf(p) for i,p in tree.changed.items()}
    def update(self,i,p):
        v=leaf(p)
        if v==leaf(self.base.default_page(i)):self.digests.pop(i,None)
        else:self.digests[i]=v
    def root(self):
        keys=sorted(self.digests);self.visits=0
        def node(l,i):
            self.visits+=1;lo=i<<l;hi=(i+1)<<l
            if lo>=self.base.count:return self.base.empty[l]
            at=bisect.bisect_left(keys,lo)
            if hi<=self.base.n//PAGE and (at==len(keys) or keys[at]>=hi):return self.base.full[l]
            if l==0:return self.digests.get(i,leaf(self.base.default_page(i)))
            return branch(node(l-1,i*2),node(l-1,i*2+1))
        return H(self.base.header+node(self.base.level,0))
def affected(shape,lo,hi,w):
    strides=[];n=1
    for x in reversed(shape):strides.insert(0,n);n*=x
    out=set()
    for idx in np.ndindex(tuple(h-l for l,h in zip(lo[:-1],hi[:-1]))):
        start=(sum((l+i)*s for l,i,s in zip(lo[:-1],idx,strides[:-1]))+lo[-1])*w
        end=start+(hi[-1]-lo[-1])*w
        out.update(range(start//PAGE,(end-1)//PAGE+1))
    return sorted(out)
def read_page(a,i):
    dt=np.dtype(a.dtype).newbyteorder('<');row=math.prod(a.shape[1:])*dt.itemsize;total=math.prod(a.shape)*dt.itemsize
    assert 0<row<=PAGE, 'reference supports bounded first-axis slab'
    start=i*PAGE;end=min(total,start+PAGE);lo=start//row;hi=(end+row-1)//row
    b=np.ascontiguousarray(a[lo:hi],dtype=dt).tobytes();out=b[start-lo*row:end-lo*row].ljust(PAGE,b'\0')
    return out,len(b)
def scan(a,p):
    pages,cells,decoded=sparse_pages(a,p);t=Tree(a.shape,a.dtype,a.fill_value,pages)
    return t,cells,decoded
def run():
    base=Path('/tmp/zs-resume/studies');d=base/'2147';out=[]
    for name,src in [('plain',base/'2146/plain'),('sharded',base/'2146/sharded'),('huge',base/'2143/actual/huge')]:
        p=d/name
        if p.exists():shutil.rmtree(p)
        shutil.copytree(src,p)
        a=zarr.open_array(str(p),mode='r+');t,_,_=scan(a,p);state=DigestTree(t);initial=state.root();assert initial==t.root()
        if name=='huge':
            edits=[((40,10),(44,14),'create'),((40,10),(44,14),'clear'),((0,0),(4,4),'modify')]
        else:edits=[((24,0,0),(26,25,53),'modify'),((24,0,0),(26,25,53),'restore')]
        for lo,hi,mode in edits:
            s=tuple(slice(l,h) for l,h in zip(lo,hi))
            if mode=='create':a[s]=np.arange(math.prod(h-l for l,h in zip(lo,hi)),dtype='<i2').reshape(tuple(h-l for l,h in zip(lo,hi)))+172
            elif mode=='clear':a[s]=a.fill_value
            elif mode=='restore':a[s]=previous
            else:previous=np.array(a[s],copy=True);a[s]=previous+1
            ids=affected(a.shape,lo,hi,a.dtype.itemsize);start=time.monotonic();decoded=0
            for i in ids:
                b,n=read_page(a,i);decoded+=n;state.update(i,b)
            root=state.root();wall=time.monotonic()-start
            full,cells,all_decoded=scan(a,p);assert root==full.root() and state.digests=={i:leaf(b) for i,b in full.changed.items()}
            if mode in ('clear','restore'):assert root==initial
            elif mode in ('create','modify'):assert root!=initial
            q=dict(name=name,mode=mode,page_ids=ids,selected_logical_bytes=decoded,physical_rescan_decoded_bytes=all_decoded,physical_cells=cells,root=root.hex(),digest_leaves=len(state.digests),node_visits=state.visits,seconds=wall)
            out.append(q);print(json.dumps(q),flush=True)
    assert [x['root'] for x in out if x['name']=='plain']==[x['root'] for x in out if x['name']=='sharded']
    (d/'results.json').write_text(json.dumps(out,indent=2))
if __name__=='__main__':run()
