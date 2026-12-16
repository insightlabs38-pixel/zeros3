"""Chronological exponent codebook screen on verified model slices; no engine format."""
import collections
import hashlib
import heapq
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WINDOWS = (16 << 10, 64 << 10, 256 << 10)
ESC = 256

def exponent(data, dtype):
    # In little-endian BF16 and F32 the exponent straddles their top two bytes.
    width = {"BF16":2, "F32":4}[dtype]
    assert len(data) % width == 0
    return bytes((x >> 7) | ((y & 127) << 1)
                 for x, y in zip(data[width-2::width], data[width-1::width]))

def table(counts, escape=False):
    heap = [(n, s, ((s, 0),)) for s, n in counts.items()]
    if escape:
        heap.append((1, ESC, ((ESC, 0),)))
    assert heap
    heapq.heapify(heap)
    while len(heap) > 1:
        a, x, p = heapq.heappop(heap)
        b, y, q = heapq.heappop(heap)
        heapq.heappush(heap, (a+b, min(x,y), tuple((s, l+1) for s,l in p+q)))
    return {s:max(1,l) for s,l in heap[0][2]}

def wirebits(hist, lengths):
    unseen = sum(n for s,n in hist.items() if s not in lengths)
    if unseen and ESC not in lengths:
        raise ValueError("missing escape")
    bits = sum(n*lengths[s] for s,n in hist.items() if s in lengths)
    return bits + unseen*(lengths.get(ESC,0)+8), unseen

def roundtrip(source, lengths):
    # Exercise canonical prefix assignment, escape and padded final byte.
    # The exact decoded exponent bytes plus the untouched other bits imply
    # lossless words; neither test imports or executes the model.
    canonical = {}
    code, old = 0, 0
    for length, symbol in sorted((l,s) for s,l in lengths.items()):
        code <<= length-old
        assert code < (1<<length)
        canonical[symbol] = (code,length)
        code += 1
        old = length
    packed, buf, used, total = bytearray(), 0, 0, 0
    def emit(value,n):
        nonlocal buf,used,total
        total += n
        buf = (buf<<n)|value
        used += n
        while used >= 8:
            used -= 8
            packed.append(buf>>used)
            buf &= (1<<used)-1
    for x in source:
        if x in canonical:
            emit(*canonical[x])
        else:
            emit(*canonical[ESC]); emit(x,8)
    if used:
        packed.append(buf<<(8-used))
    reverse = {c:s for s,c in canonical.items()}
    out, n, prefix, escaped = bytearray(),0,0,False
    for i in range(total):
        n += 1
        prefix = (prefix<<1) | ((packed[i//8]>>(7-i%8))&1)
        sym = prefix if escaped and n==8 else reverse.get((prefix,n)) if not escaped else None
        if sym is not None:
            if sym != ESC or escaped:
                out.append(sym)
            escaped = sym == ESC
            prefix, n = 0, 0
    assert not escaped and not n and out == source
    assert total == wirebits(collections.Counter(source), lengths)[0]
    return total

def main():
    inputs = {}
    for folder in ("ma4106","ma4118"):
        for row in json.loads((ROOT/folder/"manifest.json").read_text()):
            data = (ROOT/folder/"data"/row["file"]).read_bytes()
            assert len(data)==row["count"] and hashlib.sha256(data).hexdigest()==row["sha256"], row["file"]
            key = row["family"],row["role"],row["step"]
            assert key not in inputs, key
            inputs[key] = (row,exponent(data,row["dtype"]))
    assert len(inputs)==36
    histories = sorted({(f,r) for f,r,_ in inputs})
    basesteps = {(f,r):min(i for ff,rr,i in inputs if (f,r)==(ff,rr)) for f,r in histories}
    training = {(f,r):collections.Counter(inputs[f,r,i][1]) for (f,r),i in basesteps.items()}
    family_counts = {f:sum((v for (ff,_),v in training.items() if f==ff),collections.Counter())
                     for f,_ in histories}
    role_tables = {k:table(v,True) for k,v in training.items()}
    family_tables = {f:table(v,True) for f,v in family_counts.items()}
    # Two-byte symbol plus one-byte length incl ESC; two-byte entry count.
    tablebytes = lambda t: 2+3*len(t)
    observations = []
    exact = 0
    for (f,r,s),(row,values) in sorted(inputs.items()):
        if s==basesteps[f,r]:
            continue
        width = 2 if row["dtype"]=="BF16" else 4
        other = {"olmo":"pythia","pythia":"olmo"}.get(f)
        borrowed = {"frozen_role":role_tables[f,r],"frozen_family":family_tables[f]}
        if other:
            borrowed["other_f32"] = family_tables[other]
        for w in WINDOWS:
            wire = dict.fromkeys(("raw","dynamic",*borrowed),0)
            misses = dict.fromkeys(borrowed,0)
            fallbacks = dict.fromkeys(("dynamic",*borrowed),0)
            opportunities = 0
            for offset in range(0,len(values),w//width):
                v=values[offset:offset+w//width]
                hist=collections.Counter(v)
                live=table(hist)
                raw=len(v)+1  # mode; same address table excluded in all arms
                wire["raw"]+=raw
                for name,lengths in {"dynamic":live,**borrowed}.items():
                    bits,unseen=wirebits(hist,lengths)
                    size=1+(bits+7)//8+(tablebytes(lengths) if name=="dynamic" else 0)
                    fallbacks[name]+=size>=raw
                    wire[name]+=min(raw,size)
                    if name in misses:
                        misses[name]+=unseen
                    if offset==0 and s==max(i for ff,rr,i in inputs if (ff,rr)==(f,r)):
                        assert roundtrip(v,lengths)==bits
                        exact+=1
                opportunities+=1
            observations.append(dict(family=f,role=r,step=s,width=w,raw_words=len(values),
                                     blocks=opportunities,wire=wire,misses=misses,fallbacks=fallbacks))
    assert exact==99, exact
    assert roundtrip(bytes([255,0,255,1,0]),table({0:9,1:4},True))==24
    meta=dict(role={f+"/"+r:tablebytes(t) for (f,r),t in role_tables.items()},
              family={f:tablebytes(t) for f,t in family_tables.items()},exact=exact+1,
              training={f+"/"+r:s for (f,r),s in basesteps.items()})
    result=dict(metadata=meta,observations=observations)
    print(json.dumps(result,indent=2))
    for f in sorted(family_tables):
        for w in WINDOWS:
            subset=[a for a in observations if (a["family"],a["width"])==(f,w)]
            assert len(subset)==9
            charged=dict(raw=0,dynamic=0,
                         frozen_role=sum(n for k,n in meta["role"].items() if k.startswith(f+"/")),
                         frozen_family=meta["family"][f])
            if f!="smol":
                charged["other_f32"]=meta["family"][{"olmo":"pythia","pythia":"olmo"}[f]]
            sums={n:sum(a["wire"][n] for a in subset)+charge for n,charge in charged.items()}
            print(f,w,sums,file=__import__("sys").stderr)
if __name__=="__main__":
    main()
