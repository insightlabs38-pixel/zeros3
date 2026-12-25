"""Conservative native local protection burst/retention tradeoff.
Exact existing geometry formulas validated against 987's native Go receipts.
Offline arithmetic over verified 976 trace, no actual repair/failure test.
"""
import re,sys,collections,statistics
from pathlib import Path
PAGE=4096;SLICE=16384;M=2
def up(n,p=PAGE):return (n+p-1)//p*p
def col_len(n,k):return up((n+k-1)//k)
def col_bytes(n,k,j):
 if j>=k:j=0
 l=col_len(n,k);return max(0,min(l,n-j*l))
def meta(n,k):
 slices=sum((col_bytes(n,k,j)+SLICE-1)//SLICE for j in range(k+M))
 return 64+(k+M+slices+1)*32
def local_alloc(n,k):return up(2*meta(n,k)+M*col_bytes(n,k,0)+12)
def geom(n,maximum,column):
 limit=min(maximum,max(M,min(n//column,16)))
 return min(range(1,limit+1),key=lambda k:local_alloc(n,k))
def guarantee(n,k):
 # Conservative *arbitrary contiguous byte interval* within original
 # data only, assuming parity intact. All data columns covered iff k<=M.
 if k<=M:return n
 return min(n,(M-1)*col_len(n,k)+1)
def main():
 root=Path(sys.argv[1]);cases=collections.defaultdict(list)
 for line in open(root/'actual-pack-geometry.tsv'):
  name,mode,target,ix,born,last,logical,physical,records=line.split("\t")
  cases['/'.join((name,mode,target))].append(tuple(map(int,(born,last,logical,physical))))
 native={}
 for l in open(root/'native-geometry-receipt.txt'):
  q=re.search(r'grain987 trace=(\S+) cfg=(local[48]-(?:default|small)) nativepacks=\d+ files=\d+ raw_epoch=(\d+) side_epoch=(\d+) protected_epoch=(\d+)',l)
  if q:native[q[1],q[2]]=tuple(map(int,q.groups()[2:]))
 count=0
 print("trace\tk_max\tcolumn_floor\tpacks\tprotected_epoch\tparity_epoch\tmin_guarantee\tmedian_guarantee\tmedian_relative\twholepack_count\twholepack_lifetime_byte_fraction")
 for c,rows in sorted(cases.items()):
  for kmax in (4,8):
   for column in (4096,16384,65536,131072,262144,524288):
    ks=[geom(x[2],kmax,column) for x in rows]
    base=sum(x[3]*(x[1]-x[0]+1) for x in rows)
    parity=sum(local_alloc(x[2],k)*(x[1]-x[0]+1) for x,k in zip(rows,ks))
    guar=[guarantee(x[2],k) for x,k in zip(rows,ks)]
    if column in (4096,524288):
     key=(c,f"local{kmax}-"+("small" if column==4096 else "default"))
     assert native[key]==(base,parity,base+parity),(key,native[key],base,parity)
     count+=1
    relative=[v/x[2] for v,x in zip(guar,rows)]
    whole=sum(x[3]*(x[1]-x[0]+1) for x,v in zip(rows,guar) if v==x[2])
    print(c,kmax,column,len(rows),base+parity,parity,min(guar),int(statistics.median(guar)),f"{statistics.median(relative):.4f}",sum(v==x[2] for v,x in zip(guar,rows)),f"{whole/base:.4f}",sep="\t")
 assert count==96,count
 print("validated 96 exact native geometry comparisons",file=sys.stderr)
if __name__=="__main__":main()
