import pathlib,json,struct,hashlib,re
out=[]
for label,ref,stderr in [('switched','studies/4834/out/reference.json','studies/4844/out/continuous.stderr'),('continuous','studies/4842/out/reference.json','studies/4841/out/continuous.stderr')]:
 a=json.load(open(ref));r=[x for d in a for x in d['records']];text=pathlib.Path(stderr).read_text();v=re.search(r'invalid record length at ([0-9A-F]+)/([0-9A-F]+)',text);assert v;end=int(v[1],16)<<32|int(v[2],16);assert r[-1]['lsn']<end
 for x,y in zip(r,r[1:]):assert y['prev']==x['lsn']
 sha=hashlib.sha256(b''.join(struct.pack('<Q',x['lsn'])+bytes.fromhex(x['sha']) for x in r)).hexdigest()
 out.append(dict(label=label,first=r[0]['lsn'],end=end,records=len(r),raw=sum(x['total'] for x in r),switches=sum(x['rmid']==0 and x['info']&0xf0==0x40 for x in r),sha=sha))
print(json.dumps(out,separators=(',',':')))
