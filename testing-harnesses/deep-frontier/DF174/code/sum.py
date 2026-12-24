import json,glob,sys,os
S=os.path.dirname(os.path.abspath(__file__))
rows={}
for f in sorted(glob.glob(S+'/out/*.jsonl')):
    L=[json.loads(x) for x in open(f)]
    e=[x for x in L if x['step']=='end']
    if not e: continue
    e=e[0]; st=[x for x in L if x['step'] not in('end',)]
    print(f"{e['fam']:14} {e['arm']:18} logical {e['logical']/1e6:6.2f} end {e['store']/1e6:6.2f} mean {e['mean']/1e6:6.2f} cache {st[-1]['cache']/1e6:5.2f} maintCPU {e['maint_cpu']:7.1f} written {sum(x['wchar'] for x in st)/1e6:7.1f} readCPU {e['read_cpu']:.2f} idle {st[-1]['cpu']:.2f}")
