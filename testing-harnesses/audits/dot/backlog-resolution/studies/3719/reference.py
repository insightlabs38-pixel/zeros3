"""Real checkpoint bytes; measured CPU compression, modeled storage transfer. No GPU timing."""
import pathlib, sys, json, struct, hashlib, zlib, time, statistics
def sha(b): return hashlib.sha256(b).hexdigest()
def parse(p):
    b=p.read_bytes(); n=struct.unpack_from('<Q',b)[0]; h=json.loads(b[8:8+n]); data=b[8+n:]; ranges=[]
    for k,v in h.items():
        if k=='__metadata__': continue
        a,z=v['data_offsets']; assert v['dtype']=='F64' and 0<=a<=z<=len(data)
        ranges.append((a,z,k))
    ranges.sort(); assert [(a,z) for a,z,_ in ranges] and ranges[0][0]==0 and ranges[-1][1]==len(data)
    assert all(ranges[i][1]==ranges[i+1][0] for i in range(len(ranges)-1))
    return b, data, ranges
def measure(b):
    timings=[]; out=None
    for _ in range(5):
        t=time.perf_counter_ns(); c=zlib.compress(b,1); timings.append(time.perf_counter_ns()-t)
        assert out is None or out==c; out=c
    assert zlib.decompress(out)==b
    return out,int(statistics.median(timings))
def xor(a,b): return bytes(x^y for x,y in zip(a,b))
root=pathlib.Path(sys.argv[1]); expected=json.loads(pathlib.Path(sys.argv[2]).read_text())
pins={(str(x['seed'])+'-'+str(x['cut'])):x for x in expected}
rows=[]
for p in sorted(root.glob('*/state.safetensors')):
    ident=p.parent.name; b,data,ranges=parse(p); pin=pins[ident]
    assert sha(b)==pin['sha256']
    for a,z,k in ranges: assert sha(data[a:z])==pin['tensors'][k]
    prev=None
    if ident.endswith('-5'):
        pb,prev,pr=parse(root/(ident[:-1]+'4')/p.name)
        assert sha(pb)==pins[ident[:-1]+'4']['sha256'] and pr==ranges
    for size in (4096,16384,65536,262144):
        for mode in ('contiguous','role-aligned'):
            intervals=[]
            if mode=='contiguous': intervals=[(0,len(data),'mixed')]
            else:
                for a,z,k in ranges:
                    role=k.split('.')[0] if k.startswith('model.') else '.'.join(k.split('.')[:2])
                    if intervals and intervals[-1][1]==a and intervals[-1][2]==role:
                        intervals[-1]=(intervals[-1][0],z,role)
                    else: intervals.append((a,z,role))
            parts=[]; reconstructed=bytearray()
            for lo,hi,role in intervals:
                for a in range(lo,hi,size):
                    z=min(a+size,hi); raw=data[a:z]
                    c,ns=measure(raw); row=dict(role=role,start=a,n=len(raw),direct=len(c),direct_ns=ns)
                    if prev is not None:
                        t=time.perf_counter_ns(); residual=xor(raw,prev[a:z]); xns=time.perf_counter_ns()-t
                        d,dns=measure(residual)
                        assert xor(zlib.decompress(d),prev[a:z])==raw
                        row.update(delta=len(d),delta_ns=dns+xns)
                    reconstructed+=raw; parts.append(row)
            assert bytes(reconstructed)==data
            rows.append(dict(id=ident,size=size,mode=mode,body=len(data),sha256=sha(data),header_bytes=len(b)-len(data),parts=parts))
assert len(rows)==48
# Estimate transfer-plus-CPU time for each chunk. Fit only from observed same class
# predecessor, not by using held-out compression timing to preselect. For direct compression
# prediction use training source cut4; cut5 actual codec timings evaluate policy.
training=[r for r in rows if r['id'].endswith('-4')]
holdout=[r for r in rows if r['id'].endswith('-5')]
results=[]
for bandwidth in (1,2,5,10,50,200,1000):
    for size in (4096,16384,65536,262144):
        for mode in ('contiguous','role-aligned'):
            tr=[p for r in training if (r['size'],r['mode'])==(size,mode) for p in r['parts']]
            te=[p for r in holdout if (r['size'],r['mode'])==(size,mode) for p in r['parts']]
            assert tr and te
            hist={}
            for p in tr:
                typ=p['role']; hist.setdefault(typ,[]).append(p)
            def choose(p):
                h=hist[p['role']]
                ratio=sum(q['direct'] for q in h)/sum(q['n'] for q in h)
                rate=sum(q['direct_ns'] for q in h)/sum(q['n'] for q in h)
                return rate*p['n']+(ratio*p['n'])*1000/bandwidth < p['n']*1000/bandwidth
            raw=sum(p['n']*1000/bandwidth for p in te)
            direct=sum(p['direct_ns']+p['direct']*1000/bandwidth for p in te)
            select=sum(p['direct_ns']+p['direct']*1000/bandwidth if choose(p) else p['n']*1000/bandwidth for p in te)
            oracle=sum(min(p['direct_ns']+p['direct']*1000/bandwidth,p['n']*1000/bandwidth) for p in te)
            results.append(dict(bandwidth_MB_s=bandwidth,size=size,mode=mode,raw_ns=round(raw),all_direct_ns=round(direct),select_ns=round(select),oracle_ns=round(oracle),selected=sum(choose(p) for p in te),parts=len(te),raw_bytes=sum(p['n'] for p in te),direct_bytes=sum(p['direct'] for p in te),delta_bytes=sum(p['delta'] for p in te),delta_cpu_ns=sum(p['delta_ns'] for p in te)))
print(json.dumps(dict(rows=rows,model=results),indent=2,sort_keys=True))
