"""Independent scalar T.87 encoder using the original frame's qualified recipe.
Header envelope and explicit DICOM pad are preserved independently of entropy."""
import pathlib,sys,json,array,hashlib,importlib.util
spec=importlib.util.spec_from_file_location('dec',pathlib.Path(__file__).parents[1]/'4312/reference.py')
dec=importlib.util.module_from_spec(spec);spec.loader.exec_module(dec)
class Writer:
    def __init__(self):self.buf=bytearray();self.remaining=8;self.v=0;self.bits=0
    def bit(self,x):
        self.v=(self.v<<1)|x;self.remaining-=1;self.bits+=1
        if self.remaining==0:
            self.buf.append(self.v);self.remaining=7 if self.v==255 else 8;self.v=0
    def put(self,x,n):
        for i in range(n-1,-1,-1):self.bit((x>>i)&1)
    def golomb(self,m,k,limit,qbpp):
        q=m>>k;cap=limit-qbpp-1
        for _ in range(min(q,cap)):self.bit(0)
        self.bit(1)
        if q<cap:self.put(m,k)
        else:self.put(m-1,qbpp)
    def finish(self):
        # A zero stuffing byte is needed if previous final compressed octet
        # was 0xff, even if the logical code ended exactly there.
        if self.remaining!=8:self.buf.append(self.v<<self.remaining)
        return bytes(self.buf)
def entropy(raw,shape,preset):
    w,h,p,_=shape;maxval=(1<<p)-1;reset=64
    if preset is None:
        if maxval>=128:
            z=(min(maxval,4095)+128)//256;t=[z+2,4*z+3,17*z+4]
        else:
            z=256//(maxval+1);t=[max(2,3//z),max(3,7//z),max(4,21//z)]
        t=[min(maxval,v) for v in t]
    else:maxval,*t,reset=preset
    assert all(0<=v<=maxval for v in raw)
    rng=maxval+1;qbpp=maxval.bit_length();bpp=max(2,qbpp);limit=2*(bpp+max(8,bpp))
    A=[max(2,(rng+32)//64)]*367;N=[1]*367;B=[0]*365;C=[0]*365;NN=[0,0];ri=0
    def quant(g):
        a=abs(g);q=0 if a==0 else 1+sum(a>=v for v in t)
        return -q if g<0 else q
    def reduce(e):return (e+rng//2)%rng-rng//2
    def kfor(n,a):
        k=0
        while n<<k<a:k+=1
        return k
    old=[0]*(w+2);wr=Writer();stats=[0,0,0]
    for y in range(h):
        cur=[old[1]]+list(raw[y*w:(y+1)*w])+[0];old[w+1]=old[w];x=1
        while x<=w:
            a,b,c,d=cur[x-1],old[x],old[x-1],old[x+1]
            q=81*quant(d-b)+9*quant(b-c)+quant(c-a)
            if q==0:
                stats[1]+=1;end=x
                while end<=w and cur[end]==a:end+=1
                n=end-x
                while n>=1<<dec.J[ri]:
                    wr.bit(1);n-=1<<dec.J[ri];ri=min(31,ri+1)
                if end>w:
                    if n>0:wr.bit(1)
                    break
                wr.bit(0);wr.put(n,dec.J[ri]);x=end;b=old[x];kind=int(a==b);q=365+kind
                k=kfor(N[q],A[q]+(N[q]//2)*kind)
                e=reduce((cur[x]-b)*(1 if a<=b else -1))
                flip=k==0 and 2*NN[kind]<N[q]
                odd=e!=0 and ((e<0)!=flip)
                m=2*abs(e)-int(odd)-kind;assert m>=0
                wr.golomb(m,k,limit-dec.J[ri]-1,qbpp)
                if e<0:NN[kind]+=1
                A[q]+=(m+1-kind)//2
                if N[q]==reset:A[q]//=2;N[q]//=2;NN[kind]//=2
                N[q]+=1;ri=max(0,ri-1);stats[2]+=1
            else:
                sign=1 if q>0 else -1;q=abs(q)
                pred=max(0,min(maxval,sorted((a,b,a+b-c))[1]+sign*C[q]))
                e=reduce((cur[x]-pred)*sign);k=kfor(N[q],A[q]);folded=-e-1 if k==0 and 2*B[q]<=-N[q] else e
                m=-2*folded-1 if folded<0 else 2*folded
                wr.golomb(m,k,limit,qbpp)
                B[q]+=e;A[q]+=abs(e)
                if N[q]==reset:A[q]//=2;B[q]//=2;N[q]//=2
                N[q]+=1
                if B[q]<=-N[q]:B[q]=max(-N[q]+1,B[q]+N[q]);C[q]=max(-128,C[q]-1)
                elif B[q]>0:B[q]=min(0,B[q]-N[q]);C[q]=min(127,C[q]+1)
                stats[0]+=1
            x+=1
        old=cur
    bits=wr.bits;return wr.finish(),bits,stats
def main():
    base=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());rows=[]
    sha=lambda b:hashlib.sha256(b).hexdigest()
    for r in data['rows']:
        src=(base/r['file']).read_bytes();raw=(base/r['raw']).read_bytes()
        shape,preset,wire,start,end=dec.header(src)
        a=array.array('H',raw) if r['bits']==16 else raw
        generated,bits,stats=entropy(a,shape,preset)
        exact=generated==wire
        if not exact:
            m=next((i for i,(u,v) in enumerate(zip(wire,generated)) if u!=v),None)
            print(r['file'],'difference',m,len(wire),len(generated),file=sys.stderr,flush=True)
        complete=src[:start]+generated+src[end:]
        if exact:assert complete==src
        rows.append(dict(file=r['file'],sourceSHA=sha(src),rawSHA=sha(raw),generatedSHA=sha(complete),exact=exact,originalEntropyBytes=len(wire),generatedEntropyBytes=len(generated),bits=bits,stats=stats,preset=preset,shape=shape,prefixBytes=start,suffixBytes=len(src)-end))
        print(r['file'],exact,len(wire),len(generated),file=sys.stderr,flush=True)
    print(json.dumps(dict(rows=rows,exact=sum(r['exact'] for r in rows),wireBytes=sum(r['originalEntropyBytes'] for r in rows)),separators=(',',':')))
if __name__=='__main__':main()
