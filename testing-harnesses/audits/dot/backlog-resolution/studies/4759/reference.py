import pathlib,sys,json,struct,duckdb,decimal
sys.path.insert(0,str(pathlib.Path('studies/4740').resolve()));source=pathlib.Path('studies/4740/reference.py').read_text();g={};exec(source[:source.index('\nif __name__')],g);Columns=g['Columns'];readmeta=g['readmeta'];sha=g['sha'];Stats=g['Stats'];p=pathlib.Path('studies/4753/reference.py').read_text();h={};exec(p[:p.index('\nout=run')],h);catalog=h['catalog']
def raw(t,v):
 k=t['id'];w={10:1,11:1,12:2,13:4,14:8,22:4,23:8,28:1,29:2,30:4,31:8,50:16}.get(k)
 if k==21:
  precision=t['info']['precision'];w=2 if precision<=4 else 4 if precision<=9 else 8 if precision<=18 else 16
 if k in (22,23):return v if isinstance(v,str) else struct.pack('<f' if k==22 else '<d',v).hex()
 if k==50 and isinstance(v,list):v=(v[0]<<64)+v[1]
 if k==21 and isinstance(v,decimal.Decimal):v=int(v.scaleb(t['info']['scale']))
 return (int(v)&((1<<(w*8))-1)).to_bytes(w,'little').hex()
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4758/out/source.json')):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];c=duckdb.connect(str(root/a['file']),read_only=True);x=catalog(z)[0];p=x['tablePointer'];stats=Stats(readmeta(z,p['pointer'],p['offset'])).table(x['columns']);rows=[]
 for rid,rg in enumerate(stats['groups']):
  for i,(col,p) in enumerate(zip(x['columns'],rg['dataPointers'])):
   q=Columns(readmeta(z,p['pointer'],p['offset'])).column(col['type']);v=q['segments'];
   if i==0:continue
   assert len(v)==1 and v[0]['codec']==2 and v[0]['block']['block']==-1;s=v[0];b=s['stats'];d=b['data'];name=col['name'];values=c.execute('select count('+name+'),min('+name+'),max('+name+') from t').fetchone();has=values[0]>0;assert b['hasValue']==has;constant=None
   if has:
    assert d['min'] is not None and raw(col['type'],d['min'])==raw(col['type'],values[1])==raw(col['type'],values[2]);constant=raw(col['type'],d['min'])
   rows.append(dict(column=i,name=name,type=col['type'],count=s['count'],hasValue=has,hasNull=b['hasNull'],raw=constant,visibleNonNull=values[0],validityCodec=q['children'][0]['segments'][0]['codec']))
 c.close();out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],rows=rows))
print(json.dumps(out,separators=(',',':')))
