import csv,hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
based='437b632e0aeeba6894ef8e6f30d4d999dc732826'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=list(csv.DictReader((out/'LR36/raw/admissions.tsv').open(),delimiter='\t'))
add('FINDINGS.tsv',[(f'LR36-{v["id"]}',pin,v['symbols'],v['mechanism'],'LOW','resource',v['contract'],v['effect'],v['scope'],f'LR36/raw/{v["evidence"]}','actual staged regular files; exact native receipts and checksums',v['status'],v['next']) for v in rows])
add('PATCH_INDEX.tsv',[(f'LR36-{v["id"]}',pin if v['patch']=='df39-composed' else based,path:=f'LR36/patches/{v["patch"]}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),v['symbols']+('' if v['patch']=='df39-composed' else '; requires reconstructed MA54 composed source'),'LR36/REPRODUCE.md',v['status'],v['next']) for v in rows])
add('RESEARCH_INDEX.tsv',[('LR36','LR36/SOURCES.md','Seven full primary exports, 124 pages; 2023 control and 2025–2026 recent work','bounded verified cursors, fixed selection tree, exact CRC backfill and adaptive directory spans','native file compaction and old ZSR1 compatibility, matched SHA, held-out uneven sources and actual read accounting','EFFECTIVE: materially lower allocation and wall time on regular compactions; no format or verification change')])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b"""
### LR36-IDEA-01: Precompute the directory only when wire prefixes align sufficiently
A destination prefix cannot be recovered from a coarser directory alone. If all input directories are already at least as fine as the new output, a metadata-observed histogram can avoid one output backpatch in a separate experiment. Fully validate every source and the canonical output anyway; compare higher file activation cost and avoid generalizing from legacy-width fixtures.

### LR36-IDEA-02: Keep input read counters, bounds, and measured heap separate
An exact one-pass cursor avoids an entire logical body reread, but the smaller buffer can keep the request count unchanged. Measure actual raw read requests and resident state under declared concurrent compaction and caching policies before claiming physical device bandwidth or foreground QoS.
""")
