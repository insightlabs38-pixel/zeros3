import pathlib,sys,json,struct,hashlib,duckdb
root=pathlib.Path(sys.argv[1]);out=[];src=json.load(open('studies/4717/out/source.json'))['rows'];panel=json.load(open('studies/4757/out/reference.json'))
def digest(rows):
 h=hashlib.sha256()
 for rid,i,g,v,s in rows:
  h.update(struct.pack('<Qqi',rid,i,g));h.update(b'\0' if v is None else b'\1'+struct.pack('<d',v));h.update(b'\0' if s is None else b'\1'+struct.pack('<Q',len(s.encode()))+s.encode())
 return h.hexdigest()
for a,x in zip(src,panel):
 assert a['profile']==x['profile'];c=duckdb.connect(str(root/a['file']),read_only=True);rows=[]
 for q in x['selected']:
  s,k=q['start'],q['count'];r=c.execute('select rowid,id,group_id,value,label from fact where rowid>=? and rowid<? order by rowid',[s,s+k]).fetchall();rows.append(dict(start=s,count=k,visible=len(r),sha=digest(r)))
 c.close();out.append(dict(profile=a['profile'],file=a['file'],sourceSHA=a['sourceSHA'],ranges=rows))
print(json.dumps(out,separators=(',',':')))
