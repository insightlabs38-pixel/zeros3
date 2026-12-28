import pathlib,struct,hashlib,zstandard,json,sys,numpy as np
zd=zstandard.ZstdDecompressor()
def sha(b):return hashlib.sha256(b).hexdigest()
p=next((pathlib.Path(sys.argv[1])/'__fragments').iterdir());raws=[];b=(p/'a0.tdb').read_bytes();pos=0
while pos<len(b):
 c,n,w,m=struct.unpack_from('<QIII',b,pos);assert c==1 and m==0 and n==w;pos+=20;raws.append(b[pos:pos+w]);pos+=w
b=(p/'a8.tdb').read_bytes();pos=0;out=[]
while pos<len(b):
 start=pos;c,n,w,m=struct.unpack_from('<QIII',b,pos);assert c==1 and m==24;pos+=20;meta=b[pos:pos+m];pos+=m;s=b[pos:pos+w];pos+=w
 nm,nd,mo,mw,do,dw=struct.unpack('<6I',meta);assert (nm,nd)==(1,1) and mw+dw==w;prior=zd.decompress(s[:mw],max_output_size=mo);payload=zd.decompress(s[mw:],max_output_size=do);assert struct.unpack('<4I',prior)==(0,1,n,len(payload));width=payload[0];count=struct.unpack_from('<Q',payload,1)[0];assert count*2==n and count>0 and width<=16
 heads=min(count,2);values=list(struct.unpack_from('<'+'h'*heads,payload,9));head=9+heads*2;body=payload[head:];assert len(body)%8==0;bits=''.join(f'{v:064b}' for v in struct.unpack('<'+'Q'*(len(body)//8),body));needed=(count-heads)*(width+1);assert len(bits)==(needed+63)//64*64 and set(bits[needed:])<={'0'};dd=[]
 for j in range(count-heads):
  word=int(bits[j*(width+1):(j+1)*(width+1)],2);magnitude=word&((1<<width)-1);delta=-magnitude if word>>width else magnitude;dd.append(delta);v=2*values[-1]-values[-2]+delta;assert -32768<=v<=32767;values.append(v)
 raw=struct.pack('<'+'h'*count,*values);assert raw==raws[len(out)]
 replay=''.join(f'{(1<<width if d<0 else 0)|abs(d):0{width+1}b}' for d in dd);replay+='0'*((-len(replay))%64);packed=struct.pack('<'+'Q'*(len(replay)//64),*(int(replay[k:k+64],2) for k in range(0,len(replay),64)));assert payload[:head]+packed==payload
 out.append(dict(tile=len(out),byte_range=[start,pos],count=count,bits=width,head_bytes=head,words=len(body)//8,decoded_sha=sha(raw),inner_sha=sha(payload),exact_inverse=True))
print(json.dumps(out,indent=2))
