"""Collate measured paired sizes and real-file range receipts."""
from pathlib import Path
import collections as C, csv, ctypes as T, hashlib, statistics as S, sys, zlib
d=Path(sys.argv[1])
def rows(p):
 with p.open() as fp: return list(csv.DictReader(fp,delimiter='\t'))
def output(name, header, data):
 with (d/name).open('w') as f:
  w=csv.writer(f,delimiter='\t',lineterminator='\n');w.writerow(header);w.writerows(data)
def matrix():
 a={}
 for name in ['matrix.tsv','cond.tsv','physical-matrix.tsv']:
  if not (d/name).exists():continue
  for x in rows(d/name):
   key=tuple(x[k] for k in ('family','name','mode','codec','target'))
   a[key]=x
 physically={l[2]:int(l[6]) for l in (x.split('\t') for x in (d/'physical.log').read_text().splitlines()) if l[0]=='input'} if (d/'physical.log').exists() else {}
 return a, physically
def summary(a,physical):
 groups=C.defaultdict(list)
 for (fam,n,m,c,t), p in a.items():
  if fam=='physical_s2' and physical.get(n)!=1:fam='physical_s2_predicted'
  groups[fam,t,n].append((m,c,int(p['stored_bytes']),int(p['payload_bytes'])))
 results=C.defaultdict(list)
 for (fam,t,n),rs in groups.items():
  base=[v for m,c,v,p in rs if m=='row']
  if not base:continue
  base=min(base)
  ms=C.defaultdict(list)
  for m,c,v,p in rs: ms[m].append(v)
  un=groups.get((fam,'0',n))
  whole=min((v for m,c,v,p in (un or []) if m=='row'),default=base)
  for m,vs in ms.items():
   v=min(vs);results[fam,t,m].append((base,v,whole))
 output('summary-size.tsv',['family','target','mode','matched','row_bytes','mode_bytes','whole_row_bytes','wins','ties','losses'],
        ((f,t,m,len(v),sum(x for x,y,z in v),sum(y for x,y,z in v),sum(z for x,y,z in v),sum(y<x for x,y,z in v),sum(x==y for x,y,z in v),sum(y>x for x,y,z in v))
           for (f,t,m),v in sorted(results.items())))
def reads(phys):
 fn=d/'reads.tsv'
 if not fn.exists():return
 rs=rows(fn)
 with (d/'reads-summary.tsv').open('w') as f:
  w=csv.writer(f,delimiter='\t',lineterminator='\n');w.writerow('family mode target request_size points cold_B cold_calls warm_B warm_calls cold_us warm_us archives'.split())
  g=C.defaultdict(list)
  for p in rs:
   c=p['family'];n=p['name']
   if c=='physical_s2' and phys.get(n)!=1:c='physical_s2_predicted'
   g[c,p['mode'],p['target'],p['request_size']].append(p)
  for k,a in sorted(g.items()):
   n=sum(int(x['requests']) for x in a)
   nums=[sum(int(x[j]) for x in a)/n for j in ('cold_bytes','cold_calls','warm_bytes','warm_calls','cold_ns','warm_ns')]
   w.writerow([*k,n,*[f'{u/(1000 if i>=4 else 1):.3f}' for i,u in enumerate(nums)],len(a)])
def corrections():
 lib=T.CDLL('libzstd.so')
 zp=lib.ZSTD_compress;zp.argtypes=[T.c_void_p,T.c_size_t,T.c_void_p,T.c_size_t,T.c_int];zp.restype=T.c_size_t
 bound=lib.ZSTD_compressBound;bound.argtypes=[T.c_size_t];bound.restype=T.c_size_t
 zr=lib.ZSTD_decompress;zr.argtypes=[T.c_void_p,T.c_size_t,T.c_void_p,T.c_size_t];zr.restype=T.c_size_t
 def zv(x,l):
  b=T.create_string_buffer(bound(len(x)));n=zp(b,len(b),x,len(x),l)
  zz=T.create_string_buffer(len(x));assert zr(zz,len(x),b,n)==len(x) and zz.raw==x
  return n
 def best(b):
  z=zlib.compressobj(9,wbits=-15);s=z.compress(b)+z.flush()
  assert zlib.decompress(s,wbits=-15)==b
  return min(len(b),len(s),zv(b,3),zv(b,9))
 vals=[]
 for l in (d/'corrections.log').read_text().splitlines():
  if not l.startswith('fixup\t'):continue
  _,typ,name,id,n,hit,_,_,encns,decns=l.split('\t')
  f=d/'corrections'/f'{typ}__{name}__{id}.bin';b=f.read_bytes()
  orig=(d/'corpus'/typ/name/'recipe.bin').read_bytes()
  vals.append((typ,name,id,n,hit,len(orig),len(b),best(orig),best(b),encns,decns))
 output('correction-prices.tsv','family name predictor cmds hits row_raw correction_raw row_best correction_best predict_encode_ns materialize_ns'.split(),vals)
if __name__=='__main__':
 a,ph=matrix();summary(a,ph);reads(ph);corrections()
