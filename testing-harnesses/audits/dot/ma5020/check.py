"""Measure a fixed batch at the signed admin API, without starting a compiler."""
import argparse
from pathlib import Path
import statistics
import hashlib
import os
import platform
import tempfile
import json
import time

p=argparse.ArgumentParser()
p.add_argument("stock")
p.add_argument("candidate")
p.add_argument("stores")
o=p.parse_args()
o.stores=Path(o.stores)
receipt_dir=o.stores.parent/"raw"/"rounds"
receipt_dir.mkdir(exist_ok=True)
run_pin=os.environ["AUDIT_INPUT_KEY"]+";"+platform.python_version()+";"+Path("/proc/sys/kernel/random/boot_id").read_text().strip()
def encode(obj):
    return json.dumps(obj,sort_keys=True,separators=(",",":")).encode()
def key_bytes(pin,result):
    return hashlib.sha256(encode({"pin":pin,"round":result})).hexdigest()
def preserve(path,pin,result):
    item={"pin":pin,"round":result,"sha256":key_bytes(pin,result)}
    fd,tmp=tempfile.mkstemp(prefix=".passed-round.",dir=receipt_dir)
    try:
        with os.fdopen(fd,"wb") as f:
            f.write(encode(item)+b"\n");f.flush();os.fsync(f.fileno())
        os.link(tmp,path)
        d=os.open(receipt_dir,os.O_RDONLY|os.O_DIRECTORY)
        try:os.fsync(d)
        finally:os.close(d)
    finally:
        Path(tmp).unlink(missing_ok=True)
def already(path,pin):
    if not path.exists():return None
    assert path.is_file() and not path.is_symlink(),path
    x=json.loads(path.read_bytes())
    assert x["pin"]==pin and x["sha256"]==key_bytes(pin,x["round"]),path
    return x["round"]
# Keep protocol, fixture signing and CLI readiness identical to the accepted
# driver. Execute definitions only, not its earlier accepted run.
src=Path("ma5006/check.py").read_text()
cut='\nwith tempfile.TemporaryDirectory(dir=stores,prefix="cli-small-merge-") as temp:'
assert src.count(cut)==1
src=src.split(cut,1)[0]
def one(a,b):
    global src
    assert src.count(a)==1,a
    src=src.replace(a,b)
one("binary, stores = sys.argv[1:]","binary, stores = '', stores")
one("def serve(root,cap=None):","def serve(root,cap=None,stage=0):")
one("    with tempfile.TemporaryFile(dir=stores) as log:",
    '    if stage: cmd+=["-maintenance-max-stage-mib",str(stage)]\n    with tempfile.TemporaryFile(dir=stores) as log:')
one("            yield port","            yield port,p.pid")
g={"__name__":"signed_fixture","stores":o.stores}
exec(compile(src,"ma5006/check.py (reused definitions)","exec"),g)

def io_counters(pid):
    try:
        lines=Path(f"/proc/{pid}/io").read_text().splitlines()
    except (FileNotFoundError,PermissionError):
        return None
    keys={"rchar","wchar","syscr","syscw","read_bytes","write_bytes","cancelled_write_bytes"}
    out={}
    for line in lines:
        k,v=line.split(":",1)
        if k in keys:out[k]=int(v)
    assert out.keys()==keys
    return out


