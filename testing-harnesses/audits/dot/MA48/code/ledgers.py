from pathlib import Path
import hashlib,subprocess,sys
out,repo,ref=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def existing(f):
    v=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return v if v.endswith(b'\n') else v+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
rows=[
 ('001','authMigrator.candidates','Bound normalized top-eight without sorting all eligible candidates','65,536 history ranking: 9.09 to 4.73 MB/op from selector alone, exact tie order','recheck-rank-top.csv','PATCH_READY','top','Preserve full-sort fallback for unnormalized limits; recheck indexed selection'),
 ('002','authMigrator.candidates','Size score map from known distinct history','65,536 history: 9.09 to 6.73 MB/op independently; no candidate filter change','screen-hint.csv','PATCH_READY','hint','Exclude score semantics changes; validate naturally sparse lookup'),
 ('003','authMigrator.candidates','Combine exact bounded rank and score hint','65,536 history: 9.09 to 2.36 MB/op; 4-run local 25.52 to 7.38 ms','recheck-rank-rank.csv','PATCH_READY','rank','Retarget against latest validated development and keep exact candidate order'),
 ('004','authMigrator.groupCDCRefs','Reuse per-member exact dedup map after clearing','512 synthetic members 14.41 to 9.77 MB/op in combined exact ref/reclaim measurement','recheck-group-clear.csv','PATCH_READY','clear','No price or per-member count change'),
 ('005','authMigrator.groupCDCPlan;groupReclaimableParts','Capture exact first references while counting','Lower isolated wall time with larger auxiliary list than clear-only; charge retained metadata','recheck-group-group.csv','PROTOTYPE','group','Optional; do not conflate array cost with lower CPU on fixture'),
 ('006','authMigrator.planRepGroupsUnion','Compute total group bytes only when the threshold can run','Native TAR with ratio flag disabled: 21.19 to 16.26 MB/op in isolated lane','native-guard.csv','PATCH_READY','guard','Maintains exact cutoff and compare composed cases; unchanged recorded physical price'),
 ('007','authMigrator.planRepGroupsUnion','Reuse the completed group exact reclaim price','Native TAR with ratio flag disabled: 21.19 to 14.31 MB/op in isolated lane','native-reuse.csv','PATCH_READY','reuse','Same first occurrence order and memo price equality'),
 ('008','authMigrator.planRepGroupsUnion','Combine threshold guard and built price reuse','Native TAR with ratio flag disabled: 21.19 to 14.31 MB/op, identical plans across six paths','native-economics.csv','PATCH_READY','economics','Repeat real price reads on retarget'),
 ('009','authMigrator ranking and group cost','Qualify composed exact candidate and union-accounting changes','Native delta and representation plans exact, targeted indexed and race checks','qualified-extract.log','PATCH_READY','reference','Independent mode review before adoption'),
 ('010','authMigrator.groupCDCPlan;groupReclaimableParts','Ordered-first array without reusable member maps','Exact shape control; 512 synthetic members 14.36 to 15.14 MB/op, despite lower wall time','screen-union.csv','PROTOTYPE','union','Not a memory-first substitute on this fixture'),
]
add('FINDINGS.tsv',[(f'MA48-{i}',pin,s,what,'LOW','resource','native planner ranking and exact group prices',effect,'scoped group/candidate workloads',f'MA48/raw/{ev}','high exactness; timing is scoped',st,nxt) for i,s,what,effect,ev,st,patch,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA48-{i}',pin,path:=f'MA48/patches/{patch}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'MA48/REPRODUCE.md',st,nxt) for i,s,what,effect,ev,st,patch,nxt in rows])
add('COVERAGE.tsv',[('MA48',pin,'zeros3.go',83643,84277,'authRepCand .. allocatedWindowDelta',(out/'MA48/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA48-001..010',pin)])
ideas="""
### MA48-IDEA-01: Avoid materializing history-only candidates under a proven score bound
Bounded ranking still builds a score entry for each same-key history revision. If a history is strictly sorted with unique indices and bonus is exactly one, validate membership for already-scored candidates and only visit the largest eligible history-only indices needed at score one. Preserve complete indexed candidates, ties, depth/window filtering, and fallback for disordered/duplicate/unnormalized histories. LR33 tests the premise; no change yet.

### MA48-IDEA-02: Separate speculative group union staging from authoritative validation
The first-occurrence accounting lane removes decoding work but adds memory to an already exact planning scan. A more compact ref representation may avoid this tradeoff only if concrete per-file quantities and first-price order survive all opt models and real deferred/error paths. Keep validated marshal and read checks. The tested reference uses only lower-risk dedup reuse and nonredundant price calls.
"""
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+ideas.encode())
