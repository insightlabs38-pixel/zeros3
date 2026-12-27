import csv,pathlib,json,hashlib,collections,statistics
d=pathlib.Path(__file__).resolve().parent
receipts=json.loads((d/'cdn-sample-receipts.json').read_text())
header=['timestamp','cacheKey','OpType','objectSize','responseSize','responseHeaderSize','rangeStart','rangeEnd','TTL','SamplingRate','cache_hit','item_value','RequestHandler','cdn_content_type_id','vip_type']
def load(r):
 raw=(d/r['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==r['sha256']
 rows=raw.splitlines(keepends=True)
 # Arbitrary byte-range first partial row and final incomplete record excluded.
 if r['start']!=0:rows=rows[1:]
 else: assert rows.pop(0).decode().strip().split(',')==header
 if rows and not rows[-1].endswith(b'\n'):rows.pop()
 c=collections.Counter();events=[];prev=None
 for i,line in enumerate(rows):
  try:
   a=line.decode('ascii').strip().split(',')
   if len(a)!=len(header) or int(a[2])!=1:raise ValueError
   t=int(a[0]);key=a[1];size=int(a[3]);resp=int(a[4]);rh=int(a[5]);lo=int(a[6]);hi=int(a[7])
   c['valid_rows']+=1
   if prev is not None and t<prev:c['out_of_order']+=1
   prev=t
   if size<=0:c['unknown_size']+=1;continue
   if lo==-1 and hi==-1:
    # A non-range response must plausibly carry the whole known object.
    if abs((resp-rh)-size)>max(4096,size//100):c['nonrange_body_mismatch']+=1;continue
    lo=0;hi=size-1;kind='whole'
   elif 0<=lo<=hi<size:
    if lo==0 and hi==size-1:kind='whole'
    elif hi-lo+1<=65536:kind='short'
    else:kind='other'
   else:c['invalid_range']+=1;continue
   c[kind]+=1;events.append((t,i,key,size,lo,hi+1,kind))
  except (ValueError,UnicodeError):c['invalid_rows']+=1
 events.sort(key=lambda x:(x[0],x[1]))
 assert events
 return events,c
def cohort(events,minsize):
 e=[q for q in events if q[3]>=minsize]
 if not e:return {}
 t0,t1=e[0][0],e[-1][0];split=t0+(t1-t0)*6//10
 by=collections.defaultdict(list)
 for q in e:by[(q[2],q[3])].append(q)
 transitions={};policies={}
 for name,lo,hi in [('train',t0,split),('holdout',split,t1)]:
  rows=[q for q in e if lo<=q[0]<hi];base=collections.Counter(q[-1] for q in rows)
  for win in [1000,10000,60000]:
   tr=collections.Counter()
   policy={k:collections.Counter() for k in [1,2,3]}
   for history in by.values():
    run=0
    for idx,q in enumerate(history):
     t,_,key,size,a,b,kind=q
     # No lookahead is used to trigger; censor triggers without a complete observation horizon.
     if kind=='short' and idx>0 and history[idx-1][-1]=='short' and t-history[idx-1][0]<=win:run+=1
     elif kind=='short':run=1
     else:run=0
     if not(lo<=t and t+win<=hi):continue
     nxt=history[idx+1] if idx+1<len(history) and history[idx+1][0]-t<=win else None
     tr[kind+'->'+(nxt[-1] if nxt else 'none')]+=1
     if kind!='short' or run not in policy:continue
     k=run;c=policy[k];c['triggers']+=1
     if nxt:c['next_seen']+=1
     if nxt and nxt[-1]=='whole':c['next_whole']+=1
     # Bounded deterministic next-aligned bytes, never assume entire object is admitted.
     a2=min(size,((b+16383)//16384)*16384);z2=min(size,a2+256*1024)
     budget=max(0,z2-a2);c['prefetch_bytes']+=budget
     useful=max(0,min(z2,nxt[5])-max(a2,nxt[4])) if nxt else 0
     c['observed_next_overlap']+=useful
     if nxt and nxt[-1]=='whole':c['whole_overlap']+=useful
   transitions[f'{name}-{win}']=dict(tr)
   policies[f'{name}-{win}']={str(k):dict(v) for k,v in policy.items()}
  transitions[name+'-base']=dict(base)
 return dict(events=len(e),unique_keys_size=len(by),timeline_ms=[t0,t1],cut_ms=split,transitions=transitions,policies=policies)
out=[]
for r in receipts:
 events,c=load(r);x=dict(file=r['file'],sha256=r['sha256'],counters=dict(c),start_ms=events[0][0],end_ms=events[-1][0],min_64KiB=cohort(events,64<<10),min_1MiB=cohort(events,1<<20));out.append(x)
(d/'cdn-results.json').write_text(json.dumps(out,indent=2))
for x in out:
 y=x['min_1MiB'];print(x['file'],x['counters'],'duration_s',(x['end_ms']-x['start_ms'])/1000,'1MiB+',y.get('events'))
 if y:
  for w in [1000,10000,60000]:
   a=y['transitions']['holdout-'+str(w)]
   denom=sum(n for label,n in a.items() if label.startswith('short->'))
   print(' holdout',w,'short whole/eligible',a.get('short->whole',0),denom,'all transitions',a)
   print(' capped triggers',y['policies']['holdout-'+str(w)])
