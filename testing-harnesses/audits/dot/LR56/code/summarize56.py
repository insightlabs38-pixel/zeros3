import csv, collections, statistics,sys,pathlib
d=pathlib.Path(sys.argv[1])
rd=lambda p:list(csv.DictReader(open(p),delimiter='\t'))
read=rd(d/'layout.tsv');obj=rd(d/'object.tsv')
print('aggregate object costs, sum across native files (unique nodes within each object)')
bin=collections.defaultdict(lambda:[0]*4)
for r in obj:
    k=(r['target'],r['alg'],r['codec'])
    for i,a in enumerate(('root_B','unique_node_B','unique_nodes','model_locator_B')):bin[k][i]+=int(r[a])
for k,v in sorted(bin.items()):print(*k,*v,sep='\t')
print('authentic Snappy 4KiB target edit costs, globally deduplicated within each object')
for r in rd(d/'object-edits.tsv'):
    if r['baseline']=='base-SNAPPY.parquet' and r['target']=='4096' and r['alg'] in ('flat-fixed64','flat-hash16','flat-hash64','flat-ctx64','tree-hash64') and r['codec'] in ('raw','ids'):
        print(*[r[a] for a in ('edit','alg','codec','new_nodes','new_node_B','new_leaves','new_leaf_B','new_stream_root_B')],sep='\t')
print('synthetic control directory update costs, repeated across matched streams')
s=collections.defaultdict(list)
for r in rd(d/'edits.tsv'):
    if not r['edit'].startswith('actual-'):
        t=r['edit'],r['alg'],r['codec']
        s[t].append(int(r['new_node_B'])+int(r['new_root_B']))
for k,v in sorted(s.items()):
    if k[2]=='raw':print(*k,len(v),int(statistics.median(v)),sorted(v)[(len(v)-1)*95//100],sum(v),sep='\t')
print('cold point metadata bytes/calls/serialized charged root')
s=collections.defaultdict(list)
for r in read:
    if int(r['point_count']):s[r['target'],r['alg'],r['codec']].append(r)
for k,v in sorted(s.items()):
    z=sum(int(x['point_count']) for x in v)
    print(*k,z,round(sum(float(r['point_calls_avg'])*int(r['point_count']) for r in v)/z,3),
          round(sum(float(r['point_B_avg'])*int(r['point_count']) for r in v)/z),
          round(statistics.median(int(r['root_B']) for r in v)),sep='\t')
w=collections.defaultdict(lambda:[0]*5)
rr=rd(sys.argv[2])
for r in rr:
    k=r['alg'],r['codec'],r['pattern'],r['cache_nodes']
    for i,x in enumerate(('queries','io_nodes','io_B','cache_hits','cache_high_B')):w[k][i]+=int(r[x])
print('warm/cold metadata bytes per lookup; serialized cache exposure, not RSS')
for k,v in sorted(w.items()):
    if k[1]=='ids':
        print(*k,*v,round(v[1]/v[0],3),round(v[2]/v[0]),sep='\t')
print('verified point lookups',sum(int(r['point_count']) for r in read),sum(int(r['queries']) for r in rr))
