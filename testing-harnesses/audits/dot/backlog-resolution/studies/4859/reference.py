import pathlib,sys,json,struct,csv,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4858/out/source.json'))
for f in m['files']:assert sha((root/f['file']).read_bytes())==f['sourceSHA']
p=(root/'heap.bin').read_bytes();data={};forms=collections.Counter();digitTotal=0
def numeric(b):
 global digitTotal
 h=struct.unpack_from('<H',b)[0];flags=h&0xc000
 if flags==0xc000:
  assert len(b)==2 and h in (0xc000,0xd000,0xf000);sign=h;weight=0;scale=(h&0x1f80)>>7;digits=[];form='special'
 elif flags==0x8000:
  sign=0x4000 if h&0x2000 else 0;scale=(h&0x1f80)>>7;weight=(h&0x3f)-(64 if h&64 else 0);digits=list(struct.unpack('<'+'H'*((len(b)-2)//2),b[2:]));form='short'
 else:
  sign=flags;scale=h&0x3fff;weight=struct.unpack_from('<h',b,2)[0];digits=list(struct.unpack('<'+'H'*((len(b)-4)//2),b[4:]));form='long'
 assert all(0<=x<10000 for x in digits);forms[form]+=1;digitTotal+=len(digits)
 return struct.pack('>HhHH',len(digits),weight,sign,scale)+struct.pack('>'+'H'*len(digits),*digits)
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==2;at=th['t_hoff'];key=q[at:at+4];at+=4
  if th['t_bits'] and th['t_bits'][1]=='0':v='-';forms['null']+=1
  else:
   if q[at]&1:n=q[at]>>1;assert n>=3;raw=q[at+1:at+n];at+=n
   else:at=(at+3)//4*4;n=struct.unpack_from('<I',q,at)[0];assert n&3==0;n>>=2;raw=q[at+4:at+n];at+=n
   v=numeric(raw).hex()
  assert at==len(q);data[f"({b},{x['lp']})"]=[key[::-1].hex(),v]
rows=list(csv.reader(open(root/'oracle.csv')))[1:];hash=hashlib.sha256()
for r in rows:
 assert data[r[0]]==r[1:],(r,data[r[0]])
 if r[2]=='-':hash.update(b'\0')
 else:b=bytes.fromhex(r[2]);hash.update(b'\1'+struct.pack('<I',len(b))+b)
print(json.dumps(dict(sourceSHA=sha(p),sourceBytes=len(p),rows=len(rows),forms=dict(forms),digits=digitTotal,digest=hash.hexdigest()),separators=(',',':')))
