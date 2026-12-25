"""Unit718 exact healthy TSDB query-trace cache accounting.
No wall/CPU prediction. Page compressed/raw bytes and misses based on actual directory;
fixed cache bookkeeping charges are modeled, not Python runtime/RSS.
"""
from collections import OrderedDict
from pathlib import Path
import hashlib,struct,json,sys
BUDGET=2<<20
class LRU:
    def __init__(self,cap,count):
        self.cap=cap;self.count=count;self.used=0;self.high=0;self.d=OrderedDict()
    def trim(self):
        while self.d and (self.used>self.cap or len(self.d)>self.count):
            _,n=self.d.popitem(last=False);self.used-=n
    def get(self,key):
        if key not in self.d:return False
        self.d.move_to_end(key);return True
    def put(self,key,n):
        if n>self.cap:return
        if key in self.d:self.used-=self.d.pop(key)
        self.d[key]=n;self.used+=n;self.trim();self.high=max(self.high,self.used)
def directory(raw,c):
    assert c[:8]==b'DOTTSDB1'
    total,n=struct.unpack_from('>QI',c,8);assert total==len(raw) and hashlib.sha256(raw).digest()==c[20:52]
    rows=[];a=0;b=52+n*65
    for i in range(n):
        off,size,enc,stored=struct.unpack_from('>4Q',c,52+65*i)
        assert off==a and enc==b and hashlib.sha256(raw[off:off+size]).digest()==c[52+65*i+33:52+65*i+65]
        rows.append((off,size,stored));a+=size;b+=stored
    assert a==len(raw) and b==len(c)
    return rows
def simulate(queries,pages,policy):
    ghostbytes=2048*48 if policy in ('second','adaptive') else 0
    left=BUDGET-ghostbytes
    slice_limit={'page':0,'slice':left,'split':left//2,'second':left//2,'adaptive':128<<10}[policy]
    page=LRU(left-slice_limit,16);slices=LRU(slice_limit,2048);ghost=OrderedDict()
    hits=miss=decoded=stored=pagehits=lookups=recent_repeat=recent_rows=switches=peak=0
    for group in queries:
        if group is None:
            page=LRU(page.cap,16);slices=LRU(slices.cap,2048);ghost.clear();recent_repeat=recent_rows=0;continue
        for off,n in group:
            k=(off,n);lookups+=1;seen=k in ghost
            if ghostbytes:
                if seen:ghost.move_to_end(k)
                else:
                    ghost[k]=None
                    if len(ghost)>2048:ghost.popitem(last=False)
                recent_repeat+=seen;recent_rows+=1
                # Cache-level feedback only on completed past observations. Avoid
                # forecasting future ranges or cost-free tuning.
                if policy=='adaptive' and recent_rows>=128:
                    new=left//2 if recent_repeat>=32 else 128<<10
                    if new!=slices.cap:
                        switches+=1;slices.cap=new;page.cap=left-new;slices.trim();page.trim()
                    recent_repeat=recent_rows=0
            if slices.get(k):
                hits+=1;continue
            touched=[i for i,(a,z,_) in enumerate(pages) if a<off+n and a+z>off]
            assert touched
            for i in touched:
                if page.get(i):pagehits+=1;continue
                miss+=1;_,r,c=pages[i];decoded+=r;stored+=c;page.put(i,r+96)
            if policy not in ('second','adaptive') or seen:
                if n+96<=256<<10:slices.put(k,n+96)
            peak=max(peak,page.used+slices.used+48*len(ghost))
            assert peak<=BUDGET
    return dict(requests=lookups,slice_hits=hits,page_hits=pagehits,page_misses=miss,decoded_bytes=decoded,coded_bytes=stored,peak_charge=peak,switches=switches)
def run(root,trace_dir):
    for name in ['thanos-v2','promtool-v2']:
        raw=(root/name/'index').read_bytes();c=(root/name/'index.dotpages-128-post').read_bytes();pages=directory(raw,c)
        tr=json.loads((trace_dir/(name+'.trace.json')).read_text());assert tr['source_sha256']==hashlib.sha256(raw).hexdigest()
        q=[x['postings']+x['series'] for x in tr['queries']]
        def repeats(seq,k):return [x for x in seq for _ in range(k)]
        profiles={'cold':[x for a in q for x in (None,a)],'warm':q,'repeat':repeats(q[:6],4)*2,'shift':repeats(q[:6],3)+repeats(q[6:12],3)+repeats(q[:6],3),'scan-disturbance':[x for i,a in enumerate(q) for x in (q[i%3],a,q[i%3])]}
        for profile,seq in profiles.items():
            for policy in ['page','slice','split','second','adaptive']:
                print(json.dumps(dict(family=name,profile=profile,policy=policy,**simulate(seq,pages,policy))))
if __name__=='__main__':run(Path(sys.argv[1]),Path(sys.argv[2]))
