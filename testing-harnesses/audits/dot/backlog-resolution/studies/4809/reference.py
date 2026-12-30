import pathlib,sys,json,struct,csv,hashlib,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for a in json.load(open('studies/4808/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 p=(d/'vm.bin').read_bytes();headers=(d/'headers.bin').read_bytes();n=len(headers)//24;assert len(p)%8192==len(headers)%24==0
 rows=list(csv.DictReader(open(d/'visibility.csv')));assert len(rows)==n
 bits=[];flags=[]
 for i,r in enumerate(rows):
  assert int(r['blkno'])==i
  pg,o=divmod(i,32672);b=(p[pg*8192+24+o//4]>>((o%4)*2))&3 if pg<len(p)//8192 else 0
  flag=bool(struct.unpack_from('<H',headers,i*24+10)[0]&4)
  assert b in (0,1,3) and bool(b&1)==(r['all_visible']=='t') and bool(b&2)==(r['all_frozen']=='t') and flag==(r['pd_all_visible']=='t')
  bits.append(b);flags.append(flag)
 counts=collections.Counter(bits);queries=[]
 for off,c in [(0,0),(0,1),(n//2-8,31),(n-17,17),(32664,30),(32672,1),(0,n)]:
  raw=bytes(bits[off:off+c]);pages=set(i//32672 for i in range(off,off+c) if i//32672<len(p)//8192);queries.append(dict(offset=off,count=c,sha=sha(raw),physical=8192*len(pages)))
 out.append(dict(stage=a['stage'],sourceSHA=sha(p),sourceBytes=len(p),heapPages=n,clear=counts[0],visibleOnly=counts[1],frozen=counts[3],headerVisible=sum(flags),ranges=queries))
print(json.dumps(out,separators=(',',':')))
