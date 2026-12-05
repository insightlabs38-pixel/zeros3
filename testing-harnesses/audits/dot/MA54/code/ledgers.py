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
rows=list(csv.DictReader((out/'MA54/raw/admissions.tsv').open(),delimiter='\t'))
add('FINDINGS.tsv',[(f'MA54-{v["id"]}',pin,v['symbols'],v['mechanism'],'LOW','resource',v['contract'],v['effect'],v['scope'],f'MA54/raw/{v["evidence"]}','exact per-mechanism plus real store controls',v['status'],v['next']) for v in rows])
add('PATCH_INDEX.tsv',[(f'MA54-{v["id"]}',pin,path:=f'MA54/patches/{v["patch"]}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),v['symbols'],'MA54/REPRODUCE.md',v['status'],v['next']) for v in rows])
add('COVERAGE.tsv',[('MA54',pin,'zeros3.go',87371,88048,'authSimilarityStageReport .. similarityJournalAdditions',''+(out/'MA54/raw/scope.sha256').read_text().split()[0],'REVIEWED',f'MA54-{rows[0]["id"]}..{rows[-1]["id"]}',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b'''
### MA54-IDEA-01: Stream compaction through the already required output verification
Large staged compaction no longer allocates a second posting array, but still retains all input postings. Consider a bounded fan-in set of private run cursors with complete input CRC/digest checks and output-header backfill in scratch. Never publish before every input and the ordinary full final output verification succeed. Scope LR36 against verified output bytes, lookup, peak memory and exact descriptor costs.

### MA54-IDEA-02: Extend root pruning only after measuring distinct history pressure
Early root interning could avoid growing the input arena before an adjacent duplicate pass. Benchmark duplicate-heavy stable snapshots and unique-heavy histories separately. Keep every distinct UUID and expected manifest digest in stable order; reuse no proof across source fences.
''')
