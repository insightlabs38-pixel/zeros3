import pathlib,sys,json
p=pathlib.Path('studies/4297/reference.py').read_text();exec(p[:p.index('result=[]\nfor name in names:')])
out=pathlib.Path(sys.argv[2]);rows=[]
for f in json.loads(pathlib.Path('studies/4298/out/result.json').read_text()):
 b=(out/f['file']).read_bytes();assert sha(b)==f['sha'];q=parse(b);assert q['status']=='verified physical';pix=q['pixel'];d=pydicom.dcmread(out/f['file']);r=d.get_item(Tag(0x7fe00010));assert r.value_tell==pix['offset'] and sha(r.value)==pix['rawSHA'];refs=list(generate_fragments(r.value));assert [sha(z) for z in refs[1:]]==[x['sha'] for x in pix['fragments']]
 if f['kind'].startswith('empty'):assert pix['frameLayout']=='unproved without offsets'
 else:assert [x['sha'] for x in pix['frames']]==f['frameSHA']
 rows.append(dict(file=f['file'],sourceSHA=f['sha'],bytes=len(b),**q))
print(json.dumps(rows,separators=(',',':')))
