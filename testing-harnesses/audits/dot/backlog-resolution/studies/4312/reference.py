"""Original scalar JPEG-LS T.87 lossless, non-interleaved reference.
The external engines are used only to construct/check independent fixtures."""
import pathlib,sys,json,struct,hashlib,array
J=(0,0,0,0,1,1,1,1,2,2,2,2,3,3,3,3,4,4,5,5,6,6,7,7,8,9,10,11,12,13,14,15)
def header(b):
    assert b[:2]==b'\xff\xd8'; i=2; shape=None; preset=None
    while i+4<=len(b):
        assert b[i]==255
        marker=b[i+1]; n=int.from_bytes(b[i+2:i+4],'big')
        assert n>=2 and i+2+n<=len(b)
        d=b[i+4:i+2+n];i+=2+n
        if marker==0xf7:
            assert len(d)==9 and d[5]==1 and d[7:]==b'\x11\x00'
            shape=(int.from_bytes(d[3:5],'big'),int.from_bytes(d[1:3],'big'),d[0],d[6])
        elif marker==0xf8:
            assert len(d)==11 and d[0]==1 and preset is None
            preset=struct.unpack('>5H',d[1:])
        elif marker==0xda:
            assert shape and d==bytes((1,shape[3],0,0,0,0)),(shape,d)
            break
        else: assert 0xe0<=marker<=0xef or marker==0xfe,hex(marker)
    else: raise ValueError("missing scan")
    assert 2<=shape[2]<=16 and shape[0]>0 and shape[1]>0
    end=i
    while end<len(b):
        if b[end]==255 and end+1<len(b) and b[end+1]>=128:break
        end+=1
    assert b[end:end+2]==b'\xff\xd9' and b[end+2:] in (b'',b'\0')
    return shape,preset,b[i:end],i,end
class Reader:
    def __init__(self,b):
        self.b=b;self.i=0;self.left=0;self.cur=0;self.previous=0;self.bits=0
    def bit(self):
        if self.left==0:
            assert self.i<len(self.b),'entropy exhausted'
            self.cur=self.b[self.i];self.i+=1
            self.left=7 if self.previous==255 else 8
            assert self.left==8 or self.cur<128
            self.previous=self.cur
        self.left-=1;self.bits+=1
        return (self.cur>>self.left)&1
    def take(self,n):
        x=0
        for _ in range(n):x=(x<<1)|self.bit()
        return x
    def golomb(self,k,limit,qbpp):
        cap=limit-qbpp-1
        zeros=0
        while self.bit()==0:
            zeros+=1
            assert zeros<=cap
        return ((zeros<<k)|self.take(k)) if zeros<cap else self.take(qbpp)+1
