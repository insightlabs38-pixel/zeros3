"""Model the reads for retaining immutable page packs. Does not modify a store."""
import collections,importlib.util,json,random,sys,tarfile
from pathlib import Path

args=sys.argv[:]
sys.argv=[args[0],args[1]]
spec=importlib.util.spec_from_file_location("page_pack_retention",args[2])
pp=importlib.util.module_from_spec(spec)
sys.modules[spec.name]=pp
spec.loader.exec_module(pp)
sys.argv=args

def remote_read_shape(model,needed):
    result={"encoded_needed":0,"files":0,"exact_spans":0,"bridged4k_spans":0,"bridged16k_spans":0,
            "full_bytes":0,"exact_bytes":0,"bridged4k_bytes":0,"bridged16k_bytes":0}
    used=set()
    for pack in model.packs:
        off=pp.PACK_META if model.cap else 0
        keys=[]
        for key,size in pack.items():
            overhead=pp.RECORD_META if model.cap else 0
            if key in needed:
                if key in used:raise AssertionError("model duplicated a live page")
                keys.append((off,off+overhead+size))
                used.add(key);result["encoded_needed"]+=size
            off+=size+overhead
        if not keys:continue
        result["files"]+=1;result["full_bytes"]+=off
        for g,label in [(0,"exact"),(4096,"bridged4k"),(16384,"bridged16k")]:
            merged=[]
            for a,b in keys:
                if merged and a-merged[-1][1]<=g:merged[-1][1]=b
                else:merged.append([a,b])
            result[label+"_spans"]+=len(merged);result[label+"_bytes"]+=sum(b-a for a,b in merged)
    if used!=needed:raise AssertionError("not all required pages covered")
    return result

for path in args[3:]:
    with tarfile.open(path) as t:
        base=sorted({x.name.split('/',1)[-1].encode():x.size for x in t if x.isfile()}.items())
    for shape in ["scatter","cluster"]:
      for leaf in ["owner","2k-mask7"]:
        hist=collections.deque(maxlen=3);revs=[0]*len(base);rand=random.Random(784)
        models=[pp.Model("loose",0),pp.Model("32k-compact25",32<<10,.25),
                pp.Model("128k-compact25",128<<10,.25),pp.Model("1m-compact25",1<<20,.25)]
        for batch in range(12):
            if batch:
                n=max(1,len(base)//100)
                start=rand.randrange(0,len(base)-n+1)
                changed=rand.sample(range(len(base)),n) if shape=="scatter" else range(start,start+n)
                for i in changed:revs[i]+=1
            state={k:info[0] for k,info in pp.pages.tree([(k,s,revs[i]) for i,(k,s) in enumerate(base)],1,pp.pages.policies[leaf]).items()}
            hist.append(set(state));live=set.union(*hist)
            for m in models:m.latest(state);m.clean(live)
        for m in models:
            for scan,needed in [("oldest",hist[0]),("latest",hist[-1]),("union",live)]:
                print(json.dumps({"corpus":Path(path).name,"shape":shape,"leaf":leaf,"scan":scan,
                                  "pack":m.name,**remote_read_shape(m,needed)}))
