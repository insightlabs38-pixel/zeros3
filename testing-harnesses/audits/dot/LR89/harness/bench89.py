#!/usr/bin/env python3
"""Train one bounded recipe configuration, freeze, then read the holdout."""
from collections import defaultdict
from hashlib import sha256
from pathlib import Path
from statistics import mean
import argparse,json,random,subprocess,zlib
from recipes89 import CAP,decode,deflate,encode

DEV=("OpenStack","Linux","Hadoop")
HOLD=("HDFS","Apache","OpenSSH") # BGL is documented fallback if unavailable
CONFIGS=tuple((m,f) for m in ("bcd","delta","adaptive") for f in (3,6))
RECORD,PACK=96,80 # actual ZeroS3 pack-v1 44-byte record + 52-byte index; header+footer
LEVEL=6
ALIGN=4096

def frames(b):
    for i in range(0,len(b),CAP): yield b[i:i+CAP]

def rounded(n):return (n+ALIGN-1)//ALIGN*ALIGN

def data(root,phase,source):
    names=DEV if phase=="dev" else HOLD
    for n in names:
        file=root/f"{n}_2k.log"
        if n=="OpenSSH" and not file.is_file():
            n="BGL-fallback";file=root/"BGL_2k.log"
        dt=file.read_bytes()
        if not dt or len(dt)>4<<20:raise ValueError(f"unexpected fixture length {n}: {len(dt)}")
        yield n,dt
    if phase!="dev":
        rng=random.Random(10329)
        yield "control-entropy",rng.randbytes(2*CAP+1543)
        yield "control-engine-source",source.read_bytes()[:8*CAP]

def zbyte(b):
    out=subprocess.run(["zstd","-6","-q","--no-check","-c"],input=b,capture_output=True,check=True).stdout
    reconstructed=subprocess.run(["zstd","-q","-d","-c"],input=out,capture_output=True,check=True).stdout
    if reconstructed!=b:raise AssertionError("reference zstd frame")
    return len(out)

def rows_for(n,dt,configs):
    framed=list(frames(dt))
    inc=[min(len(b),len(deflate(b,LEVEL))) for b in framed]
    zsix=[min(a,zbyte(b)) for a,b in zip(inc,framed)]
    stock=PACK+RECORD*len(framed)+sum(inc)
    strong=PACK+RECORD*len(framed)+sum(zsix)
    recs=[]
    for mode,k in configs:
        use=0; sizes=[]; pure=[]; descriptor=[]; beststrong=[]; stronger_count=0
        for i,b in enumerate(framed):
            coded=encode(b,mode,k)
            carrier=deflate(coded,LEVEL)
            got=decode(zlib.decompress(carrier,-15))
            if got!=b:raise AssertionError((n,mode,k,i))
            candidate=min(len(coded),len(carrier))+1 # inner encapsulation tag
            pure.append(candidate)
            descriptor.append(len(coded))
            if candidate<inc[i]:
                sizes.append(candidate);use+=1
            else:sizes.append(inc[i])
            best_z=min(zbyte(coded)+1,candidate)
            beststrong.append(min(best_z,zsix[i]))
            stronger_count+=best_z<zsix[i]
        all_recipe=PACK+RECORD*len(framed)+sum(pure)
        best=PACK+RECORD*len(framed)+sum(sizes)
        reconstructed_strong=PACK+RECORD*len(framed)+sum(beststrong)
        recs.append(dict(family=n,content_sha256=sha256(dt).hexdigest(),raw=len(dt),frames=len(framed),
                         baseline=stock,strong_baseline=strong,strong_guarded=reconstructed_strong,
                         baseline_aligned=rounded(stock),strong_ratio=reconstructed_strong/strong,stronger_frames=stronger_count,
                         mode=mode,minfreq=k,selected_frames=use,recipe_only=all_recipe,guarded=best,guarded_aligned=rounded(best),ratio=best/stock,
                         declared_recipe_bytes=sum(descriptor),whole_deflate=len(deflate(dt,LEVEL))))
    return recs

def main():
    p=argparse.ArgumentParser()
    p.add_argument("phase",choices=("dev","hold"))
    p.add_argument("--input",type=Path,required=True);p.add_argument("--freeze",type=Path,required=True)
    p.add_argument("--source",type=Path);p.add_argument("--out",type=Path,required=True)
    args=p.parse_args()
    if args.phase=="dev" and args.freeze.exists():raise ValueError("freeze already exists")
    if args.phase=="dev": options=CONFIGS
    else:
        saved=json.loads(args.freeze.read_text())
        mode,k=tuple(saved["config"])
        options=((mode,k),)
    acc=[]
    for n,b in data(args.input,args.phase,args.source):
        acc.extend(rows_for(n,b,options))
    args.out.write_text("".join(json.dumps(x,sort_keys=True)+"\n" for x in acc))
    if args.phase=="dev":
        ratios=defaultdict(list)
        for x in acc:ratios[x["mode"],x["minfreq"]].append(x["strong_ratio"])
        choose=min(ratios,key=lambda x:(mean(ratios[x]),x))
        result=dict(config=choose,mean_development_ratio=mean(ratios[choose]),development_families=DEV,
                    heldout_families=HOLD,control_rule="compare bytes including frame overhead; one frozen config; per-frame guarded fallback",
                    development_receipts_sha256=sha256(args.out.read_bytes()).hexdigest())
        args.freeze.write_text(json.dumps(result,sort_keys=True,indent=2)+"\n")
        print(json.dumps(result,sort_keys=True))
    else:
        for x in acc:
            print(x["family"],x["selected_frames"],x["frames"],x["baseline"],x["guarded"],round(x["ratio"],4),x["strong_baseline"],x["strong_guarded"],round(x["strong_ratio"],4),sep="\t")
if __name__=="__main__":
    main()
