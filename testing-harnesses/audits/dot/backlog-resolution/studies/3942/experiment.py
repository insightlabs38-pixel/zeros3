"""Holdout stability of producer row-group boundaries. Exact group content identities,
not actual Parquet physical allocation. Real source rows, plus labelled repeats control.
"""
import hashlib,json,random,collections,statistics,pathlib
def sha(x):return hashlib.sha256(x).digest()
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
assert sha(source).hex()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.splitlines()
# Not the prior 120000:152768 development slice.
corpora={'early':lines[8000:73536],'middle':lines[75000:140536],'late':lines[155000:220536],
         'repeat-control':([lines[180000],lines[180019],lines[180029],lines[180037]]*16384)}
extra=lines[240000:250000]
methods=('fixed8192','gear4095','normalized')
def prep(rows):return [(sha(x),len(x))for x in rows]
def groups(rows,method):
 out=[];last=0;h=0;forced=0
 def result(z):
  nonlocal last,h
  r=rows[last:z]
  identity=sha(b''.join(x[0] for x in r))
  out.append((identity,len(r),sum(x[1]for x in r)))
  last=z;h=0
 for i,(k,l)in enumerate(rows,1):
  n=i-last
  if method=='fixed8192':
   cut=n==8192
  else:
   h=((h<<1)+int.from_bytes(k[:8],'little'))&((1<<64)-1)
   mask=4095 if method=='gear4095' else (8191 if n<8192 else 2047)
   natural=n>=4096 and h&mask==0
   cut=n>=12288 or natural
   if n>=12288 and not natural:forced+=1
  if cut:result(i)
 if last!=len(rows):result(len(rows))
 assert sum(g[1]for g in out)==len(rows)
 return out,forced
def paired(b,v):
 a=collections.Counter(b);z=collections.Counter(v)
 shared=a&z
 return sum(g[1]*n for g,n in shared.items()),sum(g[2]*n for g,n in shared.items())
results=[]
for corpus,rs in corpora.items():
 b=prep(rs);ex=prep(extra);baseline={m:groups(b,m) for m in methods}
 rng=random.Random(3942);edits=[]
 for width in (1,17,113,1024):
  for j in range(8):
   at=rng.randrange(len(b)-width);q=rng.randrange(len(ex)-width)
   edits.append(('insert',at,width,b[:at]+ex[q:q+width]+b[at:]))
   edits.append(('delete',at,width,b[:at]+b[at+width:]))
   edits.append(('replace',at,width,b[:at]+ex[q:q+width]+b[at+width:]))
 for width in (1,113,1024):edits.append(('append',len(b),width,b+ex[:width]))
 for op,at,width,v in edits:
  for m in methods:
   bg,bf=baseline[m];vg,vf=groups(v,m);sharedrows,sharedbytes=paired(bg,vg)
   results.append(dict(corpus=corpus,method=m,operation=op,at=at,width=width,rows=len(v),source_bytes=sum(x[1]for x in v),base_groups=len(bg),groups=len(vg),base_forced=bf,forced=vf,shared_rows=sharedrows,shared_bytes=sharedbytes))
# Report all rows, no aggregate reweighting; paired same edits across treatments.
print(json.dumps(results,sort_keys=True,separators=(',',':')))
