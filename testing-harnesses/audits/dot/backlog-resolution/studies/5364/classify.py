from collections import Counter
import json,pathlib
root=pathlib.Path(__file__).resolve().parents[1]
r=json.loads((root/'5362/out/lattice.json').read_text())
def decision(x):
 attrs=list(x['attrs'].values())
 if len(set(attrs))!=1:return 'mixed-attribute-types'
 t=attrs[0]
 if t not in ('f4','f8'):return 'non-floating-attribute'
 if x['raw'] not in ({'i1','u1','i2','u2'}|({'i4','u4'}if t=='f8'else set())):return 'nonconforming-packed-type'
 if x['actual']!=t:return 'valid-packing-metadata-external-dtype-differs'
 return 'valid-packing-metadata-dtype-matches'
out=[]
for x in r:
 reason=decision(x)
 out.append({'file':x['file'],'var':x['var'],'raw':x['raw'],'attrs':x['attrs'],'external_dtype':x['actual'],'reason':reason,'valid_positions':x['valid'],'wrapped':x['overflows'],'reference_refused':x['refused']})
counts=Counter(x['reason']for x in out)
for key,val in counts.items(): print(key,val,'positions',sum(x['valid_positions']for x in out if x['reason']==key))
for x in out:
 if x['reason']=='valid-packing-metadata-external-dtype-differs':print('difference',x['file'],x['var'],x['raw'],x['attrs'],x['external_dtype'])
(root/'5364/out/classification.json').write_text(json.dumps(out,indent=2)+'\n')
