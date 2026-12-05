import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ('001','dwDcoreIndex.indexBase;insertMixed','Exact software warm-up scheduling','Initial authentic build 0.8958 relative; cold native and real rebase not material','native-summary.tsv','unroll','NO_BENEFIT','Retain exact warm-up control; no default change.'),
 ('002','dwDcoreIndex.insertMixed','Skip ordinary home-slot warming for small tables','Combined source/gate authentic index-build geomean 1.1338 relative','selection.tsv','skip','REGRESSION','No broad win.'),
 ('003','dwDcoreIndex.insertM','Conservative empty first-home path','Authentic build geomean 0.9862; worse than selected warm-up','selection.tsv','fast','NO_BENEFIT','Whole-placement invariant holds; no evidence of meaningful gain.'),
 ('004','dwDcoreIndex.indexBase','Batch 16 locality control','Authentic build geomean 1.0064','selection.tsv','b16','NO_BENEFIT','Keep paired results.'),
 ('005','dwDcoreIndex.indexBase','Batch 128 locality control','Authentic build geomean 1.0230','selection.tsv','b128','NO_BENEFIT','Keep paired results.'),
 ('006','dwDcoreIndex.indexBase;insertMixed;insertM','Compose independent exact warm-up and probe alternatives','Authentic build geomean 0.9988','selection.tsv','combined','NO_BENEFIT','Composition does not win.'),
 ('007','dwDcoreIndex;authIdxCache.get','Guarded lazy pages preserve virtual slots and cache charge','16.78 MB to 135168 bytes table used; dense fallback CPU regresses','exact-paged.txt','paged','PROTOTYPE','No default or representative workload claim.'),
 ('008','dwDcoreIndex.indexPeriodicBase','Prove fixed-point and count unchanged drops','Synthetic 512 KiB 5.48 to 1.11 ms; allocation unchanged','cycle-summary.tsv','period','PROTOTYPE','Need verified periodic prevalence and diverse integrated wins.'),
 ('009','dwDcoreIndex.indexPeriodicBase;authIdxCache.get','Compose sparse physical pages with exact fixed-point cycle guard','Synthetic 512 KiB 5.48 to 0.071 ms; 16.78 MB to 0.320 MB; zero whole authentic fixtures trip gate','cycle-summary.tsv','paged-period','PROTOTYPE','Preserve exact branch-only prototype; no default.'),
]
add('FINDINGS.tsv',[(f'LR35-{i}',pin,s,method,'LOW','resource','checked params, exact source bytes and preserved insertion order',eff,'isolated alternatives plus native selected/period proofs',f'LR35/raw/{e}','independent logical table/program oracle; outcome restricted to repeated measured scopes',st,nxt)for i,s,method,eff,e,m,st,nxt in rows])
add('PATCH_INDEX.tsv',[(f'LR35-{i}',pin,path:=f'LR35/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'LR35/REPRODUCE.md',st,nxt)for i,s,method,eff,e,m,st,nxt in rows])
add('RESEARCH_INDEX.tsv',[('LR35','LR35/SOURCES.md','Six complete primary texts (165 pages), 2025–2026, verified full exports','Exact hash-table warm-up, probed slots, verified periodic fixed-point and sparse backing','cold native planner; actual cloned grouped rebase; native index cache admission','PARTIAL: no general warm-up win; synthetic memory/CPU prototype is exact but gated narrowly')])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b"""
### LR35-IDEA-01: Workload-measure contained periodic runs before generalizing
Keep only bounded windows with a verified full run witness; never skip crossing-window probes or move a source position ahead of existing state. Count run prevalence on representative raw byte objects separately from archive tar members and stronger synthetic stress tests before opening a replacement design.

### LR35-IDEA-02: Specialize dense/sparse hot loops only if sparse coverage merits it
The scoped physical layout pays table-access routing cost even on dense fallback. A future experiment can dispatch once outside the insert/read loops but must preserve same bounded tag/probe decisions and stored words, including collisions; compare compiled hot loops and instruction/cache miss profiles. No promoted patch.
""")
