"""Normalize independently verified source physical directories for receipt qualification."""
import pathlib,sys,json,hashlib,math,struct,bisect,random,collections,zlib
s=pathlib.Path('studies/4482/reference.py').read_text();exec(s[:s.index('idx=struct.Struct')])
roots=[pathlib.Path(p) for p in sys.argv[1:]];old=json.load(open('studies/4482/out/result.json'))['rows'];assert len(old)==len(items);rows=[]
names={p.name:p for r in roots for p in r.glob('*.h5')}
for item,result in zip(items,old):
 study,file,source,shape,chunk,cs,obj=item;assert (study,file,obj)==(result['study'],result['file'],result['object']);p=names[file];b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==source;entries=[]
 for c in cs:
  xy=c.get('coordinates',[c.get('row'),c.get('col')]);a,n=c['offset'],c['wireBytes'];assert sha(b[a:a+n]).hex()==c['wireSHA'];entries.append(dict(coordinates=xy,offset=a,bytes=n,mask=c['mask'],sha=c['wireSHA']))
 entries.sort(key=lambda x:x['coordinates']);rows.append(dict(study=study,file=file,object=obj,sourceSHA=source,sourceBytes=len(b),shape=shape,chunk=chunk,entries=entries,variants=result['variants']))
print(json.dumps(rows,separators=(',',':')))
