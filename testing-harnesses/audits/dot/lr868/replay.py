import argparse
from array import array
import bisect
import hashlib
import json
from pathlib import Path
import tarfile

class Index:
    def __init__(self,keys,width):
        assert keys==sorted(set(keys))
        self.width=width
        offsets=array('I',[0])
        assert offsets.itemsize==4
        out=bytearray()
        for i,k in enumerate(keys):
            p=0
            if width:
                first=keys[i-i%width] if i%width else b''
                for j in range(min(len(first),len(k),255)):
                    if first[j]!=k[j]:break
                    p+=1
                out.append(p)
            out.extend(k[p:])
            offsets.append(len(out))
        self.data=bytes(out)
        self.offsets=offsets
    def key(self,i):
        k=self.data[self.offsets[i]:self.offsets[i+1]]
        if not self.width:return k
        common=k[0]
        base=i-i%self.width
        start=self.offsets[base]+1
        return self.data[start:start+common]+k[1:]
    def find(self,q):
        l,r=0,len(self.offsets)-1
        while l<r:
            m=(l+r)//2
            if self.key(m)<q:l=m+1
            else:r=m
        return l,l<len(self.offsets)-1 and self.key(l)==q
    def size(self):
        return len(self.data)+len(self.offsets)*self.offsets.itemsize

def files(path):
    with tarfile.open(path,'r|gz') as t:
        out=set()
        for m in t:
            if not m.isfile():continue
            p=m.name.encode('utf8','surrogateescape')
            if b'/' in p:
                out.add(p.split(b'/',1)[1])
    return sorted(out)

def panel(keys):
    result={}
    for width in (0,8,32):
        c=Index(keys,width)
        q={b'',b'\xff',b'\x00',b'\xff\xff'}
        for i,key in enumerate(keys):
            if c.key(i)!=key:raise ValueError((i,width))
            q.update((key,key+b'\0',key+b'\xff',key[:len(key)//2]))
        for probe in q:
            i=bisect.bisect_left(keys,probe)
            if c.find(probe)!=(i,i<len(keys) and keys[i]==probe):raise ValueError((probe,width))
        result[str(width)]=dict(rows=len(keys),exact_probes=len(q),encoded_bytes=c.size())
    result['stock_key_charge']=16*len(keys)+sum(map(len,keys))
    return result

def main():
    p=argparse.ArgumentParser();p.add_argument("workspace",type=Path);args=p.parse_args()
    paths=dict(curl="lr735/fixture/curl-8.24.0.tar.gz",libarchive="lr803/fixture/libarchive-3.8.9.tar.gz",cmake="lr735/fixture/cmake-4.3.6.tar.gz")
    hashes={name:word for word,name in (x.split() for x in (args.workspace/"lr868/archive-inputs.sha256").read_text().splitlines())}
    found={}
    for name,rel in paths.items():
        path=args.workspace/rel
        with path.open('rb') as f:
            actual=hashlib.file_digest(f,"sha256").hexdigest()
        if actual!=hashes[rel]:raise ValueError("source archive does not match "+rel)
        keys=files(path)
        assert len(keys)>500
        found[name]=keys
    found['opaque-control']=sorted(hashlib.shake_128(f"lr868:{i}".encode()).digest(27) for i in range(len(found['cmake'])))
    found['long-opaque-prefix']=sorted([b'',b'x'*260+b'a',b'x'*260+b'\0',b'x'*260+b'\xff',b'\0'*1024])
    print(json.dumps({k:panel(keys) for k,keys in found.items()},indent=2))
if __name__=="__main__":main()
