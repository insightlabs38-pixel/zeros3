import contextlib,io,json,pathlib,runpy,shutil,sys,tempfile,urllib.request,urllib.error
script=pathlib.Path(__file__).with_name('restore-active-outcomes-20270101T1319.py');prefix='studies/5188/';o=prefix+'out/'
source={'native.patch':b'native patch','regression_test.go':b'actual native regression','verify_native.py':b'verifier'}
base={prefix+k:v for k,v in source.items()}
for n in ('build.exit','panel.exit','producer-update.exit'):base[o+n]=b'0\n'
base.update({o+'apply.txt':b'patching',o+'inputs.sha256':b'inputs',o+'go-version.txt':b'go version',o+'panel.txt':b'=== RUN TestNative\n--- PASS: TestNative (1s)\n',o+'producer-update.txt':b'--- PASS: TestDF45ProducerIdentity (1s)\n',o+'candidate.patch':b'patch final',o+'final-engine.txt':b'abcdef\n',o+'prefix-replay.txt':b'abcdef\n'})
def arm(name,data,expect):
 with tempfile.TemporaryDirectory() as td:
  R=pathlib.Path(td);(R/'recovery-support').mkdir();shutil.copy(script,R/'recovery-support'/'restore.py')
  (R/'catalog.json').write_text(json.dumps(dict(repo='local/test',prefix='root/',active_studies=[5188],external_reference_studies=[5188])))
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
  result=json.loads(buf.getvalue());restored=result['status'].startswith('exact native normal')
  assert restored==expect and (d/'out/producer-update.exit').exists()==expect and not (d/'out/qualification.exit').exists(),result
  print(json.dumps(dict(case=name,exact=True,status=result['status'])))
arm('prefix exact',base,True)
arm('no producer',{k:v for k,v in base.items() if k!=o+'producer-update.exit'},False)
arm('wrong source',base|{prefix+'native.patch':b'changed'},False)
arm('wrong verifier',base|{prefix+'verify_native.py':b'changed'},False)
arm('wrong replay',base|{o+'prefix-replay.txt':b'wrong'},False)
arm('missing panel PASS',base|{o+'panel.txt':b'empty'},False)
arm('explicit failed race',base|{o+'race.exit':b'1\n'},False)
