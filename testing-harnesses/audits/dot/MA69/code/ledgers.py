from pathlib import Path
import hashlib,sys
source,stage=map(Path,sys.argv[1:])
p='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def append(filename,records):
 with (stage/filename).open('w') as f:
  f.write((source/filename).read_text())
  for v in records:print(*v,sep='\t',file=f)
entries=[
 ('repBuilder.encodeExe','Write canonical data and unit table consecutively rather than copy the entire image','heap','same serialized bytes and digest inputs','independent gofmt build alloc 16.78 -> 12.67 MB','five exact native construction pairs and B9 authority','matrix.csv','high','PATCH_READY','rebase; distant writes may not have the same elapsed gain'),
 ('exeTables.readRegion','Clip last exact code window to selected end plus bounded lookahead','IO/heap','previous restart retained and candidate lookahead respected','65,541 -> 4,621 B on early 4 KiB slices; late slices much less improvement','native body meter and 2492 exact boundary assertions','native-exact.txt','high for geometry','PATCH_READY','compare isolated auth backing on current source'),
 ('exeNormalize original-byte halo','Remember the last overwritten slot across the bounded original-byte dependency','heap/CPU','candidate never needs more than five bytes of history; rewrites advance by at least five','normalization group: 3.71 MB -> .297 MB gofmt allocation','native ELF/PE normalized digest, sealed exact restore','matrix.csv','high exactness; grouped perf','PATCH_READY','qualify current parser/lookback unchanged'),
 ('exeRestartRuns; exeRestarts','Stream disallowed restart runs while preserving stock cursor/saturation behavior','heap','entire slot and original lookback dependencies unchanged','corrected variant matched 968 offsets, 256 random/saturated geometries','nine native recipe digests and independent oracle','restart-oracle.txt','high for scope','PATCH_READY','do not use preliminary phase-A restart diff'),
 ('exeParseUnitMode; exeLoad','Avoid building unused ordered units in cold decoding path','heap','same address lookup, content check and parse rejects','gofmt 248,597 -> 174,868 allocated B per cold table load','five pairs and exact native replay; unchanged table bytes','matrix.csv','high','PATCH_READY','optimize cache cost separately only if measured'),
 ('exeReadRange; exeScratch','Reuse request-local read scratch across exact regions','heap','writes are standard io.Writer calls; every reused portion fully filled','gofmt whole 3.18 -> 1.05 MB allocated; mixed elapsed','five separate pairs plus mixed native and B9 proof','matrix.csv','high for allocation','PATCH_READY','no universal throughput claim'),
 ('exeHeaderCandidate','Reject incompatible ELF/PE machine before staging','IO/heap','same legacy format validation; valid candidate can read a second prefix','ARM64 1,639,048 -> 588 B; ordinary AMD64 C still reads whole file plus 64 B','real Go cross build and independent C control','c-control.txt','high for narrow class','PROMISING_NEEDS_VALIDATION','price workload rejected-machine frequency on current source'),
 ('exeUniqueUnits; exeTables.normPtrs','Reuse sorted-address order for single selection and guard rare pointer tags before map lookup','heap/CPU','same collisions, order and original slot values','native normalization group saves 92–93% allocated; marginal CPU not isolated','exact nine-file digests, standard native B9','matrix.csv','high exactness; grouped performance','PROMISING_NEEDS_VALIDATION','attribute separately if needed after rebase'),
 ('exeUnitTable; xdEncode','Measure raw and normalized engine-native delta envelope independently','storage economics','identical version pair and buffer codec; not whole-store bytes','linked Linux -24.6%, linked Windows -17.3%; stripped near parity','four exact version pairs and same envelope digest across optimized implementations','storage-evidence.txt','high for selected families','NEGATIVE_WITH_EVIDENCE','do not claim universal storage win or new persistent savings'),
]
append('COVERAGE.tsv',[('MA69',p,'zeros3.go',98532,99475,'executable normalization and exact decoder .. exeTables.readRegion',hashlib.sha256(Path('base/scope.go.txt').read_bytes()).hexdigest(),'REVIEWED','MA69-001..MA69-009',p)])
append('FINDINGS.tsv',[(f'MA69-{i:03}',p,a,b,'LOW',c,d,e,f,'MA69/raw/'+g,h,j,k) for i,(a,b,c,d,e,f,g,h,j,k) in enumerate(entries,1)])
def row(i,n,desc='',status=None):
 e=entries[i-1]
 patch=Path('patches')/(n+'.patch')
 return f'MA69-{i:03}',p,'MA69/'+str(patch),hashlib.sha256(patch.read_bytes()).hexdigest(),desc or e[1],'MA69/REPRODUCE.md',status or e[8],e[9]
append('PATCH_INDEX.tsv',[
 row(1,'stage'), row(2,'clip'),row(3,'halo'),row(4,'restart'),row(5,'unitload'),row(6,'scratch'),row(7,'prefix'),
 row(8,'unique'),row(8,'ptrs'),row(3,'norm','corrected normalization composition'),row(6,'read','clipped + reusable buffer composition'),
 row(1,'combined','corrected first eight-candidate composition','PROTOTYPE_ONLY'),row(1,'full','qualified composition including request scratch')
])
append('IDEAS.md',[])
with (stage/'IDEAS.md').open('a') as f:
 f.write('''\n### MA69-IDEA-01: Price later restart work and fixed metadata\nClipping helped 4 KiB reads close to the restart, not late ones which still reconstruct the prefix. Compare finer or transient proof-derived restarts only if the measured request mix pays for the extra metadata and cannot already be satisfied by cached output windows.\n\n### MA69-IDEA-02: Cost-sensitive use of conditioned executable deltas\nA real linked variant may save meaningful delta bytes after normalization, while stripped builds retained little envelope benefit in this corpus. Admission needs native data/recipe cost and actual range work, not a universal transform preference.\n''')
