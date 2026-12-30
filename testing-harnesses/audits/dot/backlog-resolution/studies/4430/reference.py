import pathlib,sys,json,hashlib,struct,math,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda b:int.from_bytes(b,'big')
s=pathlib.Path('studies/4427/reference.py').read_text();exec(s[s.index('def boxlist('):s.index('rows=[];held=[]')])
rows=[]
for q in json.load(open('studies/4428/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];boxes,nested,z=parse(b)
 rows.append(dict(file=q['file'],study=4428,sourceSHA=sha(b),bytes=len(b),producerStatus=q['status'],boxes=boxes,headerBoxes=nested,stream=z))
print(json.dumps({'rows':rows,'files':len(rows),'tileParts':sum(len(r['stream']['parts']) for r in rows),'wireBytes':sum(r['bytes'] for r in rows),'boxed':sum(bool(r['boxes']) for r in rows)},separators=(',',':')))
