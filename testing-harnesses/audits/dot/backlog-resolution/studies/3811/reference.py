"""Actual independently verified frame graph, deterministic cache trace simulation.
Existing 3808 exact recovery results are an oracle for the simulation, and actual
SQLite 17-cut workload is an independent format/geometry holdout.
"""
import ast,collections,hashlib,json,pathlib,random,struct,sys,zlib
study=pathlib.Path(__file__).resolve().parents[1]
base=pathlib.Path(sys.argv[1]);suffix=sys.argv[2]
src=study/'3783/reference.py'
tree=ast.parse(src.read_text());keep=[]
for node in tree.body:
    if isinstance(node,ast.FunctionDef) and node.name in {"plane","unplane","xor","choose","encode","decode"}:keep.append(node)
    elif isinstance(node,ast.Assign) and len(node.targets)==1 and isinstance(node.targets[0],ast.Name) and node.targets[0].id in {"H","sha"}:keep.append(node)
exec(compile(ast.Module(body=keep,type_ignores=[]),str(src),"exec"))
def split(raw,n):
    body=raw[n:];assert len(body)%8==0
    words=len(body)//8;v=[words*i//4*8 for i in range(5)]
    return [raw[:n]]+[body[v[i]:v[i+1]] for i in range(4)]
def cases():
    pins=json.load(open(study/'3780/out/producer.json'))
    for seed in (17,43,91):
        states={};hashes={}
        for r in pins:
            if r['seed']!=seed:continue
            raw=(base/f'zs-training3780-{suffix}'/f"{seed}-{r['cut']}"/'state.safetensors').read_bytes()
            assert sha(raw).hex()==r['sha256'];n=struct.unpack_from('<Q',raw)[0]+8
            states[r['cut']]=split(raw,n);hashes[r['cut']]=r['sha256']
        yield str(seed),states,hashes
    states={};hashes={}
    for r in json.load(open(study/'3789/out/producer.json')):
        raw=(base/f'zs-chain3789-{suffix}'/f"cut{r['cut']:02d}.sqlite").read_bytes()
        assert sha(raw).hex()==r['sha'];c=r['cut']+4
        states[c]=split(raw,104);hashes[c]=r['sha']
    yield 'sqlite',states,hashes
def traces(order):
    ragged=order.copy();random.Random(8175).shuffle(ragged)
    tail=order[-1]
    return {"ascending":order,"descending":order[::-1],"shuffled":ragged,
            "recent-revisit":[tail-1,tail,tail-2,tail,tail-3,tail-1,tail-4,tail,tail-1,tail-2,tail,tail-3],
            "anchor-window":order[-9:],
            "hot-nonanchor":order[:8]+[order[7]]*20,
            "phase-shift":order[:8]+[tail-1]*10+[tail]*10+[tail-1]*10,
            "old-hot":order+[order[3]]*20}
results=[]
for name,states,hashes in cases():
    order=sorted(states);unit=sum(map(len,states[4]))
    for policy in ('full','chain','direct'):
        frames={};cost={};parents={};sizes={}
        for c in order:
            basecut=c-(c-4)%4
            for s,raw in enumerate(states[c]):
                f=encode(c,s,raw,0,None);opts=[(len(f),len(f),0,f)]
                if s and c!=basecut and policy!='full':
                    par=c-1 if policy=='chain' else basecut
                    f=encode(c,s,raw,par,states[par][s]);opts.append((len(f),len(f)+cost[par,s],par,f))
                _,total,par,f=min(opts,key=lambda k:(k[0],k[1],k[2]))
                frames[c,s]=f;cost[c,s]=total;sizes[c,s]=len(raw);parents[c,s]=par
        # Independently verify every actual serialized frame and the complete
        # reconstruction of every original cut before any trace accounting.
        cache={}
        def verify(c,s):
            k=(c,s)
            if k not in cache:cache[k]=decode(frames[k],c,s,verify)
            return cache[k]
        for c in order:assert sha(b''.join(verify(c,s) for s in range(5))).hex()==hashes[c]
        assert len(cache)==len(frames);cache.clear()
        fanin=collections.Counter((p,s) for (c,s),p in parents.items() if p)
        for workload,queries in traces(order).items():
            baseline=sum(cost[c,s] for c in queries for s in range(5))
            for cap in (0,unit//2,unit,2*unit,4*unit,len(order)*unit):
                for policy_cache in ('lru','parent-fanin','repeat-aware'):
                    cache=collections.OrderedDict();resident=peak=wire=miss=hit=0
                    recent=collections.deque(maxlen=4)
                    for c in queries:
                        # Causal demand only: a previously requested cut
                        # switches retention to recency on that request.
                        use_fanin=(policy_cache=='parent-fanin' or
                                   (policy_cache=='repeat-aware' and c not in recent))
                        recent.append(c)
                        active={}
                        stats=[0,0,0]
                        def get(c,s):
                            k=c,s
                            if k in active:return
                            if k in cache:
                                cache.move_to_end(k);active[k]=sizes[k];stats[2]+=1;return
                            stats[0]+=len(frames[k]);stats[1]+=1
                            p=parents[k]
                            if p:get(p,s)
                            active[k]=sizes[k]
                        for s in range(5):get(c,s)
                        wire+=stats[0];miss+=stats[1];hit+=stats[2]
                        for k,n in active.items():
                            if k in cache:cache.move_to_end(k);continue
                            if n>cap:continue
                            while resident+n>cap:
                                if use_fanin:
                                    weakest=min(cache,key=lambda k:fanin[k])
                                    if fanin[weakest]>fanin[k]:break
                                    old=cache.pop(weakest)
                                else:_,old=cache.popitem(last=False)
                                resident-=old
                            if resident+n>cap:continue
                            cache[k]=n;resident+=n;peak=max(peak,resident)
                        assert resident==sum(cache.values())<=cap
                    if cap==0:assert wire==baseline
                    results.append(dict(corpus=name,representation=policy,workload=workload,admission=policy_cache,cap=cap,units=cap/unit,wire=wire,misses=miss,hits=hit,peak=peak,queries=len(queries),stored=sum(map(len,frames.values()))))
# Compare exact accounting on all original actual traces against 3808, with no
# tolerance or timing assumption. New workloads and SQLite are not fitted.
old=json.load(open(study/'3808/out/result.json'))
lookup={(x['corpus'],x['representation'],x['workload'],x['admission'],x['cap']):x for x in results}
for x in old:
    r=lookup[str(x['seed']),x['policy'],x['workload'],x['admission'],x['cap']]
    assert (r['wire'],r['misses'],r['hits'],r['peak'],r['stored'])==(x['wire'],x['misses'],x['hits'],x['peak_retained'],x['stored'])
assert len(old)==540
print(json.dumps(results,sort_keys=True,separators=(',',':')))
