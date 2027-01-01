# StackExchange PostHistory -> generations of a posts table as they really happened: {"ops":[...]} per line of typed operations
import sys,json,xml.etree.ElementTree as ET,collections
site,out,n=sys.argv[1],sys.argv[2],int(sys.argv[3])
ev=[]
for e in ET.parse(f'{site}/PostHistory.xml').getroot():
    a=e.attrib; k=int(a['PostHistoryTypeId'])
    if k in (1,2,3,4,5,6,7,8,9): ev.append((a['CreationDate'],int(a['Id']),int(a['PostId']),k,a.get('Text',''),a.get('UserId'),a.get('Comment')))
ev.sort(); rows={}; cut=len(ev)*3//4; gens=[]; 
def flush(ids):
    gens.append([rows[i] for i in sorted(ids)])
ids=set(); step=max(1,(len(ev)-cut)//n)
for i,(at,_,p,k,text,user,com) in enumerate(ev):
    r=dict(rows.get(p) or {'id':p,'created':at+'Z','revisions':0})
    f={1:'title',4:'title',7:'title',2:'body',5:'body',8:'body',3:'tags',6:'tags',9:'tags'}[k]
    r[f]=text; r['edited']=at+'Z'; r['revisions']+=1
    if user: r['editor']=int(user)
    if com and k>3: r['comment']=com
    rows[p]=r; ids.add(p)
    if i==cut or i>cut and (i-cut)%step==0: flush(ids); ids=set()
if ids: flush(ids)
with open(out,'w') as fo:
    for g in gens: fo.write(json.dumps(g,ensure_ascii=False,separators=(',',':'))+'\n')
print(site,len(ev),'events',len(rows),'posts',len(gens),'generations',[len(g) for g in gens][:6])
