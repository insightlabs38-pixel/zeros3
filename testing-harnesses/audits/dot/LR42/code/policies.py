from collections import defaultdict
from pathlib import Path
import csv,json,re,statistics,sys

def rows(filename):
    result=[]
    for line in filename.read_text().splitlines():
        off=line.find('{"')
        if off<0:continue
        try:result.append(json.loads(line[off:]))
        except json.JSONDecodeError:pass
    return result

root=Path(sys.argv[1]); mode=sys.argv[2]; w=csv.writer(sys.stdout)
def med(vals):return statistics.median(vals)
if mode=='adaptive':
    g=defaultdict(list);summary={}
    for x in rows(root/'adaptive.txt'):
        k=(x.get('case'),x.get('cut'))
        if x['type']=='adaptive_case':summary[k]=x
        elif x['type']=='adaptive_range':g[k].append(x)
    w.writerow(['case','pred_token_cut','blocks_explicit','skeleton_delta_B','index_B','compressed_B','samples','body_B','calls','header_units','ns'])
    for k,a in sorted(g.items()):
        x=summary[k]
        w.writerow([*k,x['replaced'],x['skeleton_B']-x['original_skeleton_B'],x['index_B'],x['compress_B'],len(a),*[med(v[f] for v in a) for f in ('body_B','calls','header_units','ns')]])
if mode=='stored':
    g=defaultdict(dict);recipes=defaultdict(set)
    for p in root.glob('paired-stored-*.txt'):
        i,b=re.search(r'(\d+)-(native|stored)\.txt',p.name).groups()
        for row in rows(p):
            if row['type']=='native_range':g[row['range']][b,int(i)]=row
            elif row['type']=='native_case':recipes[b].add((row['recipe'],row['table_B'],row['zip_B']))
    assert len(recipes)==2 and recipes['native']==recipes['stored'] and len(recipes['native'])==1
    w.writerow(['range','pairs','baseline_body_B','candidate_body_B','baseline_calls','candidate_calls','median_pair_ns_ratio','min_pair_ns_ratio','max_pair_ns_ratio','reproducible_recipe'])
    for key,v in sorted(g.items()):
        i=sorted(j for k,j in v if k=='native' and ('stored',j) in v)
        a=[v['native',j] for j in i];b=[v['stored',j] for j in i]
        ratio=[y['ns']/x['ns'] for x,y in zip(a,b)]
        w.writerow([key,len(i),med(x['body_B'] for x in a),med(x['body_B'] for x in b),med(x['calls'] for x in a),med(x['calls'] for x in b),med(ratio),min(ratio),max(ratio),next(iter(recipes['native']))[0]])
if mode=='coalesce':
    g=defaultdict(list)
    for p in root.glob('coalesce-*.txt'):
        if not p.read_text().endswith('PASS\n'):continue
        for x in rows(p):
            if x['type']!='native_range':continue
            q=next(v for v in ('4096','65536','header','tail','whole') if v in x['range'])
            g[x['case'],x['mode'],q].append(x)
    w.writerow(['case','mode','kind','samples','body_B_med','body_B_max','calls_med','ns_med'])
    for k,a in sorted(g.items()):
        w.writerow([*k,len(a),med(v['body_B'] for v in a),max(v['body_B'] for v in a),med(v['calls'] for v in a),med(v['ns'] for v in a)])
