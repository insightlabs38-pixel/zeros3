import pathlib,sys,gzip,hashlib,json,struct
root=pathlib.Path(sys.argv[1]);oracle=json.load(open('studies/3346/out/oracle.json'));out=[]
for o in oracle:
 b=(root/(o['corpus']+'.gz')).read_bytes();assert hashlib.sha256(b).hexdigest()==o['source_sha'];lines=gzip.decompress(b).splitlines();D,W,N=map(int,lines[:3]);assert len(lines)==N+3;held=set(o['heldout']);mp={};j=0
 for i in range(D):
  if i not in held:mp[i]=j;j+=1
 assert j==o['documents'] and W==o['dimensions'];trip=[];rows=set()
 for l in lines[3:]:
  r,c,v=map(int,l.split());r-=1;c-=1
  if r in mp:trip.append((c,mp[r],v));rows.add(mp[r])
 h=hashlib.sha256();h.update(b'ZeroS3 sparse count values v1\x00');h.update(struct.pack('<QQ',j,W))
 for c,r,v in sorted(trip):h.update(struct.pack('<QQQ',c,r,v))
 out.append(dict(corpus=o['corpus'],archive_sha=o['source_sha'],source_sha=h.hexdigest(),rows=j,dims=W,nonzero=len(trip),norm_rows=len(rows),heldout=o['heldout']))
print(json.dumps(out,indent=2))
