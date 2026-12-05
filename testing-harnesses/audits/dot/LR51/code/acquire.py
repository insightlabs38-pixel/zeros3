#!/usr/bin/env python3
"""Pin local LR47 artifacts and fetch independent public tensor slices."""
from pathlib import Path
import hashlib,json,re,struct,subprocess,sys,csv
def read(url):
    return subprocess.check_output(["curl","-fsSL","-m","20",url])
def clipped(url, a, n, dest):
    hd=dest.with_suffix(".http")
    subprocess.run(["curl","-fsSL","--retry","1","-m","25","--max-filesize",str(n),"-D",str(hd),"--range",f"{a}-{a+n-1}",url+f"?download=true&slice={a}-{n}","-o",str(dest)],check=True)
    pat=rf'^content-range: bytes {a}-{a+n-1}/(\d+)\s*$'
    m=re.search(pat,hd.read_text(),re.I|re.M)
    if not m or dest.stat().st_size!=n: raise ValueError("range not honored")
    hd.unlink()
    return int(m[1])
def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()
old=Path(sys.argv[1]); current=Path(sys.argv[2]); dest=Path(sys.argv[3]); dest.mkdir(parents=True,exist_ok=True)
manifest=[]
def record(name, f, family, dtype, cohort, repo, rev, obj, at, total, digest=None):
    h=sha(f)
    if digest is not None and h!=digest:raise ValueError(f"bad SHA for {name}")
    p=dest/(name+".bin");p.write_bytes(f.read_bytes())
    manifest.append([name,family,dtype,cohort,repo,rev,obj,at,len(p.read_bytes()),total,h])
for k in ('oa','oc','oe','ra','rb','rd'):
    m=json.loads((old/(k+".json")).read_text())
    for sl in m['slices']:
        if sl['cohort'] not in ('fit','holdout') or sl['role'] not in ('embedding','attention','attention0','delta','mlp'):
            continue
        name=Path(sl['file']).stem
        record(name,old/sl['file'],m['family'],sl['dtype'],sl['cohort'],m['repo'],m['sha'],m['file'],sl['off'],sl['source_file_bytes'],sl['sha256'])
# Already fully downloaded authenticated public small-model artifacts.
for name,repo,rev,fn in [('tiny-gpt2','InftyAI/tiny-random-gpt2','13ad612','gpt2.safetensors'),('stories','ggml-org/tiny-llamas','def3e2dd70df35ecbf6403ea347de4c5977220c1','story.gguf')]:
    p=current/fn
    record(name,p,name,'FULL-ST' if name=='tiny-gpt2' else 'FULL-GG', 'control',repo,rev,'model.safetensors' if name=='tiny-gpt2' else 'stories260K.gguf',0,p.stat().st_size)
qprefix=current/'qwen.header'
if qprefix.is_file() and sha(qprefix)=="28b2136968798fdd915c64a63f7f1e0a418393447359fcd73a78aa5d67dddd47":
    record('qwen-gguf',qprefix,'qwen-gguf','PREFIX-GG','control','Qwen/Qwen2.5-0.5B-Instruct-GGUF','9217f5db79a29953eb74d5343926648285ec7e67','qwen2.5-0.5b-instruct-q4_k_m.gguf',0,491400032)
# Use one deterministic lower-magnitude and one large learned matrix family
# (independent from OLMo) without acquiring full weights.
for tag,repo in ([] if '--existing-only' in sys.argv else [('smol','HuggingFaceTB/SmolLM2-135M-Instruct'),('qwen','Qwen/Qwen3-0.6B'),('tinyllama','TinyLlama/TinyLlama-1.1B-Chat-v1.0')]):
    try:
        rev=json.loads(read(f"https://huggingface.co/api/models/{repo}"))['sha']
        url=f"https://huggingface.co/{repo}/resolve/{rev}/model.safetensors"
        prefix=dest/(tag+".header.tmp")
        total=clipped(url,0,262144,prefix)
        h=prefix.read_bytes()
        head=struct.unpack('<Q',h[:8])[0]
        if head+8>len(h):raise ValueError("header outside bound")
        tbl=json.loads(h[8:8+head])
        for suffix in ('self_attn.q_proj.weight','mlp.down_proj.weight','embed_tokens.weight'):
            keys=sorted(k for k,v in tbl.items() if k.endswith(suffix) and v["dtype"] in ("BF16","F16","F32"))
            if not keys:continue
            spec=tbl[keys[len(keys)//2]]
            s,e=spec["data_offsets"]
            piece=min(131072,(e-s)//2)//4*4
            later=max(piece,min(262144,e-s-piece))//4*4
            for cohort,a in [('fit',0),('holdout',later)]:
                ln=min(piece,e-s-a)//4*4
                if ln<16384: continue
                at=s+head+8+a
                name=f"{tag}-{suffix.split('.')[-2]}-{cohort}"
                part=dest/(name+".tmp")
                if clipped(url,at,ln,part)!=total: raise ValueError("total changed")
                record(name,part,tag,spec["dtype"],cohort,repo,rev,'model.safetensors',at,total)
                part.unlink()
        prefix.unlink()
    except (OSError,ValueError,KeyError,subprocess.CalledProcessError) as e:
        print(f"{tag} unavailable: {e}",file=sys.stderr)
with (dest/'manifest.tsv').open('w') as f:
    w=csv.writer(f,delimiter='\t',lineterminator='\n')
    w.writerow('name family dtype cohort repo rev object offset bytes object_bytes sha256'.split())
    w.writerows(manifest)
