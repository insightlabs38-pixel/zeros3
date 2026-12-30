"""Independent Steim-1/2 signed integer reconstruction from FDSN payloads."""
import struct
def signed(x,b):return x-(1<<b) if x>>(b-1) else x
def decode(data,count,encoding):
    assert encoding in (10,11) and len(data)%64==0 and count>0
    out=[];diffs=[];forms={};x0=xn=None
    for pos in range(0,len(data),64):
        words=struct.unpack_from('>16I',data,pos)
        if pos==0:x0,xn=signed(words[1],32),signed(words[2],32)
        for i in range(3 if pos==0 else 1,16):
            code=(words[0]>>(30-2*i))&3;v=words[i]
            if not code:continue
            if encoding==10:
                n,bits={1:(4,8),2:(2,16),3:(1,32)}[code];kind=f'{n}x{bits}'
            else:
                if code==1:n,bits=4,8
                elif code==2:
                    k=v>>30;assert k in (1,2,3);n,bits={1:(1,30),2:(2,15),3:(3,10)}[k]
                else:
                    k=v>>30;assert k in (0,1,2);n,bits={0:(5,6),1:(6,5),2:(7,4)}[k]
                kind=f'{n}x{bits}'
            forms[kind]=forms.get(kind,0)+1
            for j in range(n-1,-1,-1):diffs.append(signed((v>>(j*bits))&((1<<bits)-1),bits))
    assert len(diffs)>=count and x0 is not None
    out=[x0]
    for d in diffs[1:count]:out.append(signed((out[-1]+d)&0xffffffff,32))
    assert len(out)==count and out[-1]==xn,(count,out[-1],xn)
    return out,dict(forms=forms,firstDifference=diffs[0],availableDiffs=len(diffs),frames=len(data)//64,x0=x0,xn=xn)
