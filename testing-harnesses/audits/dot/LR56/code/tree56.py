"""Exact standalone node-directory assay on actual exported ZeroS3 leaf descriptors."""
import argparse,bisect,collections,hashlib,itertools,json,os,pathlib,random,statistics,struct,time
import zstandard as zstd

zc=zstd.ZstdCompressor(level=3);zd=zstd.ZstdDecompressor()
U64=struct.Struct('<Q')
def sha(x):return hashlib.sha256(x).digest()
def uv(x):
    if not 0<=x<1<<64:raise ValueError('uint64 range')
    b=bytearray()
    while x>=128:b.append(128|x&127);x>>=7
    b.append(x);return bytes(b)
def u(b,p):
    v=0
    for k in range(10):
        if p>=len(b):raise ValueError('short integer')
        d=b[p];p+=1;v|=(d&127)<<(7*k)
        if d<128:
            if (k and d==0) or v>=1<<64:raise ValueError('nonminimal integer')
            return v,p
    raise ValueError('long integer')
def raw(xs):return uv(len(xs))+b''.join(d+uv(n) for d,n in xs)

def readraw(b):
    n,p=u(b,0);out=[]
    if n>(len(b)-p)//33:raise ValueError('node size')
    for _ in range(n):
        d=b[p:p+32];p+=32;k,p=u(b,p)
        if not k:raise ValueError('zero child extent')
        out.append((d,k))
    if p!=len(b):raise ValueError('node payload remainder')
    return out

def ids_rle(ids):
    return b''.join(uv(i)+uv(sum(1 for _ in q)) for i,q in itertools.groupby(ids))

def ids_pack(ids,bw):
    b=bytearray();d,n=0,0
    for x in ids:
        d|=x<<n;n+=bw
        while n>=8:
            b.append(d&255);d>>=8;n-=8
    if n:b.append(d&255)
    return bytes(b)
