import pathlib,sys,json,struct,csv,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\ndef items')],g);header=g['header'];sha=lambda b:hashlib.sha256(b).hexdigest();root=pathlib.Path(sys.argv[1]);out=[]
# PostgreSQL REL_17_12: 8 KiB, 64-bit MAXALIGN, 3 physical tree levels.
slots=4069;node0=28;leaf0=node0+4095
def fsm_block(logical):
 n=logical;physical=-1
 for _ in range(3):physical+=n+1;n//=slots
 return physical
for a in json.load(open('studies/4817/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 p=(d/'fsm.bin').read_bytes();rows=list(csv.DictReader(open(d/'free.csv')));n=len(rows);assert len(p)%8192==0
 pages=[]
 for i in range(len(p)//8192):
  b=p[i*8192:(i+1)*8192];h=header(b,i)
  if h:
   assert h['lower']==24 and h['upper']==h['special']==8192;nodes=b[node0:];assert len(nodes)==8164
   # Within-page maxima, not inter-page propagation (which can lag).
   bad=sum(nodes[j]!=max(nodes[j*2+1] if j*2+1<len(nodes) else 0,nodes[j*2+2] if j*2+2<len(nodes) else 0) for j in range(4095))
   pages.append(dict(block=i,root=nodes[0],badLocalMaxima=bad,sha=sha(b)))
  else:pages.append(dict(block=i,zero=True,sha=sha(b)))
 vals=[];cats=[]
 for i,r in enumerate(rows):
  assert int(r['blkno'])==i
  l,s=divmod(i,slots);pg=fsm_block(l);v=p[pg*8192+leaf0+s] if pg<len(p)//8192 else 0
  avail=8160 if v==255 else v*32
  assert avail==int(r['avail']),(a['stage'],i,pg,v,avail,r)
  vals.append(avail);cats.append(v)
 ranges=[]
 for off,c in [(0,0),(0,min(1,n)),(max(0,n//2-2),min(9,n-max(0,n//2-2))),(max(0,n-17),min(17,n)),(0,n)]+([(4060,30),(8130,30)] if n>8160 else []):
  raw=struct.pack('<'+'H'*c,*vals[off:off+c]);phys={fsm_block(i//slots) for i in range(off,off+c) if fsm_block(i//slots)<len(p)//8192};ranges.append(dict(offset=off,count=c,sha=sha(raw),physical=8192*len(phys)))
 out.append(dict(stage=a['stage'],sourceSHA=sha(p),sourceBytes=len(p),heapPages=n,fsmPages=pages,zeroSlots=cats.count(0),maxAvail=max(vals,default=0),ranges=ranges))
print(json.dumps(out,separators=(',',':')))
