"""Actual pristine CLI and signed loopback only; no external endpoint."""
from contextlib import closing, contextmanager
from datetime import datetime, timezone
from pathlib import Path
import hashlib, hmac, http.client, json, random, shutil, signal, socket
import subprocess, sys, tempfile, time

binary, stores = sys.argv[1:]
stores=Path(stores)
access,secret,region="MA5006LOOPBACK","MA5006LocalFixtureSecret0123456789","us-east-1"
admin="/_zeros3/v1/maintenance"

def request(port,method,path,body=b"",want=200):
    host=f"127.0.0.1:{port}"
    now=datetime.now(timezone.utc)
    stamp,day=now.strftime("%Y%m%dT%H%M%SZ"),now.strftime("%Y%m%d")
    payload=hashlib.sha256(body).hexdigest()
    hdr={"host":host,"x-amz-content-sha256":payload,"x-amz-date":stamp}
    signed=";".join(sorted(hdr))
    canonical="\n".join([method,path,"","".join(f"{k}:{hdr[k]}\n" for k in sorted(hdr)),signed,payload])
    scope=f"{day}/{region}/s3/aws4_request"
    msg="\n".join(["AWS4-HMAC-SHA256",stamp,scope,hashlib.sha256(canonical.encode()).hexdigest()])
    mac=lambda k,x:hmac.new(k,x.encode(),hashlib.sha256).digest()
    key=mac(mac(mac(mac(("AWS4"+secret).encode(),day),region),"s3"),"aws4_request")
    hdr["authorization"]=f"AWS4-HMAC-SHA256 Credential={access}/{scope}, SignedHeaders={signed}, Signature={mac(key,msg).hex()}"
    with closing(http.client.HTTPConnection("127.0.0.1",port,timeout=3)) as conn:
        conn.request(method,path,body=body,headers=hdr)
        response=conn.getresponse(); data=response.read()
        assert response.status==want,(method,path,response.status,data[:300])
        return data

@contextmanager
def serve(root,cap=None):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1",0));port=sock.getsockname()[1]
    cmd=[binary,"serve","-store",str(root),"-addr",f"127.0.0.1:{port}","-access-key",access,"-secret-key",secret,"-region",region]
    if cap is not None:
        cmd+=["-maintenance","all","-maintenance-interval","0","-maintenance-max-source-packs",str(cap),"-maintenance-keep-versions","0"]
    with tempfile.TemporaryFile(dir=stores) as log:
        p=subprocess.Popen(cmd,stdout=subprocess.DEVNULL,stderr=log)
        try:
            until=time.monotonic()+10
            while True:
                try:
                    request(port,"GET","/")
                    break
                except OSError:
                    if p.poll() is not None or time.monotonic()>=until:
                        log.seek(0)
                        raise RuntimeError(("serve did not start",p.returncode,log.read().decode(errors="replace")))
                    time.sleep(.02)
            yield port
            p.send_signal(signal.SIGTERM)
            assert p.wait(timeout=10)==0
        finally:
            if p.poll() is None:
                p.kill();p.wait()

def cli(root,*flags):
    cmd=[binary,flags[0],"-store",str(root),*flags[1:]]
    p=subprocess.run(cmd,capture_output=True,timeout=25)
    assert p.returncode==0,(flags,p.stdout[:600],p.stderr[:600])
    return p.stdout

def packs(root):
    files=sorted((root/"packs").glob("*.pack"))
    return [p.name for p in files],sum(p.stat().st_blocks*512 for p in files)

def turn(port,previous):
    request(port,"POST",admin,want=202)
    deadline=time.monotonic()+8
    while time.monotonic()<deadline:
        status=json.loads(request(port,"GET",admin))
        if status["passes"]>previous and not status["running"]:
            rep=status["last"]
            assert not rep.get("error"),rep
            return status["passes"],rep
        time.sleep(.015)
    raise RuntimeError("manual maintenance did not finish")

with tempfile.TemporaryDirectory(dir=stores,prefix="cli-small-merge-") as temp:
    root=Path(temp);base=root/"seed"; bodies={}
    words="append snapshot commit case strings struct manifest packs bytes true".split()
    for i in range(12):
        key=f"p{i:02d}"
        rng=random.Random(78000+i)
        data=(" ".join(rng.choices(words,k=6500))+f"\n{i}").encode()
        with serve(base) as port:
            if i==0:
                request(port,"PUT","/b")
            request(port,"PUT","/b/"+key,data)
        bodies[key]=data
        cli(base,"repack","-apply","-recompress","-max-source-packs","1","-json")
        ids,bytes_=packs(base)
        assert len(ids)==i+1,("one real pack per seed generation",i,len(ids),bytes_)
    seed_ids,seed_bytes=packs(base)
    for cap in (1,8):
        case=root/f"cap{cap}";shutil.copytree(base,case)
        observed=previous=0
        before=(seed_ids,seed_bytes)
        with serve(case,cap) as port:
            for epoch in range(3):
                previous,report=turn(port,previous)
                after=packs(case)
                assert report.get("raw_candidate_source_bytes",0)==0,("expected precompressed sources",report)
                observed+=int(report.get("small_merged",0)>0)
                row={k:report.get(k,0) for k in ("candidate_packs","small_merged","packs_deferred","packs_written","bytes_written","packs_retired")}
                row.update(cap=cap,epoch=epoch,packs_before=len(before[0]),packs_after=len(after[0]),physical_before=before[1],physical_after=after[1],same_ids=before[0]==after[0])
                print(json.dumps(row,sort_keys=True),flush=True)
                if cap==1:assert len(after[0])>=len(before[0]),row
                before=after
        assert observed>0
        if cap==8:assert len(before[0])<len(seed_ids)
        with serve(case) as port:
            for k,v in bodies.items():assert request(port,"GET","/b/"+k)==v,k
        cli(case,"verify","-deep","-json")
    print("Both real CLI caps retained all exact signed bodies after reopen.",flush=True)
