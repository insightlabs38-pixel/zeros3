from pathlib import Path
import hashlib, sys
source,stage=map(Path,sys.argv[1:])
p='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def append(filename,records):
    with (stage/filename).open('w') as f:
        f.write((source/filename).read_text())
        for v in records:print(*v,sep='\t',file=f)
entries=[
 ('agTailLocked; agScanSpan','Read unindexed tail only, preserving absolute cursor and frame policy','IO/heap','previously indexed immutable prefix, including retry from unsealed snap','24,122,816 -> 3,616 bytes with identical calls and digests','native second store plus B9 cross-process, exact warm and reopen','native-summary.csv','high','PATCH_READY','rebase independently; cold scans unchanged','tail'),
 ('agCompact; agSeal; agReadSealAt','Prevent needless churn when there are no reclaimable record frames, tombstones or gaps','storage/write IO','seal position verified; indexed record span exactly covers data','3,600 one-piece rows: 328,320 -> 0 B per pass; real 720 object lane 66,048 -> 0 B; unchanged allocated size','native and real bodies, reopen guard and tombs still reclaim','physical-evidence.txt','high','PATCH_READY','recheck compaction admission on latest source','density'),
 ('agRewrite','Hold compact storage for sparse sets of deciding frames','retained heap','half or less of group buffer survives; unchanged append and CRC','1-in-17 survivor: 888,864 -> 58,448 B at snapshot','five native pairs and exact copied/reclaimed bytes','native-summary.csv','high retained; modeled heap not app RSS','PATCH_READY','watch local transient copy cost on denser histories','compact'),
 ('agLog.indexEntries; agLog.apply','Store one superseded membership per group, not each same-group rewrite','heap','membership-only consumers; any valid old group is still represented','hot deck 2996 -> 44 entries with identical current records','multi-group churn, tomb reclamation, race and reopen','native-summary.csv','high','PATCH_READY','keep logical multiplicity out of new readers','history'),
 ('agAppendHooks','Write a single frame directly; allocate multi-frame concatenation once','heap/CPU','immutable frame bytes, same fsync/visibility and write positions','256 frames: 416,633 -> 210,870 B per call; 1 frame saves 208 B','five paired native append runs, 33 process-kill cuts','append-summary.csv','high allocation; timing local','PATCH_READY','evaluate native protocol latency independently','append'),
 ('agSealPayload; agSeal; agReadSeal','Size seal payload and index frame exactly; preallocate checked entry array','heap/CPU','identical serialized payload, CRC, offsets, and sealing','4096: reader 1,228,736 -> 417,792 B; payload 685,466 -> 155,648 B','index read and encode matrix, B9 verify and closure','seal-summary.csv','high','PATCH_READY','rebase separately; report startup and sealing distinct','seal'),
 ('agRewrite older-membership filter','Look for outside history only on deciding tombs','CPU','same winner, lock visibility and legacy semantics','native exact; no isolated CPU speed claim','working composition and tombstone controls','qualification-ordinary.txt','high exactness','PROMISING_NEEDS_VALIDATION','attribute at scale if record CPU still matters','filter'),
 ('agLog.indexOpened','Reuse parsed active rows instead of a capacity-trimmed append','heap tradeoff','same live/log state; larger parser buffer can remain referenced','8–9% less allocated on reload; 10–40% more active extent on four of six shapes','five cold active reload pairs and negative resident control','reuse-summary.csv','high on measured heap/capacity','NEGATIVE_WITH_EVIDENCE','preserve as negative; no default adoption','reuse'),
]
append('COVERAGE.tsv',[('MA68',p,'zeros3.go',97357,98531,'grouped authority record log .. agVerify',hashlib.sha256(Path('base/scope.go.txt').read_bytes()).hexdigest(),'REVIEWED','MA68-001..MA68-008',p)])
append('FINDINGS.tsv',[(f'MA68-{i:03}',p,a,b,'LOW',c,d,e,f,'MA68/raw/'+g,h,j,k) for i,(a,b,c,d,e,f,g,h,j,k,name) in enumerate(entries,1)])
def patch(i,name,scope,status,gate):
    path=Path('patches')/(name+'.patch')
    return f'MA68-{i:03}',p,'MA68/'+str(path),hashlib.sha256(path.read_bytes()).hexdigest(),scope,'MA68/REPRODUCE.md',status,gate
listed=[patch(i,e[-1],e[1],e[8],e[9]) for i,e in enumerate(entries,1)]
listed+=[patch(1,'combined','first composed variant, contains rejected active-row reuse','PROTOTYPE_ONLY','do not promote this composition'),
 patch(2,'full','full lab composition, contains rejected active-row reuse','PROTOTYPE_ONLY','do not promote this composition'),
 patch(2,'selected','qualifying composition excluding blind active-row reuse','PATCH_READY','verify current source and ordering before port')]
append('PATCH_INDEX.tsv',listed)
append('IDEAS.md',[])
with (stage/'IDEAS.md').open('a') as f:
    f.write('''\n### MA68-IDEA-01: Preserve tight active-group resident capacity\nReusing parsed active entries avoids a transient copy but retained 10–40% larger row extents on four of six shapes. If open time becomes significant, investigate exact sizing only with an allocator-correct retained-memory gate.\n\n### MA68-IDEA-02: Select group compaction by actual reclaimable work\nAll-live, contiguous and tomb-free groups cannot shed record bytes. Keep the proven guard; test a broader byte-benefit estimate separately for mixed tombs, legacy overlap, skewed groups and format-block allocation before changing remaining threshold policy.\n''')
