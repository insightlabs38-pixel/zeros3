"""Measured admission break-even and cold-read costs for repeated actual source families."""
import json,itertools,statistics
q=json.load(open('studies/4454/out/result.json'))['rows']
s=json.load(open('studies/4455/out/result.json'))['rows'];select={ (r['source'],f['study'],f['file']):f['chunks'] for r in s for f in r['files']}
rows=[]
for r in q:
 variants=[]
 for f in r['files']:
  cs=select[r['source'],f['study'],f['file']]
  saved=f['compressed']-f['metadataBytes']-f['descriptorBytes'];read=sum(x['variants'][0]['sourceRead'] for x in cs);target=sum(x['wireBytes'] for x in cs)
  variants.append(dict(file=f['file'],study=f['study'],ordinary=f['compressed'],metadata=f['metadataBytes']+f['descriptorBytes'],saving=saved,sourceRead=read,targetRead=target,readAmplification=read/target))
 results=[]
 for use_existing in (False,True):
  fixed=r['sourceDescriptor']+(0 if use_existing else r['sourceBytes'])
  # Compare every actual subset; 16 variants means 65,535 nonempty sets.
  for n in (1,2,3,4,8,16):
   ratios=[];wins=0;recover=[]
   for subset in itertools.combinations(variants,n):
    ordinary=sum(v['ordinary'] for v in subset);carrier=fixed+sum(v['metadata'] for v in subset);ratios.append(carrier/ordinary);wins+=carrier<ordinary
    recover.append(sum(v['sourceRead'] for v in subset)/sum(v['targetRead'] for v in subset))
   results.append(dict(existingSource=use_existing,n=n,subsets=len(ratios),wins=wins,minRatio=min(ratios),medianRatio=statistics.median(ratios),maxRatio=max(ratios),medianColdReadAmplification=statistics.median(recover)))
 rows.append(dict(source=r['source'],fixed=r['sourceBytes']+r['sourceDescriptor'],variants=variants,admission=results))
print(json.dumps(rows,separators=(',',':')))
