"""Bounded cache and localized lookup assay on exact same immutable directories."""
from tree56 import *
class WarmPack(Pack):
    def __init__(self,g,p,budget):
        super().__init__(g,p)
        self.limit=budget;self.cache=collections.OrderedDict();self.cache_bytes=0;self.high=0;self.hits=0
    def node(self,entry):
        d,n=entry
        x=self.cache.get(d)
        if x is not None:
            self.cache.move_to_end(d);self.hits+=1
        else:
            off,l=self.offset[d]
            b=os.pread(self.fd,l,off);self.node_bytes+=len(b);self.calls+=1
            if sha(b)!=d:raise ValueError('authenticated node')
            a=dec(b,self.g.mode)
            x=(a,list(itertools.accumulate(q[1] for q in a)),l)
            if self.limit:
                if len(self.cache)>=self.limit:
                    _,(_,_,used)=self.cache.popitem(last=False);self.cache_bytes-=used
                self.cache[d]=x;self.cache_bytes+=l;self.high=max(self.high,self.cache_bytes)
        a,ends,l=x
        if not ends or ends[-1]!=n:raise ValueError('authenticated count')
        return a,ends
    def pick(self,q):
        r,e=self.refs,self.end
        for k in range(self.g.height+1):
            i=bisect.bisect_right(e,q)
            q-=e[i-1] if i else 0
            entry=r[i]
            if k<self.g.height:r,e=self.node(entry)
        return (*entry,q)
def main():
    p=argparse.ArgumentParser();p.add_argument('corpus',type=pathlib.Path);p.add_argument('scratch',type=pathlib.Path);a=p.parse_args()
    a.scratch.mkdir(exist_ok=True,parents=True);p=a.scratch/'warm.pack'
    r=read_rows(a.corpus)
    sample=sorted(r,key=lambda k:(-len(r[k]['A']),k))[:16]
    for cohort,keys in itertools.groupby(sorted(r),lambda k:k[:2]):
        ar=sorted(keys,key=lambda k:(-len(r[k]['A']),k))
        sample+=ar[:2]
    print('file\ttarget\tcol\tstream\talg\tcodec\tpattern\tcache_nodes\tqueries\troot_B\tio_nodes\tio_B\tcache_hits\tcache_high_B\tns_p50')
    for k in dict.fromkeys(sample):
        leaves=leafseq(r[k])
        for layout in ('flat-hash16','flat-hash64','flat-ctx64','tree-hash64'):
            for codec in ('raw','ids'):
                g=Graph(layout,codec,leaves)
                rs=random.Random(56018);uniform=[rs.randrange(g.total) for _ in range(128)]
                near=[]
                for j in range(8):
                    at=rs.randrange(g.total)
                    near += [min(g.total-1,at+rs.randrange(256)) for _ in range(16)]
                for shape,query in [('uniform',uniform),('8-clusters',near)]:
                    for limit in (0,4,16):
                        f=WarmPack(g,p,limit);times=[]
                        for q in query:
                            i=bisect.bisect_right(g.ends,q);l=g.leaf_entries[i];s=q-(g.ends[i-1] if i else 0)
                            st=time.perf_counter_ns();res=f.pick(q);times.append(time.perf_counter_ns()-st)
                            if res!=(*l,s):raise ValueError(k)
                        print(*k,layout,codec,shape,limit,len(query),len(g.root),f.calls,f.node_bytes,f.hits,f.high,int(statistics.median(times)),sep='\t')
                        f.close()
if __name__=='__main__':main()
