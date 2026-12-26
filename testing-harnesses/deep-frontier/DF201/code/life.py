#!/usr/bin/env python3
"""life.py WORK DATA ROUNDS ARM=BIN... : a server with sets beside its store takes the releases in DATA one after the other, with one
maintenance pass after each. One JSON line per arm and round: server CPU, bytes written, peak memory, pass times, what the store and its
protection take at the end. Arms run in turn, in changing order. The store of round 0 stays in WORK/ARM."""
import datetime,hashlib,hmac,http.client,json,os,re,shutil,socket,subprocess,sys,time
W,D,R=sys.argv[1],sys.argv[2],int(sys.argv[3]); arms=[a.split('=') for a in sys.argv[4:]]
AK,SK='AKIAZEROS3EXAMPLE01','zeros3exampleSecretKeyForM1TestingOnly01'
for v in ('AWS_ACCESS_KEY_ID','AWS_SECRET_ACCESS_KEY','AWS_SESSION_TOKEN','AWS_REGION','AWS_DEFAULT_REGION'): os.environ.pop(v,None)
key=lambda v:[int(x) if x.isdigit() else x for x in re.split(r'(\d+)',v)]
def req(port,m,path,body=b''):
    now=datetime.datetime.now(datetime.timezone.utc); d=now.strftime('%Y%m%dT%H%M%SZ'); e=hashlib.sha256(body).hexdigest(); host=f'127.0.0.1:{port}'
    sh='host;x-amz-content-sha256;x-amz-date'; cr=f'{m}\n{path}\n\nhost:{host}\nx-amz-content-sha256:{e}\nx-amz-date:{d}\n\n{sh}\n{e}'
    sc=f'{d[:8]}/us-east-1/s3/aws4_request'; ts=f'AWS4-HMAC-SHA256\n{d}\n{sc}\n{hashlib.sha256(cr.encode()).hexdigest()}'
    k=('AWS4'+SK).encode()
    for x in (d[:8],'us-east-1','s3','aws4_request'): k=hmac.new(k,x.encode(),hashlib.sha256).digest()
    sig=hmac.new(k,ts.encode(),hashlib.sha256).hexdigest()
    c=http.client.HTTPConnection('127.0.0.1',port,timeout=600)
    c.request(m,path,body=body,headers={'x-amz-date':d,'x-amz-content-sha256':e,'Authorization':f'AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders={sh}, Signature={sig}'})
    r=c.getresponse(); b=r.read()
    if r.status>=300: sys.exit(f'{m} {path}: {r.status} {b[:300]}')
    return b
def du(p): return sum(os.lstat(os.path.join(a,f)).st_blocks*512 for a,_,fs in os.walk(p) for f in fs)
def run(name,B,rnd):
    st=f'{W}/{name}'; shutil.rmtree(st,ignore_errors=True)
    s=socket.socket(); s.bind(('127.0.0.1',0)); port=s.getsockname()[1]; s.close()
    serve=lambda:subprocess.Popen([B,'serve','-store',st,'-addr',f'127.0.0.1:{port}','-maintenance','all','-maintenance-interval','0'],stdout=open(st+'.log','a'),stderr=subprocess.STDOUT)
    def up(p):
        while True:
            try: socket.create_connection(('127.0.0.1',port),1).close(); return
            except OSError: time.sleep(.02)
    p=serve(); up(p); req(port,'PUT','/b'); p.terminate(); p.wait()
    subprocess.run([B,'protect','init','-store',st],check=True,stdout=subprocess.DEVNULL)
    open(st+'.log','w').close(); p=serve(); up(p); t0=time.time(); ns=0; ms=0; mb=0
    for v in sorted(os.listdir(D),key=key):
        subprocess.run([B,'sync','-endpoint',f'http://127.0.0.1:{port}',f'{D}/{v}','s3://b/'],check=True,stdout=subprocess.DEVNULL)
        M='/_zeros3/v1/maintenance'; was=json.loads(req(port,'GET',M))['passes']; req(port,'POST',M)
        while True:
            r=json.loads(req(port,'GET',M))
            if r['passes']>was and not r['running']: break
            time.sleep(.01)
        pr=r['last'].get('protect') or {}; ns+=pr.get('us',0); m=pr.get('metadata') or {}; ms+=m.get('us',0); mb+=(m.get('encoded') or {}).get('written_bytes',0)
    wall=time.time()-t0; f=open(f'/proc/{p.pid}/stat').read().rsplit(') ',1)[1].split(); io=dict(l.split(': ') for l in open(f'/proc/{p.pid}/io').read().splitlines())
    hwm=int(re.search(r'VmHWM:\s+(\d+)',open(f'/proc/{p.pid}/status').read())[1]); p.terminate(); p.wait()
    print(json.dumps({'arm':name,'round':rnd,'wall_s':round(wall,2),'cpu_s':(int(f[11])+int(f[12]))/100,'written_mb':round((int(io['write_bytes'])-int(io['cancelled_write_bytes']))/1e6,2),'rss_mb':round(hwm/1e3),
      'protect_ms':round(ns/1e3),'metadata_ms':round(ms/1e3),'metadata_written_mb':round(mb/1e6,2),'store_kb':round((du(st)-du(st+'/protect'))/1e3),'protect_kb':round(du(st+'/protect')/1e3),
      'metadata_kb':round(du(st+'/protect/meta')/1e3) if os.path.exists(st+'/protect/meta') else 0}),flush=True)
for r in range(R):
    for name,B in (arms if r%2==0 else arms[::-1]): run(name,B,r)