def ids_unpack(b,n,bw):
    if len(b)!=(bw*n+7)//8:raise ValueError('dictionary indices size')
    for j in range(n):
        bit=j*bw;i,r=divmod(bit,8)
        yield (int.from_bytes(b[i:i+(r+bw+7)//8],'little')>>r)&((1<<bw)-1)
def enc(xs,mode):
    b=raw(xs)
    if mode=='raw':return b
    choices=[b'\0'+b,b'\1'+zc.compress(b)]
    if mode=='zstd':return min(choices,key=len)
    table=list(dict.fromkeys(d for d,_ in xs))
    ids={x:i for i,x in enumerate(table)}
    bw=(len(table)-1).bit_length() if table else 0
    dict_bytes=b''.join(table);count=uv(len(xs))+uv(len(table))
    sizes=[x[1] for x in xs]
    # Constant counts appear naturally in fixed-width leaf groups.
    if sizes and all(i==sizes[0] for i in sizes):cnt=b'\1'+uv(sizes[0])
    else:cnt=b'\0'+b''.join(map(uv,sizes))
    a=[ids[d] for d,_ in xs]
    ip=ids_pack(a,bw);rle=ids_rle(a)
    choices += [b'\2'+count+dict_bytes+cnt+ip, b'\3'+count+dict_bytes+cnt+rle]
    return min(choices,key=len)
def dec(b,mode):
    if mode=='raw':return readraw(b)
    typ,p=b[0],1
    if typ in (0,1):
        return readraw(zd.decompress(b[p:],max_output_size=1<<20) if typ else b[p:])
    n,p=u(b,p);k,p=u(b,p)
    if n>4096 or n<1 or k>n or p+k*32>len(b) or not k:raise ValueError('dictionary dimensions')
    ids=[b[p+32*i:p+32*(i+1)] for i in range(k)];p+=32*k
    const=b[p];p+=1
    if const:
        ct,p=u(b,p);sizes=[ct]*n
    else:
        sizes=[]
        for _ in range(n):
            ct,p=u(b,p);sizes.append(ct)
    if typ==2:
        ii=list(ids_unpack(b[p:],n,(k-1).bit_length()))
    elif typ==3:
        ii=[]
        while p<len(b):
            x,p=u(b,p);m,p=u(b,p)
            if not m or m>n-len(ii):raise ValueError('dictionary run')
            ii.extend([x]*m)
    else:raise ValueError('unsupported codec')
    if len(ii)!=n or any(i>=k for i in ii) or any(not j for j in sizes):raise ValueError('dictionary ordinals/counts')
    return [(ids[i],n) for i,n in zip(ii,sizes)]

LAYOUTS={
 'flat-fixed64':('fixed',64,0),
 'flat-hash16':('hash',16,0),
 'flat-hash32':('hash',32,0),
 'flat-hash64':('hash',64,0),
 'flat-hash128':('hash',128,0),
 'flat-ctx64':('ctx',64,0),
 'tree-hash64':('hash',64,16),
 'tree-ctx64':('ctx',64,16),
}
MODES=('raw','zstd','ids')
def rot(x,n):return ((x<<n)&((1<<64)-1))|(x>>(64-n))
def groups(xs,kind,avg):
    if kind=='fixed':
        for j in range(0,len(xs),avg):yield xs[j:j+avg]
        return
    lo=(4 if avg<=32 else avg//8);hi=avg*4
    prefix=0;recent=older=0
    for i,(d,n) in enumerate(xs):
        if kind=='ctx':
            key=int.from_bytes(d[:8],'little')
            v=key^rot(recent,17)^rot(older,31)
            older,recent=recent,key
        else:v=d[0]
        dep=i-prefix+1
        if dep>=hi or dep>=lo and not (v&(avg-1)):
            yield xs[prefix:i+1];prefix=i+1
    if prefix<len(xs):yield xs[prefix:]

class Graph:
    def __init__(self,layout,mode,leaves):
        kind,avg,upper=LAYOUTS[layout];self.mode=mode;self.height=1;self.nodes={}
        self.leaf_entries=[];self.leaf_sizes={}
        for d,n,b in leaves:
            self.leaf_entries.append((d,n))
            if d in self.leaf_sizes and b!=self.leaf_sizes[d]:raise ValueError('digest size mismatch')
            self.leaf_sizes[d]=b
        self.leaf_nodes=self.write(groups(self.leaf_entries,kind,avg))
        ref=self.leaf_nodes
        # Do not spend an extra I/O on a one-level root that is already bounded.
        if upper and len(ref)>upper*2:
            ref=self.write(groups(ref,kind,upper))
            self.height=2
        self.root=raw(ref)
        self.rootrefs=ref
        assert readraw(self.root)==ref
        self.ends=[];self.total=0
        for d,n in self.leaf_entries:
            self.total+=n;self.ends.append(self.total)
    def write(self,part):
        refs=[]
        for a in part:
            body=enc(a,self.mode);d=sha(body)
            if dec(body,self.mode)!=a:raise ValueError('sequence changed')
            if d in self.nodes and self.nodes[d]!=body:raise ValueError('digest collision')
            self.nodes[d]=body;refs.append((d,sum(n for _,n in a)))
        return refs
    def verify(self):
        return self.read_seq(self.rootrefs,self.height)==self.leaf_entries
    def read_seq(self,refs,h):
        result=[]
        if h==0:return refs
        for d,n in refs:
            p=self.nodes[d];a=dec(p,self.mode)
            if sha(p)!=d or sum(k for _,k in a)!=n:raise ValueError('node proof')
            result.extend(self.read_seq(a,h-1))
        return result

class Pack:
    """Actually persist node bytes; index is measured separately as an in-memory map."""
    def __init__(self,g,p):
        self.offset={}
        with p.open('wb') as f:
            f.write(g.root)
            for d,b in g.nodes.items():
                self.offset[d]=(f.tell(),len(b))
                f.write(b)
        self.fd=os.open(p,os.O_RDONLY);self.g=g;self.size=p.stat().st_size
        self.root=os.pread(self.fd,len(g.root),0)
        if self.root!=g.root:raise ValueError('root bytes')
        self.refs=readraw(self.root)
        self.end=[];n=0
        for _,x in self.refs:n+=x;self.end.append(n)
        self.node_bytes=self.calls=0
    def close(self):os.close(self.fd)
    def pick(self,n):
        rs=self.refs;ends=self.end;i=bisect.bisect_right(ends,n)
        entry=rs[i]
        n-=ends[i-1] if i else 0
        for _ in range(self.g.height):
            pos,l=self.offset[entry[0]]
            b=os.pread(self.fd,l,pos);self.node_bytes+=len(b);self.calls+=1
            if sha(b)!=entry[0]:raise ValueError('read node identity')
            rs=dec(b,self.g.mode)
            if sum(i[1] for i in rs)!=entry[1]:raise ValueError('read node counts')
            for e in rs:
                if n<e[1]:entry=e;break
                n-=e[1]
            else:raise ValueError('read past node')
        return (*entry,n)

def read_rows(src):
    result={}
    for p in sorted(src.glob('*.jsonl')):
        with p.open() as f:
            for line in f:
                r=json.loads(line)
                key=r['F'],r['T'],r['C'],r['S']
                if key in result:raise ValueError('duplicate stream')
                result[key]=r
    return result
def leafseq(r):return [(bytes.fromhex(x['D']),x['N'],x['B']) for x in r['A']]

def mutations(xs):
    n=len(xs);mid=n//2;k=max(1,min(4,n//16)); out={}
    if n>=8:
        out['insert-existing']=xs[:mid]+xs[mid-4:mid]+xs[mid:]
        out['remove-middle']=xs[:mid]+xs[mid+k:]
        out['replace-existing']=xs[:mid]+xs[mid-1:mid]+xs[mid+1:]
        out['append-existing']=xs+xs[:k]
    return out
def pop(old,new):
    ids=set(new.nodes)-set(old.nodes)
    leaf=set(new.leaf_sizes)-set(old.leaf_sizes)
    return len(ids),sum(len(new.nodes[d]) for d in ids),len(leaf),sum(new.leaf_sizes[d] for d in leaf),len(new.root) if new.root!=old.root else 0
def qr(actual,key,alg,codec):
    d=Graph(alg,codec,actual)
    assert d.verify()
    return d
def main():
    p=argparse.ArgumentParser();p.add_argument('corpus',type=pathlib.Path);p.add_argument('output',type=pathlib.Path);p.add_argument('--reads',type=int,default=20)
    a=p.parse_args();a.output.mkdir(exist_ok=True,parents=True)
    rs=read_rows(a.corpus)
    sample=sorted(rs,key=lambda k:(-len(rs[k]['A']),k))[:24]
    # Stratify the point workload by fixture, grouping target and stream kind.
    # A largest-only selection heavily underrepresents the 4 KiB target.
    for f,keys in itertools.groupby(sorted(rs),lambda k:k[:2]):
        keys=list(keys)
        for kind in ('value','level'):
            ar=sorted((k for k in keys if k[3]==kind),key=lambda k:(-len(rs[k]['A']),k))
            sample+=ar[:2]
    samples=set(sample); genuine=0; rows=0; std_verified=0; objs={}
    stats=open(a.output/'layout.tsv','w')
    stats.write('file\ttarget\tcolumn\tstream\tcount\tunique_leaf\talg\tcodec\tnodes\troot_B\tnode_B\tpoint_count\tpoint_calls_avg\tpoint_B_avg\tpoint_B_p95\tpoint_ns_p50\tpoint_leaf_B_avg\tpoint_offset_hash\n')
    edits=open(a.output/'edits.tsv','w')
    edits.write('file\ttarget\tcolumn\tstream\tcount\tedit\talg\tcodec\tnew_nodes\tnew_node_B\tnew_leaves\tnew_leaf_B\tnew_root_B\n')
    for idx,(key,r) in enumerate(rs.items()):
        actual=leafseq(r)
        native=Graph('flat-hash64','raw',actual)
        true=[(bytes.fromhex(x['D']),x['N'],x['B']) for x in r['V']]
        assert [(d,n,len(native.nodes[d])) for d,n in native.rootrefs]==true,key
        std_verified+=1
        ed=mutations(actual) if key in samples else {}
        if key[0].startswith('base-'):
            for kind in ('edit','insert','delete','append'):
                nk=(kind+'-'+key[0][5:],*key[1:])
                if nk in rs:
                    w=leafseq(rs[nk])
                    if w!=actual:
                        ed['actual-'+('one-bit' if kind=='edit' else kind)]=w
                        genuine+=1
        for alg in LAYOUTS:
            for codec in MODES:
                g=qr(actual,key,alg,codec)
                fkey=(key[0],key[1],alg,codec)
                node_store,leaf_store,roots=objs.setdefault(fkey,({},{},{}))
                node_store.update((d,len(q)) for d,q in g.nodes.items())
                leaf_store.update(g.leaf_sizes)
                roots[key[2:]]=(sha(g.root),len(g.root))
                row=[*key,len(actual),len(g.leaf_sizes),alg,codec,len(g.nodes),len(g.root),sum(map(len,g.nodes.values()))]
                if a.reads and key in samples:
                    qf=a.output/'one.pack';f=Pack(g,qf);h=hashlib.sha256();ts=[];costs=[];body_read=0
                    rand=random.Random(56003); qs=[0,g.total-1]
                    qs += [rand.randrange(g.total) for _ in range(a.reads)]
                    for q in qs:
                        i=bisect.bisect_right(g.ends,q)
                        l=g.leaf_entries[i];skip=q-(g.ends[i-1] if i else 0)
                        sz=f.node_bytes
                        start=time.perf_counter_ns();v=f.pick(q);ts.append(time.perf_counter_ns()-start)
                        assert v==(*l,skip),(key,q,v)
                        costs.append(f.node_bytes-sz);body_read+=g.leaf_sizes[v[0]];h.update(v[0]+U64.pack(v[2]))
                    row += [len(qs),f.calls/len(qs),f.node_bytes/len(qs),sorted(costs)[int((len(qs)-1)*.95)],int(statistics.median(ts)),body_read/len(qs),h.hexdigest()]
                    f.close()
                else:row += [0,0,0,0,0,0,'']
                stats.write('\t'.join(map(str,row))+'\n');rows+=1
                for name,x in ed.items():
                    w=qr(x,key,alg,codec)
                    result=pop(g,w)
                    edits.write('\t'.join(map(str,[*key,len(actual),name,alg,codec,*result]))+'\n')
    with (a.output/'object.tsv').open('w') as of, (a.output/'object-edits.tsv').open('w') as ed:
        of.write('file\ttarget\talg\tcodec\tstreams\tunique_nodes\tunique_node_B\troot_B\tunique_leaf\tunique_leaf_B\tmodel_locator_B\n')
        ed.write('baseline\ttarget\talg\tcodec\tedit\tnew_nodes\tnew_node_B\tnew_leaves\tnew_leaf_B\tnew_stream_roots\tnew_stream_root_B\n')
        for k,(ns,ls,rs) in sorted(objs.items()):
            of.write('\t'.join(map(str,[*k,len(rs),len(ns),sum(ns.values()),sum(x[1] for x in rs.values()),len(ls),sum(ls.values()),48*len(ns)]))+'\n')
            if not k[0].startswith('base-'):continue
            for verb in ('edit','insert','delete','append'):
                ik=(verb+'-'+k[0][5:],*k[1:])
                if ik not in objs:continue
                nn,nl,nr=objs[ik]
                new=set(nn)-set(ns);new_leaf=set(nl)-set(ls);new_r=[x for p,x in nr.items() if rs.get(p)!=x]
                ed.write('\t'.join(map(str,[*k,verb,len(new),sum(nn[d] for d in new),len(new_leaf),sum(nl[d] for d in new_leaf),len(new_r),sum(x[1] for x in new_r)]))+'\n')
    print('native roots validated',std_verified,'genuine changed streams',genuine,'sampled streams',len(samples),'layout cells',rows)
if __name__=='__main__':main()
