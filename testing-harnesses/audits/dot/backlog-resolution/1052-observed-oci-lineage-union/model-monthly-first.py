import json,sys,collections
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
hist=collections.defaultdict(set);panels=[]
for t in sorted(epoch):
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
print(json.dumps({'reports':len(rows),'manifest_sections':rootcount,'layer_references':sum(len(i['layers']) for r in rows for i in r['images']),'unique_layer_descriptors':metric(set(sizes)),'eligible_linux_gzip_descriptors':metric(eligible),'panels':panels},indent=2))
