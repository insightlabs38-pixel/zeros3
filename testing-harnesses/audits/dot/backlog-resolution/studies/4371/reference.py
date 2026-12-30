"""Exact forward HCOMPRESS recipes and canonical PLIO on new non-aligned source holdout."""
import pathlib,sys,json,numpy as np
s=pathlib.Path('studies/4363/reference.py').read_text();exec(s[:s.index('rows=[]\nfor f in meta:')]);hencode=encode
s=pathlib.Path('studies/4365/reference.py').read_text();exec(s[s.index('def decode('):s.index('rows=[]\nfor idx')]);pencode=encode
source=pathlib.Path(sys.argv[1]);derived=pathlib.Path(sys.argv[2])
manifest=json.loads(pathlib.Path('studies/4369/out/result.json').read_text());rows=[]
for typ,metaName in [('HCOMPRESS_1','hmeta'),('PLIO_1','pmeta')]:
 for f in json.loads(pathlib.Path(f'studies/4369/out/{metaName}.json').read_text()):
  p=next(q for q in manifest if q['algo']==typ and f['file']==f'{q["file"]}-{q["hdu"]}-{typ}.fits')
  b=(derived/f['file']).read_bytes();assert sha(b)==f['sourceSHA']
  main=(source/p['file']).read_bytes();info=next(q for q in fit['sources'] if q['name']==p['file'])['physical'][p['hdu']]
  w=info['bitpix']//8;nx,ny=info['axes'];raw=main[info['data']:info['data']+info['logical']];assert sha(raw)==f['rawSHA'];image=np.frombuffer(raw,dtype='>i'+str(w)).reshape(ny,nx);tx,ty=f['tile'];gx=(nx+tx-1)//tx
  tiles=[]
  for q in f['tiles']:
   i=q['row'];x,y=i%gx*tx,i//gx*ty;dx,dy=min(tx,nx-x),min(ty,ny-y);a=image[y:y+dy,x:x+dx];z=b[q['offset']:q['offset']+q['wireBytes']]
   assert sha(a.tobytes())==q['decodedSHA'] and sha(z)==q['wireSHA']
   if typ=='HCOMPRESS_1':
    scale,depths,modes=read_recipe(z);assert hencode(a.astype('=i8'),scale,depths,modes)==z
    packed=bytearray((len(modes)+7)//8)
    for j,v in enumerate(modes):
     if v:packed[j//8]|=1<<(j%8)
    recipe=bytes((scale,*depths))+bytes(packed)
   else:
    assert pencode(a.ravel().tolist(),False)==z;recipe=b''
   tiles.append(dict(row=i,wireSHA=sha(z),recipe=recipe.hex(),recipeSHA=sha(recipe),recipeBytes=len(recipe),wireBytes=len(z),count=q['count']))
  rows.append(dict(file=f['file'],tiles=tiles,type=typ));print(typ,f['file'],len(tiles),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'totals':{k:dict(tiles=sum(len(r['tiles']) for r in rows if r['type']==k),pixels=sum(t['count'] for r in rows if r['type']==k for t in r['tiles']),wire=sum(t['wireBytes'] for r in rows if r['type']==k for t in r['tiles']),recipes=sum(t['recipeBytes'] for r in rows if r['type']==k for t in r['tiles'])) for k in ('HCOMPRESS_1','PLIO_1')}},separators=(',',':')))
