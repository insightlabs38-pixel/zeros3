"""ZeroS3 page codec/boundary model, stdlib only. No store changes."""
import functools,hashlib,hmac,json,random,sys,tarfile

TARGET=4096
LIMIT=65536
KEY_BUDGET=16*LIMIT
CT=b"application/octet-stream"
policies={"owner":(4096,15),"2k-mask15":(2048,15),"2k-mask7":(2048,7),
          "4k-mask7":(4096,7),"8k-mask15":(8192,15),"fixed-owner-average":None}

def uv(x):
    b=bytearray()
    while x>=128:
        b.append((x&127)|128)
        x>>=7
    b.append(x)
    return bytes(b)

@functools.lru_cache(maxsize=100000)
def obj(key,size,generation):
    h=hashlib.sha256(key+b'\0'+uv(generation)).digest()
    # Canonical compact UUID and ETag are fixed-width, same-size edits keep sizes exact.
    return b'\x01\x03'+h+uv(size)+b'\0'+h[:16]+h[16:]

@functools.lru_cache(maxsize=150000)
def anchor_byte(key,seed):
    return hmac.new(seed.to_bytes(32,'big'),key,hashlib.sha256).digest()[0]

class Page:
    def __init__(self,leaf):
        self.leaf=leaf
        self.body=bytearray()
        self.first=None
        self.last=b""
        self.count=0
        self.keybytes=0
        self.rows=0
        self.keys=[]
    def push(self,key,value,logical_rows):
        if self.first is None:self.first=key
        n=0
        while n<min(len(self.last),len(key)) and self.last[n]==key[n]:n+=1
        self.body.extend(uv(n)+uv(len(key)-n)+uv(len(value))+key[n:]+value)
        self.last=key
        self.count+=1
        self.keybytes+=len(key)
        self.rows+=logical_rows
        if self.leaf:self.keys.append(key)
    def emit(self,level,pages):
        dic=uv(1)+uv(len(CT))+CT if self.leaf and self.count else uv(0)
        header=b'ZMP1'+bytes([level])+b'\0'*3+uv(self.count)+dic
        encoded=header+self.body
        if len(encoded)>LIMIT:raise AssertionError('hard size limit exceeded')
        digest=hashlib.sha256(encoded).digest()
        pages[digest]=(len(encoded),tuple(self.keys),level,self.first,self.last)
        return self.first or b'',digest,self.rows

def tree(rows,seed,policy,rowcap=None):
    pages={}
    leaves=[]
    p=Page(True)
    for key,size,rev in rows:
        dictionary_bytes=len(CT)+10 if p.count else 0
        if p.count and (p.keybytes+len(key)>KEY_BUDGET or
                        len(p.body)+dictionary_bytes+len(key)+len(CT)+36+32+128>LIMIT):
            leaves.append(p.emit(0,pages))
            p=Page(True)
        p.push(key,obj(key,size,rev),1)
        if policy is None:
            cut=p.count>=rowcap
        else:
            target,mask=policy
            cut=(len(p.body)+len(CT)+10)>=target and anchor_byte(key,seed)&mask==0
        if cut:
            leaves.append(p.emit(0,pages))
            p=Page(True)
    if p.count or not leaves:leaves.append(p.emit(0,pages))
    level=0
    while len(leaves)>1:
        level+=1
        incoming,leaves=leaves,[]
        p=Page(False)
        for first,digest,n in incoming:
            if p.count>1 and (p.keybytes+len(first)>KEY_BUDGET or len(p.body)+len(first)+96>LIMIT):
                leaves.append(p.emit(level,pages))
                p=Page(False)
            p.push(first,digest+uv(n),n)
            if p.count>1 and len(p.body)>=TARGET and anchor_byte(first,seed)&15==0:
                leaves.append(p.emit(level,pages))
                p=Page(False)
        if p.count:leaves.append(p.emit(level,pages))
    assert leaves[0][2]==len(rows)
    return pages

def measure(before,after,changed):
    new=after.keys()-before.keys()
    leaves=[p for p in after.values() if p[2]==0]
    pairs={hash_:p for hash_,p in after.items() if p[2]==0}
    touched=sum(1 for p in before.values() if p[2]==0 and any(k in changed for k in p[1]))
    prior_leaves=sum(p[2]==0 for p in before.values())
    return {"old_leaves":prior_leaves,"new_leaves":len(leaves),"old_leaves_containing_edits":touched,
            "rewritten_leaf_pages":sum(d in new for d in pairs),"all_pages":len(after),"new_pages":len(new),
            "new_encoded_bytes":sum(after[d][0] for d in new),
            "new_aligned_bytes":sum(((after[d][0]+4095)//4096)*4096 for d in new),
            "new_aligned_plus_scan_bytes":sum(((after[d][0]+4095)//4096)*4096 for d in new)+sum(p[0] for p in after.values())}

for path in sys.argv[1:]:
    with tarfile.open(path) as t:
        files={x.name.split('/',1)[-1].encode():x.size for x in t if x.isfile()}
    base=sorted((k,z,0) for k,z in files.items())
    keys=[x[0] for x in base]
    for seed in [1,2]:
        rand=random.Random(783+seed)
        n=max(1,len(base)//100)
        scatter=set(rand.sample(keys,n))
        cluster=set(keys[len(keys)//3:len(keys)//3+n])
        scenarios={}
        for name,changed in [("scatter-overwrite",scatter),("cluster-overwrite",cluster)]:
            scenarios[name]=([(k,z,int(k in changed)) for k,z,_ in base],changed)
        scenarios["head-insert"]=(sorted(base+[(f"!incoming/{i:05}".encode(),4096,0) for i in range(n)]),set())
        scenarios["scatter-remove"]=([(k,z,v) for k,z,v in base if k not in scatter],scatter)
        owner=tree(base,seed,policies["owner"])
        width=round(len(base)/max(1,sum(p[2]==0 for p in owner.values())))
        for name,policy in policies.items():
            before=owner if name=="owner" else tree(base,seed,policy,width)
            for scene,(later,changed) in scenarios.items():
                after=tree(later,seed,policy,width)
                m=measure(before,after,changed)
                if scene.endswith("-overwrite") and (m["old_leaves"]!=m["new_leaves"] or
                                                     m["old_leaves_containing_edits"]!=m["rewritten_leaf_pages"]):
                    raise AssertionError("same-size edits drove boundary movement")
                print(json.dumps({"corpus":path.rsplit('/',1)[-1],"files":len(base),"seed":seed,
                                  "policy":name,"scenario":scene,**m}))
