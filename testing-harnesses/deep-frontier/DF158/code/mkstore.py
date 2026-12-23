#!/usr/bin/env python3
"""mk.py BIN STORE SETS... : a store from release directories. SET is bucket=DIR (every subdirectory one release:
synced over the last, removed keys deleted, then a snapshot), tree=DIR (generations of one file tree) or
volume=N (N generations of a sparse 1 GiB volume with edits)."""
import datetime,hashlib,hmac,http.client,json,os,random,re,socket,subprocess,sys,time,urllib.parse
B,ST=sys.argv[1:3]; sets=[a.split('=') for a in sys.argv[3:]]
AK,SK='AKIAZEROS3EXAMPLE01','zeros3exampleSecretKeyForM1TestingOnly01'
for _v in ('AWS_ACCESS_KEY_ID','AWS_SECRET_ACCESS_KEY','AWS_SESSION_TOKEN','AWS_REGION','AWS_DEFAULT_REGION'): os.environ.pop(_v,None)
def run(*a,**k):
    r=subprocess.run([B,*a],capture_output=True,**k)
    if r.returncode: sys.exit(f'{a}: {r.stdout.decode()}{r.stderr.decode()}')
    return r.stdout.decode()
def rel(d): return sorted(os.listdir(d),key=lambda v:[int(x) if x.isdigit() else x for x in re.split(r'(\d+)',v)])
s=socket.socket(); s.bind(('127.0.0.1',0)); port=s.getsockname()[1]; s.close()
def req(c,m,path):
    now=datetime.datetime.now(datetime.timezone.utc); d=now.strftime('%Y%m%dT%H%M%SZ'); e=hashlib.sha256(b'').hexdigest(); host=f'127.0.0.1:{port}'
    p=urllib.parse.quote(path,safe='/~-_.'); sh='host;x-amz-content-sha256;x-amz-date'
    cr=f'{m}\n{p}\n\nhost:{host}\nx-amz-content-sha256:{e}\nx-amz-date:{d}\n\n{sh}\n{e}'
    sc=f'{d[:8]}/us-east-1/s3/aws4_request'; ts=f'AWS4-HMAC-SHA256\n{d}\n{sc}\n{hashlib.sha256(cr.encode()).hexdigest()}'
    k=('AWS4'+SK).encode()
    for x in (d[:8],'us-east-1','s3','aws4_request'): k=hmac.new(k,x.encode(),hashlib.sha256).digest()
    sig=hmac.new(k,ts.encode(),hashlib.sha256).hexdigest()
    c.request(m,p,headers={'x-amz-date':d,'x-amz-content-sha256':e,'Authorization':f'AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders={sh}, Signature={sig}'})
    r=c.getresponse(); bb=r.read()
    if r.status>=300: sys.exit(f'{m} {path}: {r.status} {bb}')
bk=[x for x in sets if x[0] not in('tree','volume')]
if bk:
    srv=subprocess.Popen([B,'serve','-store',ST,'-addr',f'127.0.0.1:{port}'],stdout=open(ST+'.log','w'),stderr=subprocess.STDOUT)
    try:
        while True:
            try: socket.create_connection(('127.0.0.1',port),1).close(); break
            except OSError: time.sleep(.05)
        ep=['-endpoint',f'http://127.0.0.1:{port}']; c=http.client.HTTPConnection('127.0.0.1',port)
        for b,d in bk:
            req(c,'PUT','/'+b); had=set()
            for v in rel(d):
                t=f'{d}/{v}'; have={os.path.relpath(os.path.join(p,f),t) for p,_,fs in os.walk(t) for f in fs}
                run('sync',*ep,t,f's3://{b}/')
                for k in sorted(had-have): req(c,'DELETE',f'/{b}/{k}')
                had=have; print(b,v,len(have),run('snapshot','create',*ep,'-json',f's3://{b}/').replace('\n',' ')[:60])
    finally: srv.terminate(); srv.wait()
for k,d in sets:
    if k=='tree':
        vs=rel(d); o=json.loads(run('tree','import','-store',ST,f'{d}/{vs[0]}')); print(json.dumps(o)[:150])
        t=o.get('tree') or o['root']['tree']
        for v in vs[1:]: run('tree','sync','-checksum','-store',ST,f'{d}/{v}',t)
    if k=='volume':
        rnd=random.Random(1); o=json.loads(run('volume','create','-store',ST,'-size','1G')); v=o.get('volume') or o['root']['volume']
        run('volume','write','-store',ST,'-offset','0',v,input=bytes(rnd.randbytes(3<<20)))
        for g in range(int(d)-1):
            for _ in range(8): run('volume','write','-store',ST,'-offset',str(rnd.randrange(0,1<<30,4096)//2),v,input=(b'gen%d '%g)*rnd.randrange(100,30000))
            run('volume','zero','-store',ST,'-offset',str(rnd.randrange(0,3<<20,4096)),'-length','64K',v)
