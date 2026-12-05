from pathlib import Path
import subprocess,hashlib,sys
out,repo,parent=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ("001","planAuthorityClosure;authClosureWire.write","Keep typed digests across planning and serialization","48.84 to 23.46 MB alloc in 512×324 isolated plan; first occurrence, held, and exact wire unchanged","cost.log","typed","Retarget separately; representation path still validates refs."),
 ("002","authRecord.marshalInto;planAuthorityClosure;authClosureWire.write","Reuse a private destination while keeping canonical marshal and CRC validation","48.84 to 25.73 MB alloc in 512×324 isolated plan","cost.log","record","Keep the same early record error and do not reuse parser-owned input."),
 ("003","importAuthorityClosure","Reuse verified payload scratch after synchronous staging","20.32 to 15.25 MB alloc on the authentic 5.41 MB import; timing results vary","import.log","import","No change to existing proof, importer cap or write pipeline."),
 ("004","Authority native closure planning/write/import","Compose three exact allocation mechanisms","48.84 to 0.355 MB isolated plan; four exact native wire receipts and old-peer/restart proof","native-combined.receipt","combined","Check independent host resource profile and latest closed pin before promotion."),
]
add('FINDINGS.tsv',[(f'MA51-{i}',pin,s,method,'LOW','resource','exact native wire and staging',effect,'native closure export/import, valid scratch fixtures',f'MA51/raw/{e}','exact receipts; isolated/local performance','PATCH_READY',nxt)for i,s,method,effect,e,m,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA51-{i}',pin,path:=f'MA51/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'MA51/REPRODUCE.md','PATCH_READY',nxt)for i,s,method,effect,e,m,nxt in rows])
add('COVERAGE.tsv',[('MA51',pin,'zeros3.go',85709,86202,'authClosureOrder .. countingByteReader',(out/'MA51/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA51-001..004',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b"""
### MA51-IDEA-01: Bound imported record count metadata without assuming parser ownership
Verified component buffers can be reused after synchronous staging. That proof does not cover imported record parse buffers or representation descriptors. Measure any retained-byte opportunity separately and prove parser results own all dependent slices and ordering before attempting reuse. Keep the trailer and object-level proof gates intact.

### MA51-IDEA-02: Preserve conservative negotiated fallback before changing frame geometry
Already-held bases give much thinner transfers independent of the scratch edits. Scope any native transfer optimization to supported peers and exact held identities; compare legacy fallback, physical writes and resumed transfers before proposing a format change.
""")
