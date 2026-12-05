from pathlib import Path
import sys,hashlib,subprocess
out,repo,ref=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def existing(f):
    v=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return v if v.endswith(b'\n') else v+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
rows=[
 ('001','authSketch.add','Do not temporarily append an extra entry when bottom-k is already full','4 KiB direct 1,008 to 752 B/op in isolation; persisted hash order unchanged','screen-fit.csv','fit','Test representative small and multi-part sketch inputs after retargeting'),
 ('002','authFeatures','Bypass per-part scheduling for a single contiguous range','4 KiB direct 15 to 6 allocs in isolation; 5 in final sketch composition','screen-single.csv','single','Do not change rolling hash or requested k'),
 ('003','authSketchAt','Use contiguous outgoing bytes for internal rolling windows','Repeated sketch composition Lua reader 6.31 to 5.04 ms; nginx 36.90 to 28.14 ms','recheck-sketch.csv','contiguous','Exact partial nonzero-read behavior required; no CPU claim for direct-slice lane'),
 ('004','authPieceEnds','Avoid intermediate parsed unit length list','Coded fixture 13,072 to 11,144 B/op; all physical cut coordinates identical','screen-units.csv','units','Legacy isolated allocation count mixed; preserve opaque fallback and multi-frame proof'),
 ('005','Store.authWritePieces','Reserve piece metadata exactly after first successful CAS add','Coded staged write 49,984 to 48,608 B/op, 274 to 269 allocs; legacy count also lower','native-reserve.csv','reserve','Retain nil-empty, cancellation and CAS order'),
 ('006','Store.authProveWithOutput','Bound main output scratch and reuse nonshared probe destinations','4 KiB+7 probes 410,768 to 128,144 B/op, 444 to 438 allocs, exact hashes plus fetched counters','native-proof.csv','proof','Do not share cold contexts or affect admission timing'),
 ('007','authOrderMigration','Use typed order and compare full digest only at timestamp tie','65,536 mixed 25.36 to 17.36 ms; 128,910 exact chronology positions','sort-sort.csv','sort','Check small/large timing and same tie ordering after retargeting'),
 ('008','Store.authority proof/sketch/migration','Compose selected independent scoped work','native real grouped/loose reopened stores, exact output, race and standalone','qualified-extract.log','reference','Use individual patches rather than stacking'),
]
add('FINDINGS.tsv',[(f'MA47-{i}',pin,s,what,'LOW','resource','authority planner and proof',effect,'scoped verified planner and scratch body data',f'MA47/raw/{ev}','high exactness; scoped bench','PATCH_READY',nxt) for i,s,what,effect,ev,patch,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA47-{i}',pin,path:=f'MA47/patches/{patch}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'MA47/REPRODUCE.md','PATCH_READY',nxt) for i,s,what,effect,ev,patch,nxt in rows])
sha=(out/'MA47/raw/scope.sha256').read_text().split()[0]
add('COVERAGE.tsv',[('MA47',pin,'zeros3.go',82955,83642,'authSketch .. AuthorityMigrateContext',sha,'REVIEWED','MA47-001..008',pin)])
idea='''
### MA47-IDEA-01: Minimize exact proof destination scratch further
Main proof and cold probe contexts remain deliberately independent. Today a separate narrow probe destination is allocated once per proof. Consider reusing its already-consumed whole-proof buffer only if writer and hash lifetime are verified, size handling exact, and the next probe never mistakes failed bytes for evidence. This is a smaller candidate than the verified proof-buffer patch and is not promoted.

### MA47-IDEA-02: Price actual oldest-index cache hit shapes before changing indexing
authIdxCache already deduplicates concurrent index builds by exact immutable content identity and admits only complete builds. Measure depth/reuse profiles before replacing its simple order slice; do not reuse a build under differing index-policy parameters. No cache issue proven here, distinct from MA45's native program second-entry MRU.
'''
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+idea.encode())
