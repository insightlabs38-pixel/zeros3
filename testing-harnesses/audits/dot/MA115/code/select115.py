from pathlib import Path
from csv import DictReader
from statistics import median
import sys
data=list(DictReader(Path(sys.argv[1]).open(),delimiter='\t'))
groups={a['fixture'] for a in data if a['mode']=='base' and a['fixture']!='fixture-body'}
assert len(groups)==4
m={(a['mode'],a['fixture']):a for a in data}
def p(mode):
 a=[m[mode,x] for x in sorted(groups)]
 b=[m['base',x] for x in sorted(groups)]
 x=median([int(v['allocs_saved'])/int(s['allocs_op']) for v,s in zip(a,b)])
 y=median([int(v['b_saved'])/int(s['b_op']) for v,s in zip(a,b)])
 t=median([float(v['ns_ratio']) for v in a])
 return x,y,t
out=[]
for mode in ('base','aa','prefix','strpart','keypart'):
 x,y,t=p(mode);out.append(f'{mode}\t{x:.4f}\t{y:.4f}\t{t:.4f}')
a,b,k=p('keypart')
x,y,z=p('strpart')
best='keypart' if a>=.30 and b>=.10 and k<=1.10 else ('strpart' if x>=.15 and y>=.10 and z<=1.10 else 'prefix')
Path(sys.argv[2]).write_text('candidate\tmedian_alloc_fraction_saved\tmedian_byte_fraction_saved\tmedian_stage_time_ratio\n'+'\n'.join(out)+'\nselected\t'+best+'\n')
print(best)
