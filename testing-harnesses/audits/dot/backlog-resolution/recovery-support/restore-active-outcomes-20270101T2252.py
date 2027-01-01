"""Recover published terminal receipts only if exact local study source matches."""
import argparse,pathlib,json,hashlib,gzip,base64,urllib.request,urllib.error,urllib.parse,concurrent.futures,os,tempfile,time
R=pathlib.Path(__file__).resolve().parents[1]
p=argparse.ArgumentParser();p.add_argument('--revision',required=True,help='latest verified audit/dot immutable commit');p.add_argument('--study',type=int,action='append');p.add_argument('--check-only',action='store_true');p.add_argument('--catalog',default='recovery-support/active-source-catalog-20270101T0940.json');a=p.parse_args();catalog=json.loads((R/a.catalog).read_text())
prefix='https://raw.githubusercontent.com/'+catalog['repo']+'/'+urllib.parse.quote(a.revision,safe='/')+'/'+catalog['prefix']
def get(rel,optional=False):
 for i in range(3):
  try:
   with urllib.request.urlopen(prefix+urllib.parse.quote(rel,safe='/'),timeout=45) as r:return r.read()
  except urllib.error.HTTPError as e:
   if e.code==404 and optional:return None
   if i==2:raise
  except OSError:
   if i==2:raise
  time.sleep(i+1)
def put(rel,b):
 q=R/rel
 if q.exists():
  if q.read_bytes()!=b:raise RuntimeError('different local receipt, preserve: '+rel)
  return
 if a.check_only:return
 q.parent.mkdir(parents=True,exist_ok=True)
 with tempfile.NamedTemporaryFile(dir=q.parent,prefix=q.name+'.recover.',delete=False) as f:f.write(b);f.flush();os.fsync(f.fileno());tmp=pathlib.Path(f.name)
 try:
  if q.exists():
   if q.read_bytes()!=b:raise RuntimeError('local receipt changed: '+rel)
  else:os.replace(tmp,q)
 finally:tmp.unlink(missing_ok=True)
