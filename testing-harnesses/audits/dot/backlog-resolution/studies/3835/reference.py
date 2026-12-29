"""Actual Arrow chunk group Merkle range proof tradeoffs; not native trust."""
import hashlib,json,pathlib,random,struct,sys,statistics
import pyarrow.parquet as pq
pins=json.load(open(sys.argv[1]));sha=lambda b:hashlib.sha256(b).digest()
def leaf(raw,a,b):return sha(b'\x00'+struct.pack('<QQ',a,b)+raw[a:b])
def parent(a,b):return sha(b'\x01'+a+b)
def levels(xs):
    out=[xs]
    while len(xs)>1:
        xs=[parent(xs[i],xs[min(i+1,len(xs)-1)])for i in range(0,len(xs),2)]
        out.append(xs)
    return out
def proof(tree,selected):
    active=set(selected);result={}
    for h,v in enumerate(tree[:-1]):
        for i in sorted(active):
            j=i^1
            if j<len(v) and j not in active:result[h,j]=v[j]
        active={i//2 for i in active}
    return result
def verify(items,proof,counts):
    nodes=dict(items)
    need=set(proof)
    for h,n in enumerate(counts[:-1]):
        nxt={}
        for i in sorted({j//2 for j in nodes}):
            l,r=i*2,min(i*2+1,n-1)
            def get(j):
                if j in nodes:return nodes[j]
                key=(h,j)
                if key not in proof:return None
                need.discard(key);return proof[key]
            a,b=get(l),get(r)
            if a is None or b is None:return None
            nxt[i]=parent(a,b)
        nodes=nxt
    return nodes.get(0) if not need and len(nodes)==1 else None
out=[]
for x in pins:
    path=pathlib.Path(x['path']);raw=path.read_bytes();source=sha(raw);assert source.hex()==x['sha']
    meta=pq.ParquetFile(path).metadata;cols=meta.num_columns;rows=[]
    for g in range(meta.num_row_groups):
        rg=meta.row_group(g);assert rg.num_columns==cols
        for c in range(cols):
            v=rg.column(c);a=min(o for o in (v.dictionary_page_offset,v.data_page_offset)if o is not None and o>=0);b=a+v.total_compressed_size
            assert 4<=a<b<=len(raw)-meta.serialized_size-8
            rows.append((g,c,a,b))
    ordered=sorted(rows,key=lambda x:x[2]);assert all(a[3]<=b[2] for a,b in zip(ordered,ordered[1:]))
    where={r[:2]:i for i,r in enumerate(ordered)}
    cases=[]
    for g in (0,meta.num_row_groups//4,meta.num_row_groups//2,3*meta.num_row_groups//4,meta.num_row_groups-1):
        cases.extend([(g,tuple(range(cols))),(g,(0,cols//4,cols//2,cols-1)),(g,tuple(sorted(random.Random(g+3794).sample(range(cols),min(8,cols)))))])
    for width in (1,4,16,64,256,1024):
        groups=[ordered[i:i+width]for i in range(0,len(ordered),width)]
        spans=[(q[0][2],q[-1][3])for q in groups]
        tree=levels([leaf(raw,a,b)for a,b in spans]);counts=[len(v)for v in tree]
        root=sha(b'\x02'+source+struct.pack('<QQ',len(raw),len(spans))+tree[-1][0])
        indexBytes=sum(counts)*32 # stored node digests only, separate existing page/chunk directory
        qs=[]
        for g,cs in cases:
            chosen={where[g,c]//width for c in cs};pr=proof(tree,chosen)
            items={i:leaf(raw,*spans[i])for i in chosen}
            q=verify(items,pr,counts);assert q==tree[-1][0]
            assert sha(b'\x02'+source+struct.pack('<QQ',len(raw),len(spans))+q)==root
            i=min(chosen);bad=dict(items);bad[i]=sha(items[i])
            assert verify(bad,pr,counts)!=tree[-1][0]
            # Verified enclosing group bytes contain the exact original selected ranges.
            fetched=sum(spans[i][1]-spans[i][0]for i in chosen)
            exact=sum(ordered[where[g,c]][3]-ordered[where[g,c]][2]for c in cs)
            assert fetched>=exact
            for c in cs:
                a,b=ordered[where[g,c]][2:];lo,hi=spans[where[g,c]//width]
                assert raw[lo:hi][a-lo:b-lo]==raw[a:b]
            # proof includes node digest plus explicit level/index (modeled 8 bytes)
            qs.append(dict(group=g,cols=len(cs),leaves=len(chosen),exact=exact,fetched=fetched,proof=len(pr)*40,leaf_ranges=len(chosen)*16))
        out.append(dict(name=x['name'],source=len(raw),chunks=len(ordered),width=width,leaves=len(spans),digest_index=indexBytes,commitment=root.hex(),queries=qs))
print(json.dumps(out,sort_keys=True,separators=(',',':')))
