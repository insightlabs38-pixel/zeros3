from dataclasses import dataclass
from datetime import datetime,timedelta,timezone
import hashlib,random,csv,sys
@dataclass(frozen=True)
class Expect:
    key:str;version:str;size:int;digest:bytes
@dataclass(frozen=True)
class Report:
    key:str;version:str;size:int;digest:bytes;alg:str;kind:str;success:bool;job:str;observed:datetime
def corroborates(expected,records,job,now,max_age):
    wanted={(x.key,x.version):x for x in expected}
    if len(wanted)!=len(expected) or any(not v for _,v in wanted):return False
    seen=set()
    for x in records:
        k=x.key,x.version;e=wanted.get(k)
        if e is None or k in seen or not x.success or x.job!=job or x.alg!="SHA256" or x.kind!="FULL_OBJECT":return False
        if not x.version or x.size!=e.size or x.digest!=e.digest or x.observed.tzinfo is None or not now-max_age<=x.observed<=now:return False
        seen.add(k)
    return seen==wanted.keys()
def digest(b):return hashlib.sha256(b).digest()
if __name__=="__main__":
    rng=random.Random(803);b=rng.randbytes(2<<20)
    full=digest(b)
    composite=lambda w:digest(b"".join(digest(b[i:i+w]) for i in range(0,len(b),w)))
    assert full!=composite(1<<20) and full!=composite(512<<10) and composite(1<<20)!=composite(512<<10)
    now=datetime(2026,12,24,10,tzinfo=timezone.utc);e=Expect("local", "version-1",len(b),full);r=Report(e.key,e.version,e.size,e.digest,"SHA256","FULL_OBJECT",True,"expected-job",now)
    from dataclasses import replace
    assert corroborates([e],[r],"expected-job",now,timedelta(hours=1))
    for q in (replace(r,version="version-2"),replace(r,size=e.size+1),replace(r,digest=composite(1<<20)),replace(r,kind="COMPOSITE"),replace(r,alg="CRC64"),replace(r,success=False),replace(r,job="old-job"),replace(r,observed=now-timedelta(hours=2)),replace(r,observed=now+timedelta(seconds=1)),replace(r,observed=now.replace(tzinfo=None))):
        assert not corroborates([e],[q],"expected-job",now,timedelta(hours=1))
    for q in ([],[r,r],[r,replace(r,key="other")]):assert not corroborates([e],q,"expected-job",now,timedelta(hours=1))
    print("Full SHA-256 and two part geometries differ; complete provider-corroboration controls pass. No independent-payload verification claim.",file=sys.stderr)
    w=csv.writer(sys.stdout);w.writerow(["GiB","avg_object_MiB","objects","batch_example_usd","hypothetical_read_per_GiB","read_example_usd","batch_minus_read"])
    for B in (1,10,100,1024,10240):
        for avg in (1,8,64):
            n=(B*1024+avg-1)//avg
            job=.25+n/1e6+B*.004
            for rate in (0,.01,.09):
                read=n*.0004/1000+B*rate
                w.writerow((B,avg,n,round(job,6),rate,round(read,6),round(job-read,6)))
