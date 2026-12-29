import ctypes as C,pathlib,sys,json,hashlib,subprocess,lzma,struct
base=pathlib.Path(sys.argv[1]);d=base/'zs-bcj-cross3618';out=d/'stream3619';out.mkdir(exist_ok=True)
lib=C.CDLL('liblzma.so.5')
apis={}
for arch in ('arm64','riscv64'):
 name='riscv'if arch=='riscv64'else arch;f=getattr(lib,'lzma_bcj_'+name+'_decode');f.argtypes=[C.c_uint32,C.POINTER(C.c_uint8),C.c_size_t];f.restype=C.c_size_t;apis[arch]=f
sha=lambda b:hashlib.sha256(b).hexdigest()
def vli(b,i):
 n=0
 for j in range(9):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:return n,i
 raise ValueError('vli')
def extract(blob,arch):
 hs=(blob[12]+1)*4;h=blob[12:12+hs];flags=h[1];i=2
 if flags&64:_,i=vli(h,i)
 if flags&128:_,i=vli(h,i)
 fs=[]
 for _ in range((flags&3)+1):
  id,i=vli(h,i);n,i=vli(h,i);fs.append((id,h[i:i+n]));i+=n
 assert [x[0]for x in fs]==[10 if arch=='arm64'else 11,33]
 start=int.from_bytes(fs[0][1],'little');dp=fs[1][1][0];dictionary=(2|(dp&1))<<(dp//2+11)
 at=12+hs;i=at
 while True:
  ctl=blob[i];i+=1
  if ctl==0:break
  if ctl in (1,2):n=int.from_bytes(blob[i:i+2],'big')+1;i+=2+n
  else:n=int.from_bytes(blob[i+2:i+4],'big')+1;i+=4+int(ctl>=192)+n
 pre=lzma.decompress(blob[at:i],format=lzma.FORMAT_RAW,filters=[dict(id=lzma.FILTER_LZMA2,dict_size=dictionary)])
 raw=subprocess.check_output(['xz','-dc'],input=blob);assert len(raw)==len(pre)
 return start,pre,raw
def decode_stream(pre,arch,start,chunk):
 f=apis[arch];pending=b'';pos=start;out=bytearray();max_tail=0
 for i in range(0,len(pre),chunk):
  data=pending+pre[i:i+chunk];buf=(C.c_uint8*len(data)).from_buffer_copy(data);n=f(pos&0xffffffff,buf,len(data));assert 0<=n<=len(data)
  assert n%(4 if arch=='arm64'else 2)==0
  out.extend(bytes(buf[:n]));pending=bytes(buf[n:]);pos+=n;max_tail=max(max_tail,len(pending));assert len(pending)<=(3 if arch=='arm64'else 7)
 out.extend(pending);return bytes(out),max_tail
rows=[]
prior=json.load(open(pathlib.Path(__file__).parent.parent/'3618/out/result.json'))
for x in prior['rows']:
 arch=x['arch'];blob=pathlib.Path(x['enc'][arch]['path']).read_bytes();start,pre,raw=extract(blob,arch);assert sha(raw)==x['raw_sha']
 for chunk in (127,4096,65536):
  q,tail=decode_stream(pre,arch,start,chunk);assert q==raw
  rows.append(dict(arch=arch,kind=x['tag'],start=start,chunk=chunk,size=len(raw),tail=tail,raw_sha=sha(raw),filtered_sha=sha(pre),wire_sha=sha(blob)))
for arch in ('arm64','riscv64'):
 data=(d/f'gofmt-{arch}-text.raw').read_bytes()[:65536]
 for start in (4096,0xfffff000):
  flag='riscv'if arch=='riscv64'else arch
  blob=subprocess.check_output(['xz','-6','--threads=1','--check=crc32','--'+flag+'=start='+str(start),'--lzma2=dict=65536','-c'],input=data)
  si,pre,raw=extract(blob,arch);assert si==start and raw==data
  (out/f'{arch}-{start}.xz').write_bytes(blob)
  for chunk in (1,3,5,7,31,4096):
   q,tail=decode_stream(pre,arch,start,chunk);assert q==raw
   rows.append(dict(arch=arch,kind='nonzero-control',start=start,chunk=chunk,size=len(raw),tail=tail,raw_sha=sha(raw),filtered_sha=sha(pre),wire_sha=sha(blob)))
print(json.dumps(dict(rows=rows),indent=2))
