import pathlib,sys,json
sys.path.insert(0,str(pathlib.Path('studies/4740').resolve()))
# Prior simple parser supplies exact data pointer and stats schema; extend the child grammar only.
source=pathlib.Path('studies/4740/reference.py').read_text();g={};exec(source[:source.index("\nif __name__")],g);Columns=g['Columns'];readmeta=g['readmeta'];sha=g['sha']
class Nested(Columns):
 def column(self,t):
  assert self.peek()!=99;rows=self.opt(100,lambda:self.list(lambda:self.datapointer(t)),[]);children=[]
  if t['id']!=-1:children.append(self.prop(101,lambda:self.column({'id':-1})))
  if t['id']==101:children.append(self.prop(102,lambda:self.column(t['info']['child'])))
  if t['id']==100:
   self.field(102);cs=t['info']['children'];assert self.u()==len(cs);children.extend(self.column(c['type']) for c in cs)
  self.end();return dict(segments=rows,children=children)
codec={1:'Uncompressed',2:'Constant',3:'RLE',4:'Dictionary',5:'PFOR',6:'BitPacking',7:'FSST',8:'Chimp',9:'Patas',10:'ALP',11:'ALPRD',12:'ZSTD',13:'Roaring',14:'Empty Validity',15:'DICT_FSST'}
def flat(c,path):
 pos=0;rows=[]
 for j,s in enumerate(c['segments']):
  rows.append((str(path),j,codec[s['codec']],s['block']['block'],s['block']['offset'],pos,s['count']));pos+=s['count']
 for i,x in enumerate(c['children']):rows.extend(flat(x,path+[i]))
 return rows
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];cat=json.load(open('studies/4737/out/reference.json'))['rows'];geom=json.load(open('studies/4744/out/reference.json'));out=[]
for a,c,g in zip(src,cat,geom):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];tables=[]
 for e,t in zip([x for x in c['entries'] if x['kind']==1],g['tables']):
  assert e['name']==t['table'];res=[];ext=a[e['name']]
  for rid,rg in enumerate(t['result']['groups']):
   for i,(col,p) in enumerate(zip(e['columns'],rg['dataPointers'])):
    b=readmeta(z,p['pointer'],p['offset']);r=Nested(b)
    try:
     q=r.column(col['type']);got=flat(q,[i]);expected=[(x['column_path'],x['segment_id'],x['compression'],x['block_id'],x['block_offset'],x['start'],x['count']) for x in ext if x['row_group_id']==rid and x['column_id']==i];assert got==expected,(got,expected);res.append(dict(rowGroup=rid,column=i,consumed=r.i,segments=len(got),receipt=q))
    except (AssertionError,ValueError,KeyError) as ex:res.append(dict(rowGroup=rid,column=i,unsupportedOffset=r.i,error=str(ex)[:1000],nextBytes=b[r.i:r.i+32].hex()))
  tables.append(dict(table=e['name'],columns=res))
 out.append(dict(profile=a['profile'],tables=tables))
print(json.dumps(out,separators=(',',':')))
