"""Mock immutable publication reads; test restore decisions without network or real state."""
import contextlib,io,json,pathlib,runpy,shutil,sys,tempfile,urllib.request,urllib.error
here=pathlib.Path(__file__).resolve().parent
script=here/'restore-active-outcomes-20270101T1314.py'
c=dict(repo='local/test',prefix='root/',active_studies=[5188],external_reference_studies=[5188],external_expected_counts={"5188":2})
prefix='studies/5188/'
def b(x):return json.dumps(x).encode()
source={'native.patch':b'native patch','regression_test.go':b'actual native test','verify_native.py':b'actual external verifier'}
receipt=[dict(file='shard0',count=17,generation=3,commitment='a'*64),dict(file='shard1',count=5,generation=3,commitment='a'*64)]
report=[dict(file=x['file'],rows=x['count'],source_generation=x['generation'],source_commitment=x['commitment'],exact=True) for x in receipt]
base={prefix+k:v for k,v in source.items()}
base.update({prefix+'out/'+x:b'0\n' for x in ('qualification.exit','build.exit','panel.exit','producer-update.exit','race-build.exit','race.exit')})
base.update({prefix+'out/candidate.patch':b'patch',prefix+'out/final-engine.txt':b'abc\n',prefix+'out/replay.txt':b'abc\n',prefix+'out/panel.txt':b'PASS\n'})
good={prefix+'out/external.exit':b'0\n',prefix+'out/receipt.json':b(receipt),prefix+'out/external.jsonl':b'\n'.join(b(x) for x in report)}
def arm(name,extra,expect,existing=None):
 with tempfile.TemporaryDirectory() as td:
  R=pathlib.Path(td);(R/'recovery-support').mkdir();shutil.copy(script,R/'recovery-support'/'restore.py')
  (R/'catalog.json').write_text(json.dumps(c))
  d=R/prefix;d.mkdir(parents=True)
  for k,v in source.items():(d/k).write_bytes(v)
  if existing:
   for k,v in existing.items():
    p=R/k;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(v)
  data=base|extra
  old_url,old_argv=urllib.request.urlopen,sys.argv
  def urlopen(url,timeout=None):
   path=str(url).split('/root/',1)[1]
   if path not in data:raise urllib.error.HTTPError(str(url),404,'absent',{},None)
   return io.BytesIO(data[path])
  buf=io.StringIO();fail=None
  try:
   urllib.request.urlopen=urlopen
   sys.argv=['restore.py','--revision','test','--catalog','catalog.json']
   with contextlib.redirect_stdout(buf):runpy.run_path(str(R/'recovery-support'/'restore.py'),run_name='__main__')
  except RuntimeError as e:fail=str(e)
  finally:urllib.request.urlopen=old_url;sys.argv=old_argv
  terminal=d/'out'/'qualification.exit'
  if expect=='conflict':
   assert fail and not terminal.exists() and (R/(prefix+'out/panel.txt')).read_bytes()==existing[prefix+'out/panel.txt']
   return dict(case=name,exact=True,status='local conflicting receipt preserved')
  assert fail is None
  result=json.loads(buf.getvalue().strip())
  assert (result['status']=='exact source, published terminal receipt')==(expect=='restore'),result
  assert terminal.exists()==(expect=='restore')
  if expect=='restore':
   assert (d/'out'/'external.exit').read_bytes()==b'0\n'
   assert (d/'out'/'external.jsonl').read_bytes()==good[prefix+'out/external.jsonl']
   assert (d/'out'/'receipt.json').read_bytes()==good[prefix+'out/receipt.json']
  return dict(case=name,exact=True,status=result['status'])
cases=[
 ('native_only',{},'hold',None),
 ('external red',good|{prefix+'out/external.exit':b'1\n'},'hold',None),
 ('external log absent',{k:v for k,v in good.items() if not k.endswith('jsonl')},'hold',None),
 ('missing one file',good|{prefix+'out/external.jsonl':b(report[0])},'hold',None),
 ('both logs incomplete but matched',good|{prefix+'out/receipt.json':b(receipt[:1]),prefix+'out/external.jsonl':b(report[0])},'hold',None),
 ('wrong root',good|{prefix+'out/external.jsonl':b'\n'.join(b(x) for x in [report[0]|{'source_commitment':'bad'},report[1]])},'hold',None),
 ('duplicate files',good|{prefix+'out/external.jsonl':b'\n'.join(b(x) for x in [report[0],report[0]])},'hold',None),
 ('different verifier',good|{prefix+'verify_native.py':b'other'},'hold',None),
 ('all exact',good,'restore',None),
 ('conflicting local receipt',good,'conflict',{prefix+'out/panel.txt':b'prior incompatible receipt'}),
]
for v in cases:print(json.dumps(arm(*v)))
