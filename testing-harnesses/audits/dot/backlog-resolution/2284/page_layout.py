"""Storage-only sparse virtual page overlay; no kernel/process memory access."""
from pathlib import Path
import hashlib,random,struct,os,json,tempfile,sys
P=4096; N=8192
src=Path(sys.argv[1]);elf=Path(sys.argv[2])
a=src.read_bytes();b=elf.read_bytes()
def sha(x):return hashlib.sha256(x).digest()
def page(data,i):
    off=(i*7919)%(len(data)-P)
    return data[off:off+P]
rng=random.Random(2284)
# Explicitly synthetic virtual mapping and access traces; all nonzero pages
# derived from exact owner source and installed compiler executable.
base=[page(b,i%1024) for i in range(N)]
changed=sorted(rng.sample(range(N),1536))
private={}
for j,v in enumerate(changed):
    private[v]=bytes(P) if j%9==0 else page(a,(j%384 if j%3==0 else j))
hot=[v for j,v in enumerate(changed) if (j*17)%43<8]
pred=hot[::2]+hot[1::2]
traces={
 "predicted":pred[:256],
 "sequential":list(range(1024,4096,3)),
 "heldout_random":random.Random(9).sample(changed,256),
 "heldout_phase":changed[-384:],
 "mixed":random.Random(19).sample(range(N),512),
}
def actual(v):return private.get(v,base[v])
root=sha(b''.join(sha(actual(i)) for i in range(N))).hex()
rows=[]
for arm in ("address","predicted","predicted_dedup"):
    order=changed if arm=="address" else pred+[v for v in changed if v not in set(pred)]
    loc={};seen={};payload=bytearray()
    for v in order:
        data=private[v]
        if not any(data):loc[v]=-1;continue
        d=sha(data)
        if arm=="predicted_dedup" and d in seen:
            at=seen[d]
        else:
            at=len(payload);payload.extend(data);seen[d]=at
        loc[v]=at
    mapping=b''.join(struct.pack("<Iq32s",v,loc[v],sha(private[v])) for v in changed)
    with tempfile.TemporaryDirectory(dir=os.getenv("TMPDIR","/tmp")) as td:
        fn=Path(td)/"private.bin";fn.write_bytes(payload)
        mp=Path(td)/"map.bin";mp.write_bytes(mapping)
        # independent decode, exact all visible pages and mapping digest.
        parsed={v:(at,h) for v,at,h in struct.iter_unpack("<Iq32s",mp.read_bytes())}
        fd=os.open(fn,os.O_RDONLY)
        try:
            for v in range(N):
                if v in parsed:
                    at,h=parsed[v];data=bytes(P) if at<0 else os.pread(fd,P,at)
                    assert sha(data)==h and data==actual(v)
                else:assert base[v]==actual(v)
            for label,trace in traces.items():
                for batch_limit in (1,64,len(trace)):
                    got_all=[];charged=0;calls=0
                    # Demand order (batch_limit=1) would give no coalescing;
                    # retain an extra whole-trace order arm via -1 for the
                    # original predicted access-ordered stream.
                    for begin in range(0,len(trace),batch_limit):
                        batch=trace[begin:begin+batch_limit]
                        ordered=sorted({parsed[v][0] for v in batch if v in parsed and parsed[v][0]>=0})
                        runs=[]
                        for off in ordered:
                            if runs and runs[-1][1]==off and off-runs[-1][0]<256*1024:runs[-1][1]+=P
                            else:runs.append([off,off+P])
                        got={}
                        for l,r in runs:
                            d=os.pread(fd,r-l,l);assert len(d)==r-l;charged+=len(d);calls+=1
                            for off in range(l,r,P):got[off]=d[off-l:off-l+P]
                        got_all.extend((bytes(P) if parsed[v][0]<0 else got[parsed[v][0]]) if v in parsed else base[v] for v in batch)
                    exact=b"".join(got_all)
                    assert exact==b"".join(actual(v) for v in trace)
                    rows.append(dict(mode=arm,trace=label,batch_limit=batch_limit,pages=len(trace),calls=calls,read_bytes=charged,payload_bytes=len(payload),metadata_bytes=len(mapping),exact_sha=sha(exact).hex()))
        finally:os.close(fd)
print(json.dumps(dict(source_sha=sha(a).hex(),elf_sha=sha(b).hex(),virtual_pages=N,private_changed=len(private),zero_pages=sum(not any(v) for v in private.values()),root=root,rows=rows),indent=2))
