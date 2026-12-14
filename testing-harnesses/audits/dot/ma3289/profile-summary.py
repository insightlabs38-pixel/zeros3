"""Read the relevant subset of Go's compressed pprof protobuf using stdlib."""
import collections
import gzip
import json
import sys

def vi(buf,i):
    out=0
    for shift in range(0,70,7):
        v=buf[i];i+=1
        out|=(v&127)<<shift
        if v<128:return out,i
    raise ValueError("overflow")
def fields(buf):
    out=collections.defaultdict(list)
    i=0
    while i<len(buf):
        tag,i=vi(buf,i)
        f,w=tag>>3,tag&7
        if w==0:v,i=vi(buf,i)
        elif w==2:
            n,i=vi(buf,i);v=buf[i:i+n];i+=n
        elif w in (1,5):n=8 if w==1 else 4;v=buf[i:i+n];i+=n
        else:raise ValueError(w)
        if i>len(buf):raise ValueError("short wire field")
        out[f].append(v)
    return out
def packed(seq):
    for b in seq:
        if isinstance(b,int):yield b;continue
        idx=0
        while idx<len(b):
            n,idx=vi(b,idx)
            yield n if n<1<<63 else n-(1<<64)

def summarize(path):
    with gzip.open(path,'rb') as f:p=fields(f.read())
    strings=[b.decode() for b in p[6]]
    kinds=[strings[fields(t)[1][0]] for t in p[1]]
    assert 'alloc_space' in kinds and 'alloc_objects' in kinds
    fun={z[1][0]:strings[z[2][0]] for z in map(fields,p[5])}
    loc={z[1][0]:[fun.get(v[1][0],"?") for v in map(fields,z[4]) if v[1]] for z in map(fields,p[4])}
    out=[collections.Counter() for _ in kinds]
    for z in map(fields,p[2]):
        frames=[name for id in packed(z[1]) for name in loc.get(id,[])]
        if "zeros3.(*Store).verifyBodiesDeep" not in frames and not any("verifyBodiesDeep." in a for a in frames):continue
        vs=list(packed(z[2]))
        assert len(vs)==len(kinds)
        for i,n in enumerate(vs):out[i][frames[0]]+=n
    return {k:{"total":sum(m.values()),"top":m.most_common(20)} for k,m in zip(kinds,out,strict=True) if k.startswith("alloc_")}
for path in sys.argv[1:]:
    print(json.dumps(summarize(path),sort_keys=True))
