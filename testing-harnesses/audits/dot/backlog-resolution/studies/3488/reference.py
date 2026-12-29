# CPU-only deterministic training step recovery reference, not GPU fault handling.
import hashlib, json, math, numpy as np, sklearn
from sklearn.datasets import load_digits
from pathlib import Path
def sha(b): return hashlib.sha256(b).hexdigest()
def wire(parts): return b''.join(np.ascontiguousarray(p,dtype='<f8').tobytes() for p in parts)
def pack(parts, cursor, rng):
    body=wire(parts)
    meta=json.dumps({'cursor':cursor,'rng':rng.bit_generator.state,'shapes':[p.shape for p in parts],'sha256':sha(body)},sort_keys=True,separators=(',',':')).encode()
    return body,meta
def split(b,k=16):
    n=math.ceil(len(b)/k)
    d=np.frombuffer(b+b'\0'*(n*k-len(b)),dtype=np.uint8).reshape(k,n).copy()
    return d,np.bitwise_xor.reduce(d,axis=0)
def recover(d,p,index,n,digest):
    d=d.copy()
    d[index]=p^np.bitwise_xor.reduce(np.delete(d,index,axis=0),axis=0)
    b=d.tobytes()[:n]
    if sha(b)!=digest: raise ValueError('invalid or mixed generation')
    return b
def decode(body,meta):
    m=json.loads(meta)
    if sha(body)!=m['sha256']: raise ValueError('digest mismatch')
    arr=[]; off=0
    for shape in m['shapes']:
        n=math.prod(shape)*8
        arr.append(np.frombuffer(body[off:off+n],dtype='<f8').reshape(shape).copy());off+=n
    assert off==len(body)
    r=np.random.default_rng();r.bit_generator.state=m['rng']
    return arr,m['cursor'],r
def step(parts,i,r,X,Y):
    w,b,v,c,mw,mb,mv,mc,sw,sb,sv,sc=parts
    grad=[np.zeros_like(p) for p in parts[:4]]; transient=0; losses=[]
    for _ in range(4):
        idx=r.integers(0,len(X),size=32)
        x=X[idx]; y=Y[idx]
        h=np.tanh(x@w+b); mask=(r.random(h.shape)>=.25)/.75
        hd=h*mask; logits=hd@v+c
        e=np.exp(logits-logits.max(1,keepdims=True));prob=e/e.sum(1,keepdims=True)
        losses.append(-np.log(prob[np.arange(len(idx)),y]).mean())
        delta=prob.copy();delta[np.arange(len(idx)),y]-=1;delta/=len(idx)
        dh=(delta@v.T)*mask*(1-h*h)
        for g,dg in zip(grad,[x.T@dh,dh.sum(0),hd.T@delta,delta.sum(0)]):g+=dg/4
        transient+=sum(a.nbytes for a in (x,h,mask,hd,logits,prob,delta,dh,idx))
    out=[[],[],[]]
    for p,m,s,g in zip(parts[:4],parts[4:8],parts[8:],grad):
        m=.9*m+.1*g;s=.999*s+.001*g*g
        p=p-.001*(m/(1-.9**(i+1)))/(np.sqrt(s/(1-.999**(i+1)))+1e-8)
        for q,a in zip(out,(p,m,s)):q.append(a)
    return sum(out,[]),i+1,r,transient,sum(losses)/4
def run(seed,hidden):
    digits=load_digits();X=np.ascontiguousarray(digits.data/16,dtype='<f8');Y=digits.target
    rng=np.random.default_rng(seed)
    weights=[rng.normal(0,.1,(64,hidden)),np.zeros(hidden),rng.normal(0,.1,(hidden,10)),np.zeros(10)]
    parts=weights+[np.zeros_like(p) for p in weights]*2
    n=0; tests=0; stale_refusals=0; transient_total=0; loss=[]; prev=None
    for i in range(12):
        body,meta=pack(parts,n,rng); data,p=split(body)
        pp,nn,rr=decode(body,meta);expected=step(pp,nn,rr,X,Y)
        target,tm=pack(expected[0],expected[1],expected[2]);transient_total+=expected[3];loss.append(expected[4])
        # Every data shard, not just one conveniently selected state; byte exact Adam + RNG continuation.
        for j in range(len(data)):
            damaged=data.copy();damaged[j]=0
            recovered=recover(damaged,p,j,len(body),sha(body))
            got=step(*decode(recovered,meta),X,Y)
            assert pack(got[0],got[1],got[2])==(target,tm)
            tests+=1
        if prev is not None:
            for j in range(len(data)):
                damaged=data.copy();damaged[j]=0
                try:recover(damaged,prev,j,len(body),sha(body))
                except ValueError:stale_refusals+=1
                else:raise AssertionError('stale parity unexpectedly accepted')
        # A transient failure after partial computation must replay with the ORIGINAL RNG;
        # a cursor-only retry uses different dropout and batch choices and is refused by identity.
        a,b,r=decode(body,meta);r.random(31)
        alt=step(a,b,r,X,Y)
        assert pack(alt[0],alt[1],alt[2])!=(target,tm)
        prev=p.copy();parts,n,rng=expected[:3]
    final,_=pack(parts,n,rng)
    return dict(seed=seed,hidden=hidden,dataset_sha=sha(wire([X])+Y.astype('<i8').tobytes()),checkpoint_bytes=len(body),parity_bytes=len(p),metadata_bytes=len(meta),transient_bytes_total=transient_total,exact_replay_cases=tests,stale_parity_refusals=stale_refusals,cursor_only_negative_cases=12,final_sha=sha(final),loss_first=loss[0],loss_last=loss[-1])
def main():
    result={'numpy':np.__version__,'sklearn':sklearn.__version__,'profiles':[run(s,h) for s,h in [(17,64),(43,128),(91,192)]]}
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=='__main__': main()
