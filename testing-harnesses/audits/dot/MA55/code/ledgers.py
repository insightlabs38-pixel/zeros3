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
rows=list(csv.DictReader((out/'MA55/raw/admissions.tsv').open(),delimiter='\t'))
add('FINDINGS.tsv',[(f'MA55-{v["id"]}',pin,v['symbols'],v['mechanism'],'LOW','resource',v['contract'],v['effect'],v['scope'],f'MA55/raw/{v["evidence"]}','exact per-mechanism plus real store controls',v['status'],v['next']) for v in rows])
add('PATCH_INDEX.tsv',[(f'MA55-{v["id"]}',pin,path:=f'MA55/patches/{v["patch"]}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),v['symbols'],'MA55/REPRODUCE.md',v['status'],v['next']) for v in rows])
add('COVERAGE.tsv',[('MA55',pin,'zeros3.go',88049,88659,'writeAuthSimilarityTombstones .. authSimilarityQuery.postingWindow',''+(out/'MA55/raw/scope.sha256').read_text().split()[0],'REVIEWED',f'MA55-{rows[0]["id"]}..{rows[-1]["id"]}',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b'''
### MA55-IDEA-01: Direct bounded tombstone writes need the existing durability contract
The focused reader avoids redundant raw/typed copies. A writer variant could pack fixed chunks into a staged file, hashes and fsync before rename, then exact re-open. Do not alter the broad durable writer API or silently substitute weaker publication order.

### MA55-IDEA-02: Keep posting-window cost synchronized with run count and cache policy
New per-run scratch reduces allocation, not header/directory ReadAt calls or time spent checking the journal fence. Test whether hot repeats justify cache-level work on actual verified generation lifetime before adding naturally stale memo state.
''')
