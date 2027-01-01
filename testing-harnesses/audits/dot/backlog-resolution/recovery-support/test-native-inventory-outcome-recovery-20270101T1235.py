import contextlib,io,json,pathlib,runpy,shutil,sys,tempfile,urllib.request,urllib.error,hashlib,struct
here=pathlib.Path(__file__).resolve().parent;script=here/'restore-active-outcomes-20270101T1235.py';prefix='studies/5180/'
source={'reference_test.go':b'native test','verify.py':b'external verifier'}
def jd(x):return json.dumps(x,separators=(',',':')).encode()
def hash(b):return hashlib.sha256(b).hexdigest()
rows=[];base={prefix+k:v for k,v in source.items()};base[prefix+'out/native-reference.exit']=b'0\n';base[prefix+'out/native-reference.txt']=b'native_full=99 exact_files=1\n--- PASS: TestNativeGoInventory5180\nPASS\n'
for i,name in enumerate(('go1270.inventory','go1275.inventory')):
 h=dict(version=1,id=str(i),generation=i+1,commitment=str(i+1)*64,count=1)
 row=bytes([i])+bytes(31)+struct.pack('<Q',i+1)
 b=b'ZRCI1\n'+jd(h)+b'\n'+row;b+=hashlib.sha256(b).digest()
 rows.append(dict(file=name,sha256=hash(b),**{k:h[k] for k in ('id','generation','commitment','count')}));base[prefix+'out/'+name]=b
base[prefix+'out/receipt.json']=jd(rows)
report=[dict(source=x['file'],count=x['count'],receipt_digest=x['sha256'],commitment=x['commitment'],exact=True) for x in rows]+[dict(sender='go1270.inventory',receiver='go1275.inventory'),dict(sender='go1275.inventory',receiver='go1270.inventory')]
external={prefix+'out/external.exit':b'0\n',prefix+'out/external.jsonl':b'\n'.join(jd(x) for x in report)}
def arm(name,data,expect):
 with tempfile.TemporaryDirectory() as td:
  R=pathlib.Path(td);(R/'recovery-support').mkdir();shutil.copy(script,R/'recovery-support'/'restore.py')
  (R/'catalog.json').write_text(json.dumps(dict(repo='local/test',prefix='root/',active_studies=[5180],external_reference_studies=[5180])))
  d=R/prefix;d.mkdir(parents=True)
  for k,v in source.items():(d/k).write_bytes(v)
  old,argv=urllib.request.urlopen,sys.argv
  def read(url,timeout=None):
   key=str(url).split('/root/',1)[1]
   if key not in data:raise urllib.error.HTTPError(str(url),404,'absent',{},None)
   return io.BytesIO(data[key])
  buf=io.StringIO()
  try:
   urllib.request.urlopen=read;sys.argv=['restore.py','--revision','test','--catalog','catalog.json']
   with contextlib.redirect_stdout(buf):runpy.run_path(str(R/'recovery-support'/'restore.py'),run_name='__main__')
  finally:urllib.request.urlopen=old;sys.argv=argv
  result=json.loads(buf.getvalue());restored=result['status'].startswith('exact native inventory')
  assert restored==expect and (d/'out/native-reference.exit').exists()==expect,result
  if expect:
   for x in rows:assert (d/'out'/x['file']).read_bytes()==base[prefix+'out/'+x['file']]
  print(json.dumps(dict(case=name,exact=True,status=result['status'])))
arm('native binaries exact, no external',base,True)
arm('full external exact',base|external,True)
arm('one binary absent',{k:v for k,v in base.items() if not k.endswith('go1275.inventory')},False)
arm('binary differs',base|{prefix+'out/go1275.inventory':b'bad'},False)
arm('wrong receipt identity',base|{prefix+'out/receipt.json':jd([rows[0],rows[1]|{'commitment':'wrong'}])},False)
arm('external incomplete',base|external|{prefix+'out/external.jsonl':jd(report[0])},False)
arm('changed native source',base|{prefix+'reference_test.go':b'different'},False)

arm('native pass log absent',{k:v for k,v in base.items() if not k.endswith('native-reference.txt')},False)
