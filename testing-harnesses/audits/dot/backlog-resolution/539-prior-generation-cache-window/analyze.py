from pathlib import Path
import json
P=Path(__file__).parent
def parse(f):
 return {x['epoch']:x for x in (json.loads(l) for l in (P/f).read_text().splitlines()) if x.get('phase')=='optimize'}
a,b=parse('raw_lanes_lane-cur.jsonl'),parse('raw_lanes_lane-cur-ret.jsonl')
assert a.keys()==b.keys() and all(a[i]['plan_sha']==b[i]['plan_sha'] and a[i]['rc']==b[i]['rc']==0 for i in a)
print('actual_exact_plan_hashes',len(a))
print('actual_rollback_18',a[18]['bin'],a[18]['cpu_s'],b[18]['cpu_s'],a[18]['reuse']['option_hits'],b[18]['reuse']['option_hits'],a[18]['reuse']['option_misses'],b[18]['reuse']['option_misses'],a[18]['plancache'],b[18]['plancache'])
print('actual_all_retention_extra_byte_epochs',sum(b[i]['plancache']-a[i]['plancache'] for i in a),'full_trace_CPU',sum(a[i]['cpu_s'] for i in a),sum(b[i]['cpu_s'] for i in b))
previous=a[14]['plancache']
for h in (1,2,3,4):
 epochs=list(range(15,15+h));actual=sum(b[i]['plancache']-a[i]['plancache'] for i in epochs)
 print(f'window={h} epochs={epochs} previous_dir_upper_bytes={previous} max_extra_byte_epochs={previous*h} actual_keep_everything_excess={actual} reaches_observed_rollback={h>=3}')
print('conditional_epoch_18_CPU_saving',a[18]['cpu_s']-b[18]['cpu_s'])
print('current_owner_scope: key parameters are per kind; exact previous generation usage needs explicit retained-key metadata, cannot infer from opaque digest filenames. This is a storage upper bound, no prediction of equal hit rates or current-owner CPU.')