with g["tempfile"].TemporaryDirectory(dir=o.stores,prefix="ma5020-paired-") as t:
    root=Path(t)
    for shape in ("text-mixed","periodic-tail"):
        seed=root/shape
        bodies={}
        g["binary"]=o.stock
        for i in range(12):
            key=f"p{i:02d}"
            rng=g["random"].Random(57000+i)
            if shape=="text-mixed":
                words="append snapshot commit case strings struct manifest packs bytes true".split()
                data=(" ".join(rng.choices(words,k=6500))+f"\n{i}").encode()
            else:
                block=bytes(rng.randrange(128) for _ in range(2075))
                data=block*21+bytes(str(i),"ascii")+block[:i*7]
            with g["serve"](seed) as (port,_):
                if i==0:g["request"](port,"PUT","/b")
                g["request"](port,"PUT","/b/"+key,data)
            bodies[key]=data
            g["cli"](seed,"repack","-apply","-recompress","-max-source-packs","1","-json")
        seed_view=g["packs"](seed)
        assert len(seed_view[0])==12,seed_view
        def probe(binary,cap,stage,epoch_count,nick):
            dst=root/"trial"
            g["shutil"].copytree(seed,dst)
            try:
                g["binary"]=binary
                with g["serve"](dst,cap,stage) as (port,pid):
                    # Linux per-process scheduler clock, including Go's
                    # worker threads. Verify its advance independently at launch.
                    clock=(~pid<<3)|2
                    previous=0
                    pre_io=io_counters(pid)
                    cpu0=time.clock_gettime_ns(clock)
                    wall0=time.perf_counter_ns()
                    reports=[]
                    for _ in range(epoch_count):
                        previous,rep=g["turn"](port,previous)
                        reports.append(rep)
                    cpu=time.clock_gettime_ns(clock)-cpu0
                    wall=time.perf_counter_ns()-wall0
                    post_io=io_counters(pid)
                    measured_io=None if pre_io is None or post_io is None else {k:post_io[k]-pre_io[k] for k in pre_io}
                    assert cpu>0 and wall>0
                after=g["packs"](dst)
                assert reports[0].get("small_merged",0)==8,reports[0]
                if cap==1:assert after==seed_view
                else:assert len(after[0])<len(seed_view[0])
                with g["serve"](dst) as (port,_):
                    for key,v in bodies.items():assert g["request"](port,"GET","/b/"+key)==v,key
                g["cli"](dst,"verify","-deep","-json")
                return {"cpu_ns":cpu,"driver_span_ns":wall,"writer":sum(r.get("bytes_written",0) for r in reports),
                        "retired":sum(r.get("packs_retired",0) for r in reports),"pack_ids":after[0],"alloc":after[1],"arm":nick,"proc_io":measured_io}
            finally:g["shutil"].rmtree(dst)
        for cap,stage,rounds,n in ((1,0,5,18),(1,1,2,8),(8,0,2,1)):
            allrows=[]
            for rnd in range(rounds):
                proof_pin=hashlib.sha256(encode([run_pin,shape,cap,stage,rnd,n,seed_view])).hexdigest()
                receipt=receipt_dir/f"{proof_pin}.json"
                reused=already(receipt,proof_pin)
                if reused is not None:
                    print(json.dumps(reused,sort_keys=True),flush=True)
                    allrows.append(reused["rows"])
                    continue
                arms=[(o.stock,"A"),(o.candidate,"B"),(o.stock,"C")]
                if rnd%2:arms.reverse()
                rows={key:probe(binary,cap,stage,n,key) for binary,key in arms}
                assert rows["A"]["pack_ids"]==rows["B"]["pack_ids"]==rows["C"]["pack_ids"]
                assert rows["A"]["alloc"]==rows["B"]["alloc"]==rows["C"]["alloc"]
                assert rows["A"]["retired"]==rows["B"]["retired"]==rows["C"]["retired"]
                if stage or cap!=1:assert rows["A"]["writer"]==rows["B"]["writer"]==rows["C"]["writer"]
                record={"shape":shape,"cap":cap,"stage":stage,"round":rnd,"epochs":n,"rows":rows}
                preserve(receipt,proof_pin,record)
                print(json.dumps(record,sort_keys=True),flush=True)
                allrows.append(rows)
            summary={key:statistics.median(row[key]["cpu_ns"] for row in allrows) for key in ("A","B","C")}
            print(json.dumps({"shape":shape,"cap":cap,"stage":stage,"cpu_median_ns":summary,
                "candidate_faster_than_both":sum(r["B"]["cpu_ns"]<min(r["A"]["cpu_ns"],r["C"]["cpu_ns"]) for r in allrows),
                "rounds":rounds,"signed_verified":3*rounds*len(bodies)},sort_keys=True),flush=True)
        g["shutil"].rmtree(seed)
