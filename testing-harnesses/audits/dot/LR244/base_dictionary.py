#!/usr/bin/env python3
"""A charged older-release anchor screen over exact plaintext frame reads.
No format, network I/O, shared store, or production option is implemented.
"""
import json, hashlib, random, statistics, sys
from pathlib import Path
from native_zstd import compress, expand, cc, dd, cfree, dfree, ver, p95

K=1024
def run(f, directory):
    old=(directory/(f+"-old.tar")).read_bytes()
    new=(directory/(f+"-new.tar")).read_bytes()
    full=len(compress(new))
    # Cost the pinned prior input on its own native 64KiB frames. Producer
    # build and prior content both immutable; it is not free after expiry.
    bw=64*K
    old_frames=[old[i:i+bw]for i in range(0,len(old),bw)]
    old_encoded=[compress(w)for w in old_frames]
    rng=random.Random(244)
    requests=[rng.randrange(len(new)-4*K+1)for _ in range(512)]
    for w in [4*K,16*K,64*K,256*K]:
        plain=[new[i:i+w]for i in range(0,len(new),w)]
        stock=[compress(x)for x in plain]
        for strategy in ["none","previous-template","relative-base-16k"]:
            frames,dictionaries,refs=[],[],[]
            for i,data in enumerate(plain):
                if strategy=="none":
                    a,b=0,0
                elif strategy=="previous-template":
                    # Raw retained dictionary, fixed at the old second 16KiB.
                    a,b=16*K,32*K
                else:
                    # Deterministic, closed-holdout choice; selection never
                    # looks at new-frame similarity. Both offsets map using
                    # relative archive progression to handle gross growth.
                    a=max(0,min(len(old)-16*K, (i*w*len(old)//len(new))//K*K))
                    b=min(len(old),a+16*K)
                option,ident=old[a:b],(a,b)
                out=stock[i]
                if option:
                    z=compress(data,option)
                    # One-byte flag per entry charged below, even for stock
                    # fallbacks; half ties keep the independent frame.
                    if len(z)<len(out):
                        out=z
                    else:
                        ident,option=(0,0),b""
                frames.append(out); dictionaries.append(option);refs.append(ident)
                assert expand(out,len(data),option)==data, (f,w,strategy,i)
            cache,light=[],[]
            required=set()
            for a,b in refs:
                if b>a:
                    required.update(range(a//bw, (b-1)//bw+1))
            stored=sum(map(len,frames))+len(frames)*(8+(strategy!="none"))+17
            if strategy=="previous-template" and required:
                stored+=16*K
            keep=sum(len(old_encoded[j])+8 for j in required) if strategy=="relative-base-16k" else 0
            for i in requests:
                lo,hi=i//w,(i+4*K-1)//w
                data=b"".join(expand(frames[j],len(plain[j]),dictionaries[j])for j in range(lo,hi+1))
                assert data[i-lo*w:i-lo*w+4*K]==new[i:i+4*K]
                bytes_needed=sum(len(frames[j])+(8+(strategy!="none")) for j in range(lo,hi+1))
                consumers=set()
                used=[(a,b)for a,b in refs[lo:hi+1]if b>a]
                for a,b in used:
                    consumers.update(range(a//bw,(b-1)//bw+1))
                if strategy=="previous-template" and used:
                    extra=16*K
                else:
                    extra=sum(len(old_encoded[j])+8 for j in consumers)
                cache.append(bytes_needed)
                light.append(bytes_needed+extra)
            print(json.dumps(dict(
                  family=f,width=w,strategy=strategy,lib=ver().decode(),old_sha=hashlib.sha256(old).hexdigest(),
                  new_sha=hashlib.sha256(new).hexdigest(),full_B=full,storage_B=stored,
                  retain_base_frames_B=keep,dict_frames=sum(bool(x)for x in dictionaries),
                  mean_warm_B=statistics.mean(cache),mean_cold_B=statistics.mean(light),
                  p95_warm_B=p95(cache),p95_cold_B=p95(light),exact=len(requests)),sort_keys=True))

try:
 for f in ["lua","nginx","zlib","curl"]:
  run(f,Path(sys.argv[1]))
finally:
 cfree(cc);dfree(dd)
