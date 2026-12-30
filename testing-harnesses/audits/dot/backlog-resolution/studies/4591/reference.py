"""Independent HFS+ on two actual original decoded Apple partition images."""
import pathlib,sys,json,hashlib,contextlib,io
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();meta=json.load(open('studies/4590/out/result.json'))['rows'];rows=[]
src=pathlib.Path('studies/4584/reference.py').read_text()
old="q=json.load(open('studies/4583/out/acquire.txt'))[0]"
assert src.count(old)==1
for q in meta:
 p=root/q['file'];expected=next(x['sha'] for x in q['entries'] if x['type']=='48465300-0000-11aa-aa11-00306543ecac');assert sha((p/'hfsplus.raw').read_bytes())==expected
 s=src.replace(old,"q={'sha':"+repr(expected)+"}");sys.argv=['studies/4584/reference.py',str(p)];buf=io.StringIO()
 with contextlib.redirect_stdout(buf):exec(compile(s,'studies/4584/reference.py','exec'),{})
 x=json.loads(buf.getvalue());rows.append(dict(file=q['file'],**x))
print(json.dumps(dict(rows=rows),separators=(',',':')))
