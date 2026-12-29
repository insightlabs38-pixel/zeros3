"""Independent loop-based ext4 directory hash reference; standard integer transforms."""
import struct
MASK=(1<<32)-1
DEFAULT=[0x67452301,0xefcdab89,0x98badcfe,0x10325476]
def rol(x,n):x&=MASK;return ((x<<n)|(x>>(32-n)))&MASK
def words(data,n,signed):
 length=len(data);pad=length*0x01010101&MASK;data=data[:n*4];out=[]
 for i in range(0,len(data),4):
  v=pad
  for x in data[i:i+4]:v=((v<<8)+(x-256 if signed and x>=128 else x))&MASK
  out.append(v)
 return out+[pad]*(n-len(out))
def md4half(state,w):
 state=list(state);x=state.copy()
 for schedule,shifts,k,f in [
  (range(8),(3,7,11,19),0,lambda b,c,d:(b&c)|(~b&d)),
  ((1,3,5,7,0,2,4,6),(3,5,9,13),0x5a827999,lambda b,c,d:(b&c)|(b&d)|(c&d)),
  ((3,7,2,6,1,5,0,4),(3,9,11,15),0x6ed9eba1,lambda b,c,d:b^c^d)]:
  for i,j in enumerate(schedule):
   a=(-i)%4;b,c,d=(x[(a+z)%4] for z in (1,2,3))
   x[a]=rol(x[a]+f(b,c,d)+w[j]+k,shifts[i%4])
 return [(a+b)&MASK for a,b in zip(state,x)]
def tea(state,w):
 a,b=state[:2];total=0
 for _ in range(16):
  total=(total+0x9e3779b9)&MASK
  a=(a+(((b<<4)+w[0])^(b+total)^((b>>5)+w[1])))&MASK
  b=(b+(((a<<4)+w[2])^(a+total)^((a>>5)+w[3])))&MASK
 return [(state[0]+a)&MASK,(state[1]+b)&MASK,*state[2:]]
def final(x):
 x&=0xfffffffe
 return x if x!=0xfffffffe else 0xfffffffc
def hashname(data,version,seed):
 signed=version<3;mode=version%3
 if mode==0:
  a,b=0x12a3fe2d,0x37abe8f9
  for c in data:
   if signed and c>=128:c-=256
   h=(b+(a^(c*7152373)))&MASK
   if h&0x80000000:h=(h-0x7fffffff)&MASK
   a,b=h,a
  return final((a<<1)&MASK),0
 st=list(seed) if any(seed) else DEFAULT.copy();step=32 if mode==1 else 16
 for i in range(0,len(data),step):
  w=words(data[i:],step//4,signed);st=md4half(st,w) if mode==1 else tea(st,w)
 return (final(st[1]),st[2]) if mode==1 else (final(st[0]),st[1])
