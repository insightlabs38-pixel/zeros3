# real rows -> CSV/JSONL + schema for zeros3 typed (run with the venv, trusted lab tools)
import sys,json,csv,datetime,xml.etree.ElementTree as ET,base64,os
import pyarrow.parquet as pq
S=sys.argv[1]; O=sys.argv[2]; os.makedirs(O,exist_ok=True)
def w(n,sch,rows):
    json.dump(sch,open(f'{O}/{n}.schema.json','w'))
    with open(f'{O}/{n}.jsonl','w') as f:
        for r in rows: f.write(json.dumps(r,ensure_ascii=False,separators=(',',':'))+'\n')
# taxi: key pickup time, row number (the source has no key)
t=pq.read_table(S+'/taxi/yellow_2024-01.parquet').slice(0,200000)
ty={}
for f in t.schema:
    s=str(f.type); ty[f.name]='timestamp' if 'timestamp' in s else 'int32' if s=='int32' else 'int64' if s=='int64' else 'float64' if s=='double' else 'text'
def conv(k,v): return v.strftime('%Y-%m-%dT%H:%M:%S.%fZ') if k=='timestamp' and v is not None else v
rows=[{'row':i,**{k:conv(ty[k],v) for k,v in r.items()}} for i,r in enumerate(t.to_pylist())]
w('taxi',{'fields':[{'name':'row','type':'int64'}]+[{'name':k,'type':v,**({} if k=='tpep_pickup_datetime' else {'nullable':True})} for k,v in ty.items()],'key':['tpep_pickup_datetime','row']},rows)
# StackExchange posts
P=[('Id','int64'),('PostTypeId','int32'),('ParentId','int64'),('AcceptedAnswerId','int64'),('CreationDate','timestamp'),('Score','int32'),('ViewCount','int64'),('OwnerUserId','int64'),('OwnerDisplayName','text'),('LastEditorUserId','int64'),('LastEditorDisplayName','text'),('LastEditDate','timestamp'),('LastActivityDate','timestamp'),('ClosedDate','timestamp'),('CommunityOwnedDate','timestamp'),('Title','text'),('Tags','text'),('AnswerCount','int32'),('CommentCount','int32'),('FavoriteCount','int32'),('ContentLicense','text'),('Body','text')]
d=dict(P)
for site in ('beer','computergraphics'):
    out=[]
    for e in ET.parse(f'{S}/se/{site}/Posts.xml').getroot():
        a=e.attrib; assert not set(a)-set(d),set(a)-set(d)
        out.append({k:int(v) if d[k][:3]=='int' else v+'Z' if d[k]=='timestamp' else v for k,v in a.items()})
    w('posts-'+site,{'fields':[{'name':k,'type':v,**({} if k=='Id' else {'optional':True})} for k,v in P],'key':['Id']},out)
# OWID: wide, sparse; key country/date or country/year
for n,key,cols in (('covid',['iso_code','date'],60000),('co2',['country','year'],60000)):
    rd=csv.reader(open(f'{S}/owid/{n}.csv')); h=next(rd)
    text={'iso_code','continent','location','date','tests_units','country'}
    sch={'fields':[{'name':k,'type':'text' if k in text else 'int32' if k=='year' else 'float64',**({} if k in key else {'nullable':True})} for k in h],'key':key}
    rows=[]
    for i,r in zip(range(cols),rd): rows.append({k:(None if v=='' else v if k in text else int(v) if k=='year' else float(v)) for k,v in zip(h,r)})
    w(n,sch,rows)
# CIFAR: small binary images
t=pq.read_table(S+'/img/cifar10_test.parquet').slice(0,6000).to_pylist()
w('cifar',{'fields':[{'name':'n','type':'int32'},{'name':'label','type':'int32'},{'name':'png','type':'binary'}],'key':['n']},[{'n':i,'label':r['label'],'png':base64.b64encode(r['img']['bytes']).decode()} for i,r in enumerate(t)])
