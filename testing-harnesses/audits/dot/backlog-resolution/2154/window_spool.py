"""Fixed raw-page windows with single physical decode and temporary fragment spool."""
from pathlib import Path
from collections import OrderedDict
import hashlib,json,math,os,struct,tempfile,time
import numpy as np,zarr
from merkle import Tree,PAGE,sparse_pages
from incremental import DigestTree

def spool(a,root,cap,spoolroot):
    shape=tuple(map(int,a.shape));dt=np.dtype(a.dtype).newbyteorder('<');w=dt.itemsize
    tree=Tree(shape,dt,a.fill_value,{});dig=DigestTree(tree)
    strides=[];n=1
    for x in reversed(shape):strides.insert(0,n);n*=x
    chunks=tuple(map(int,a.shards or a.chunks));cells=[];physical=decoded=written=read=records=0
    for f in root.rglob('*'):
        if not f.is_file() or f.name=='zarr.json':continue
        q=str(f.relative_to(root)).split('/')
        if q[0]!='c' or len(q)!=len(shape)+1 or not all(x.isdigit() for x in q[1:]):raise ValueError(str(f))
        cells.append(tuple(map(int,q[1:])))
    cells.sort();assert len(set(cells))==len(cells)
    handles=OrderedDict();used=set();maxopen=0;reopens=0
    def store(off,data):
        nonlocal written,records,maxopen,reopens
        while data:
            page,pos=divmod(off,PAGE);take=min(len(data),PAGE-pos);bucket=page//cap
            f=handles.pop(bucket,None)
            if f is None:
                if len(handles)>=8:_,old=handles.popitem(last=False);old.close()
                if bucket in used:reopens+=1
                f=open(spoolroot/str(bucket),'ab');used.add(bucket)
            handles[bucket]=f;maxopen=max(maxopen,len(handles))
            assert 1<=cap<=256;packet=struct.pack('<BHH',page%cap,pos,take%PAGE)+data[:take];f.write(packet);written+=len(packet);records+=1
            data=data[take:];off+=take
    for c in cells:
        lo=tuple(x*y for x,y in zip(c,chunks));hi=tuple(min(l+s,n) for l,s,n in zip(lo,chunks,shape));assert all(l<h for l,h in zip(lo,hi))
        a0=np.ascontiguousarray(a[tuple(slice(l,h) for l,h in zip(lo,hi))],dtype=dt);decoded+=a0.nbytes;physical+=1
        for idx in np.ndindex(a0.shape[:-1]):
            off=(sum((l+i)*s for l,i,s in zip(lo[:-1],idx,strides[:-1]))+lo[-1])*w
            store(off,np.ascontiguousarray(a0[idx],dtype=dt).tobytes())
    for f in handles.values():f.close()
    allocated=sum((spoolroot/str(k)).stat().st_blocks*512 for k in used)
    assert written==sum((spoolroot/str(k)).stat().st_size for k in used)
    peak=0
    for bucket in sorted(used):
        pages={}
        with open(spoolroot/str(bucket),'rb') as f:
            while head:=f.read(5):
                assert len(head)==5;local,pos,n=struct.unpack('<BHH',head);assert local<cap;page=bucket*cap+local;n=n or PAGE;assert page<tree.count and 0<n<=PAGE-pos
                b=f.read(n);assert len(b)==n;read+=5+n
                if page not in pages:pages[page]=bytearray(tree.default_page(page));peak=max(peak,len(pages));assert peak<=cap
                pages[page][pos:pos+n]=b
        for i,b in pages.items():dig.update(i,b)
        del pages
    assert read==written
    return dig.root(),dict(cap=cap,physical=physical,decoded=decoded,raw_pages_peak=peak,raw_bytes_peak=peak*PAGE,fragments=records,spool_bytes=written,spool_allocated=allocated,spool_read=read,buckets=len(used),max_open=maxopen,reopens=reopens,leaf_hashes=len(dig.digests),node_visits=dig.visits)
def run():
    base=Path('/tmp/zs-resume/studies');d=base/'2154';cwd=Path.cwd();out=[]
    for name,p in [('weather-plain',base/'2146/plain'),('weather-sharded',base/'2146/sharded'),('huge-sparse',base/'2143/actual/huge'),('wide-narrow-slab',base/'2149/wide-narrow-slab'),('wide-full-slab',base/'2149/wide-full-slab')]:
        a=zarr.open_array(str(p),mode='r');pages,_,_=sparse_pages(a,p);want=Tree(a.shape,a.dtype,a.fill_value,pages).root()
        for cap in (2,4,16):
            with tempfile.TemporaryDirectory(dir=cwd,prefix='zs-sem-spool-') as temp:
                start=time.monotonic();r,q=spool(a,p,cap,Path(temp));wall=time.monotonic()-start;assert r==want
                row=dict(name=name,root=r.hex(),seconds=wall,**q);out.append(row);print(json.dumps(row),flush=True)
    (d/'results.json').write_text(json.dumps(out,indent=2))
if __name__=='__main__':run()
