import csv
import hashlib
import subprocess
import sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
with (out/'MA58/raw/admissions.tsv').open() as f: rows=list(csv.DictReader(f,delimiter='\t'))
add('FINDINGS.tsv',[(f'MA58-{r["id"]}',pin,r['symbols'],r['mechanism'],r['severity'],r['class'],r['contract'],r['effect'],r['scope'],f'MA58/raw/{r["evidence"]}',r['confidence'],r['status'],r['next']) for r in rows])
add('PATCH_INDEX.tsv',[(f'MA58-{r["id"]}',pin,p:=f'MA58/patches/{r["patch"]}.patch',hashlib.sha256((out/p).read_bytes()).hexdigest(),r['symbols'],'MA58/REPRODUCE.md',r['status'],r['next']) for r in rows])
add('COVERAGE.tsv',[('MA58',pin,'zeros3.go',90393,91192,'rgBuild .. rgIndexedCandidates',(out/'MA58/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA58-001..MA58-009',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b'''
### MA58-IDEA-01: Scoped metadata compaction needs latency qualification
Carrying only a decoded digest and needed external chunks reduces allocation on large alias-heavy states, but wall time was inconclusive. Price files, live residency, metadata scan time and actual scoped optimizer activity on several native stores before adopting it.
''')
