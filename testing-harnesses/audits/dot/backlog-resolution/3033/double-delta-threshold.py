import pathlib,sys,struct,hashlib,json,zstandard,numpy as np
p=next((pathlib.Path(sys.argv[1])/'__fragments').iterdir());oracle=json.load(open('studies/3032/out/result.json'));zd=zstandard.ZstdDecompressor();out=[]
def sha(b):return hashlib.sha256(b).hexdigest()
for i,row in enumerate(oracle):
 width=row['width'];fmt={2:'h',4:'i',8:'q'}[width];b=(p/f'a{i}.tdb').read_bytes();rr=[]
 for x in row['tiles']:
  start,end=x['byte_range'];v=b[start:end];c,n,w,m=struct.unpack_from('<QIII',v);assert c==1 and m==24 and 20+m+w==len(v);nm,nd,mo,mw,do,dw=struct.unpack_from('<6I',v,20);assert (nm,nd)==(1,1);s=v[20+m:];prior=zd.decompress(s[:mw],max_output_size=mo);inner=zd.decompress(s[mw:],max_output_size=do);assert struct.unpack('<4I',prior)==(0,1,n,len(inner)) and sha(inner)==x['inner_sha'];bits=inner[0];count=struct.unpack_from('<Q',inner,1)[0];assert count*width==n
  if bits>=width*8-1:
   raw=inner[9:];assert len(raw)==n;mode='raw'
  else:
   h=min(count,2);head=9+h*width;values=list(struct.unpack_from('<'+fmt*h,inner,9));body=inner[head:];assert len(body)%8==0;stream=''.join(f'{v:064b}' for v in struct.unpack('<'+'Q'*(len(body)//8),body));needed=(count-h)*(bits+1);assert len(stream)==(needed+63)//64*64 and set(stream[needed:])<={'0'};dd=[]
   for j in range(count-h):
    word=int(stream[j*(bits+1):(j+1)*(bits+1)],2);a=word&((1<<bits)-1);delta=-a if word>>bits else a;dd.append(delta);values.append(2*values[-1]-values[-2]+delta)
   raw=struct.pack('<'+fmt*count,*values);replay=''.join(f'{(1<<bits if d<0 else 0)|abs(d):0{bits+1}b}' for d in dd);replay+='0'*((-len(replay))%64);packed=struct.pack('<'+'Q'*(len(replay)//64),*(int(replay[k:k+64],2) for k in range(0,len(replay),64)));assert inner[:head]+packed==inner;mode='delta'
  assert sha(raw)==x['raw_sha'];rr.append(dict(tile=x['tile'],bits=bits,count=count,type_bytes=width,mode=mode,decoded_sha=sha(raw),inner_sha=sha(inner)))
 out.append(dict(field=row['field'],tiles=rr))
print(json.dumps(out,indent=2))
