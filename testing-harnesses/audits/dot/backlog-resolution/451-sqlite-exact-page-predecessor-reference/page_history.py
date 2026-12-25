"""Offline exact page-history reference for F32: no engine changes."""
from pathlib import Path
from collections import Counter
import hashlib, json, lzma, os, random, sqlite3, struct, sys, tempfile, time, zlib

H=hashlib.sha256
HEADER=struct.Struct('<BII32s') # tag, base record (0xffffffff for literal), payload length, page digest
ROOT=struct.Struct('<Q32sI') # original length, checksum, number of page record references
U32=struct.Struct('<I')
def xor(a,b): return bytes(x^y for x,y in zip(a,b))
def enc(raw): return zlib.compress(raw,6)
class Archive:
    def __init__(self,ps,delta):
        self.ps=ps;self.delta=delta;self.records=[];self.roots=[];self.data=[];self.depth=[];self.by_hash={}
    def add(self,raw):
        refs=[];prior=self.roots[-1][2] if self.roots else []
        for n,off in enumerate(range(0,len(raw),self.ps)):
            page=raw[off:off+self.ps];assert len(page)==self.ps
            digest=H(page).digest()
            if digest in self.by_hash:
                idx=self.by_hash[digest];assert self.data[idx]==page;refs.append(idx);continue
            compressed=enc(page);tag,base,payload=(1,0xffffffff,compressed) if len(compressed)<len(page) else (0,0xffffffff,page)
            if self.delta and n<len(prior):
                b=prior[n]
                if self.depth[b]<3:
                    coded=enc(xor(page,self.data[b]))
                    if len(coded)<len(payload):tag,base,payload=2,b,coded
            idx=len(self.records);self.records.append(HEADER.pack(tag,base,len(payload),digest)+payload)
            self.data.append(page);self.depth.append(self.depth[base]+1 if tag==2 else 0)
            self.by_hash[digest]=idx;refs.append(idx)
        self.roots.append((len(raw),H(raw).digest(),refs))
    def wire(self):
        # Actual binary byte count, not estimates; the directory permits one
        # record read without scanning variable-length earlier records.
        header=struct.pack('<8sIII',b'ZPS451\x00\x00',self.ps,len(self.records),len(self.roots))
        offset=0;directory=[]
        for r in self.records:directory.append(struct.pack('<Q',offset));offset+=len(r)
        return header+b''.join(directory)+b''.join(self.records)+b''.join(ROOT.pack(n,h,len(refs))+b''.join(U32.pack(ref) for ref in refs) for n,h,refs in self.roots)
class Reader:
    def __init__(self,wire):
        self.wire=wire
        magic,self.ps,n,nroots=struct.unpack_from('<8sIII',wire);assert magic==b'ZPS451\x00\x00'
        self.offsets=struct.unpack_from('<'+'Q'*n,wire,20)
        self.start=20+8*n
        end=self.start
        for o in self.offsets:
            tag,base,length,digest=HEADER.unpack_from(wire,self.start+o)
            end=max(end,self.start+o+HEADER.size+length)
        self.roots=[];pos=end
        for _ in range(nroots):
            length,digest,nref=ROOT.unpack_from(wire,pos);pos+=ROOT.size
            refs=struct.unpack_from('<'+'I'*nref,wire,pos);pos+=4*nref
            self.roots.append((length,digest,refs))
        assert pos==len(wire)
    def page(self,idx,cache,counters):
        if idx in cache:return cache[idx]
        at=self.start+self.offsets[idx]
        tag,base,n,digest=HEADER.unpack_from(self.wire,at)
        payload=self.wire[at+HEADER.size:at+HEADER.size+n]
        counters[0]+=HEADER.size+n;counters[1]+=1
        if tag==0:page=payload
        elif tag==1:page=zlib.decompress(payload)
        else:
            assert tag==2 and base<idx
            page=xor(zlib.decompress(payload),self.page(base,cache,counters))
        assert len(page)==self.ps and H(page).digest()==digest
        cache[idx]=page;return page
    def whole(self,i):
        size,dig,refs=self.roots[i];count=[0,0];cache={}
        data=b''.join(self.page(r,cache,count) for r in refs)
        assert len(data)==size and H(data).digest()==dig
        return data
    def range(self,i,off,n):
        size,_,refs=self.roots[i];assert off+n<=size
        lo=off//self.ps;hi=(off+n-1)//self.ps
        count=[0,0];cache={}
        data=b''.join(self.page(refs[p],cache,count) for p in range(lo,hi+1))
        return data[off-lo*self.ps:off-lo*self.ps+n],count
def main(root):
    for ps in (4096,16384):
        paths=[root/f'p{ps}-{i}.sqlite' for i in range(4)]
        raw=[p.read_bytes() for p in paths]
        print(json.dumps(dict(ps=ps,source=[dict(bytes=len(b),sha256=H(b).hexdigest()) for b in raw],solid_xz=len(lzma.compress(b''.join(raw),preset=6)),individual_zlib=sum(len(enc(b)) for b in raw))))
        rnd=random.Random(451+ps)
        cases={n:[(i:=j%4,rnd.randrange(0,len(raw[i])-n+1),n) for j in range(192)] for n in (4096,65536)}
        for mode in dict(exact=False,delta=True):
            delta=mode=='delta';t0=time.process_time();a=Archive(ps,delta)
            histories=[]
            for b in raw:
                a.add(b);histories.append(len(a.wire()))
            wire=a.wire();encode=time.process_time()-t0
            reader=Reader(wire)
            for i,b in enumerate(raw):
                got=reader.whole(i);assert got==b
                with tempfile.TemporaryDirectory() as d:
                    p=Path(d)/'restored.sqlite';p.write_bytes(got)
                    with sqlite3.connect(p) as c:assert c.execute('PRAGMA integrity_check').fetchone()==('ok',)
            print(json.dumps(dict(ps=ps,mode=mode,wire=len(wire),history=histories,encode_cpu=encode,kinds=dict(Counter(r[0] for r in a.records)),max_depth=max(a.depth),records=len(a.records),dir_bytes=8*len(a.records),manifest_bytes=sum(ROOT.size+4*len(r) for _,_,r in a.roots))))
            for n,qs in cases.items():
                t0=time.process_time();counts=[]
                for i,off,size in qs:
                    got,count=reader.range(i,off,size);assert got==raw[i][off:off+size];counts.append(count)
                totals=[sum(x[k] for x in counts) for k in range(2)]
                print(json.dumps(dict(ps=ps,mode=mode,range=n,queries=len(qs),cpu=time.process_time()-t0,payload_and_record_header_read=totals[0],records_read=totals[1],max_records=max(x[1] for x in counts))))
if __name__=='__main__':main(Path(sys.argv[1]))
