"""Count pin-piece reuse without making native performance claims."""
from collections import OrderedDict, defaultdict
from pathlib import Path
import argparse
import gzip
import hashlib
import io
import json
import tarfile

PIECE=32 << 10
VERSIONS=range(19,25)

def identity(data):return hashlib.sha256(data).digest()
def pieces(data):
    v=memoryview(data)
    return [(identity(v[i:i+PIECE]),len(v[i:i+PIECE])) for i in range(0,len(v),PIECE)]

class LRU:
    def __init__(self,capacity):self.cap,self.used,self.at=capacity,0,OrderedDict()
    def get(self,k):
        if k not in self.at:return False
        self.at.move_to_end(k)
        return True
    def put(self,k,n):
        if n>self.cap:return
        if k in self.at:return
        while self.used+n>self.cap:
            _,v=self.at.popitem(last=False);self.used-=v
        self.at[k]=n;self.used+=n

def distinct(seq):
    m={}
    for body,ps in seq:
        if body in m:
            assert m[body]==ps
        else:
            m[body]=ps
    return list(m.items())

def count(groups,cap,width,local):
    pool=LRU(cap);entries=wire=checks=0
    for cohort in groups:
        for i in range(0,len(cohort),width):
            block=cohort[i:i+width]
            if not block:continue
            small=[LRU(local) for _ in block]
            for ordinal in range(max(len(p) for _,p in block)):
                for j,(_,ps) in enumerate(block):
                    if ordinal>=len(ps):continue
                    k,n=ps[ordinal]
                    checks+=1
                    if small[j].get(k):continue
                    if not pool.get(k):
                        entries+=1;wire+=n
                        pool.put(k,n)
                    small[j].put(k,n)
    return dict(reads=entries,claimed=wire,piece_visits=checks)

def main():
    p=argparse.ArgumentParser()
    p.add_argument('fixtures',type=Path)
    a=p.parse_args()
    raw_objs=[]
    zip_objs=[]
    by_path=defaultdict(list)
    arg_receipt=[]
    for v in VERSIONS:
        name=f'curl-8.{v}.0.tar.gz'
        path=a.fixtures/name
        blob=path.read_bytes()
        tar=gzip.decompress(blob)
        arg_receipt.append(dict(name=name,archive_sha256=identity(blob).hex(),tar_sha256=identity(tar).hex()))
        raw_objs.append((identity(tar),pieces(tar)))
        zip_objs.append((identity(blob),pieces(blob)))
        with tarfile.open(fileobj=io.BytesIO(tar),mode='r:') as f:
            for member in f:
                if not member.isfile() or member.size<PIECE:continue
                data=f.extractfile(member).read()
                assert len(data)==member.size and '/' in member.name
                rel=member.name.split('/',1)[1]
                by_path[rel].append((identity(data),pieces(data)))
    print(json.dumps({"fixtures":arg_receipt},sort_keys=True))
    changed=[distinct(by_path[p]) for p in sorted(by_path) if len(by_path[p])>1]
    changed=[g for g in changed if len(g)>1]
    # Global body identity collapse (AuthLive does not repeat entire bodies).
    seen=set()
    for i,g in enumerate(changed):
        fresh=[]
        for body,ps in g:
            if body not in seen:
                seen.add(body)
                fresh.append((body,ps))
        changed[i]=fresh
    changed=[g for g in changed if g]
    members=sorted(distinct([body for group in changed for body in group]),key=lambda row:row[0])
    named=[
        ('exact-compressed-archives',[distinct(zip_objs)]),
        ('original-tar-bytes',[distinct(raw_objs)]),
        ('changed-large-members-digest-order',[members]),
        ('changed-large-members-known-path-cue',changed)]
    for mode,groups in named:
        n=sum(map(len,groups))
        for cap in (128<<10,1<<20,8<<20):
            reference=count(groups,cap,1,PIECE)
            for width in (1,2,4,8):
                out=count(groups,cap,width,PIECE)
                assert out['piece_visits']==reference['piece_visits']
                print(json.dumps(dict(mode=mode,proofs=n,groups=len(groups),cap=cap,width=width,**out),sort_keys=True))
if __name__=='__main__':main()
