"""Exact offline recovery-session study on original optimizer checkpoint wires.

Reuse prior independent codec definitions only, not its measured results.
Charge complete serialized frame bytes fetched on miss; distinguish decoded
retention from in-flight memory. No host I/O/network or native format claim.
"""
import ast, collections, hashlib, json, pathlib, random, struct, sys, zlib
root=pathlib.Path(sys.argv[1]); pins=json.load(open(sys.argv[2]))
srcfile=pathlib.Path(__file__).resolve().parents[1]/"3783/reference.py"
tree=ast.parse(srcfile.read_text())
# Reuse the exact prior format constants and pure codec functions.
keep=[]
for node in tree.body:
    if isinstance(node, ast.FunctionDef) and node.name in {"plane","unplane","xor","choose","encode","decode"}:
        keep.append(node)
    elif isinstance(node,ast.Assign) and len(node.targets)==1 and isinstance(node.targets[0],ast.Name) and node.targets[0].id in {"H","sha"}:
        keep.append(node)
exec(compile(ast.Module(body=keep,type_ignores=[]),str(srcfile),"exec"))
results=[]
for seed in (17,43,91):
    states={}; hashes={}
    for p in pins:
        if p["seed"]!=seed: continue
        r=(root/f"{seed}-{p['cut']}"/"state.safetensors").read_bytes()
        assert sha(r).hex()==p["sha256"]
        n=struct.unpack_from("<Q",r)[0]+8; head,body=r[:n],r[n:]
        assert len(body)%8==0
        words=len(body)//8; cuts=[words*i//4*8 for i in range(5)]
        states[p["cut"]]=[head]+[body[cuts[i]:cuts[i+1]] for i in range(4)]
        hashes[p["cut"]]=p["sha256"]
    order=sorted(states); assert order==list(range(4,17))
    ragged=order.copy(); random.Random(8175).shuffle(ragged)
    workloads={"ascending":order,"descending":order[::-1],"shuffled":ragged,
               "recent-revisit":[15,16,14,16,13,15,12,16,15,14,16,13],
               "anchor-window":[8,9,10,11,12,13,14,15,16]}
    for policy in ("full","chain","direct"):
        frames={}; costs={}
        for c in order:
            base=c-(c-4)%4
            for s,raw in enumerate(states[c]):
                full=encode(c,s,raw,0,None)
                options=[(len(full),len(full),0,full)]
                if s and c!=base and policy!="full":
                    parent=c-1 if policy=="chain" else base
                    f=encode(c,s,raw,parent,states[parent][s])
                    options.append((len(f),len(f)+costs[parent,s],parent,f))
                _,total,parent,f=min(options,key=lambda x:(x[0],x[1],x[2]))
                frames[c,s]=f; costs[c,s]=total
        unit=sum(len(v) for v in states[4])
        # Session cache only. Full within-target intermediates are preserved
        # equally for every cap, then dropped or admitted into session LRU.
        # Parent fan-in is computed from immutable declared frame descriptors,
        # not future replay order or untrusted cache hits.
        fanin=collections.Counter()
        for (c,s),f in frames.items():
            par=H.unpack(f[:H.size])[5]
            if par:fanin[par,s]+=1
        for workload,queries in workloads.items():
            baseline=sum(costs[c,s] for c in queries for s in range(5))
            union=set()
            for cap,admission in [(cap,admission) for cap in (0,unit//2,unit,2*unit,4*unit,13*unit) for admission in ("lru","parent-fanin")]:
                cache=collections.OrderedDict(); resident=peak=0
                wire=misses=hits=0; fetched=set()
                for c in queries:
                    active={}
                    def get(c,s):
                        key=(c,s)
                        if key in active:return active[key]
                        if key in cache:
                            cache.move_to_end(key); active[key]=cache[key]
                            stats[2]+=1;return active[key]
                        f=frames[key];stats[0]+=len(f);stats[1]+=1;fetched.add(key)
                        active[key]=decode(f,c,s,get)
                        return active[key]
                    stats=[0,0,0]
                    arr=b"".join(get(c,s) for s in range(5))
                    assert sha(arr).hex()==hashes[c]
                    wire+=stats[0];misses+=stats[1];hits+=stats[2]
                    # Admission order is completion order (including ancestors).
                    for key,v in active.items():
                        if key in cache:
                            cache.move_to_end(key);continue
                        if len(v)>cap:continue
                        while resident+len(v)>cap:
                            if admission=="parent-fanin":
                                # If a new low-fan-in frame would displace only
                                # more valuable parents, skip admission.
                                weakest=min(cache,key=lambda k:fanin[k])
                                if fanin[weakest]>fanin[key]:break
                                old=cache.pop(weakest)
                            else:_,old=cache.popitem(last=False)
                            resident-=len(old)
                        if resident+len(v)>cap:continue
                        cache[key]=v;resident+=len(v);peak=max(peak,resident)
                    assert resident==sum(map(len,cache.values()))<=cap
                if cap==0:
                    assert wire==baseline;union=fetched.copy()
                if cap==13*unit: assert wire==sum(len(frames[k]) for k in union)
                results.append(dict(seed=seed,policy=policy,workload=workload,
                    cap=cap,admission=admission,units=cap/unit,queries=len(queries),wire=wire,
                    misses=misses,hits=hits,peak_retained=peak,uncached=baseline,
                    unique_wire=sum(len(frames[k]) for k in union),
                    unique_frames=len(union),stored=sum(map(len,frames.values()))))
print(json.dumps(results,sort_keys=True,separators=(",",":")))
