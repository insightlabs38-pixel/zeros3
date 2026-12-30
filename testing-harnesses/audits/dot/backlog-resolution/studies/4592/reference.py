import pathlib,sys,json,hashlib,contextlib,io
root=pathlib.Path(sys.argv[1]);sha=lambda z:hashlib.sha256(z).hexdigest();ext=json.load(open('studies/4591/out/result.json'))['rows'];src=pathlib.Path('studies/4585/reference.py').read_text();needle="ext=json.load(open('studies/4584/out/result.json'))";assert src.count(needle)==1
rows=[]
for q in ext:
 p=root/q['file'];assert sha((p/'hfsplus.raw').read_bytes())==q['fileSHA'];s=src.replace(needle,'ext='+repr(q));sys.argv=['studies/4585/reference.py',str(p)];buf=io.StringIO()
 with contextlib.redirect_stdout(buf):exec(compile(s,'studies/4585/reference.py','exec'),{})
 x=json.loads(buf.getvalue());rows.append(dict(file=q['file'],**x))
print(json.dumps(dict(rows=rows),separators=(',',':')))
