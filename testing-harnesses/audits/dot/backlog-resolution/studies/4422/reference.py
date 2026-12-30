"""Independent raw PNG code and filter proof on standard grayscale/RGB(A) controls."""
import pathlib,sys,json,hashlib,struct,zlib,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
s=pathlib.Path('studies/4418/reference.py').read_text();exec(s[s.index('def paeth('):s.index('rows=[]\nfor q in')])
rows=[]
for q in json.load(open('studies/4421/out/result.json')):
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];m=messages(b)[0][0];f=m['fields'][0];ss={v['offset']:b[v['offset']:v['offset']+v['length']] for v in m['sections']};wire=ss[f['data']][5:];x,c,r=unpack_png(wire,q['points'],q['width'])
 assert sha(x.astype('>u4').tobytes())==q['knownCodeSHA'] and sha(x.astype('>f8').tobytes())==q['knownValueSHA'];assert len(set(r['filters']))==5
 rows.append(dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),width=q['width'],count=q['points'],ref=0.0,binary=0,decimal=0,codeSHA=q['knownCodeSHA'],valueSHA=q['knownValueSHA'],externalGRIB=q['status'],**r))
print(json.dumps({'rows':rows,'points':sum(r['count'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows)},separators=(',',':')))