def one(i):
 d=f'studies/{i}/';o=d+'out/';native=(R/d/'native.patch').is_file()
 terminal='qualification.exit' if native else 'native-reference.exit'
 external_ref=i in catalog.get('external_reference_studies',[])
 race_ref=i in catalog.get('reference_race_studies',[])
 rc=get(o+terminal,True)
 if rc is None and native:
  names=['native.patch','regression_test.go']
  if (R/d/'verify_native.py').is_file():names.append('verify_native.py')
  for name in names:
   p=R/d/name;b=get(d+name,True)
   if b is None or not p.is_file() or b!=p.read_bytes():return dict(study=i,status='source differs; do not recover native prefix')
  gates={name:get(o+name,True) for name in ('build.exit','panel.exit','producer-update.exit')}
  if any(b is None or b.strip()!=b'0' for b in gates.values()):return dict(study=i,status='no exact native normal/producer prefix')
  for name in ('race-build.exit','race.exit'):
   b=get(o+name,True)
   if b is not None and b.strip()!=b'0':return dict(study=i,status='published failed race prefix; do not retry',blocked=True)
  required=('apply.txt','inputs.sha256','go-version.txt','panel.txt','producer-update.txt','candidate.patch','final-engine.txt','prefix-replay.txt')
  r={name:get(o+name,True) for name in required}
  if any(b is None for b in r.values()) or not r['candidate.patch'] or r['final-engine.txt'].strip() not in r['prefix-replay.txt'] or b'=== RUN ' not in r['panel.txt'] or b'--- PASS: ' not in r['panel.txt'] or b'--- PASS: TestDF45ProducerIdentity ' not in r['producer-update.txt']:
   return dict(study=i,status='incomplete native replay or guard receipt; do not skip')
  for name,b in r.items():put(o+name,b)
  for name in ('build.txt','pre-engine.txt'):
   b=get(o+name,True)
   if b is not None:put(o+name,b)
  put(o+'build.exit',gates['build.exit']);put(o+'panel.exit',gates['panel.exit'])
  put(o+'producer-update.exit',gates['producer-update.exit'])
  return dict(study=i,status='exact native normal/producer prefix recovered; race pending',exit='0')
 if rc is None and not race_ref:return dict(study=i,status='no published terminal result')
 sources=['native.patch','regression_test.go'] if native else ['reference_test.go']
 if external_ref:sources.append('verify_native.py' if native else 'verify.py')
 if race_ref:sources.append('incumbent_test.go')
 for name in sources:
  p=R/d/name;b=get(d+name,True)
  if b is None or not p.is_file() or b!=p.read_bytes():return dict(study=i,status='source differs; do not skip')
 if race_ref:
  pass_line=b'--- PASS: TestRecordLockActualPostChurn5159 '
  normal=get(o+'normal.exit',True);normal_log=get(o+'normal.txt',True)
  if rc is None:
   if normal is not None and normal.strip()==b'0' and normal_log is not None and pass_line in normal_log:
    put(o+'normal.txt',normal_log);err=get(o+'normal-error.txt',True)
    if err is not None:put(o+'normal-error.txt',err)
    put(o+'normal.exit',normal)
    return dict(study=i,status='exact source, published normal prefix recovered',exit='0')
   return dict(study=i,status='no exact published normal prefix')
  if rc.strip()==b'0':
   build=get(o+'race-build.exit',True);race=get(o+'race.exit',True);race_log=get(o+'race.txt',True);combined=get(o+'native-reference.txt',True)
   if any(x is None or x.strip()!=b'0' for x in (normal,build,race)) or normal_log is None or race_log is None or pass_line not in normal_log or pass_line not in race_log or combined!=normal_log+race_log:
    return dict(study=i,status='incomplete reference normal/race coverage; do not skip')
 if rc.strip()==b'0' and not native:
  log=get(o+'native-stage.txt',True) or get(o+'native-reference.txt',True)
  if not log or b'--- PASS:' not in log:return dict(study=i,status='exact reference log missing; do not skip')
  if i==5371:
   body=get(o+'ordinal-pages.json.gz',True);sha=get(o+'ordinal-pages.sha256',True)
   if body is None or sha is None or hashlib.sha256(body).hexdigest()!=sha.decode().split()[0]:
    return dict(study=i,status='ordinal page artifact missing or not exact; do not skip')
   try:
    pages=json.loads(gzip.decompress(body))
    if not pages:raise ValueError('empty ordinal pages')
    for page in pages:
     b=base64.b64decode(page['Raw'],validate=True)
     if hashlib.sha256(b).hexdigest()!=page['SHA256'] or len(page['Root'])!=64 or page['Count']<1:raise ValueError('ordinal page identity')
   except (ValueError,KeyError,TypeError,OSError):return dict(study=i,status='invalid ordinal page artifact; do not skip')
   put(o+'ordinal-pages.json.gz',body);put(o+'ordinal-pages.sha256',sha)
 if rc.strip()==b'0' and native:
  required=['build.exit','panel.exit','producer-update.exit','race-build.exit','race.exit']
  gate={name:get(o+name,True) for name in required}
  if any(v is None or v.strip()!=b'0' for v in gate.values()):return dict(study=i,status='incomplete gate receipt; do not skip')
  patch=get(o+'candidate.patch',True);final=get(o+'final-engine.txt',True);replay=get(o+'replay.txt',True)
  if not patch or not final or not replay or final.strip() not in replay:return dict(study=i,status='incomplete replay receipt; do not skip')
  if i in (5120,5140) or (R/d/'verify_native.py').is_file():
   ex=get(o+'external.exit',True)
   if ex is None or ex.strip()!=b'0':return dict(study=i,status='external qualification not complete; do not skip')
 # 5180's independent verifier consumes durable actual binary native receipts.
 # Recover their verified native completion even if external Python did not run.
 # Other references keep the existing all-or-nothing policy.
 if i==5180 and rc.strip()==b'0' and external_ref:
  manifest=get(o+'receipt.json',True);blobs={}
  native_log=get(o+'native-reference.txt',True)
  if not native_log or b'--- PASS: TestNativeGoInventory5180' not in native_log or b'native_full=' not in native_log or b'exact_files=' not in native_log:return dict(study=i,status='native inventory qualification log incomplete; do not skip')
  if not manifest:return dict(study=i,status='actual native inventory receipts missing; do not skip')
  try:
   rows=json.loads(manifest)
   if len(rows)!=2 or {x['file'] for x in rows}!={'go1270.inventory','go1275.inventory'}:raise ValueError('inventory filenames')
   for x in rows:
    name=x['file'];b=get(o+name,True)
    if not b or hashlib.sha256(b).hexdigest()!=x['sha256'] or b[:6]!=b'ZRCI1\n' or hashlib.sha256(b[:-32]).digest()!=b[-32:]:raise ValueError('inventory bytes')
    end=b.index(b'\n',6)+1;h=json.loads(b[6:end]);data=b[end:-32]
    if any(h[k]!=x[k] for k in ('id','generation','commitment','count')) or len(data)!=40*x['count']:raise ValueError('inventory root or length')
    tuples=[data[j:j+40] for j in range(0,len(data),40)]
    if any(int.from_bytes(t[32:],'little')<=0 for t in tuples) or any(u[:32]>=v[:32] for u,v in zip(tuples,tuples[1:])):raise ValueError('inventory order')
    blobs[name]=b
   ex=get(o+'external.exit',True);report=get(o+'external.jsonl',True)
   if ex is not None and ex.strip()==b'0':
    actual=[json.loads(line) for line in report.splitlines()]
    by={x['source']:(x['count'],x['receipt_digest'],x['commitment']) for x in actual if x.get('exact') is True}
    expected={x['file']:(x['count'],x['sha256'],x['commitment']) for x in rows}
    directions={(x['sender'],x['receiver']) for x in actual if 'sender' in x}
    if len(actual)!=4 or by!=expected or directions!={('go1270.inventory','go1275.inventory'),('go1275.inventory','go1270.inventory')}:raise ValueError('external coverage')
  except (ValueError,KeyError,TypeError,AttributeError):return dict(study=i,status='native inventory or external receipt mismatch; do not skip')
  # Preserve terminal marker last. No external marker when external was never run.
  for name,b in blobs.items():put(o+name,b)
  put(o+'receipt.json',manifest)
  for name in ('inputs.sha256','go-version.txt','native-reference.txt','native-reference-error.txt','external.jsonl','external-error.txt','external.exit'):
   b=get(o+name,True)
   if b is not None:put(o+name,b)
  put(o+terminal,rc)
  return dict(study=i,status='exact native inventory and external receipt' if ex is not None and ex.strip()==b'0' else 'exact native inventory prefix recovered',exit='0',files=len(blobs)+2)
 if rc.strip()==b'0' and external_ref:
  ex=get(o+'external.exit',True);receipt=get(o+'receipt.json',True);report=get(o+'external.jsonl',True)
  if ex is None or ex.strip()!=b'0' or not receipt or not report:return dict(study=i,status='external reference incomplete; do not skip native output recovery')
  # The Parquet shard reference has an explicit expected artifact receipt. Do
  # not treat an external exit code alone as proof of a complete, exact run.
  if i in (5151,5167,5183,5188):
   try:
    expected=json.loads(receipt);actual=[json.loads(line) for line in report.splitlines() if line.strip()]
    a={x['file']:(x['count'],x['generation'],x['commitment']) for x in expected}
    b={x['file']:(x['rows'],x['source_generation'],x['source_commitment']) for x in actual if x['exact'] is True}
    if not a or len(a)!=len(expected) or len(b)!=len(actual) or a!=b:raise ValueError('external artifact coverage')
    count=catalog.get('external_expected_counts',{}).get(str(i))
    if count is not None and len(a)!=count:raise ValueError('wrong complete artifact count')
   except (ValueError,TypeError,KeyError):return dict(study=i,status='external reference coverage differs; do not skip native output recovery')
 names=['inputs.sha256','go-version.txt',terminal]
 if native:names+=['apply.txt','build.exit','build.txt','panel.exit','panel.txt','producer-update.exit','producer-update.txt','race-build.exit','race-build.txt','race.exit','race.txt','candidate.patch','final-engine.txt','replay.txt','prefix-replay.txt','external.exit','external.jsonl','external-error.txt','pre-engine.txt']
 else:names+=['native-reference.txt','native-reference-error.txt','native-stage.txt']
 if external_ref:names+=['external.exit','external.jsonl','external-error.txt','receipt.json']
 if race_ref:names+=['normal.txt','normal-error.txt','normal.exit','race-build.txt','race-build.exit','race.txt','race-error.txt','race.exit']
 names=[x for x in dict.fromkeys(names) if x!=terminal]
 count=0
 for name in names:
  b=get(o+name,True)
  if b is not None:put(o+name,b);count+=1
 # Write terminal last so interruption cannot falsely mark restored completion.
 put(o+terminal,rc);return dict(study=i,status='exact source, published terminal receipt',exit=rc.decode().strip(),files=count+1)
def guarded(i):
 try:return one(i)
 except Exception as e:return dict(study=i,status='independent outcome restore error; preserve local files',blocked=True,error=str(e))
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
 for result in pool.map(guarded,a.study or catalog['active_studies']):print(json.dumps(result),flush=True)
