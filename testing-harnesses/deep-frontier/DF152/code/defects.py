#!/usr/bin/env python3
"""defects.py REPO OUT: plants one defect at a time in a copy of the package and runs the DF152 tests; every one must be caught"""
import subprocess,sys,pathlib,concurrent.futures as cf,shutil
R,O=pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]); src=(R/'zeros3.go').read_text()
D={'phrase never given back':('		if e.phrases[p]--; e.phrases[p] == 0 {\n			e.bytes -= int64(h.cost[p])','		if e.phrases[p]--; e.phrases[p] == 0 {\n			e.bytes -= 0'),
'phrase paid by each holder':('		if e.phrases[p]++; e.phrases[p] == 1 {','		if e.phrases[p]++; e.phrases[p] >= 1 {'),
'raw chunks priced as shared':('!seen[c] && !g.craw[c] {','!seen[c] {'),
'sharing under a read price':(' || p.ReadWeight > 0 || p.WholeWeight > 0 {',' {'),
'families never split':('	if !relatedPacks || !packRefOn || total < 2*relatedMin {','	if true || !relatedPacks || !packRefOn || total < 2*relatedMin {'),
'the rest is lost':('		out[k] = append(out[k], c)\n	}\n	switch {','		if k > 0 {\n			out[k] = append(out[k], c)\n		}\n	}\n	switch {'),
'pass limits ignored':('		fits := lim == nil ||','		fits := true || lim == nil ||'),
'cancelled pass goes on':('			if err := enc.checkpoint(); err != nil {\n				return nil, err\n			}\n		}\n	}\n	size := map','			_ = enc.checkpoint()\n		}\n	}\n	size := map'),
'one shared window joins':('				if v >= max(2, len(fs)/relatedShare) {','				if v >= 1 {')}
def run(kv):
    i,(n,(a,b))=kv; assert src.count(a)==1,(n,src.count(a)); d=O/f'd{i}'; d.mkdir(parents=True,exist_ok=True)
    for f in list(R.glob('*.go'))+[R/'go.mod']: shutil.copy(f,d)
    if not (d/'testdata').exists(): (d/'testdata').symlink_to(R/'testdata')
    (d/'zeros3.go').write_text(src.replace(a,b))
    p=subprocess.run(['go','test','-count=1','-run','^TestDF152','.'],cwd=d,capture_output=True,text=True)
    f=[l.split()[2] for l in p.stdout.splitlines() if l.startswith('--- FAIL')]
    return f"{'caught' if f else 'MISSED'}  {n}: {' '.join(f) or p.stdout[-200:]+p.stderr[-200:]}"
only=sys.argv[3:]
with cf.ThreadPoolExecutor(2) as x: print('\n'.join(x.map(run,[(i,kv) for i,kv in enumerate(D.items()) if not only or kv[0] in only])))
