from pathlib import Path
import hashlib,shutil,sys

prev,stage=map(Path,sys.argv[1:3])
stage.mkdir(parents=True,exist_ok=True)
p='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def append(f,rows):
    shutil.copyfile(prev/f,stage/f)
    with (stage/f).open('a') as out:
        for row in rows:print(*row,sep='\t',file=out)
append('COVERAGE.tsv', [('MA67',p,'zeros3.go',96225,97356,'canonical representation staging and shared streams .. zipReadRange',hashlib.sha256(Path('base/scope.go.txt').read_bytes()).hexdigest(),'REVIEWED','MA67-001..MA67-007',p)])
entries=[
 ('canonCached; canonInflateMode','Verify reusable plaintext without writing an extra copy','disk/temp','cache hit + existing source at exact SHA and size','3.28 MB per pass -> 0 or 0.66 MB on shared shapes; control unchanged','native gzip planning and applied authority lifecycle','raw/native-tests.txt','high for temp bytes','PATCH_READY','compare with latest source; no durable savings claimed','gzip'),
 ('zipReadRange','Clip read-ahead and bypass single STORED read window','IO/heap','STORED or mixed output range, raw body binding preserved','16 MiB -> 4 KiB scoped read; 32 MiB -> 182296 B crossing entries','native file-backed ZIP with mixed table semantics','raw/matrix.csv','high','PATCH_READY','seekable body call costs and HTTP p95 not measured','range'),
 ('zipEntries','Reuse verified tail bytes when whole directory fits','IO/heap','central directory is completely contained in the fetched tail','384 entries: 91669 -> 65557 source bytes; 1280 and 2400 fallback unchanged','four directory sizes and native ready/reconstruct tests','raw/matrix.csv','high','PATCH_READY','compare on latest source','directory'),
 ('encodeZip; zipWrite; zipReadRange','Bound stored-entry staging and replay, cap batch prefetch','IO/heap','large STORED extents; no claim for compressed-only archives','137.0 -> 28.0 MB decoder alloc and 182.4 -> 35.7 MB constructor alloc; logical calls 5 -> 39','two 18 MiB stored entries, mixed small-entry control, paired native replay','raw/matrix.csv','high memory; deployment call-cost unknown','PROTOTYPE_ONLY','shape cold/high-latency authority backing before adopting whole variant','deep,storebuild,stream,batch'),
 ('zipParse; repReadCache.putDerived','Charge retained table backing once plus unit header arrays','heap accounting','immutable parsed ZIP representation; cached slices retain backing array','native mixed quote 9374 -> 7191 B; other shapes can cost more','estimated derived-cache membership, not measured RSS','raw/native-tests.txt','high mechanism; residency times unmeasured','PROMISING_NEEDS_VALIDATION','verify retention charge over a diverse table census','cache'),
 ('encodeZip raw','Read RAW directly into final table capacity','allocation','same offset and complete ReadAt; no partial table published','exact generated recipe digest; isolated allocation not timed separately','same native builder and bounded proof','raw/matrix.csv','high exactness; unknown marginal time','PROMISING_NEEDS_VALIDATION','test very large real RAW portions and ZIP metadata','raw'),
 ('zipWrite; repIRReconstructStream','Bound replay ring by concrete SectionReader size','heap','ZIP validated sections; pipe-backed gzip still uses stock rolling history','see final compressed-entry allocation pairs','native exact mixed ZIP and existing byte-proof suites','raw/matrix.csv','high for bounded history','PATCH_READY','consider independently; still replays full entry','ring,clippedring'),
]
append('FINDINGS.tsv',[(f'MA67-{i:03}',p,a,b,'LOW',c,d,e,f,'MA67/'+g,h,j,k) for i,(a,b,c,d,e,f,g,h,j,k,patch) in enumerate(entries,1)])
def patchrow(i,name,e):
    path=Path('patches')/(name+'.patch')
    return f'MA67-{i:03}',p,'MA67/'+str(path),hashlib.sha256(path.read_bytes()).hexdigest(),e[1],'MA67/REPRODUCE.md',e[8],e[9]
append('PATCH_INDEX.tsv',[patchrow(i,name,e) for i,e in enumerate(entries,1) for name in e[-1].split(',')])
shutil.copyfile(prev/'IDEAS.md',stage/'IDEAS.md')
with (stage/'IDEAS.md').open('a') as f:
    f.write("""\n### MA67-IDEA-01: Seek exact ZIP DEFLATE within one large entry\nThe bounded ring only cuts allocation; current ZIP replay still covers the entire selected deflated entry. Test existing gzip bit-offset machinery on ZIP entries, rate-limit proof/index cost, and account for predicted dynamic blocks that may force a full-block header reconstruction.\n\n### MA67-IDEA-02: Tune body-call granularity by backing kind\nBounded whole ZIP locally reduced byte work and heap but raised source calls. Replay shaped upstream costs, including remote/nested authority and cold open, before enabling a prefetch/window policy across all backings.\n""")
