import contextlib,io,json,pathlib,runpy,shutil,sys,tempfile,urllib.request,urllib.error
here=pathlib.Path(__file__).resolve().parent;script=here/'restore-active-outcomes-20270101T1058.py'
c=dict(repo='local/test',prefix='root/',active_studies=[5159],reference_race_studies=[5159])
prefix='studies/5159/'
source={'reference_test.go':b'new native test','incumbent_test.go':b'exact incumbent test'}
normal=b'--- PASS: TestRecordLockActualPostChurn5159 (1.0s)\nPASS\n'
race=b'--- PASS: TestRecordLockActualPostChurn5159 (2.0s)\nPASS\n'
base={prefix+k:v for k,v in source.items()}
good_normal={prefix+'out/normal.exit':b'0\n',prefix+'out/normal.txt':normal,prefix+'out/normal-error.txt':b''}
good_all={prefix+'out/native-reference.exit':b'0\n',prefix+'out/race-build.exit':b'0\n',prefix+'out/race.exit':b'0\n',prefix+'out/race.txt':race,prefix+'out/native-reference.txt':normal+race}|good_normal
def arm(name,extra,expect):
 with tempfile.TemporaryDirectory() as td:
  R=pathlib.Path(td);(R/'recovery-support').mkdir();shutil.copy(script,R/'recovery-support'/'restore.py');(R/'catalog.json').write_text(json.dumps(c))
  d=R/prefix;d.mkdir(parents=True)
  for k,v in source.items():(d/k).write_bytes(v)
  data=base|extra;old_url,old_argv=urllib.request.urlopen,sys.argv
  def urlopen(url,timeout=None):
   path=str(url).split('/root/',1)[1]
   if path not in data:raise urllib.error.HTTPError(str(url),404,'absent',{},None)
   return io.BytesIO(data[path])
  buf=io.StringIO()
  try:
   urllib.request.urlopen=urlopen;sys.argv=['restore.py','--revision','test','--catalog','catalog.json']
   with contextlib.redirect_stdout(buf):runpy.run_path(str(R/'recovery-support'/'restore.py'),run_name='__main__')
  finally:urllib.request.urlopen=old_url;sys.argv=old_argv
  result=json.loads(buf.getvalue().strip());out=d/'out'
  assert (out/'native-reference.exit').exists()==(expect=='complete'),result
  assert (out/'normal.exit').exists()==(expect in ('complete','prefix')),result
  if expect=='complete':assert (out/'race.exit').read_bytes()==b'0\n' and (out/'native-reference.txt').read_bytes()==normal+race
  if expect=='prefix':assert not (out/'race.exit').exists() and (out/'normal.txt').read_bytes()==normal
  return dict(case=name,exact=True,status=result['status'])
for x in [('partial exact',good_normal,'prefix'),('partial missing PASS',good_normal|{prefix+'out/normal.txt':b'not pass'},'hold'),('different incumbent',good_normal|{prefix+'incumbent_test.go':b'other'},'hold'),('missing race',good_all|{prefix+'out/race.exit':b'1\n'},'hold'),('combined differs',good_all|{prefix+'out/native-reference.txt':normal},'hold'),('complete',good_all,'complete')]:
 print(json.dumps(arm(*x)))
