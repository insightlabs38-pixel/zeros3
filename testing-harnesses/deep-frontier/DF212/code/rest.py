from lib import *
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc, datetime as dt, threading, random
from pyiceberg.catalog.rest import RestCatalog
from pyiceberg.exceptions import CommitFailedException, TableAlreadyExistsError, NoSuchTableError
from pyiceberg.partitioning import PartitionSpec, PartitionField
from pyiceberg.transforms import DayTransform
from pyiceberg.expressions import EqualTo, LessThan
s=Srv(9324,"rest"); s.fs.mkdir("wh")
def cat(): return RestCatalog("z",uri=s.ep+"/_zeros3/v1/iceberg",warehouse="wh",**{"rest.sigv4-enabled":"true","rest.signing-name":"s3","rest.signing-region":"us-east-1","client.access-key-id":A,"client.secret-access-key":K},**s.props)
c=cat(); c.create_namespace("n")
d=pq.read_table("data/green_2024-01.parquet",columns=["VendorID","lpep_pickup_datetime","PULocationID","trip_distance"]).cast(pa.schema([("VendorID",pa.int64()),("lpep_pickup_datetime",pa.timestamp("us")),("PULocationID",pa.int64()),("trip_distance",pa.float64())])); day=pc.cast(d["lpep_pickup_datetime"],pa.date32())
P=lambda i:d.filter(pc.equal(day,dt.date(2024,1,i)))
t=c.create_table("n.t",schema=d.schema); 
with t.update_spec() as u: u.add_field("lpep_pickup_datetime",DayTransform(),"d")
try: c.create_table("n.t",schema=d.schema); assert 0
except TableAlreadyExistsError as e: print("twice:",type(e).__name__)
t.append(pa.concat_tables([P(1),P(2)])); t.append(P(3)); n=sum(len(P(i)) for i in (1,2,3))
def rows(): return c.load_table("n.t").scan().to_arrow()
assert len(rows())==n; T=s.z("table","list"); T=T["table"] if isinstance(T,dict) else T[0]["table"]; f=s.z("table","files",T); print("native",f["plan"],f["files"][0]["path"]); assert f["plan"]["records"]==n
print("staging left:",s.fs.find("wh"))
t.delete(EqualTo("VendorID",1)); m=len(rows()); assert m==pc.sum(pc.not_equal(pa.concat_tables([P(1),P(2),P(3)])["VendorID"],1)).as_py(); print("after delete",m)
t.overwrite(P(2),overwrite_filter=(LessThan("lpep_pickup_datetime","2024-01-02T00:00:00"))); print("overwritten",len(rows()))
with t.update_schema() as u: u.add_column("note",__import__("pyiceberg.types",fromlist=["StringType"]).StringType()); u.rename_column("PULocationID","pickup")
t=c.load_table("n.t"); x=P(4).rename_columns(["VendorID","lpep_pickup_datetime","pickup","trip_distance"]).append_column("note",pa.array(["x"]*len(P(4)))); t.append(x); r=rows(); print("evolved",r.schema.names,len(r))
# a stale writer: refused, refreshed, repeated
a,b=cat().load_table("n.t"),cat().load_table("n.t"); a.append(x)
try: b.append(x); print("stale append: taken after retry or without conflict")
except CommitFailedException as e: print("stale writer refused:",str(e)[:140])
before=len(rows()); ok=[0]; L=threading.Lock()
def w(k):
    for _ in range(4):
        for tr in range(60):
            try: cat().load_table("n.t").append(x); L.acquire(); ok[0]+=1; L.release(); break
            except CommitFailedException: time.sleep(random.random()*0.05)
        else: print("gave up")
th=[threading.Thread(target=w,args=(k,)) for k in range(4)]; t0=time.time(); [y.start() for y in th]; [y.join() for y in th]; assert ok[0]==16 and len(rows())==before+16*len(x),(ok,len(rows())); print("4 writers, 16 appends, s:",round(time.time()-t0,2))
t=c.load_table("n.t")
with t.manage_snapshots() as ms: ms.create_tag(c.load_table("n.t").current_snapshot().snapshot_id,"v1")
ck=s.z("table","check","-deep",T); print(ck); assert not ck.get("problems") and not ck.get("unused")
# DuckDB through the same catalog
q=s.duck()
try:
    q.execute(f"ATTACH 'wh' AS z (TYPE iceberg, ENDPOINT '{s.ep}/_zeros3/v1/iceberg', AUTHORIZATION_TYPE 'sigv4', ENDPOINT_TYPE 'none')" if False else f"ATTACH 'wh' AS z (TYPE iceberg, ENDPOINT '{s.ep}/_zeros3/v1/iceberg', AUTHORIZATION_TYPE 'none')")
    print("duckdb reads",q.execute("select count(*) from z.n.t").fetchall())
except Exception as e: print("duckdb:",str(e)[:400])
print(open(s.store+".log").read()[-600:])
c.drop_table("n.t")
try: c.load_table("n.t"); assert 0
except NoSuchTableError: print("dropped; still a table:",s.z("table","show",T)["records"])
