"""Model space and GC debt with exact LR783 digest rows; no on-disk change."""
from collections import deque
from dataclasses import dataclass,field
import importlib.util,json,random,sys,tarfile

args=sys.argv[:]
sys.argv=[args[0]]
spec=importlib.util.spec_from_file_location("lr783",args[1])
pages=importlib.util.module_from_spec(spec);spec.loader.exec_module(pages)
sys.argv=args

def aligned(n):return (n+4095)//4096*4096
PACK_META=64
RECORD_META=64

@dataclass
class Model:
    name:str
    cap:int
    compact:float=0
    packs:list=field(default_factory=list)
    allocated_writes:int=0
    reclaimed:int=0
    peak:int=0
    peak_with_staging_upper:int=0
    rewrites:int=0
    def size(self, pack):
        if self.cap==0:return aligned(next(iter(pack.values())))
        return aligned(PACK_META+sum(n+RECORD_META for n in pack.values()))
    def write(self, records, rewrite=False):
        for p in records:
            if rewrite:self.rewrites+=self.size(p)
            self.allocated_writes+=self.size(p)
            self.packs.append(p)
    def latest(self,state):
        present={k for p in self.packs for k in p}
        self.write(self.bin((k,v) for k,v in state.items() if k not in present))
    def bin(self,records):
        group={};n=PACK_META
        for k,z in records:
            if self.cap==0:
                yield {k:z};continue
            if group and n+z+RECORD_META>self.cap:
                yield group;group={};n=PACK_META
            group[k]=z;n+=z+RECORD_META
        if group:yield group
    def clean(self,live):
        remake=[];fresh=[]
        before=sum(self.size(p) for p in self.packs)
        self.peak=max(self.peak,before)
        for p in self.packs:
            survivors={k:v for k,v in p.items() if k in live}
            if not survivors:
                self.reclaimed+=self.size(p);continue
            if self.compact and len(survivors)!=len(p) and sum(survivors.values())<=self.compact*sum(p.values()):
                self.reclaimed+=self.size(p);remake.extend(survivors.items());continue
            fresh.append(p)
        self.packs=fresh
        staged=list(self.bin(remake))
        self.peak_with_staging_upper=max(self.peak_with_staging_upper,before+sum(self.size(p) for p in staged))
        self.write(staged,True)
        if not live<={k for p in self.packs for k in p}:raise AssertionError("lost reachable page")
    def result(self,live):
        stored=sum(self.size(p) for p in self.packs)
        dead=sum(v for p in self.packs for k,v in p.items() if k not in live)
        return {"policy":self.name,"stored_bytes":stored,"write_bytes":self.allocated_writes,
                "rewrite_bytes":self.rewrites,"peak_before_gc_bytes":self.peak,
                "peak_staging_upper_bytes":self.peak_with_staging_upper,"dead_encoded_bytes":dead,"containers":len(self.packs)}

for path in args[2:]:
    with tarfile.open(path) as t:
        base=sorted({x.name.split('/',1)[-1].encode():x.size for x in t if x.isfile()}.items())
    for shape in ["scatter","cluster"]:
      for leaf in ["owner","2k-mask7"]:
        hist=deque(maxlen=3);revs=[0]*len(base);rand=random.Random(784)
        models=[Model("loose",0)]
        for pack in [32<<10,128<<10,1<<20]:
            base_label=f"{pack>>10}k"
            for pct in [0,10,25,50,75]:
                label="sealed" if pct==0 else f"compact{pct}"
                models.append(Model(f"{base_label}-{label}",pack,pct/100))
        for batch in range(12):
            if batch:
                n=max(1,len(base)//100)
                start=rand.randrange(0,len(base)-n+1)
                changed=rand.sample(range(len(base)),n) if shape=="scatter" else range(start,start+n)
                for i in changed:revs[i]+=1
            state={k:info[0] for k,info in pages.tree([(k,s,revs[i]) for i,(k,s) in enumerate(base)],1,pages.policies[leaf]).items()}
            hist.append(set(state))
            live=set.union(*hist)
            for m in models:
                m.latest(state);m.clean(live)
        for m in models:
            print(json.dumps({"corpus":path.rsplit('/',1)[-1],"versions":12,"retained":3,"change_shape":shape,
                              "leaf_policy":leaf,**m.result(live)}))
