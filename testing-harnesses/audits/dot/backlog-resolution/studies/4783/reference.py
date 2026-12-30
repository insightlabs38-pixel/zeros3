import pathlib,sys,json,struct,duckdb
sys.path.insert(0,str(pathlib.Path('studies/4740').resolve()));p=pathlib.Path('studies/4740/reference.py').read_text();g={};exec(p[:p.index('\nif __name__')],g);Columns=g['Columns'];readmeta=g['readmeta'];sha=g['sha'];Stats=g['Stats'];p=pathlib.Path('studies/4753/reference.py').read_text();h={};exec(p[:p.index('\nout=run')],h);catalog=h['catalog']
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4773/out/source.json')):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];x=catalog(z)[0];p=x['tablePointer'];stats=Stats(readmeta(z,p['pointer'],p['offset'])).table(x['columns']);c=duckdb.connect(str(root/a['file']),read_only=True);visible=dict(c.execute('select rowid,k from t').fetchall());c.close();rows=[]
 for rid,rg in enumerate(stats['groups']):
  p=rg['dataPointers'][0];q=Columns(readmeta(z,p['pointer'],p['offset'])).column(x['columns'][0]['type']);assert len(q['children'][0]['segments'])==1;start=rg['start']
  for j,s in enumerate(q['segments']):
   assert s['codec']==1 and s['block']['block']>=0;n=s['count']*8;b=s['block'];at=12288+b['block']*65536+8+b['offset'];raw=z[at:at+n];assert len(raw)==n and (s['byteSize'] is None or s['byteSize']==n);checked=0
   for i,k in enumerate(struct.iter_unpack('<q',raw)):
    if start+i in visible:assert k[0]==visible[start+i];checked+=1
   rows.append(dict(rowGroup=rid,column=0,path=[],segment=j,codec=1,legacy=s['byteSize'] is None,bytes=n,sourceSHA=sha(raw),visibleChecked=checked));start+=s['count']
 out.append(dict(profile=a['profile'],lane='key',file=a['file'],sourceSHA=a['sourceSHA'],rows=rows))
for lane,ref in [('roaring','reference.json'),('constant','constant.json')]:
 for a in json.load(open('studies/4762/out/'+ref)):
  rows=[dict(rowGroup=x['rowGroup'],column=x['column'],path=[0],segment=0,codec=13,legacy=a['profile']=='v1.5.0',bytes=x['bytes'],sourceSHA=x['sourceSHA'],visibleChecked=x['count']) for x in a['rows']];out.append(dict(profile=a['profile'],lane=lane,file=a['profile']+'.duckdb',sourceSHA=a['sourceSHA'],rows=rows))
print(json.dumps(out,separators=(',',':')))
