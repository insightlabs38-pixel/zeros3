import json,subprocess,os,time,duckdb,s3fs,atexit,shutil
S=os.path.dirname(os.path.abspath(__file__)); A="AKIAZEROS3EXAMPLE01"; K="zeros3exampleSecretKeyForM1TestingOnly01"
os.environ.update(AWS_ACCESS_KEY_ID=A,AWS_SECRET_ACCESS_KEY=K,AWS_REGION="us-east-1")
class Srv:
    def __init__(s,port,store,bin="z3",fresh=True,args=()):
        s.port,s.ep,s.store,s.bin=port,f"http://127.0.0.1:{port}",f"{S}/{store}",f"{S}/{bin}"
        if fresh: shutil.rmtree(s.store,ignore_errors=True)
        s.args=args; s.start(); atexit.register(s.stop)
        s.props={"s3.endpoint":s.ep,"s3.access-key-id":A,"s3.secret-access-key":K,"s3.region":"us-east-1"}
    def start(s):
        s.p=subprocess.Popen([s.bin,"serve","-addr",f"127.0.0.1:{s.port}","-store",s.store,*s.args],stdout=open(s.store+".log","a"),stderr=subprocess.STDOUT)
        import socket
        for _ in range(200):
            try: socket.create_connection(("127.0.0.1",s.port),0.2).close(); break
            except OSError: time.sleep(0.05)
        s.fs=s3fs.S3FileSystem(key=A,secret=K,client_kwargs={"endpoint_url":s.ep,"region_name":"us-east-1"},use_listings_cache=False,skip_instance_cache=True)
    def stop(s):
        if s.p.poll() is None: s.p.terminate(); s.p.wait()
    def z(s,*a,input=None,ok=True,raw=False):
        r=subprocess.run([s.bin,a[0],a[1],"-endpoint",s.ep,*map(str,a[2:])],capture_output=True,text=True,input=input)
        if ok and r.returncode: raise Exception(f"{r.stderr}: {str(a)[:200]}")
        if not ok:
            assert r.returncode,(a,"should fail"); return r.stderr.strip()
        if raw: return r.stdout
        try: return json.loads(r.stdout)
        except Exception: return [json.loads(l) for l in r.stdout.splitlines()]
    def duck(s):
        q=duckdb.connect(); q.execute(f"LOAD httpfs; LOAD iceberg; CREATE SECRET (TYPE s3, KEY_ID '{A}', SECRET '{K}', ENDPOINT '127.0.0.1:{s.port}', USE_SSL false, URL_STYLE 'path', REGION 'us-east-1')"); return q
    def ice(s,meta):
        from pyiceberg.table import StaticTable
        return StaticTable.from_metadata(meta,properties=s.props)
