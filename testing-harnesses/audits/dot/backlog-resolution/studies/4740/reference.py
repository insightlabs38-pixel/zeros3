import pathlib,sys,json,struct,hashlib
sys.path.insert(0,str(pathlib.Path('studies/4739').resolve()))
from reference import Stats,readmeta,sha
class Columns(Stats):
 def base(self,t):
  if t['id']==-1:
   hn=self.prop(100,self.boolean);hv=self.prop(101,self.boolean);d=self.prop(102,self.u);self.field(103);self.end();self.end();return dict(hasNull=hn,hasValue=hv,distinct=d,data={})
  return super().base(t)
 def datapointer(self,t):
  old=self.opt(100,self.u);count=self.opt(101,self.u,0);p=self.prop(102,self.block);codec=self.prop(103,self.u);stats=self.prop(104,lambda:self.base(t));state=self.opt(105,self.boolean,False)
  if state: raise ValueError(('unsupported segment state',self.i,codec,self.b[self.i:self.i+48].hex()))
  size=self.opt(106,lambda:self.nullable(self.u));self.end();return dict(oldStart=old,count=count,block=p,codec=codec,stats=stats,byteSize=size)
 def column(self,t):
  assert self.peek()!=99;rows=self.opt(100,lambda:self.list(lambda:self.datapointer(t)),[]);children=[]
  if t['id']!=-1: children.append(self.prop(101,lambda:self.column({'id':-1})))
  self.end();return dict(segments=rows,children=children)
if __name__=='__main__':
 root=pathlib.Path(sys.argv[1]);out=[];cat=json.load(open('studies/4738/out/reference.json'))['rows'];stats=json.load(open('studies/4739/out/reference.json'))
 for r,s in zip(cat,stats):
  z=(root/r['profile']).read_bytes();assert sha(z)==r['sourceSHA']; table=next(x for x in r['entries'] if x['kind']==1); cols=[]
  for g in s['receipt']['groups']:
   for i,(col,p) in enumerate(zip(table['columns'],g['dataPointers'])):
    b=readmeta(z,p['pointer'],p['offset']);parser=Columns(b);res=parser.column(col['type']);cols.append(dict(column=col['name'],rowStart=g['start'],consumed=parser.i,receipt=res))
  manifest=4724 if r['profile']=='strings.duckdb' else 4734; expected=json.load(open(f'studies/{manifest}/out/source.json'))['rows']; got=[]; codec={2:'Constant',3:'RLE',6:'BitPacking',14:'Empty Validity',15:'DICT_FSST'}
  for i,c in enumerate(cols):
   for child, rec in [(False,c['receipt']),(True,c['receipt']['children'][0])]:
    start=c['rowStart'];path=f'[{i}, 0]' if child else f'[{i}]'
    for j,v in enumerate(rec['segments']):
     got.append((path,j,codec[v['codec']],v['block']['block'],v['block']['offset'],start,v['count']));start+=v['count']
     if v['block']['block']>=0: assert v['byteSize']>0 and v['block']['offset']+v['byteSize']<=65536-8
  want=[(x['column_path'],x['segment_id'],x['compression'],x['block_id'],x['block_offset'],x['start'],x['count']) for x in expected];assert got==want,(r['profile'],got,want)
  out.append(dict(profile=r['profile'],columns=cols,segmentCount=len(got),physicalBytes=sum(v['byteSize'] for c in cols for rec in [c['receipt'],c['receipt']['children'][0]] for v in rec['segments'] if v['block']['block']>=0)))
 print(json.dumps(out,separators=(',',':')))
