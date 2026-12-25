import json,sys,collections,datetime
rows=json.load(open(sys.argv[1]));valid={"application/vnd.oci.image.layer.v1.tar+gzip","application/vnd.docker.image.rootfs.diff.tar.gzip"}
sizes={};roles=collections.defaultdict(set);epoch=collections.defaultdict(lambda:collections.defaultdict(set));rootcount=0
for r in rows:
 assert r['epoch'] in range(4) and len(r['commit'])==40 and len(r['blob'])==40
 for im in r['images']:
  rootcount+=1
  for l in im['layers']:
   k=l['id'];n=l['n'];assert n>=0 and isinstance(n,int)
   if k in sizes:assert sizes[k]==n,(k,sizes[k],n)
   sizes[k]=n;roles[k].add((im['platform'],l['mime']));epoch[r['epoch']][r['family']].add(k)
eligible={k for k,v in roles.items() if all(p.startswith("linux;") and m in valid for p,m in v)}
def n(x):return sum(sizes[i] for i in x)
def metric(s):return {'blobs':len(s),'bytes':n(s)}
hist=collections.defaultdict(set);panels=[];known_roles=collections.defaultdict(set)
def observe(r,roles):
 for im in r['images']:
  for l in im['layers']: roles[l['id']].add((im['platform'],l['mime']))
def allowed(roles):return {k for k,v in roles.items() if all(p.startswith("linux;") and m in valid for p,m in v)}
def stamp(r):return datetime.datetime.fromisoformat(r['date'])

for t in sorted(epoch):
 for r in rows:
  if r['epoch']==t:observe(r,known_roles)
 eligible=allowed(known_roles)
 curr=set().union(*epoch[t].values());old=set().union(*hist.values()) if hist else set();all_=old|curr
 naive=set().union(*(hist[f]-epoch[t][f] for f in epoch[t]))
 cold=(old-curr)&eligible
 safe2=(cold- set().union(*epoch[t-1].values())) if t else set()
 # A descriptor referenced by another current root must remain treated as current.
 bad=naive&curr&eligible
 assert cold.isdisjoint(curr) and safe2<=cold
 d={'epoch':t,'all_seen':metric(all_),'current':metric(curr),'previously_seen':metric(old),'earlier_any_referenced_current':metric(old&curr),'eligible_old_only':metric(cold),'eligible_old_only_two_samples':metric(safe2),'family_only_naive':metric(naive&eligible),'family_only_false_cold':metric(bad),'excluded_non_linux_or_media':metric((old-curr)-eligible)}
 if t+1 in epoch:
  future=set().union(*epoch[t+1].values());d['old_only_reappear_next']=metric(cold&future);d['old_only_two_reappear_next']=metric(safe2&future)
 # Distinct current families per layer; cross-root sharing observed.
 cnt=collections.Counter(k for f,x in epoch[t].items() for k in x)
 d['cross_family_current_shared']=metric({k for k,v in cnt.items() if v>1})
 d['per_family']={}
 for f,x in epoch[t].items():
  d['per_family'][f]={'current':metric(x),'old_only_family':metric((hist[f]-x)&eligible),'false_cold_current_other_family':metric((hist[f]-x)&curr&eligible),'global_old_only_contribution':metric((hist[f]-curr)&eligible)}
  hist[f]|=x
 panels.append(d)
# Monthly snapshots hide asynchronous shared-layer updates. Replay each observed
# upstream report in timestamp order; do not infer any unobserved tag change.
current={};history=collections.defaultdict(set);known_roles=collections.defaultdict(set);events=[]
for r in sorted(rows,key=stamp):
 f=r['family'];before=set().union(*current.values()) if current else set()
 observe(r,known_roles);eligible=allowed(known_roles)
 now={l['id'] for im in r['images'] for l in im['layers']}
 previous=current.get(f,set());current[f]=now;history[f]|=now
 curr=set().union(*current.values());old=set().union(*history.values());cold=(old-curr)&eligible
 family_prior=set().union(*(history[k]-current[k] for k in current))
 bad=(family_prior&curr)&eligible
 # Specific new transition may move previous-family content cold while still referenced elsewhere.
 incorrectly_retired=(previous-now)&curr&eligible
 assert cold.isdisjoint(curr)
 events.append({'date':r['date'],'family':f,'known_families':len(current),'epoch':r['epoch'],
 'current':metric(curr),'old_only':metric(cold),'family_only_false_cold':metric(bad),
 'new_transition_false_cold':metric(incorrectly_retired)})
 # Last metric is intentionally not used; read demand is unavailable. Future manifest reappearance
 # is measured explicitly on cold sets below.
 events[-1]['cold_reappears_later']=metric(cold&set().union(*(set(l['id'] for im in q['images'] for l in im['layers']) for q in rows if stamp(q)>stamp(r)))) if any(stamp(q)>stamp(r) for q in rows) else metric(set())
print(json.dumps({'reports':len(rows),'manifest_sections':rootcount,'layer_references':sum(len(i['layers']) for r in rows for i in r['images']),'unique_layer_descriptors':metric(set(sizes)),'eligible_linux_gzip_descriptors':metric(allowed(roles)),'panels':panels,'staggered_events':events},indent=2))
