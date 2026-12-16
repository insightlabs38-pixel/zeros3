"""Byte/pressure model with genuine input chunks, not a native cache benchmark."""
from collections import Counter
import hashlib, json, random, sqlite3, tempfile, zlib
from pathlib import Path

top=Path(__file__).resolve().parent.parent
def sha(raw): return hashlib.sha256(raw).digest()
def read(base,item,key="sha256",count="size"):
    p=base/item["file"]
    raw=p.read_bytes()
    assert len(raw)==item[count] and sha(raw).hex()==item[key],p
    return raw

def sqlite_body(tmp):
    p=tmp/"screen.db"
    with sqlite3.connect(p) as c:
        c.execute("PRAGMA page_size=4096")
        c.execute("PRAGMA journal_mode=delete")
        c.execute("CREATE TABLE event(id INTEGER PRIMARY KEY, amount INTEGER, data TEXT)")
        c.executemany("INSERT INTO event VALUES(?,?,?)",((i,i%12281,json.dumps(dict(host="city"+str(i%50),role="maint",row=i,labels=["warm","sys"],body="read checkpoint immutable "*10))) for i in range(28000)))
    with sqlite3.connect(p) as c:
        assert c.execute("PRAGMA integrity_check").fetchall()==[("ok",)]
    return p.read_bytes()

def chunks(raw):
    return (raw[i:i+32768] for i in range(0,len(raw),32768))

def fixture(tmp):
    m=json.loads((top/"ma4196/manifest.json").read_text())
    p=json.loads((top/"ma4204/manifest.json").read_text())
    groups={"sqlite":[sqlite_body(tmp)]}
    for family in ("pythia","olmo"):
        groups[family]=[read(top/"ma4196/data",x,count="count") for x in m if x["family"]==family]
    groups["parquet"]=[read(top/"ma4204/data",x) for x in p]
    sizes,ids={},{}
    for name, objects in groups.items():
        seq=[]
        for obj in objects:
            for part in chunks(obj):
                k=sha(part)
                if k not in sizes:
                    c=zlib.compress(part,1)
                    assert zlib.decompress(c)==part
                    sizes[k]=(len(part),len(c))
                seq.append(k)
        ids[name]=list(dict.fromkeys(seq))
    return sizes,ids

class Clock:
    def __init__(self, budget):
        self.budget=budget
        self.total=self.hand=0
        self.ring=[]
        self.items={}
    def get(self,k):
        if k in self.items:
            self.items[k][3]=True
            return self.items[k]
    def remove(self,k):
        v=self.items.pop(k)
        self.total-=v[1]
        index=v[0]
        last=self.ring.pop()
        if index < len(self.ring):
            self.ring[index]=last
            self.items[last][0]=index
    def put(self,k,length,compressed):
        if length>self.budget:return False
        if k in self.items:self.remove(k)
        while self.total+length>self.budget:
            if self.hand>=len(self.ring):self.hand=0
            item=self.ring[self.hand]
            if self.items[item][3]:
                self.items[item][3]=False
                self.hand+=1
            else:self.remove(item)
        self.items[k]=[len(self.ring),length,compressed,False]
        self.ring.append(k)
        self.total+=length
        assert self.total<=self.budget
        return True

def simulate(seq,sizes,budget,mode):
    c=[Clock(budget//16) for _ in range(16)]
    door=[{} for _ in c]
    x=Counter()
    for k in seq:
        j=k[0]&15
        sh=c[j]
        raw,z=sizes[k]
        # Model potential reuse of already stored compressed bytes. No compression cost taken.
        # 4 bytes length/form overhead; both arms charge the same 128-byte entry overhead.
        use=mode!="raw" and (z+4)*2<=raw
        old=sh.get(k)
        if old is not None:
            x["hits"]+=1
            if old[2]:
                x["decompress_in"]+=z
                x["decompress_out"]+=raw
                if mode=="promote":
                    sh.put(k,raw+128,False)
            continue
        x["misses"]+=1
        x["lower_stored"]+=min(z,raw)
        x["lower_decoded"]+=raw
        fp=int.from_bytes(k[8:16],"little")|1
        slot=(fp>>5)%64
        if door[j].get(slot)!=fp:
            door[j][slot]=fp
        elif sh.put(k,(z+4 if use else raw)+128,use):
            x["admitted"]+=1
    x["resident"]=sum(sh.total for sh in c)
    x["compressed_resident"]=sum(v[2] for sh in c for v in sh.items.values())
    return dict(x)

def workload(ids,style):
    rng=random.Random(520421)
    keys=ids.copy();rng.shuffle(keys)
    hot=keys[:96]
    if style=="hot":
        return hot*18
    if style=="scan-mix":
        rest=keys[96:]
        waves=[rest[i:i+128] for i in range(0,len(rest),128)]
        return [k for w in waves for k in (hot+w+hot)] + hot*6
    if style=="mid":
        mid=keys[:480]
        return [k for _ in range(10) for k in rng.sample(mid,len(mid))]
    raise ValueError(style)

def main():
    with tempfile.TemporaryDirectory(prefix="lr1014-") as tmp:
        sizes,ids=fixture(Path(tmp))
    for name,k in sorted(ids.items()):
        eligible=[x for x in k if (sizes[x][1]+4)*2<=sizes[x][0]]
        print(json.dumps({"corpus":name,"keys":len(k),"at_least_2x":len(eligible),
                          "raw_payload":sum(sizes[x][0] for x in k),
                          "eligible_payload":sum(sizes[x][0] for x in eligible),
                          "zlib":zlib.ZLIB_RUNTIME_VERSION}))
    ids["mixed"]=list(dict.fromkeys(k for a in ids.values() for k in a))
    for name in ("mixed","sqlite","parquet","pythia","olmo"):
        for shape in ("hot","scan-mix","mid"):
            seq=workload(ids[name],shape)
            for cap in (2,4,8,16,32):
                for m in ("raw","compressed","promote"):
                    counters=simulate(seq,sizes,cap<<20,m)
                    assert counters.get("hits",0)+counters["misses"]==len(seq)
                    print(json.dumps({"corpus":name,"shape":shape,"budget_mib":cap,"mode":m,**counters}))
if __name__=="__main__":main()
