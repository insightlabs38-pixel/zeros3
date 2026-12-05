from pathlib import Path
import hashlib, sys
source,stage=map(Path,sys.argv[1:])
p='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def append(filename,records):
    with (stage/filename).open('w') as f:
        f.write((source/filename).read_text())
        for v in records: print(*v,sep='\t',file=f)
entries=[
 ('zipParse; zipReadRange; newDFSeekLayout','Capture exact unit bit offsets during encode and share native DEFLATE seek engine','IO/CPU','testing-only tagged ZIP recipe; whole proof validates bit offsets and object digest','held-out 4.53 MB -> 156 KB 4 KiB source reads at +4110 table bytes including headers','eight native ZIP fixtures with direct/ranged/whole tests; no compatibility marker','LR42/raw/native-summary.csv','high on lab archives','PROTOTYPE_ONLY','feature flag, provenance, downgrade and compatibility design before deployment'),
 ('repIREncodeStream; repIRMaterializeRange','Separate exact dynamic header cost from checkpoint density','CPU/metadata','native predictive output and bit offsets unchanged','2 MiB JSON adds 405 B skeleton to avoid most header-only units and IO','3348 byte comparisons, 7 adaptive token caps and true archive lookups','LR42/raw/adaptive-summary.csv','high for tested corpus; no generic threshold','PROMISING_NEEDS_VALIDATION','avoid tuning a universal token cutoff; price locality and real workloads'),
 ('zipStoredLayout; zipWriteStoredDF','Derive exact five-byte stored-DEFLATE headers and range geometry from original skeleton','IO/CPU','large all-stored DEFLATE blocks, whole proof unchanged','2 MiB -> 4 KiB actual underlying plaintext reads; same one call, root and table','five process pairs and 648 exact alignment assertions plus targeted race','LR42/raw/stored-summary.csv','high on formal shape and observed fixtures','PATCH_READY','reconcile against current source; measure representative rough archive distribution'),
 ('repPlainWin; prefetchZipRange','Coalesce explicit-header ranges into bounded predicted plaintext extent','IO/latency','opt-in lab only; no broad prefetch decision; fallback preserves proof','42 -> 1 calls at unchanged ~625 KB on JSON 64 KiB; 15 -> 1 at 377 KB on holdout','mixed ZIP, two delays over local body source, strong and weak lanes','LR42/raw/coalesce-summary.csv','high for logical bytes; simulated network','PROTOTYPE_ONLY','shape real nested remote authority and preserve ciphertext/source verification'),
 ('repIRRangeIndex.Checkpoints','Compare sparse bit offsets at strides 1/4/16/64','disk/CPU','late narrow queries across compressor styles','stride 64 may read > entire entry due lead-in and repeatedly requested history','10 deterministic fixtures plus current engine source holdout; exact output independently verified','LR42/raw/exact-summary.csv','high for checked geometry','NEGATIVE_WITH_EVIDENCE','do not select very sparse global stride without demand gates'),
]
append('FINDINGS.tsv',[(f'LR42-{i:03}',p,a,b,'LOW',c,d,e,f,g,h,j,k) for i,(a,b,c,d,e,f,g,h,j,k) in enumerate(entries,1)])
def patch(i,name):
 e=entries[i-1]; path=Path('patches')/(name+'.patch')
 return f'LR42-{i:03}',p,'LR42/'+str(path),hashlib.sha256(path.read_bytes()).hexdigest(),e[1],'LR42/REPRODUCE.md',e[8],e[9]
append('PATCH_INDEX.tsv',[patch(1,'native-zip-seek'),patch(3,'native-zip-stored'),patch(4,'native-zip-coalesce')])
append('RESEARCH_INDEX.tsv',[('LR42','LR42/SOURCES.md','Eight browser PDFs (95 pp), two complete HTML articles, one citation-followed PDF','Exact partial ZIP DEFLATE; priced offsets and Huffman headers; pure stored block direct ranges; bounded read coalescing','10 fixtures, 3348 direct checks, 472 native ranges, 648 stored edges, adaptive and shaped controls','EFFECTIVE no-format stored-decode; PROMISING tagged seek and bounded coalescing')])
append('IDEAS.md',[])
with (stage/'IDEAS.md').open('a') as f:
    f.write('''\n### LR42-IDEA-01: Disposable, proof-derived ZIP seek metadata\nA future index could leave the existing recipe digest unchanged if separately keyed by that exact content and created only after whole replay. Quantify how often repeated narrow reads amortize construction and retained spill, and define versioning, invalidation and safe absence. Current tagged proof lab does not implement this.\n\n### LR42-IDEA-02: Coalesce explicit spans under nested authority\nThe request-local predicted extent traded fewer logical body calls for no extra bytes compared with narrow replay on two 64 KiB fixtures. Shape real nested hot/cold body-call costs and adjacent prefetch rather than importing the local sleep model.\n''')
