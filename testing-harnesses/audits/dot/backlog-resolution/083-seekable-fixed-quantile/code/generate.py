"""Frozen explicit quantile distribution, not NumPy's normal generator."""
import hashlib,math,random,struct,sys,time
from pathlib import Path
import numpy as np
from scipy.special import ndtri
P=Path(__file__).resolve().parent
SCALE=1<<24
N=1<<53
M=(1<<64)-1
GAMMA=0x9e3779b97f4a7c15
OFF=[];TABLE=[]
for k in range(53):
    OFF.append(len(TABLE))
    step=1<<max(0,k-6)
    ts=range(1<<k,(1<<(k+1))+1,step)
    TABLE.extend(round(float(-ndtri(t/(1<<54)))*SCALE) for t in ts)
raw=struct.pack("<"+"i"*len(TABLE),*TABLE)
(P/"q24.bin").write_bytes(raw)
print("table_bytes",len(raw),"entries",len(TABLE),"sha256",hashlib.sha256(raw).hexdigest())
def q24(u):
    if not 0<=u<N:raise ValueError("53-bit uniform required")
    t=2*min(u,N-1-u)+1
    k=t.bit_length()-1
    shift=max(k-6,0)
    j,rem=divmod(t-(1<<k),1<<shift)
    a,b=TABLE[OFF[k]+j:OFF[k]+j+2]
    q=a-(((a-b)*rem+((1<<shift)>>1))>>shift)
    return -q if u<N//2 else q
def splitmix(i,seed):
    z=(seed+(i+1)*GAMMA)&M
    z=((z^(z>>30))*0xbf58476d1ce4e5b9)&M
    z=((z^(z>>27))*0x94d049bb133111eb)&M
    return (z^(z>>31))>>11
def target():
    rng=random.Random(83)
    values=[rng.getrandbits(53) for _ in range(300_000)]
    values += [0,1,2,N//2-1,N//2,N-3,N-2,N-1]
    # Both signs and mid/edge at every piece, including rare extreme tails.
    for k in range(53):
        step=1<<max(0,k-6)
        for lo in range(1<<k,1<<(k+1),step):
            for t in [lo,lo+step//2,lo+step-1]:
                u=min(N//2-1,max(0,(t-1)//2))
                values.extend([u,N-1-u])
    return values
values=target()
start=time.monotonic()
a=np.array([q24(v) for v in values],dtype="<i4")
print("test_count",len(a),"wall",time.monotonic()-start,"sha256",hashlib.sha256(a.tobytes()).hexdigest())
(P/"inputs.bin").write_bytes(struct.pack("<"+"Q"*len(values),*values))
(P/"expected.sha256").write_text(hashlib.sha256(a.tobytes()).hexdigest()+"\n")
u=np.array(values,dtype=np.uint64);tail=np.minimum(u,N-1-u)
p=(tail.astype(np.float64)*2+1)/(1<<54)
ref=ndtri(p)*np.where(u<N//2,1,-1)
err=np.abs(a.astype(np.float64)/SCALE-ref)
print("targeted_max_abs",err.max(),"rms",np.sqrt(np.mean(err**2)),"q99_abs",np.quantile(err,.99))
h=hashlib.sha256();n=1_000_000
sumx=sumxx=0.0;start=time.monotonic()
for i in range(n):
    v=q24(splitmix(i,831))
    h.update(struct.pack("<i",v));x=v/SCALE;sumx+=x;sumxx+=x*x
print("counter_count",n,"sha256",h.hexdigest(),"mean",sumx/n,"variance",sumxx/n-(sumx/n)**2,"wall",time.monotonic()-start)
(P/"counter.sha256").write_text(h.hexdigest()+"\n")
# Analytic interpolation envelope evaluated numerically from the monotone
# second derivative of |Phi^-1(p)| on p<=1/2: z/phi(z)^2.
bound=0.5/SCALE
for k in range(53):
    step=1<<max(0,k-6)
    if step==1:continue  # every representable t is a knot
    dp=step/(1<<54)
    for lo in range(1<<k,1<<(k+1),step):
        z=float(-ndtri(lo/(1<<54)))
        phi=math.exp(-z*z/2)/math.sqrt(2*math.pi)
        bound=max(bound,dp*dp*z/(8*phi*phi)+1/SCALE)
assert err.max()<=bound
print("numerical analytic absolute envelope",bound,"max_abs_q",TABLE[0]/SCALE)
rr=random.Random(8383)
with (P/"seek.tsv").open("w") as f:
    for i in [0,1,2,(1<<32)-1,1<<32,(1<<63)-1,1<<63,(1<<64)-1]+[rr.getrandbits(64) for _ in range(64)]:
        seed=rr.getrandbits(64);f.write(f"{i}\t{seed}\t{q24(splitmix(i,seed))}\n")
