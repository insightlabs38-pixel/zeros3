import ast,hashlib,json,pathlib,random,struct,sys
# Reuse documented independent physical parser, not the external writer.
p=pathlib.Path('studies/4215/reference.py');tree=ast.parse(p.read_text())
m=ast.Module(body=[x for x in tree.body if isinstance(x,ast.FunctionDef) and x.name in ('sha','parse')],type_ignores=[])
exec(compile(m,str(p),'exec'))
root=pathlib.Path(sys.argv[1]);manifest=json.loads(pathlib.Path('studies/4216/out/result.json').read_text())['rows'];o=[]
for x in manifest:
 b=(root/x['file']).read_bytes();assert sha(b)==x['wireSHA']
 q=parse(b);assert q['version']==x['version'] and q['format']==x['format'] and q['pointOffset']==x['pointOffset'] and q['points']==x['records'] and q['pointSize']==x['width'] and q['compressed']==x['compressed']
 if not q['compressed']:assert q['physicalPointSHA']==x['rawSHA']
 o.append(dict(file=x['file'],sourceSHA=x['wireSHA'],size=len(b),physical=q,oracleGeometryMatch=True,oracleRawPointExact=not q['compressed']))
print(json.dumps(o,separators=(',',':')))
