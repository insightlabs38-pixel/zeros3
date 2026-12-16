from pathlib import Path
import json,sys
a,p,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4496VortexLoopbackPacing','TestMA4506WaRPPlan').replace('MA4496 workers=','MA4506 workers=')
plan=[x for x in json.loads(p.read_text()) if (x['parallelism'],x['delay_ms'])==(4,25)][0]
assert plan['modeled_choice']==3
g=plan['planned']
arr=str(g).replace('[','{').replace(']','}')
data=sum(z-a for a,z in g)
old="shapes := [][][2]int64{fuse, mid, split}"
assert s.count(old)==1
s=s.replace(old,f"candidate := [][2]int64{arr}\n shapes := [][][2]int64{{fuse, mid, split, candidate}}")
s=s.replace('4 * time.Millisecond, 25 * time.Millisecond','25 * time.Millisecond, 80 * time.Millisecond')
s=s.replace('[]int{1, 4}', '[]int{4}')
s=s.replace('[]int64{4896372, 1994720, 68760}[arm]',f'[]int64{{4896372, 1994720, 68760, {data}}}[arm]')
assert '80 * time.Millisecond' in s and str(data) in s
b.write_text(s)
