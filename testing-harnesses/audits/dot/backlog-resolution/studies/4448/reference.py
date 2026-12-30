"""Compare old SZIP producer tie policies on the exact upstream original."""
import pathlib,sys,json,hashlib,math,collections,zlib,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('def decode(')])
s=pathlib.Path('studies/4416/reference.py').read_text();exec(s[s.index('def geometry('):s.index('rows=[]\nfor q in')])
canonical_source=s[s.index('def canonical('):s.index('rows=[]\nfor q in')]
rows=[]
for q in json.load(open('studies/4446/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];opts,block,bits,line=q['params'];rsi=(line+block-1)//block;width=8;flags=8;assert bits==32
 for c in q['chunks']:
  w=b[c['offset']+4:c['offset']+c['wireBytes']];count=math.ceil(c['rawBytes']/line)*rsi*block;x,old=decode(w,width,block,rsi,count,flags)
  variants=[]
  for label,policy in [('current','min(ks,key=lambda k:(abs(k-kprev),k))'),('minimum','min(ks)'),('maximum','max(ks)'),('previous-high-tie','min(ks,key=lambda k:(abs(k-kprev),-k))')]:
   a=canonical_source.replace('min(ks,key=lambda k:(abs(k-kprev),k))',policy);exec(a)
   v,r=canonical(x,width,block,rsi,flags);diff=sum(a!=b for a,b in zip(r,old))+abs(len(r)-len(old));variants.append(dict(policy=label,exact=v==w,bytes=len(v),differentRecipe=diff))
  # Test a policy tied to the reference-interval position, not source filename.
  a=canonical_source.replace('min(ks,key=lambda k:(abs(k-kprev),k))','(max(ks) if first else min(ks,key=lambda k:(abs(k-kprev),k)))');exec(a)
  v,r=canonical(x,width,block,rsi,flags);variants.append(dict(policy='max-at-reference',exact=v==w,bytes=len(v),differentRecipe=sum(a!=b for a,b in zip(r,old))+abs(len(r)-len(old))))
  rows.append(dict(file=q['file'],row=c['row'],col=c['col'],originalBytes=len(w),variants=variants))
print(json.dumps(rows,separators=(',',':')))
