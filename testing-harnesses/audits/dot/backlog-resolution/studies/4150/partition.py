import contextlib,hashlib,io,json,pathlib,runpy,sys
base=pathlib.Path(sys.argv[1]);source=pathlib.Path(__file__).parents[1]/'4147'/'experiment.py'
sys.argv=[str(source),str(base)]
with contextlib.redirect_stdout(io.StringIO()) as buf:scope=runpy.run_path(str(source))
expected=source.with_name('out')/'result.json'
assert buf.getvalue().encode()==expected.read_bytes()
rows=[]
for name,parts in sorted(scope['partition'].items()):
 b=(base/name).read_bytes();cuts=sorted(parts);segments=[]
 for lo,hi in zip(cuts,cuts[1:]):
  if hi>lo:segments.append({'offset':lo,'size':hi-lo,'sha':hashlib.sha256(b[lo:hi]).hexdigest()})
 rows.append({'name':name,'size':len(b),'sha':hashlib.sha256(b).hexdigest(),'segments':segments})
print(json.dumps(rows,sort_keys=True,indent=2))
