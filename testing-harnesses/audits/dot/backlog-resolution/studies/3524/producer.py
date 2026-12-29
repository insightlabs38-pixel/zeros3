import pathlib,sys,json,hashlib,lzma,os
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';out=d/'bcj3524';out.mkdir(exist_ok=True)
ref=json.load(open(pathlib.Path(__file__).parent.parent/'3519/out/result.json'));rows=[]
sha=lambda b:hashlib.sha256(b).hexdigest()
def vli(b,i):
 n=0
 for j in range(9):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:return n,i
 raise ValueError("VLI")
def extract(p):
 hs=(p[12]+1)*4;head=p[12:12+hs];flags=head[1];i=2
 if flags&64:_,i=vli(head,i)
 if flags&128:_,i=vli(head,i)
 fl=[]
 for _ in range((flags&3)+1):
  typ,i=vli(head,i);k,i=vli(head,i);pr=head[i:i+k];i+=k;fl.append((typ,pr))
 assert [x[0]for x in fl]==[4,33];start=int.from_bytes(fl[0][1],'little');dictprop=fl[1][1][0];dictionary=(2|(dictprop&1))<<(dictprop//2+11)
 at=12+hs;i=at
 while 1:
  ctl=p[i];i+=1
  if ctl==0:break
  if ctl in [1,2]:n=int.from_bytes(p[i:i+2],'big')+1;i+=2+n
  else:
   n=int.from_bytes(p[i+2:i+4],'big')+1;i+=4+int(ctl>=192)+n
 pre=lzma.decompress(p[at:i],format=lzma.FORMAT_RAW,filters=[{'id':lzma.FILTER_LZMA2,'dict_size':dictionary}]);raw=lzma.decompress(p);assert len(pre)==len(raw);return start,pre,raw
def save(tag,p):
 start,pre,raw=extract(p);name=f'{tag}-{len(rows)}';(out/(name+'.filtered')).write_bytes(pre);(out/(name+'.raw')).write_bytes(raw);(out/(name+'.xz')).write_bytes(p)
 rows.append(dict(name=name,start_offset=start,size=len(raw),filtered_sha=sha(pre),raw_sha=sha(raw),changed_bytes=sum(a!=b for a,b in zip(pre,raw))))
for x in ref['profiles']:
 if x['profile']!='xz-bcj':continue
 raw=(d/'xz-bcj-a.sqfs').read_bytes()
 for r in x['rows']:
  if r['filters'][0][0]!=4:continue
  p=None;at=0
  while 1:
   i=raw.find(b'\xfd7zXZ\0',at)
   if i<0:break
   q=raw[i:i+r['xz_size']]
   if sha(q)==r['xz_sha']:p=q;break
   at=i+1
  assert p is not None;save('actual',p)
# Real ELF slices with nonzero and near-wrap start offsets, plus tiny controls.
data=(d/'bin3518/bash').read_bytes()
for start in [0,4096,0x1031,0xfffffff0]:
 for size in [4,8192,65536]:
  raw=data[8192:8192+size];p=lzma.compress(raw,format=lzma.FORMAT_XZ,filters=[{'id':lzma.FILTER_X86,'start_offset':start},{'id':lzma.FILTER_LZMA2,'dict_size':65536}],check=lzma.CHECK_CRC32);save('control',p)
print(json.dumps(dict(rows=rows,actual=sum(r['name'].startswith('actual')for r in rows),controls=sum(r['name'].startswith('control')for r in rows)),indent=2))
