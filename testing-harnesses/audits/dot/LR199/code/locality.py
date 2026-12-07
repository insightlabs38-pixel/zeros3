"""Native-pack import-reuse locality proxy; no kernel timing claims."""
from collections import OrderedDict, defaultdict
from hashlib import sha256
from pathlib import Path
from struct import unpack_from
import random,sys

PAGE=4096
CRC=[]
for n in range(256):
    for _ in range(8): n=(n>>1)^(0x82f63b78 if n&1 else 0)
    CRC.append(n)
def crc(buf):
    c=0xffffffff
    for b in buf:c=(c>>8)^CRC[(c^b)&255]
    return c^0xffffffff

def inventory(p,number):
    with p.open("rb") as f:
        assert f.read(4)==b"ZSPK"
        f.seek(-64,2);tail=f.read(64)
        assert tail[:4]==b"ZSPF" and crc(tail[:60])==unpack_from("<I",tail,60)[0]
        count,off=unpack_from("<QQ",tail,8)
        f.seek(off); rows=f.read(count*52)
        assert len(rows)==count*52 and crc(rows)==unpack_from("<I",tail,56)[0] and not f.seek(0)
        h=sha256()
        left=off+count*52
        while left:
            block=f.read(min(left,1<<20))
            assert block
            left-=len(block);h.update(block)
        assert h.digest()==tail[24:56]
    out=[]
    nxt=60
    for i in range(count):
        start=i*52
        dig=rows[start:start+32]
        offset,size,logical,codec=unpack_from("<QIIB",rows,start+32)
        assert offset==nxt and size>0
        nxt=offset+size+44
        if codec not in (3,5,7):out.append((dig,number,offset-44,offset+size,logical))
    assert nxt-44==off
    print("native",number,h.hexdigest(),count,len(out))
    return out

def touch(lru,item,cap):
    hit=item in lru
    lru[item]=0;lru.move_to_end(item)
    if len(lru)>cap:lru.popitem(last=False)
    return not hit

def measures(q):
    byfd=[OrderedDict(),OrderedDict()]
    fifo=OrderedDict()
    bypage=[OrderedDict(),OrderedDict()]
    fd=[0,0,0];miss=[0,0];connected=0
    prev=None
    for _,p,a,b,_ in q:
        for i,c in enumerate((1,4)):fd[i]+=touch(byfd[i],p,c)
        if p not in fifo:
            fd[2]+=1;fifo[p]=0
            if len(fifo)>8:fifo.popitem(last=False)
        if prev and prev[0]==p and prev[1]==a:connected+=1
        prev=p,b
        for page in range(a//PAGE,(b-1)//PAGE+1):
            for i,c in enumerate((128,1024)):miss[i]+=touch(bypage[i],(p,page),c)
    return *fd,*miss,connected

def main():
    full={}
    for i,p in enumerate(map(Path,sys.argv[1:])):
        for x in inventory(p,i):
            if x[0] in full:assert full[x[0]][-1]==x[-1]
            else:full[x[0]]=x
    physical=sorted(full.values(),key=lambda x:x[1:3])
    rng=random.Random(199367)
    print("workload ordering record_count fd1_opens fd4_opens fd8_fifo_opens pages128_misses pages1024_misses adjacent_pairs")
    for shape in ("all","scattered","clustered"):
        if shape=="all":rows=physical
        elif shape=="scattered":rows=[x for x in physical if rng.randrange(16)==0]
        else:rows=[x for i,x in enumerate(physical) if i%2048<128]
        archive=sorted(rows)
        verify=sha256(b"".join(x[0] for x in archive)).hexdigest()
        for width in (1,32,128,512,4096,len(archive)):
            q=[]
            for a in range(0,len(archive),width):q.extend(sorted(archive[a:a+width],key=lambda x:x[1:3]))
            assert verify==sha256(b"".join(sorted(x[0] for x in q))).hexdigest()
            print(shape,width,len(q),*measures(q))

if __name__=="__main__":main()