def decode(b):
    (w,h,p,_),preset,entropy,start,end=header(b)
    maxval=(1<<p)-1
    if preset is None:
        if maxval>=128:
            scale=(min(maxval,4095)+128)//256
            t1,t2,t3=scale+2,4*scale+3,17*scale+4
        else:
            scale=256//(maxval+1)
            t1,t2,t3=max(2,3//scale),max(3,7//scale),max(4,21//scale)
        t1=min(maxval,t1);t2=max(t1,min(maxval,t2));t3=max(t2,min(maxval,t3))
        reset=64
    else:
        maxval,t1,t2,t3,reset=preset
        assert 1<=maxval<(1<<p) and 1<=t1<=t2<=t3<=maxval and 3<=reset<=65535
    rng=maxval+1;qbpp=(rng-1).bit_length();bpp=max(2,maxval.bit_length());limit=2*(bpp+max(8,bpp))
    init=max(2,(rng+32)//64)
    A=[init]*367;N=[1]*367;B=[0]*365;C=[0]*365;NN=[0,0];run=0
    r=Reader(entropy);old=[0]*(w+2);ret=array.array('H');stats=[0]*5
    # old[0] holds the previous row's left boundary, not its first sample.
    def quant(g):
        if g<=-t3:return -4
        if g<=-t2:return -3
        if g<=-t1:return -2
        if g<0:return -1
        if g==0:return 0
        if g<t1:return 1
        if g<t2:return 2
        if g<t3:return 3
        return 4
    for y in range(h):
        cur=[0]*(w+2);cur[0]=old[1];old[w+1]=old[w];x=1
        while x<=w:
            a,b,c,d=cur[x-1],old[x],old[x-1],old[x+1]
            q=81*quant(d-b)+9*quant(b-c)+quant(c-a)
            if q==0:
                stats[1]+=1
                while r.bit():
                    n=min(1<<J[run],w-x+1);cur[x:x+n]=[a]*n;x+=n
                    if n==1<<J[run]:run=min(31,run+1)
                    if x>w:break
                if x>w:continue
                n=r.take(J[run]);assert n<w-x+1,'run remainder'
                cur[x:x+n]=[a]*n;x+=n
                b=old[x];kind=int(a==b);q=365+kind
                k=0
                while (N[q]<<k)<A[q]+(N[q]//2)*kind:k+=1
                m=r.golomb(k,limit-J[run]-1,qbpp)
                v=m+kind; odd=v&1; mag=(v+odd)//2
                switch=k==0 and 2*NN[kind]<N[q]
                e=-mag if bool(odd)!=switch else mag
                if e<0:NN[kind]+=1
                A[q]+=(m+1-kind)//2
                if N[q]==reset:
                    A[q]//=2;N[q]//=2;NN[kind]//=2
                N[q]+=1;run=max(0,run-1)
                cur[x]=(b+(e if a<=b else -e))%rng
                stats[2]+=1
            else:
                sign=1 if q>0 else -1;q=abs(q)
                pred=sorted((a,b,a+b-c))[1]
                pred=max(0,min(maxval,pred+sign*C[q]))
                k=0
                while N[q]<<k<A[q]:k+=1
                m=r.golomb(k,limit,qbpp)
                e=-(m//2)-1 if m&1 else m//2
                if k==0 and 2*B[q]<=-N[q]:e=-e-1
                B[q]+=e;A[q]+=abs(e)
                if N[q]==reset:A[q]//=2;B[q]//=2;N[q]//=2
                N[q]+=1
                if B[q]<=-N[q]:
                    B[q]=max(-N[q]+1,B[q]+N[q]);C[q]=max(-128,C[q]-1)
                elif B[q]>0:
                    B[q]=min(0,B[q]-N[q]);C[q]=min(127,C[q]+1)
                cur[x]=(pred+sign*e)%rng
                stats[0]+=1
            x+=1
        ret.extend(cur[1:w+1]);old=cur
    # Entropy termination allows only zero alignment bits, including one
    # stuffed trailing byte after an exact 0xff. No extra entropy octets.
    used=r.bits
    while r.left:assert r.bit()==0,'nonzero alignment'
    if r.i<len(entropy):
        assert r.previous==255 and entropy[r.i:]==b'\0','excess entropy'
    return ret,(w,h,p),dict(start=start,end=end,entropyBytes=len(entropy),bits=used,regular=stats[0],runs=stats[1],interruptions=stats[2])
def main():
    source=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());rows=[]
    for x in data['rows']:
        b=(source/x['file']).read_bytes();raw=(source/x['raw']).read_bytes()
        assert hashlib.sha256(b).hexdigest()==x['wireSHA'] and hashlib.sha256(raw).hexdigest()==x['rawSHA']
        a,shape,stats=decode(b);got=bytes(a) if x['bits']==16 else bytes(a.tolist())
        if got!=raw:
            expected=array.array('H',raw) if x['bits']==16 else raw
            mismatch=next((i for i,(u,v) in enumerate(zip(a,expected)) if u!=v),None)
            raise ValueError((x['file'],shape,mismatch,a[mismatch],expected[mismatch],stats))
        rows.append(dict(file=x['file'],rawSHA=x['rawSHA'],wireSHA=x['wireSHA'],shape=shape,**stats))
        print(x['file'],shape,stats,file=sys.stderr,flush=True)
    print(json.dumps(dict(rows=rows,rawBytes=data['rawBytes'],wireBytes=data['wireBytes']),separators=(',',':')))
if __name__=='__main__':main()
