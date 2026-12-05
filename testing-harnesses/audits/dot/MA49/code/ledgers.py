import hashlib,subprocess,sys
from pathlib import Path
out,repo,ref=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def prev(f):
    return subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(prev(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ("001","authRefine;dwDcoreIndex.MatchLocal","Private descriptor workspace for each literal rematch","real Lua/nginx mixed literal control: 329,856 to 213,840 B/op, 913 to 7 allocations","screen.tsv","PATCH_READY","refine","Same COPY/literal wire and match order; no retained data beyond the existing target"),
 ("002","xdFromDw;authMigrator.bestDelta","Reuse operation conversion workspace across candidates","very small allocation/code-path effect in authentic candidate construction; isolated timing inconclusive","screen.tsv","PROTOTYPE","convert","Keep separate; not in selected reference"),
 ("003","authMigrator.deltaAddedBytes","Share target membership only within one bestDelta call","already-pinned 1,024-reference accounting 658,816 to 84,864 B per eight price calls","screen.tsv","PATCH_READY","cost","Keep live ref lookup and fresh validated marshal"),
 ("004","authMigrator.deltaAddedBytes","Cache canonical pin price within that one target","4,093-reference unpinned synthetic price 29.81 to 5.18 MB; composition 2.88 MB","screen.tsv","PATCH_READY","pin","Shape is synthetic; rely on native plan correctness and macro budgets"),
 ("005","authMigrator.bestDelta","Evaluate single-worker matching without per-base goroutine","exact isolated plans; lower CPU in some cells, allocation delta small and intervals not generally separable","screen.tsv","PROTOTYPE","serial","No changes to the multi-worker route; optional recheck"),
 ("006","authMigrator.deltaCompressor","Keep one price-only flate workspace per serial migration pass","authentic recompressed candidate B/op 5.34 to 4.37 MB, raw policy control unchanged","codec.tsv","PROTOTYPE","compressor","Memory-only option; complete-plan CPU did not improve. Keep workspace private."),
 ("007","authMigrator.bestDelta;deltaAddedBytes;authRefine","Qualify refinement, exact price membership/pins, and compressor composition","matched all crossed native dry/applied plan and stored record receipts, lifecycle/race/build","cpu-summary.tsv","PROTOTYPE","selected","No default recommendation: warm 12-target CPU median rose even though recompressed allocation declined"),
 ("008","authMigrator.bestDelta","Compose original five ablations as a screen control","exact auth delta wire; preserved rejected small lanes as a separate comparison","screen.tsv","PROTOTYPE","combined","Not the final selected reference"),
]
add('FINDINGS.tsv',[(f'MA49-{i}',pin,s,method,"LOW","resource","bounded native multi-base price/match paths",eff,"actual source fixtures and synthetic price/refine matrices",f"MA49/raw/{e}","exact receipts; local resource results",status,nxt)for i,s,method,eff,e,status,m,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA49-{i}',pin,path:=f'MA49/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,"MA49/REPRODUCE.md",status,nxt)for i,s,method,eff,e,status,m,nxt in rows])
add('COVERAGE.tsv',[('MA49',pin,'zeros3.go',84278,84952,'xdFromDw .. commitRep and adjacency',(out/'MA49/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA49-001..008',pin)])
(out/'IDEAS.md').write_bytes(prev('IDEAS.md')+b"""
### MA49-IDEA-01: Verify lifetime and memory effect of windowed teardown
The applying windowed path releases readers before exact proof, while several no-publication exits rely on defers. Forced scavenging, per-reader page cache lifetime and the shared window cache have different lifetimes. Measure peak RSS and elapsed time together on several sequential >32 MiB histories before changing cleanup order, pacing or guarantees.

### MA49-IDEA-02: Only price-cache windows with a complete source/staging contract
The guarded cached-size route does not make opening and indexing the chosen base redundant: a later read error has real visibility and fallback implications. It also does not authorize skipping exact encoding or CAS proof. Check precise lease/invalidation and path-independent early-out conditions if profiling warrants it. Preserve live-space rechecks.
""")
