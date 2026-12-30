import collections,hashlib,json,math,pathlib,struct,sys
from fractions import Fraction
from decimal import Decimal
# Guarded exact native source geometry witness from prior physical study.
ref=pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0];exec(ref)
roots=list(map(pathlib.Path,sys.argv[1:3]));refdata=json.loads(pathlib.Path('studies/4246/out/result.json').read_text())['columns'];tabs={(q['file'],q['hdu']):q for q in json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables']}
fmt={'B':'B','I':'h','J':'i','K':'q','E':'f','D':'d'};rows=[];totals=collections.Counter()
def frac(text):return Fraction(Decimal(text.replace('D','E').replace('d','e')))
for c in refdata:
 p=next(r/c['file'] for r in roots if (r/c['file']).is_file());b=p.read_bytes();assert sha(b)==c['sourceSHA']
 h=parse(b)[c['hdu']];d=tabs[c['file'],c['hdu']]['columns'][c['column']];n=d['repeat'];scale,zero=frac(c['scale']),frac(c['zero']);exact=set();projected=collections.defaultdict(set);worst=Fraction(0);nwrong=0;rounded=0;count=0
 for q in c['selected']:
  if 'oracleSHA' not in q:continue
  p=h['data']+q['row']*h['rowBytes']+d['offset'];raw=b[p:p+d['size']]
  for x in struct.unpack('>'+str(n)+fmt[c['type']],raw):
   if not math.isfinite(x) or c['null'] is not None and x==int(c['null']):continue
   tru=Fraction(x)*scale+zero;f=float(x)*float(scale)+float(zero)
   if not math.isfinite(f):continue
   exact.add(tru);projected[struct.pack('>d',f).hex()].add(tru);count+=1
   err=abs(Fraction(f)-tru);worst=max(worst,err)
   if err:rounded+=1
   if Fraction(float(tru))!=Fraction(f):nwrong+=1
 collisions=sum(len(v)-1 for v in projected.values() if len(v)>1)
 totals.update(count=count,rounded=rounded,notNearest=nwrong,collisions=collisions)
 if rounded or collisions:
  rows.append(dict(file=c['file'],hdu=c['hdu'],column=c['column'],scale=c['scale'],zero=c['zero'],count=count,rounded=rounded,notNearest=nwrong,distinct=len(exact),uniqueBinary64=len(projected),collisions=collisions,absoluteErrorNumerator=str(worst.numerator),absoluteErrorDenominator=str(worst.denominator)))
# Exact standard unsigned convention and large raw integer boundary from
# independently produced 4247, not a natural astronomy measurement.
control=json.loads(pathlib.Path('studies/4247/out/semantic.json').read_text());controlled=[]
for x in control[6]['rows']:
 exact=int(x['exactUnsigned']);approx=float(exact);controlled.append(dict(raw=x['raw'],exact=str(exact),binary64=struct.pack('>d',approx).hex(),rounding=int(approx)-exact))
print(json.dumps(dict(stats=dict(totals),columns=rows,controlledUnsigned=controlled),separators=(',',':')))
