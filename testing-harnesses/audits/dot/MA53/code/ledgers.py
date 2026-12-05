import csv,hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=list(csv.DictReader((out/'MA53/raw/admissions.tsv').open(),delimiter='\t'))
add('FINDINGS.tsv',[(f'MA53-{v["id"]}',pin,v['symbols'],v['mechanism'],'LOW','resource',v['contract'],v['effect'],v['scope'],f'MA53/raw/{v["evidence"]}','exact per-mechanism plus real store controls',v['status'],v['next']) for v in rows])
add('PATCH_INDEX.tsv',[(f'MA53-{v["id"]}',pin,path:=f'MA53/patches/{v["patch"]}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),v['symbols'],'MA53/REPRODUCE.md',v['status'],v['next']) for v in rows])
add('COVERAGE.tsv',[('MA53',pin,'zeros3.go',86886,87370,'AuthorityReadCost .. writeAuthSimilarityRun',''+(out/'MA53/raw/scope.sha256').read_text().split()[0],'REVIEWED',f'MA53-{rows[0]["id"]}..{rows[-1]["id"]}',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b"""
### MA53-IDEA-01: Keep a direct availability proof scoped to its one body
Whole-store inventory still belongs to reachability and maintenance reports. Named-body copy/restore must still resolve and verify its entire closure locally. Do not reuse the old inventory result or reuse component stats across store mutations.

### MA53-IDEA-02: Test virtual-location layouts against tiny and wide body fanout
Locators keep exact first claims; changing the stored body-sha representation need not affect the public layout. Full rebuild still parses verified manifests, which can dominate the footprint. Sample real per-body fanout before deploying any two-shape private index.

### MA53-IDEA-03: Keep logical read accounting independent of the output sink
A pin has an exact piece access schedule and a private cold budget. Deltas and representation readers can repeat windows or fall back to materialization, so generic split reads can change the metric. Check a direct counted read path against repeated-piece eviction and actual seek behavior as separate experiments.
""")
