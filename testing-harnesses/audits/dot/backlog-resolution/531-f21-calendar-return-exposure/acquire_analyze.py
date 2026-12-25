import subprocess,json,pathlib,re,hashlib,csv,datetime as dt,collections,urllib.parse
P=pathlib.Path(__file__).parent
old=P.parent/'f21rent527-study'
def read(p):
 with p.open() as f:return list(csv.DictReader(f,delimiter='\t'))
lines=read(old/'f20-lines-arrivals.tsv');known=read(old/'arrivals.tsv')
packages=['react','express','typescript','protobufjs','axios']
stable=re.compile(r'^\d+\.\d+\.\d+$')
def version(v):return tuple(map(int,v.split('.')))
def tim(s):return dt.datetime.fromisoformat(s.replace('Z','+00:00'))
cut=tim('2026-12-05T10:38:00Z')
all_events=[]
for pkg in packages:
 print('package',pkg,flush=True)
 tmp=pathlib.Path('/tmp')/('zs-f21-time-'+pkg+'.json')
 url='https://registry.npmjs.org/'+urllib.parse.quote(pkg,safe='')
 subprocess.run(['curl','--fail','--silent','--show-error','--location','--compressed','--max-time','100','--max-filesize','100000000','--output',str(tmp),url],check=True)
 raw=tmp.read_bytes();m=json.loads(raw)
 t={v:s for v,s in m['time'].items() if stable.fullmatch(v) and tim(s)<=cut}
 (P/(pkg+'-stable-times.json')).write_text(json.dumps(t,indent=1)+'\n')
 print('official_packument_sha256',hashlib.sha256(raw).hexdigest(),'bytes',len(raw),'stable_as_of_cutoff',len(t),flush=True)
 tmp.unlink()
 source=[x for x in lines if x['package']==pkg]
 last=source[-1]['version'];assert last in t
 end=tim(t[last]);truncated={v:s for v,s in t.items() if tim(s)<=end}
 order=sorted(truncated,key=lambda v:truncated[v])
 pos={v:i for i,v in enumerate(order)}
 recomputed=[]
 refs=collections.defaultdict(list)
 for i,v in enumerate(order):
  lower=[u for u in order[:i] if version(u)<version(v)]
  if not lower:continue
  b=max(lower,key=version);rank=i-pos[b];refs[b].append(i)
  recomputed.append((v,b,rank))
 prior=[(x['version'],x['base'],int(x['base_publish_rank'])) for x in source]
 same=recomputed==prior
 missing=[x for x in prior if x not in set(recomputed)]
 extra=[x for x in recomputed if x not in set(prior)]
 arrivals=[x for x in known if x['package']==pkg]
 exact_dates=sum(x['t_base']==truncated.get(x['base']) and x['t_arrival']==truncated.get(x['version']) and x['t_prune']==truncated.get(order[pos[x['base']]+2]) for x in arrivals if x['base'] in pos and pos[x['base']]+2<len(order))
 after_cut=sum(tim(ts)>end for ts in t.values())
 print('original_transition_match',same,'known_prior',len(prior),'reconstructed',len(recomputed),'missing',len(missing),'extra',len(extra),'F21_prior_date_triples_exact',exact_dates,'of',len(arrivals),'additional_stable_releases_before_cut',after_cut,'original_last_time',end.isoformat(),flush=True)
 if not same or exact_dates!=len(arrivals):
  print('excluded_rank_or_dates',missing[:8],extra[:8],flush=True);continue
 # If metadata confirms no additional release through original freeze, use
 # the freeze as observation endpoint; otherwise censor at the verified last.
 censor=cut if after_cut==0 else end
 ev=[]
 for i,v in enumerate(order[:-2]):
  prune=i+2;prune_at=tim(truncated[order[prune]])
  future=[j for j in refs[v] if j>prune]
  delta=min((tim(truncated[order[j]])-prune_at).total_seconds()/86400 for j in future) if future else None
  exposure=(censor-prune_at).total_seconds()/86400
  ev.append((exposure,delta))
 all_events.extend(ev)
 print('pruned_candidates',len(ev),'observed_late_natural_base',sum(x[1] is not None for x in ev),flush=True)
 for h in (30,90,180,365,730):
  elig=[x for x in ev if x[0]>=h];hits=sum(x[1] is not None and x[1]<=h for x in elig)
  print(f'days={h} complete_exposure={len(elig)} censored={len(ev)-len(elig)} hit={hits} no_use={len(elig)-hits} frac_no_use={(len(elig)-hits)/len(elig) if elig else float("nan"):.6f}',flush=True)
print('VERIFIED_PACKAGES_TOTAL',len(all_events),flush=True)
for h in (30,90,180,365,730):
 elig=[x for x in all_events if x[0]>=h];hits=sum(x[1] is not None and x[1]<=h for x in elig)
 print(f'days={h} complete_exposure={len(elig)} censored={len(all_events)-len(elig)} hit={hits} no_use={len(elig)-hits} frac_no_use={(len(elig)-hits)/len(elig) if elig else float("nan"):.6f}',flush=True)
