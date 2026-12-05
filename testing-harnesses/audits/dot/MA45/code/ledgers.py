from pathlib import Path
import sys,subprocess,hashlib
out,repo,ref=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def existing(f):
    data=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return data if data.endswith(b'\n') else data+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
status=[
 ('001','Store.authOpenReader','Do not create whole SHA-256 accumulator for a part read','resource','committed native windowed authority record','fresh cached 4KiB 172 to 171 allocations; -128 B/op; unchanged done/whole digest','digest-digest.csv','PATCH_READY','range-hash','Rerun live branch signed whole and partial receipts'),
 ('002','authWinBody.cached','Direct MRU and second-entry moves retain exact LRU','performance','alternating segment-directory and program accesses with large retained order','128 live entries: alternating pair 83.25 to 37.6 ns; real ZW3 sliding second-entry 736 hits','program-trace.log','PATCH_READY','second-entry','Measure native workload distribution; uniform large-cache results do not benefit often'),
 ('003','authWinBody.ReadAt','Resume already decoded containing window without another frame search','performance','repeated range hits of the already verified cached window','cached 4KiB at 2048 frame map: 69.41 to 52.56 ns median; minimal wide-read effect','cursor-cursor.csv','PATCH_READY','frame-cursor','Benchmark actual integrated whole/ranged traffic; no physical I/O claim'),
 ('004','authExecState.execMode;authWinBody.unit;authDeltaBody.ReadAt','Skip redundant pass using parser-validated residual mode','performance','validated ADD/COPY with no possible residual','exact traces and known residual/no-residual native program modes; timing by shape','hint-final-exact.log','PATCH_READY','residual-hint','Rerun native coded/uncoded and legacy differential tests on live code'),
 ('005','authExecState.exec;authWinCache.get;authWinCache.load','Ablate monotone sort, first position, MRU and in-loop residual predicate','performance','scoped synthetic and isolated cache hits','some shape-specific CPU gains; confounded or regression controls; no broad default','screen-summary.csv','NO_BENEFIT','','Revisit only with measured end-to-end hotness'),
 ('006','authWinBody;authExecState;authObjReader','Compose retained window and range changes','resource','grouped/loose native and scratch authority paths','qualified held-out and signed, focused legacy/windowed compatibility, race, standalone','qualified-extract.log','PATCH_READY','combined','Review pieces independently; do not stack on top of this composition'),
]
add('FINDINGS.tsv',[(f'MA45-{i}',pin,s,m,'LOW',cls,pre,r,'native windowed authority replay',f'MA45/raw/{ev}','high exactness; isolated measurements only',st,nxt) for i,s,m,cls,pre,r,ev,st,patch,nxt in status])
add('PATCH_INDEX.tsv',[(f'MA45-{i}',pin,loc:=f'MA45/patches/{patch}.patch',hashlib.sha256((out/loc).read_bytes()).hexdigest(),s,'MA45/REPRODUCE.md',st,nxt) for i,s,m,cls,pre,r,ev,st,patch,nxt in status if patch])
sha=(out/'MA45/raw/scope.sha256').read_text().split()[0]
add('COVERAGE.tsv',[('MA45',pin,'zeros3.go',81497,82284,'windowed authority constants .. authOpenReader',sha,'REVIEWED','MA45-001..006',pin)])
idea='''
### MA45-IDEA-01: Price zero-copy staging for a full authority writer piece
Native window and ZN7 writers can call synchronous casBatch.Add on full chunks; the following asynchronous flush owns staged files, not the caller slice. Count emitted write widths and buffer occupancy first. A candidate may avoid one memory copy or unnecessary eager buffer, but must prove exact piece/hash and ordering, partial-write counts, sticky error and align/finalize behavior. No native write-speed result yet.

### MA45-IDEA-02: Coalescing-aware authority prefetch
The range executor currently prefetches each COPY before reading merged extents. Compare the exact stock planned/fetched spans, handling shared piece/cache hits, translated gaps and downstream verification before combining requests. This is separate from the rejected generic sort check and the measured piece offset index. No throughput or storage claim.
'''
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+idea.encode())
