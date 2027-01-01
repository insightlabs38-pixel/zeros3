import pathlib,json
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5360/out'
rows=json.load(open(base/'5288/out/external.json'));actual=json.load(open(base/'5341/out/external.json'))
a={(x['Label'].removesuffix('-fixed'),x['Fixed']):x for x in actual}
by={(x['Label'],x['Mode']):x for x in rows}
def uniq(fr):
 d={}
 for f in fr:d.setdefault(f['SHA'],f)
 return d
reports=[]
for fam in ('owner','photo'):
 for mode in ('fixed','cdc'):
  for i in (1,2):
   old=by[(f'{fam}-r{i-1}',mode)];new=by[(f'{fam}-r{i}',mode)];frames=uniq(old['Frames']);keys=list(frames);prev=uniq(by[(f'{fam}-r{i-2}',mode)]['Frames']) if i==2 else {}
   overlap=[f for f in new['Frames'] if f['SHA'] in frames]
   obs=a[(new['Label'],mode=='fixed')];assert len(overlap)==obs['Reused'] and sum(f['Compressed']for f in overlap)==obs['OldRead']
   for limit in (8,16,32,64,len(keys)):
    if limit>len(keys):continue
    order={
     'first':keys,'last':keys[::-1],'largest-plain':sorted(keys,key=lambda k:(-frames[k]['Decoded'],k)),
     'largest-net':sorted(keys,key=lambda k:(-(frames[k]['Decoded']-frames[k]['Compressed']),k)),
     'digest-sample':sorted(keys),'spread':[keys[round(j*(len(keys)-1)/max(1,limit-1))]for j in range(limit)],
     'prior-reused':sorted(keys,key=lambda k:(k not in prev,-frames[k]['Decoded'],k))}
    for name,pick in order.items():
     chosen=set(pick[:limit]);matched=[x for x in new['Frames'] if x['SHA']in chosen]
     r={'family':fam,'mode':mode,'revision':i,'limit':limit,'prior_unique':len(keys),'policy':name,'reuse_frames':len(matched),'plain_reused':sum(x['Decoded']for x in matched),'old_read':sum(x['Compressed']for x in matched),'all_reuse_plain':sum(x['Decoded']for x in overlap),'all_reuse_frames':len(overlap)}
     reports.append(r)
   print(fam,mode,i,'prior frames',len(keys),'actual full reuse',len(overlap),flush=True)
(out/'inventory.json').write_text(json.dumps(reports,indent=2)+'\n')
